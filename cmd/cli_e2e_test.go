package cmd

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/HobiqoraLabs/ChaosLab/internal/project"
)

// TestCLIHelperProcess runs the real Cobra CLI in a child test process so
// command exit codes, flags, stdout, and stderr can be checked end to end.
func TestCLIHelperProcess(t *testing.T) {
	if os.Getenv("CHAOS_CLI_HELPER") != "1" {
		return
	}
	separator := -1
	for i, arg := range os.Args {
		if arg == "--" {
			separator = i
			break
		}
	}
	if separator < 0 {
		os.Exit(2)
	}
	os.Args = append([]string{os.Args[0]}, os.Args[separator+1:]...)
	Execute()
	os.Exit(0)
}

func TestCLICommandsEndToEnd(t *testing.T) {
	projectDir := t.TempDir()
	result := runCLI(t, "--project", projectDir, "init")
	requireCLIOutput(t, result, "Initialized Chaos Lab project")
	result = runCLI(t, "--project", projectDir, "init")
	requireCLIFailure(t, result, "config already exists")

	result = runCLI(t, "--project", projectDir, "project", "show")
	requireCLIOutput(t, result, "Config:", filepath.Join(projectDir, ".chaos", "config.yaml"))

	result = runCLI(t, "--project", projectDir, "target", "list")
	requireCLIOutput(t, result, "No targets configured")

	targetServer := newLoopbackHTTPServer(t, http.NotFoundHandler())
	targetURL := targetServer.URL + "/health?fixed=1"

	result = runCLI(t, "--project", projectDir, "target", "add", "local-api", "--url", targetURL)
	requireCLIOutput(t, result, `Added target "local-api"`)
	result = runCLI(t, "--project", projectDir, "target", "list")
	requireCLIOutput(t, result, "local-api", targetURL)
	result = runCLI(t, "--project", projectDir, "target", "show", "local-api")
	requireCLIOutput(t, result, "Target:  local-api", targetURL)
	result = runCLI(t, "--project", projectDir, "target", "add", "local-api", "--url", targetURL)
	requireCLIFailure(t, result, "file already exists")
	result = runCLI(t, "--project", projectDir, "target", "add", "missing-url")
	requireCLIFailure(t, result, "required flag(s)", "not set")
	brokenTargetPath := filepath.Join(projectDir, ".chaos", "targets", "broken.yaml")
	if err := os.WriteFile(brokenTargetPath, []byte("[invalid"), 0o644); err != nil {
		t.Fatal(err)
	}
	requireCLIFailure(t, runCLI(t, "--project", projectDir, "target", "list"), "parse target")
	if err := os.Remove(brokenTargetPath); err != nil {
		t.Fatal(err)
	}

	result = runCLI(t, "--project", projectDir, "experiment", "create", "api-latency", "--target", "local-api", "--duration", "30s", "--fault", "latency", "--delay", "10ms")
	requireCLIOutput(t, result, "Created experiment", "chaos experiment plan api-latency", "chaos experiment run api-latency")
	result = runCLI(t, "--project", projectDir, "experiment", "create", "api-errors", "--target", "local-api", "--fault", "error-rate", "--probability", "0.1")
	requireCLIOutput(t, result, "Created experiment")
	result = runCLI(t, "--project", projectDir, "experiment", "create", "api-latency", "--target", "local-api")
	requireCLIFailure(t, result, "file already exists")
	result = runCLI(t, "--project", projectDir, "experiment", "list")
	requireCLIOutput(t, result, "api-latency", "latency delay=10ms", "api-errors", "probability=0.1")
	brokenExperimentPath := filepath.Join(projectDir, ".chaos", "experiments", "broken.yaml")
	if err := os.WriteFile(brokenExperimentPath, []byte("[invalid"), 0o644); err != nil {
		t.Fatal(err)
	}
	requireCLIFailure(t, runCLI(t, "--project", projectDir, "experiment", "list"), "parse experiment")
	if err := os.Remove(brokenExperimentPath); err != nil {
		t.Fatal(err)
	}
	result = runCLI(t, "--project", projectDir, "experiment", "validate", "api-latency")
	requireCLIOutput(t, result, `Experiment "api-latency" is valid`, "did not apply a fault")
	result = runCLI(t, "--project", projectDir, "experiment", "plan", "api-latency")
	requireCLIOutput(t, result, "Request limits: 1000 total, 20 in any rolling second, 32 concurrent", "Status: preview only", "no network request or fault action was made")

	result = runCLI(t, "--verbose", "--project", projectDir, "project", "show")
	requireCLIOutput(t, result, "Config:")
	if !strings.Contains(result.stderr, `msg="command started"`) || !strings.Contains(result.stderr, `msg="command completed"`) {
		t.Errorf("verbose command logs = %q, want start and completion events", result.stderr)
	}

	result = runCLI(t, "--project", projectDir, "target", "add", "remote-api", "--url", "https://example.com")
	requireCLIFailure(t, result, "loopback")
	result = runCLI(t, "--project", projectDir, "experiment", "create", "bad-flags", "--target", "local-api", "--fault", "latency", "--probability", "0.5")
	requireCLIFailure(t, result, "--probability can only be used")
	result = runCLI(t, "--project", projectDir, "experiment", "run", "api-latency")
	requireCLIFailure(t, result, "requires an interactive confirmation")
	requireContains(t, result.stdout, "Request limits: 1000 total, 20 in any rolling second, 32 concurrent")
	result = runCLI(t, "--project", projectDir, "experiment", "stop")
	requireCLIFailure(t, result, "no active Chaos Lab run")
	if _, err := os.Stat(filepath.Join(projectDir, ".chaos", "state", "active-run.json")); !os.IsNotExist(err) {
		t.Errorf("confirmation refusal left active run state; stat error = %v", err)
	}

	result = runCLI(t, "--project", projectDir, "completion", "bash")
	requireCLIOutput(t, result, "bash completion V2 for chaos")
	result = runCLI(t, "help", "experiment")
	requireCLIOutput(t, result, "Experiments are project-local definitions")
	result = runCLI(t)
	requireCLIOutput(t, result, "Usage:", "Available Commands:")

	result = runCLI(t, "--project", projectDir, "target", "show")
	requireCLIFailure(t, result, "accepts 1 arg")
	result = runCLI(t, "--project", projectDir, "experiment", "plan", "missing")
	requireCLIFailure(t, result, "chaos experiment plan", "missing.yaml")
	result = runCLI(t, "--project", projectDir, "ui")
	requireCLIFailure(t, result, "needs an interactive terminal")
}

