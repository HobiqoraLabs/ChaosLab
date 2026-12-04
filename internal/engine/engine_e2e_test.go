package engine

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/HobiqoraLabs/ChaosLab/internal/definition"
	"github.com/HobiqoraLabs/ChaosLab/internal/project"
)

func TestProxyScopeMethodsBodyAndLatency(t *testing.T) {
	type targetRequest struct {
		method string
		path   string
		query  string
	}
	seen := make(chan targetRequest, 8)
	server := newEngineTestServer(t, http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		seen <- targetRequest{method: request.Method, path: request.URL.Path, query: request.URL.RawQuery}
		_, _ = io.WriteString(writer, "healthy")
	}))
	ctx, experiment, target := createEngineDefinitions(t, server.URL+"/health?fixed=1", definition.Fault{Type: "latency", Delay: "10ms"}, "10s")
	fixture := startEngineFixture(t, ctx, experiment, target)
	proxyURL := fixture.run.ProxyURL()

	started := time.Now()
	response := engineRequest(t, http.MethodGet, proxyURL+"/untrusted/path?override=1", nil)
	latency := time.Since(started)
	body, err := io.ReadAll(response.Body)
	_ = response.Body.Close()
	if err != nil {
		t.Fatalf("read GET response: %v", err)
	}
	if response.StatusCode != http.StatusOK || response.Header.Get("X-ChaosLab-Injected") != "latency" || string(body) != "healthy" {
		t.Fatalf("GET response = status %d, injected %q, body %q", response.StatusCode, response.Header.Get("X-ChaosLab-Injected"), body)
	}
	if latency < 10*time.Millisecond {
		t.Errorf("latency fault added %s; want at least 10ms", latency)
	}
	if got := <-seen; got != (targetRequest{method: http.MethodGet, path: "/health", query: "fixed=1"}) {
		t.Errorf("forwarded request = %+v; want exact configured endpoint", got)
	}

	response = engineRequest(t, http.MethodHead, proxyURL, nil)
	_ = response.Body.Close()
	if response.StatusCode != http.StatusOK || response.Header.Get("X-ChaosLab-Injected") != "latency" {
		t.Errorf("HEAD response = status %d, injected %q", response.StatusCode, response.Header.Get("X-ChaosLab-Injected"))
	}
	if got := <-seen; got != (targetRequest{method: http.MethodHead, path: "/health", query: "fixed=1"}) {
		t.Errorf("forwarded HEAD = %+v; want exact configured endpoint", got)
	}

	response = engineRequest(t, http.MethodPost, proxyURL, nil)
	if response.StatusCode != http.StatusMethodNotAllowed || response.Header.Get("X-ChaosLab-Rejected") != "method" {
		t.Errorf("POST response = %d with rejection %q; want method rejection", response.StatusCode, response.Header.Get("X-ChaosLab-Rejected"))
	}
	drainEngineResponse(t, response)
	response = engineRequest(t, http.MethodGet, proxyURL, strings.NewReader("body"))
	if response.StatusCode != http.StatusBadRequest || response.Header.Get("X-ChaosLab-Rejected") != "request-body" {
		t.Errorf("GET with body response = %d with rejection %q; want body rejection", response.StatusCode, response.Header.Get("X-ChaosLab-Rejected"))
	}
	drainEngineResponse(t, response)
	chunkedRequest, err := http.NewRequest(http.MethodGet, proxyURL, io.NopCloser(strings.NewReader("chunked body")))
	if err != nil {
		t.Fatal(err)
	}
	chunkedRequest.ContentLength = -1
	chunkedResponse, err := (&http.Client{Timeout: 3 * time.Second}).Do(chunkedRequest)
	if err != nil {
		t.Fatalf("chunked GET through proxy: %v", err)
	}
	if chunkedResponse.StatusCode != http.StatusBadRequest || chunkedResponse.Header.Get("X-ChaosLab-Rejected") != "request-body" {
		t.Errorf("chunked GET response = %d with rejection %q; want body rejection", chunkedResponse.StatusCode, chunkedResponse.Header.Get("X-ChaosLab-Rejected"))
	}
	drainEngineResponse(t, chunkedResponse)
	response = engineRequest(t, http.MethodGet, wrongEngineProxyToken(proxyURL), nil)
	if response.StatusCode != http.StatusNotFound {
		t.Errorf("invalid proxy path status = %d; want 404", response.StatusCode)
	}
	drainEngineResponse(t, response)

	result := fixture.finish(t, true)
	if result.Requests != 2 || result.InjectedFaults != 2 || result.Rejected != 3 || result.UpstreamErrors != 0 {
		t.Errorf("run result = %+v; want 2 forwarded, 2 injected, 3 rejected, and no upstream errors", result)
	}
	if _, err := os.Stat(filepath.Join(ctx.Root, activeRunRelativePath)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("active state remains after stop: %v", err)
	}
	logData, err := os.ReadFile(result.LogPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"experiment run started", "fault injected", "experiment run finished"} {
		if !strings.Contains(string(logData), want) {
			t.Errorf("run log %q does not contain %q", logData, want)
		}
	}
	info, err := os.Stat(result.LogPath)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Errorf("log permissions = %o; want 600", info.Mode().Perm())
	}
	stateInfo, err := os.Stat(filepath.Join(ctx.Root, ".chaos", "state"))
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && stateInfo.Mode().Perm() != 0o700 {
		t.Errorf("state directory permissions = %o; want 700", stateInfo.Mode().Perm())
	}
	lockInfo, err := os.Stat(filepath.Join(ctx.Root, filepath.FromSlash(activeRunLockRelativePath)))
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && lockInfo.Mode().Perm() != 0o600 {
		t.Errorf("run lock permissions = %o; want 600", lockInfo.Mode().Perm())
	}
	ignore, err := os.ReadFile(filepath.Join(ctx.Root, ".chaos", ".gitignore"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(ignore), "/logs/") || !strings.Contains(string(ignore), "/state/") {
		t.Errorf("runtime ignore file = %q; want logs and state exclusions", ignore)
	}
}