func TestCLIExperimentRunEndToEnd(t *testing.T) {
	type targetRequest struct {
		method string
		path   string
		query  string
	}
	seen := make(chan targetRequest, 8)
	targetServer := newLoopbackHTTPServer(t, http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		seen <- targetRequest{method: request.Method, path: request.URL.Path, query: request.URL.RawQuery}
		_, _ = io.WriteString(writer, "healthy")
	}))

	projectDir := t.TempDir()
	requireCLIOutput(t, runCLI(t, "--project", projectDir, "init"), "Initialized Chaos Lab project")
	targetURL := targetServer.URL + "/health?fixed=1"
	requireCLIOutput(t, runCLI(t, "--project", projectDir, "target", "add", "local-api", "--url", targetURL), "Added target")
	requireCLIOutput(t, runCLI(t, "--project", projectDir, "experiment", "create", "latency", "--target", "local-api", "--duration", "30s", "--fault", "latency", "--delay", "10ms"), "Created experiment")

	running := startCLI(t, "--project", projectDir, "experiment", "run", "latency", "--yes")
	proxyLine := running.readUntilPrefix(t, "Proxy URL: ")
	proxyURL := strings.TrimSpace(strings.TrimPrefix(proxyLine, "Proxy URL: "))

	// A caller can add a suffix to the proxy path, but forwarding remains pinned
	// to the exact endpoint saved in the selected experiment.
	requestURL := proxyURL + "/untrusted/path?override=1"
	response, err := http.Get(requestURL)
	if err != nil {
		t.Fatalf("GET through proxy: %v", err)
	}
	body, readErr := io.ReadAll(response.Body)
	_ = response.Body.Close()
	if readErr != nil {
		t.Fatalf("read proxy response: %v", readErr)
	}
	if response.StatusCode != http.StatusOK || response.Header.Get("X-ChaosLab-Injected") != "latency" || string(body) != "healthy" {
		t.Fatalf("proxied GET response = status %d, injected %q, body %q", response.StatusCode, response.Header.Get("X-ChaosLab-Injected"), body)
	}
	if got := <-seen; got != (targetRequest{method: http.MethodGet, path: "/health", query: "fixed=1"}) {
		t.Errorf("target received %+v; expected configured endpoint only", got)
	}

	request, err := http.NewRequest(http.MethodHead, proxyURL, nil)
	if err != nil {
		t.Fatal(err)
	}
	response, err = http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("HEAD through proxy: %v", err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusOK || response.Header.Get("X-ChaosLab-Injected") != "latency" {
		t.Errorf("proxied HEAD response = status %d, injected %q", response.StatusCode, response.Header.Get("X-ChaosLab-Injected"))
	}
	if got := <-seen; got != (targetRequest{method: http.MethodHead, path: "/health", query: "fixed=1"}) {
		t.Errorf("target received %+v for HEAD; expected configured endpoint only", got)
	}

	response = requestProxy(t, http.MethodPost, proxyURL, nil)
	if response.StatusCode != http.StatusMethodNotAllowed || response.Header.Get("X-ChaosLab-Rejected") != "method" {
		t.Errorf("POST response = status %d, rejected %q; want method rejection", response.StatusCode, response.Header.Get("X-ChaosLab-Rejected"))
	}
	drainAndClose(t, response)
	response = requestProxy(t, http.MethodGet, proxyURL, strings.NewReader("body"))
	if response.StatusCode != http.StatusBadRequest || response.Header.Get("X-ChaosLab-Rejected") != "request-body" {
		t.Errorf("GET with body response = status %d, rejected %q; want body rejection", response.StatusCode, response.Header.Get("X-ChaosLab-Rejected"))
	}
	drainAndClose(t, response)
	response = requestProxy(t, http.MethodGet, wrongProxyToken(proxyURL), nil)
	if response.StatusCode != http.StatusNotFound {
		t.Errorf("invalid proxy path status = %d, want 404", response.StatusCode)
	}
	drainAndClose(t, response)

	stopResult := runCLI(t, "--project", projectDir, "experiment", "stop")
	requireCLIOutput(t, stopResult, "Stop request sent", ".chaos", "logs")

	output, stderr, err := running.finish(t)
	if err != nil {
		t.Fatalf("run process failed: %v\nstdout:\n%s\nstderr:\n%s", err, output, stderr)
	}
	requireContains(t, output, "Run finished: stopped by chaos experiment stop", "Requests: 2", "Faults applied: 2", "Requests rejected by proxy safeguards: 2")
	logPath := filepath.Join(projectDir, ".chaos", "logs")
	entries, err := os.ReadDir(logPath)
	if err != nil || len(entries) != 1 {
		t.Fatalf("run logs = %v, %v; want exactly one log", entries, err)
	}
	logFile := filepath.Join(logPath, entries[0].Name())
	logData, err := os.ReadFile(logFile)
	if err != nil {
		t.Fatal(err)
	}
	requireContains(t, string(logData), "experiment run started", "fault injected", "experiment run finished")
	info, err := os.Stat(logFile)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Errorf("run log permissions = %o; want 600", info.Mode().Perm())
	}
	if _, err := os.Stat(filepath.Join(projectDir, ".chaos", "state", "active-run.json")); !os.IsNotExist(err) {
		t.Errorf("active run state remained after stop; stat error = %v", err)
	}
	ignore, err := os.ReadFile(filepath.Join(projectDir, ".chaos", ".gitignore"))
	if err != nil {
		t.Fatal(err)
	}
	requireContains(t, string(ignore), "/logs/", "/state/")
}

func TestCLIExperimentRunCleansUpOnSIGTERM(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows does not deliver SIGTERM to child processes")
	}
	projectDir := t.TempDir()
	targetServer := newLoopbackHTTPServer(t, http.NotFoundHandler())
	requireCLIOutput(t, runCLI(t, "--project", projectDir, "init"), "Initialized Chaos Lab project")
	requireCLIOutput(t, runCLI(t, "--project", projectDir, "target", "add", "local-api", "--url", targetServer.URL+"/health"), "Added target")
	requireCLIOutput(t, runCLI(t, "--project", projectDir, "experiment", "create", "shutdown", "--target", "local-api", "--duration", "30s", "--fault", "latency", "--delay", "1ms"), "Created experiment")

	running := startCLI(t, "--project", projectDir, "experiment", "run", "shutdown", "--yes")
	proxyLine := running.readUntilPrefix(t, "Proxy URL: ")
	proxyURL := strings.TrimSpace(strings.TrimPrefix(proxyLine, "Proxy URL: "))
	if err := running.command.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatalf("send SIGTERM to running CLI: %v", err)
	}
	output, stderr, err := running.finish(t)
	if err != nil {
		t.Fatalf("CLI exit after SIGTERM: %v\nstdout:\n%s\nstderr:\n%s", err, output, stderr)
	}
	requireContains(t, output, "Run finished: interrupted or canceled")
	if _, err := os.Stat(filepath.Join(projectDir, ".chaos", "state", "active-run.json")); !os.IsNotExist(err) {
		t.Errorf("SIGTERM left active run state behind; stat error = %v", err)
	}
	entries, err := os.ReadDir(filepath.Join(projectDir, ".chaos", "logs"))
	if err != nil || len(entries) != 1 {
		t.Fatalf("run logs after SIGTERM = %v, %v; want one completed log", entries, err)
	}
	logData, err := os.ReadFile(filepath.Join(projectDir, ".chaos", "logs", entries[0].Name()))
	if err != nil {
		t.Fatal(err)
	}
	requireContains(t, string(logData), `reason="interrupted or canceled"`, "experiment run finished")
	parsedProxyURL, err := url.Parse(proxyURL)
	if err != nil {
		t.Fatal(err)
	}
	if parsedProxyURL.Scheme != "http" || !strings.HasPrefix(parsedProxyURL.Host, "127.0.0.1:") {
		t.Fatalf("running CLI printed unexpected proxy URL %q", proxyURL)
	}
	connection, err := net.DialTimeout("tcp4", parsedProxyURL.Host, 100*time.Millisecond)
	if err == nil {
		_ = connection.Close()
		t.Error("proxy listener remained open after SIGTERM cleanup")
	}
}