func TestErrorRateOneAlwaysInjectsAndDoesNotContactTarget(t *testing.T) {
	var targetRequests atomic.Int32
	server := newEngineTestServer(t, http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		targetRequests.Add(1)
		writer.WriteHeader(http.StatusOK)
	}))
	ctx, experiment, target := createEngineDefinitions(t, server.URL+"/", definition.Fault{Type: "error-rate", Probability: 1}, "10s")
	fixture := startEngineFixture(t, ctx, experiment, target)

	response := engineRequest(t, http.MethodGet, fixture.run.ProxyURL(), nil)
	body, err := io.ReadAll(response.Body)
	_ = response.Body.Close()
	if err != nil {
		t.Fatalf("read injected response: %v", err)
	}
	if response.StatusCode != http.StatusServiceUnavailable || response.Header.Get("X-ChaosLab-Injected") != "true" || !strings.Contains(string(body), "injected error") {
		t.Errorf("error-rate response = status %d, header %q, body %q", response.StatusCode, response.Header.Get("X-ChaosLab-Injected"), body)
	}
	if got := targetRequests.Load(); got != 0 {
		t.Errorf("target received %d requests for a fully injected error-rate run", got)
	}
	result := fixture.finish(t, true)
	if result.Requests != 1 || result.InjectedFaults != 1 || result.UpstreamErrors != 0 {
		t.Errorf("error-rate run result = %+v", result)
	}
}

func TestUpstreamFailureReturnsBadGatewayAndIsLogged(t *testing.T) {
	server := newEngineTestServer(t, http.NotFoundHandler())
	ctx, experiment, target := createEngineDefinitions(t, server.URL+"/", definition.Fault{Type: "latency", Delay: "1ms"}, "10s")
	fixture := startEngineFixture(t, ctx, experiment, target)
	server.Close()

	response := engineRequest(t, http.MethodGet, fixture.run.ProxyURL(), nil)
	body, err := io.ReadAll(response.Body)
	_ = response.Body.Close()
	if err != nil {
		t.Fatalf("read bad-gateway response: %v", err)
	}
	if response.StatusCode != http.StatusBadGateway || !strings.Contains(string(body), "could not reach") {
		t.Errorf("upstream failure response = status %d, body %q", response.StatusCode, body)
	}
	result := fixture.finish(t, true)
	if result.UpstreamErrors != 1 {
		t.Errorf("upstream error count = %d; want 1", result.UpstreamErrors)
	}
	logData, err := os.ReadFile(result.LogPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(logData), "forward request failed") {
		t.Errorf("run log %q does not include the upstream failure", logData)
	}
}

func TestRunAutomaticallyStopsAtTotalRequestBudget(t *testing.T) {
	var targetRequests atomic.Int32
	server := newEngineTestServer(t, http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		targetRequests.Add(1)
		writer.WriteHeader(http.StatusOK)
	}))
	ctx, experiment, target := createEngineDefinitions(t, server.URL+"/", definition.Fault{Type: "latency", Delay: "1ms"}, "10s")
	fixture := startEngineFixture(t, ctx, experiment, target)
	fixture.run.maxRequests = 2
	fixture.run.maxRequestsPerSecond = 10

	for requestNumber := 1; requestNumber <= 2; requestNumber++ {
		response := engineRequest(t, http.MethodGet, fixture.run.ProxyURL(), nil)
		if response.StatusCode != http.StatusOK {
			t.Errorf("request %d status = %d; want 200", requestNumber, response.StatusCode)
		}
		drainEngineResponse(t, response)
	}
	result := fixture.finish(t, false)
	if result.Reason != "total request safety limit reached" || result.Requests != 2 || result.Rejected != 0 {
		t.Errorf("total-budget result = %+v", result)
	}
	if got := targetRequests.Load(); got != 2 {
		t.Errorf("target received %d requests after a total budget of 2", got)
	}
}

func TestRequestBeyondTotalBudgetIsRejected(t *testing.T) {
	server := newEngineTestServer(t, http.NotFoundHandler())
	ctx, experiment, target := createEngineDefinitions(t, server.URL+"/", definition.Fault{Type: "latency", Delay: "1ms"}, "10s")
	fixture := startEngineFixture(t, ctx, experiment, target)
	fixture.run.maxRequests = 1
	fixture.run.requests.Store(1)
	response := httptest.NewRecorder()
	if admitted, _ := fixture.run.admitRequest(response); admitted {
		t.Fatal("admitRequest() accepted a request beyond the total budget")
	}
	if response.Code != http.StatusServiceUnavailable || response.Header().Get("X-ChaosLab-Rejected") != "total-request-limit" {
		t.Errorf("over-budget response = status %d, rejected %q", response.Code, response.Header().Get("X-ChaosLab-Rejected"))
	}
	result := fixture.finish(t, false)
	if result.Reason != "total request safety limit reached" || result.Requests != 1 || result.Rejected != 1 {
		t.Errorf("over-budget result = %+v", result)
	}
}