func TestCLIExperimentStopRecoversAfterProcessCrash(t *testing.T) {
	projectDir := t.TempDir()
	targetServer := newLoopbackHTTPServer(t, http.NotFoundHandler())
	requireCLIOutput(t, runCLI(t, "--project", projectDir, "init"), "Initialized Chaos Lab project")
	requireCLIOutput(t, runCLI(t, "--project", projectDir, "target", "add", "local-api", "--url", targetServer.URL+"/health"), "Added target")
	requireCLIOutput(t, runCLI(t, "--project", projectDir, "experiment", "create", "crash-recovery", "--target", "local-api", "--duration", "30s", "--fault", "latency", "--delay", "1ms"), "Created experiment")

	running := startCLI(t, "--project", projectDir, "experiment", "run", "crash-recovery", "--yes")
	running.readUntilPrefix(t, "Proxy URL: ")
	if err := running.command.Process.Kill(); err != nil {
		t.Fatalf("terminate running CLI process: %v", err)
	}
	if _, stderr, err := running.finish(t); err == nil {
		t.Fatalf("CLI unexpectedly exited successfully after forced termination; stderr:\n%s", stderr)
	}
	statePath := filepath.Join(projectDir, ".chaos", "state", "active-run.json")
	if _, err := os.Stat(statePath); err != nil {
		t.Fatalf("forced termination did not leave the expected stale-state fixture: %v", err)
	}

	result := runCLI(t, "--project", projectDir, "experiment", "stop")
	requireCLIOutput(t, result, "Removed stale state for an exited experiment", ".chaos", "logs")
	if _, err := os.Stat(statePath); !os.IsNotExist(err) {
		t.Errorf("stale active-run state remains after recovery: %v", err)
	}
	logEntries, err := os.ReadDir(filepath.Join(projectDir, ".chaos", "logs"))
	if err != nil || len(logEntries) != 1 {
		t.Errorf("run logs after crash recovery = %v, %v; want the original run log retained", logEntries, err)
	}
}

func TestGuidedMenuCanInitializeSelectedFolder(t *testing.T) {
	projectDir := t.TempDir()
	previousProjectPath := projectPath
	projectPath = projectDir
	t.Cleanup(func() { projectPath = previousProjectPath })
	var output bytes.Buffer
	input := strings.NewReader("1\n3\ny\n\n0\n0\n")
	if err := runTerminalUI(input, &output); err != nil {
		t.Fatalf("runTerminalUI() error = %v", err)
	}
	if _, err := project.Resolve(projectDir, ""); err != nil {
		t.Fatalf("guided menu did not initialize the selected folder: %v\noutput:\n%s", err, output.String())
	}
	requireContains(t, output.String(), "Initialize this folder?", "Project initialized")
}

type runningCLI struct {
	command *exec.Cmd
	cancel  context.CancelFunc
	scanner *bufio.Scanner
	stderr  bytes.Buffer
	lines   []string
	done    bool
}