func TestRunAutomaticallyStopsAtRollingRequestRateLimit(t *testing.T) {
	var targetRequests atomic.Int32
	server := newEngineTestServer(t, http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		targetRequests.Add(1)
		writer.WriteHeader(http.StatusOK)
	}))
	ctx, experiment, target := createEngineDefinitions(t, server.URL+"/", definition.Fault{Type: "latency", Delay: "1ms"}, "10s")
	fixture := startEngineFixture(t, ctx, experiment, target)
	fixture.run.maxRequests = 10
	fixture.run.maxRequestsPerSecond = 2

	for requestNumber := 1; requestNumber <= 3; requestNumber++ {
		response := engineRequest(t, http.MethodGet, fixture.run.ProxyURL(), nil)
		if requestNumber <= 2 {
			if response.StatusCode != http.StatusOK {
				t.Errorf("request %d status = %d; want 200", requestNumber, response.StatusCode)
			}
		} else if response.StatusCode != http.StatusTooManyRequests || response.Header.Get("X-ChaosLab-Rejected") != "request-rate-limit" {
			t.Errorf("request over rolling rate budget = status %d, rejected %q; want request-rate-limit rejection", response.StatusCode, response.Header.Get("X-ChaosLab-Rejected"))
		}
		drainEngineResponse(t, response)
	}
	result := fixture.finish(t, false)
	if result.Reason != "request rate safety limit reached" || result.Requests != 2 || result.Rejected != 1 {
		t.Errorf("rate-budget result = %+v", result)
	}
	if got := targetRequests.Load(); got != 2 {
		t.Errorf("target received %d requests after a rate budget of 2 per second", got)
	}
}

func TestProxyRejectsBeyondConcurrentRequestLimit(t *testing.T) {
	arrived := make(chan struct{}, maxConcurrentRequests)
	release := make(chan struct{})
	targetServer := newEngineTestServer(t, http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		arrived <- struct{}{}
		select {
		case <-release:
			writer.WriteHeader(http.StatusOK)
		case <-request.Context().Done():
		}
	}))
	var releaseOnce sync.Once
	releaseTarget := func() { releaseOnce.Do(func() { close(release) }) }
	t.Cleanup(releaseTarget)
	ctx, experiment, target := createEngineDefinitions(t, targetServer.URL+"/", definition.Fault{Type: "latency", Delay: "1ms"}, "10s")
	fixture := startEngineFixture(t, ctx, experiment, target)
	fixture.run.maxRequestsPerSecond = maxConcurrentRequests + 1
	transport := &http.Transport{MaxConnsPerHost: maxConcurrentRequests + 2, DisableKeepAlives: true}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, Timeout: 8 * time.Second}
	completed := make(chan *http.Response, maxConcurrentRequests)
	errorsFound := make(chan error, maxConcurrentRequests)
	for range maxConcurrentRequests {
		go func() {
			response, err := client.Get(fixture.run.ProxyURL())
			if err != nil {
				errorsFound <- err
				return
			}
			completed <- response
		}()
	}
	for i := 0; i < maxConcurrentRequests; i++ {
		select {
		case <-arrived:
		case err := <-errorsFound:
			t.Fatalf("concurrent request failed before filling limit: %v", err)
		case <-time.After(5 * time.Second):
			t.Fatalf("only %d requests reached target; wanted %d", i, maxConcurrentRequests)
		}
	}
	response, err := client.Get(fixture.run.ProxyURL())
	if err != nil {
		t.Fatalf("request beyond concurrency limit: %v", err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusServiceUnavailable || response.Header.Get("X-ChaosLab-Rejected") != "concurrency-limit" {
		t.Errorf("request over concurrency cap = status %d, rejected %q", response.StatusCode, response.Header.Get("X-ChaosLab-Rejected"))
	}
	releaseTarget()
	for i := 0; i < maxConcurrentRequests; {
		select {
		case response := <-completed:
			if response.StatusCode != http.StatusOK {
				t.Errorf("request %d status = %d; want 200", i, response.StatusCode)
			}
			_ = response.Body.Close()
			i++
		case err := <-errorsFound:
			t.Errorf("in-flight request failed: %v", err)
			i++
		case <-time.After(5 * time.Second):
			t.Fatalf("timed out collecting in-flight response %d", i)
		}
	}
	result := fixture.finish(t, true)
	if result.Requests != maxConcurrentRequests+1 || result.Rejected != 1 || result.InjectedFaults != maxConcurrentRequests {
		t.Errorf("concurrency run result = %+v", result)
	}
	logData, err := os.ReadFile(result.LogPath)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(string(logData), "msg=\"fault injected\""); got != 5 {
		t.Errorf("sampled fault log entries = %d; want 5 for %d injections", got, result.InjectedFaults)
	}
}

func TestStartRejectsCanceledOrChangedPlansAndSecondActiveRun(t *testing.T) {
	server := newEngineTestServer(t, http.NotFoundHandler())
	ctx, experiment, target := createEngineDefinitions(t, server.URL+"/", definition.Fault{Type: "latency", Delay: "1ms"}, "10s")

	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Start(canceled, ctx, experiment, target); !errors.Is(err, context.Canceled) {
		t.Errorf("Start(canceled context) error = %v; want context.Canceled", err)
	}
	changedExperiment := experiment
	changedExperiment.Duration = "9s"
	if _, err := Start(context.Background(), ctx, changedExperiment, target); err == nil || !strings.Contains(err.Error(), "experiment definition changed") {
		t.Errorf("Start(changed experiment) error = %v; want definition-changed error", err)
	}
	changedTarget := target
	changedTarget.URL += "changed"
	if _, err := Start(context.Background(), ctx, experiment, changedTarget); err == nil || !strings.Contains(err.Error(), "target definition changed") {
		t.Errorf("Start(changed target) error = %v; want target-changed error", err)
	}
	experimentFile := filepath.Join(ctx.Root, ".chaos", "experiments", experiment.Name+".yaml")
	originalExperiment, err := os.ReadFile(experimentFile)
	if err != nil {
		t.Fatal(err)
	}
	changedExperimentFile := strings.Replace(string(originalExperiment), "duration: 10s", "duration: 9s", 1)
	if changedExperimentFile == string(originalExperiment) {
		t.Fatal("could not mutate the saved experiment fixture")
	}
	if err := os.WriteFile(experimentFile, []byte(changedExperimentFile), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Start(context.Background(), ctx, experiment, target); err == nil || !strings.Contains(err.Error(), "experiment definition changed") {
		t.Errorf("Start(after experiment file change) error = %v; want definition-changed error", err)
	}
	if err := os.WriteFile(experimentFile, originalExperiment, 0o644); err != nil {
		t.Fatal(err)
	}
	targetFile := filepath.Join(ctx.Root, ".chaos", "targets", target.Name+".yaml")
	originalTarget, err := os.ReadFile(targetFile)
	if err != nil {
		t.Fatal(err)
	}
	changedTargetFile := strings.Replace(string(originalTarget), target.URL, target.URL+"changed", 1)
	if changedTargetFile == string(originalTarget) {
		t.Fatal("could not mutate the saved target fixture")
	}
	if err := os.WriteFile(targetFile, []byte(changedTargetFile), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Start(context.Background(), ctx, experiment, target); err == nil || !strings.Contains(err.Error(), "target definition changed") {
		t.Errorf("Start(after target file change) error = %v; want target-changed error", err)
	}
	if err := os.WriteFile(targetFile, originalTarget, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(ctx.Root, activeRunRelativePath)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("invalid start attempts created active state: %v", err)
	}

	fixture := startEngineFixture(t, ctx, experiment, target)
	if _, err := Start(context.Background(), ctx, experiment, target); err == nil || !strings.Contains(err.Error(), "another run is active") {
		t.Errorf("second Start() error = %v; want active-run conflict", err)
	}
	if _, err := os.Stat(filepath.Join(ctx.Root, activeRunRelativePath)); err != nil {
		t.Errorf("second Start() removed the first run state: %v", err)
	}
	fixture.finish(t, true)
}

func TestRunStopsWhenDurationExpires(t *testing.T) {
	server := newEngineTestServer(t, http.NotFoundHandler())
	ctx, experiment, target := createEngineDefinitions(t, server.URL+"/", definition.Fault{Type: "latency", Delay: "1ms"}, "40ms")
	fixture := startEngineFixture(t, ctx, experiment, target)
	result := fixture.finish(t, false)
	if result.Reason != "duration elapsed" || result.Experiment != experiment.Name {
		t.Errorf("duration result = %+v", result)
	}
	if _, err := os.Stat(filepath.Join(ctx.Root, activeRunRelativePath)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("active state remains after duration expiry: %v", err)
	}
}

func TestStopRejectsMissingMalformedIncompleteAndRemoteState(t *testing.T) {
	tests := []struct {
		name string
		data []byte
		want string
	}{
		{name: "missing", want: "no active Chaos Lab run"},
		{name: "malformed", data: []byte("{"), want: "parse active run state"},
		{name: "incomplete", data: mustJSON(activeRunState{Version: 1}), want: "unsupported or incomplete"},
		{name: "remote control address", data: mustJSON(activeRunState{Version: 1, Token: "secret", ControlURL: "http://example.com/stop"}), want: "invalid local control address"},
		{name: "control credentials", data: mustJSON(activeRunState{Version: 1, Token: "secret", ControlURL: "http://user:pass@127.0.0.1:80/stop"}), want: "invalid local control address"},
		{name: "control query", data: mustJSON(activeRunState{Version: 1, Token: "secret", ControlURL: "http://127.0.0.1:80/stop?extra=1"}), want: "invalid local control address"},
		{name: "control fragment", data: mustJSON(activeRunState{Version: 1, Token: "secret", ControlURL: "http://127.0.0.1:80/stop#fragment"}), want: "invalid local control address"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			if _, err := project.Init(root); err != nil {
				t.Fatal(err)
			}
			ctx, err := project.Resolve(root, "")
			if err != nil {
				t.Fatal(err)
			}
			if test.data != nil {
				path := filepath.Join(root, filepath.FromSlash(activeRunRelativePath))
				if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, test.data, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			_, err = Stop(ctx)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("Stop() error = %v; want text %q", err, test.want)
			}
		})
	}
}

func TestStopRemovesStaleRunStateOnlyWhenRunLockIsFree(t *testing.T) {
	t.Run("stale run", func(t *testing.T) {
		var controlRequests atomic.Int32
		server := newEngineTestServer(t, http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			controlRequests.Add(1)
			writer.WriteHeader(http.StatusAccepted)
		}))
		root := t.TempDir()
		if _, err := project.Init(root); err != nil {
			t.Fatal(err)
		}
		ctx, err := project.Resolve(root, "")
		if err != nil {
			t.Fatal(err)
		}
		statePath := filepath.Join(root, filepath.FromSlash(activeRunRelativePath))
		if err := os.MkdirAll(filepath.Dir(statePath), 0o700); err != nil {
			t.Fatal(err)
		}
		state := activeRunState{
			Version:    activeRunStateVersion,
			Experiment: "abandoned",
			Token:      "stale-token",
			ControlURL: server.URL + "/stop",
			LogPath:    filepath.Join(root, ".chaos", "logs", "abandoned.log"),
			StartedAt:  time.Now().Add(-time.Minute),
		}
		if err := os.WriteFile(statePath, mustJSON(state), 0o600); err != nil {
			t.Fatal(err)
		}

		result, err := Stop(ctx)
		if err != nil {
			t.Fatalf("Stop() stale state error = %v", err)
		}
		if !result.StaleStateRemoved || result.LogPath != state.LogPath {
			t.Errorf("Stop() result = %+v; want stale state removed with original log path", result)
		}
		if got := controlRequests.Load(); got != 0 {
			t.Errorf("Stop() contacted stale control address %d times; want no request", got)
		}
		if _, err := os.Stat(statePath); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("stale state remains after recovery: %v", err)
		}
	})

	t.Run("active run", func(t *testing.T) {
		var controlRequests atomic.Int32
		server := newEngineTestServer(t, http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			controlRequests.Add(1)
			if request.Header.Get("Authorization") != "Bearer active-token" {
				http.Error(writer, "unauthorized", http.StatusUnauthorized)
				return
			}
			writer.WriteHeader(http.StatusAccepted)
		}))
		root := t.TempDir()
		if _, err := project.Init(root); err != nil {
			t.Fatal(err)
		}
		ctx, err := project.Resolve(root, "")
		if err != nil {
			t.Fatal(err)
		}
		statePath := filepath.Join(root, filepath.FromSlash(activeRunRelativePath))
		if err := os.MkdirAll(filepath.Dir(statePath), 0o700); err != nil {
			t.Fatal(err)
		}
		state := activeRunState{Version: activeRunStateVersion, Token: "active-token", ControlURL: server.URL + "/stop"}
		if err := os.WriteFile(statePath, mustJSON(state), 0o600); err != nil {
			t.Fatal(err)
		}
		lock, locked, err := acquireRunStateLock(filepath.Join(root, filepath.FromSlash(activeRunLockRelativePath)))
		if err != nil || !locked {
			t.Fatalf("acquire active run lock = %v, %v", locked, err)
		}
		defer lock.Close()

		result, err := Stop(ctx)
		if err != nil {
			t.Fatalf("Stop() active state error = %v", err)
		}
		if result.StaleStateRemoved || result.LogPath != state.LogPath {
			t.Errorf("Stop() result = %+v; want active stop request", result)
		}
		if got := controlRequests.Load(); got != 1 {
			t.Errorf("active stop control requests = %d; want 1", got)
		}
		if _, err := os.Stat(statePath); err != nil {
			t.Errorf("active state was removed while its lock was held: %v", err)
		}
	})
}