func startCLI(t *testing.T, args ...string) *runningCLI {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	command := newCLICommand(ctx, args...)
	stdout, err := command.StdoutPipe()
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	running := &runningCLI{command: command, cancel: cancel}
	command.Stderr = &running.stderr
	if err := command.Start(); err != nil {
		cancel()
		t.Fatalf("start CLI: %v", err)
	}
	running.scanner = bufio.NewScanner(stdout)
	running.scanner.Buffer(make([]byte, 1024), 1<<20)
	t.Cleanup(func() {
		if !running.done {
			_ = command.Process.Kill()
			_ = command.Wait()
			running.done = true
		}
		cancel()
	})
	return running
}

func (r *runningCLI) readUntilPrefix(t *testing.T, prefix string) string {
	t.Helper()
	for r.scanner.Scan() {
		line := r.scanner.Text()
		r.lines = append(r.lines, line)
		if strings.HasPrefix(line, prefix) {
			return line
		}
	}
	_, stderr, err := r.finish(t)
	t.Fatalf("CLI output ended before %q (process error %v)\nstderr:\n%s", prefix, err, stderr)
	return ""
}

func (r *runningCLI) finish(t *testing.T) (string, string, error) {
	t.Helper()
	for r.scanner.Scan() {
		r.lines = append(r.lines, r.scanner.Text())
	}
	scanErr := r.scanner.Err()
	waitErr := r.command.Wait()
	r.done = true
	r.cancel()
	if waitErr == nil {
		waitErr = scanErr
	}
	return strings.Join(r.lines, "\n"), r.stderr.String(), waitErr
}

func runCLI(t *testing.T, args ...string) cliResult {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	command := newCLICommand(ctx, args...)
	var stdout, stderr bytes.Buffer
	command.Stdout, command.Stderr = &stdout, &stderr
	err := command.Run()
	return cliResult{stdout: stdout.String(), stderr: stderr.String(), err: err}
}

type cliResult struct {
	stdout string
	stderr string
	err    error
}

func newCLICommand(ctx context.Context, args ...string) *exec.Cmd {
	commandArgs := []string{"-test.run=^TestCLIHelperProcess$", "--"}
	commandArgs = append(commandArgs, args...)
	command := exec.CommandContext(ctx, os.Args[0], commandArgs...)
	command.Env = append(os.Environ(), "CHAOS_CLI_HELPER=1")
	return command
}

func requestProxy(t *testing.T, method, proxyURL string, body io.Reader) *http.Response {
	t.Helper()
	request, err := http.NewRequest(method, proxyURL, body)
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Timeout: 3 * time.Second}
	response, err := client.Do(request)
	if err != nil {
		t.Fatalf("%s %s: %v", method, proxyURL, err)
	}
	return response
}

func drainAndClose(t *testing.T, response *http.Response) {
	t.Helper()
	if _, err := io.Copy(io.Discard, response.Body); err != nil {
		t.Errorf("drain response body: %v", err)
	}
	if err := response.Body.Close(); err != nil {
		t.Errorf("close response body: %v", err)
	}
}

func wrongProxyToken(proxyURL string) string {
	parsed, err := url.Parse(proxyURL)
	if err != nil {
		panic(err)
	}
	parsed.Path = "/not-a-valid-token"
	return parsed.String()
}

func newLoopbackHTTPServer(t *testing.T, handler http.Handler) *httptest.Server {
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

func requireCLIOutput(t *testing.T, result cliResult, substrings ...string) {
	t.Helper()
	if result.err != nil {
		t.Fatalf("CLI command failed: %v\nstdout:\n%s\nstderr:\n%s", result.err, result.stdout, result.stderr)
	}
	requireContains(t, result.stdout, substrings...)
}

func requireCLIFailure(t *testing.T, result cliResult, substrings ...string) {
	t.Helper()
	if result.err == nil {
		t.Fatalf("CLI unexpectedly succeeded\nstdout:\n%s\nstderr:\n%s", result.stdout, result.stderr)
	}
	requireContains(t, result.stderr, "time=", "level=ERROR", `msg="command failed"`)
	requireContains(t, result.stderr, substrings...)
}

func requireContains(t *testing.T, value string, substrings ...string) {
	t.Helper()
	for _, substring := range substrings {
		if !strings.Contains(value, substring) {
			t.Errorf("output %q does not contain %q", value, substring)
		}
	}
}

func TestCLIRunFailureHasUsefulCommandContext(t *testing.T) {
	projectDir := t.TempDir()
	requireCLIOutput(t, runCLI(t, "--project", projectDir, "init"), "Initialized")
	result := runCLI(t, "--project", projectDir, "target", "show", "missing")
	requireCLIFailure(t, result, "read target", "chaos target show")
}