func TestStopPreservesUnverifiableLegacyRunState(t *testing.T) {
	root := t.TempDir()
	if _, err := project.Init(root); err != nil {
		t.Fatal(err)
	}
	ctx, err := project.Resolve(root, "")
	if err != nil {
		t.Fatal(err)
	}
	statePath := filepath.Join(root, filepath.FromSlash(activeRunRelativePath))
	if err := os.MkdirAll(filepath.Dir(statePath), 0o700); err != nil {
		t.Fatal(err)
	}
	state := activeRunState{Version: 1, Token: "legacy-token", ControlURL: "http://127.0.0.1:1/stop", LogPath: "legacy.log"}
	if err := os.WriteFile(statePath, mustJSON(state), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Stop(ctx); err == nil || !strings.Contains(err.Error(), "cannot be safely verified automatically") {
		t.Fatalf("Stop() on unreachable version-1 state error = %v; want manual-verification guidance", err)
	}
	if _, err := os.Stat(statePath); err != nil {
		t.Errorf("unverifiable legacy state was removed: %v", err)
	}
}

func TestStopRequiresValidRunControlToken(t *testing.T) {
	server := newEngineTestServer(t, http.NotFoundHandler())
	ctx, experiment, target := createEngineDefinitions(t, server.URL+"/", definition.Fault{Type: "latency", Delay: "1ms"}, "10s")
	fixture := startEngineFixture(t, ctx, experiment, target)
	statePath := filepath.Join(ctx.Root, filepath.FromSlash(activeRunRelativePath))
	stateData, err := os.ReadFile(statePath)
	if err != nil {
		t.Fatal(err)
	}
	var state activeRunState
	if err := json.Unmarshal(stateData, &state); err != nil {
		t.Fatal(err)
	}
	state.Token = "incorrect-token"
	tampered, err := json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(statePath, tampered, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Stop(ctx); err == nil || !strings.Contains(err.Error(), "HTTP 401") {
		t.Fatalf("Stop() with invalid token error = %v; want HTTP 401", err)
	}
	if err := os.WriteFile(statePath, stateData, 0o600); err != nil {
		t.Fatal(err)
	}
	fixture.finish(t, true)
}

func TestPinnedDialerRefusesHostDriftAndNonLoopbackAddresses(t *testing.T) {
	dial := pinnedLoopbackDialer("localhost", []net.IPAddr{{IP: net.ParseIP("127.0.0.1")}})
	if _, err := dial(context.Background(), "tcp", "example.com:80"); err == nil || !strings.Contains(err.Error(), "unexpected upstream host") {
		t.Errorf("dialer accepted mismatched hostname: %v", err)
	}
	dial = pinnedLoopbackDialer("localhost", []net.IPAddr{{IP: net.ParseIP("192.0.2.1")}})
	if _, err := dial(context.Background(), "tcp", "localhost:80"); err == nil || !strings.Contains(err.Error(), "no loopback address") {
		t.Errorf("dialer accepted non-loopback resolution: %v", err)
	}
}

type engineFixture struct {
	context  project.Context
	run      *Run
	runCtx   context.Context
	cancel   context.CancelFunc
	finished bool
}

func createEngineDefinitions(t *testing.T, endpoint string, fault definition.Fault, duration string) (project.Context, definition.Experiment, definition.Target) {
	t.Helper()
	root := t.TempDir()
	if _, err := project.Init(root); err != nil {
		t.Fatal(err)
	}
	ctx, err := project.Resolve(root, "")
	if err != nil {
		t.Fatal(err)
	}
	target := definition.Target{Version: definition.SchemaVersion, Name: "local", Type: "http", URL: endpoint}
	if _, err := definition.SaveTarget(ctx, target); err != nil {
		t.Fatal(err)
	}
	experiment := definition.Experiment{Version: definition.SchemaVersion, Name: "trial", Target: target.Name, Duration: duration, Fault: fault}
	if _, err := definition.SaveExperiment(ctx, experiment); err != nil {
		t.Fatal(err)
	}
	return ctx, experiment, target
}

func startEngineFixture(t *testing.T, ctx project.Context, experiment definition.Experiment, target definition.Target) *engineFixture {
	t.Helper()
	runCtx, cancel := context.WithCancel(context.Background())
	run, err := Start(runCtx, ctx, experiment, target)
	if err != nil {
		cancel()
		t.Fatalf("Start() error = %v", err)
	}
	fixture := &engineFixture{context: ctx, run: run, runCtx: runCtx, cancel: cancel}
	t.Cleanup(func() {
		if fixture.finished {
			return
		}
		fixture.cancel()
		if _, err := fixture.run.Wait(fixture.runCtx); err != nil {
			t.Errorf("cleanup run: %v", err)
		}
		fixture.finished = true
	})
	return fixture
}

func (f *engineFixture) finish(t *testing.T, requestStop bool) Result {
	t.Helper()
	if requestStop {
		if _, err := Stop(f.context); err != nil {
			t.Fatalf("Stop() error = %v", err)
		}
	}
	result, err := f.run.Wait(f.runCtx)
	f.finished = true
	f.cancel()
	if err != nil {
		t.Fatalf("Run.Wait() error = %v", err)
	}
	return result
}

func newEngineTestServer(t *testing.T, handler http.Handler) *httptest.Server {
	t.Helper()
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen on IPv4 loopback: %v", err)
	}
	server := httptest.NewUnstartedServer(handler)
	server.Listener = listener
	server.Start()
	t.Cleanup(server.Close)
	return server
}

func engineRequest(t *testing.T, method, target string, body io.Reader) *http.Response {
	t.Helper()
	request, err := http.NewRequest(method, target, body)
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Timeout: 3 * time.Second}
	response, err := client.Do(request)
	if err != nil {
		t.Fatalf("%s %s: %v", method, target, err)
	}
	return response
}

func drainEngineResponse(t *testing.T, response *http.Response) {
	t.Helper()
	if _, err := io.Copy(io.Discard, response.Body); err != nil {
		t.Errorf("drain response: %v", err)
	}
	if err := response.Body.Close(); err != nil {
		t.Errorf("close response: %v", err)
	}
}

func wrongEngineProxyToken(proxyURL string) string {
	parsed, err := url.Parse(proxyURL)
	if err != nil {
		panic(err)
	}
	parsed.Path = "/not-a-valid-token"
	return parsed.String()
}

func mustJSON(value any) []byte {
	data, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	return data
}
