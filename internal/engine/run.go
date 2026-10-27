// Package engine runs bounded HTTP faults through an explicitly selected local proxy.
package engine

import (
	"context"
	cryptorand "crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/amansinghnishad/ChaosLab/internal/definition"
	"github.com/amansinghnishad/ChaosLab/internal/project"
)

// Result summarizes one completed run.
type Result struct {
	Experiment     string
	Reason         string
	Requests       uint64
	InjectedFaults uint64
	UpstreamErrors uint64
	Rejected       uint64
	LogPath        string
}

// Run is a bounded, loopback-only HTTP fault proxy for one experiment.
type Run struct {
	experiment definition.Experiment
	target     definition.Target
	duration   time.Duration
	proxyURL   string
	logPath    string
	activePath string
	state      activeRunState
	stateLock  *runStateLock

	proxyServer    *http.Server
	controlServer  *http.Server
	proxyListener  net.Listener
	controlListen  net.Listener
	requestsCtx    context.Context
	cancelRequests context.CancelFunc
	stopRequests   chan string
	serveErrors    chan error
	logFile        *os.File
	logger         *slog.Logger

	requests             atomic.Uint64
	injectedFaults       atomic.Uint64
	upstreamErrors       atomic.Uint64
	rejected             atomic.Uint64
	requestSlots         chan struct{}
	requestLimitMu       sync.Mutex
	requestTimes         []time.Time
	maxRequests          int
	maxRequestsPerSecond int
}

// Start validates the confirmed experiment and target, then starts their
// loopback-only fault proxy. It refuses to run if either definition changed
// after the caller showed the user the plan.
// Requests are changed only when a caller deliberately sends them to ProxyURL.
func Start(ctx context.Context, projectCtx project.Context, plannedExperiment definition.Experiment, plannedTarget definition.Target) (*Run, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("start experiment: %w", err)
	}
	experiment, err := definition.ValidateExperimentFile(projectCtx, plannedExperiment.Name)
	if err != nil {
		return nil, err
	}
	if experiment != plannedExperiment {
		return nil, fmt.Errorf("experiment definition changed after confirmation; preview it again before running")
	}
	target, err := definition.LoadTarget(projectCtx, experiment.Target)
	if err != nil {
		return nil, fmt.Errorf("load experiment target: %w", err)
	}
	if target != plannedTarget {
		return nil, fmt.Errorf("target definition changed after confirmation; preview the experiment again before running")
	}
	duration, err := time.ParseDuration(experiment.Duration)
	if err != nil {
		return nil, fmt.Errorf("parse validated duration: %w", err)
	}
	targetURL, err := url.ParseRequestURI(target.URL)
	if err != nil {
		return nil, fmt.Errorf("parse target URL: %w", err)
	}
	addresses, err := resolveLoopback(ctx, targetURL.Hostname())
	if err != nil {
		return nil, err
	}
	if err := ensureRuntimeFilesIgnored(projectCtx.Root); err != nil {
		return nil, err
	}

	if err := os.MkdirAll(filepath.Join(projectCtx.Root, ".chaos", "logs"), 0o700); err != nil {
		return nil, fmt.Errorf("create run log directory: %w", err)
	}
	if err := os.MkdirAll(filepath.Join(projectCtx.Root, ".chaos", "state"), 0o700); err != nil {
		return nil, fmt.Errorf("create run state directory: %w", err)
	}
	stateLockPath := filepath.Join(projectCtx.Root, filepath.FromSlash(activeRunLockRelativePath))
	stateLock, locked, err := acquireRunStateLock(stateLockPath)
	if err != nil {
		return nil, err
	}
	if !locked {
		return nil, fmt.Errorf("another run is active in Chaos Lab project %q", projectCtx.Config.Name)
	}
	lockTransferred := false
	defer func() {
		if !lockTransferred {
			_ = stateLock.Close()
		}
	}()
	activePath := filepath.Join(projectCtx.Root, filepath.FromSlash(activeRunRelativePath))
	if _, err := os.Stat(activePath); err == nil {
		return nil, fmt.Errorf("active run state already exists at %s; run `chaos experiment stop` to stop the run or safely remove stale state", activePath)
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("inspect active run state: %w", err)
	}
	startedAt := time.Now().UTC()
	logPath := filepath.Join(projectCtx.Root, ".chaos", "logs", startedAt.Format("20060102T150405.000000000Z")+"-"+experiment.Name+".log")
	logFile, err := os.OpenFile(logPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return nil, fmt.Errorf("create run log %s: %w", logPath, err)
	}
	logger := slog.New(slog.NewTextHandler(logFile, nil))

	proxyListener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		_ = logFile.Close()
		_ = os.Remove(logPath)
		return nil, fmt.Errorf("start local fault proxy: %w", err)
	}
	controlListener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		_ = proxyListener.Close()
		_ = logFile.Close()
		_ = os.Remove(logPath)
		return nil, fmt.Errorf("start local run-control listener: %w", err)
	}

	tokenBytes := make([]byte, 64)
	if _, err := cryptorand.Read(tokenBytes); err != nil {
		_ = proxyListener.Close()
		_ = controlListener.Close()
		_ = logFile.Close()
		_ = os.Remove(logPath)
		return nil, fmt.Errorf("generate local run-control token: %w", err)
	}
	token := hex.EncodeToString(tokenBytes[:32])
	proxyToken := hex.EncodeToString(tokenBytes[32:])
	proxyURL := "http://" + proxyListener.Addr().String() + "/" + proxyToken
	controlURL := "http://" + controlListener.Addr().String() + "/stop"
	state := activeRunState{
		Version:    activeRunStateVersion,
		Experiment: experiment.Name,
		ProxyURL:   proxyURL,
		ProxyToken: proxyToken,
		ControlURL: controlURL,
		Token:      token,
		LogPath:    logPath,
		StartedAt:  startedAt,
	}
	if err := writeActiveState(activePath, state); err != nil {
		_ = proxyListener.Close()
		_ = controlListener.Close()
		_ = logFile.Close()
		_ = os.Remove(logPath)
		return nil, err
	}

	requestsCtx, cancelRequests := context.WithCancel(context.Background())
	run := &Run{
		experiment:           experiment,
		target:               target,
		duration:             duration,
		proxyURL:             proxyURL,
		logPath:              logPath,
		activePath:           activePath,
		state:                state,
		stateLock:            stateLock,
		proxyListener:        proxyListener,
		controlListen:        controlListener,
		requestsCtx:          requestsCtx,
		cancelRequests:       cancelRequests,
		stopRequests:         make(chan string, 1),
		serveErrors:          make(chan error, 2),
		requestSlots:         make(chan struct{}, maxConcurrentRequests),
		maxRequests:          definition.MaxRequestsPerRun,
		maxRequestsPerSecond: definition.MaxRequestsPerSecond,
		logFile:              logFile,
		logger:               logger,
	}
	lockTransferred = true
	run.proxyServer = run.newProxyServer(targetURL, addresses)
	run.controlServer = run.newControlServer()
	run.serve("fault proxy", run.proxyServer, proxyListener)
	run.serve("run control", run.controlServer, controlListener)
	logger.Info("experiment run started",
		"experiment", experiment.Name,
		"target", target.Name,
		"target_url", target.URL,
		"fault", experiment.Fault.Type,
		"fault_details", run.FaultDescription(),
		"duration", duration,
		"proxy_url", proxyURL,
		"pid", os.Getpid(),
	)
	return run, nil
}

// ProxyURL returns the loopback URL where test requests must be sent.
func (r *Run) ProxyURL() string { return r.proxyURL }

// TargetURL returns the configured endpoint receiving forwarded requests.
func (r *Run) TargetURL() string { return r.target.URL }

// Duration returns the bounded duration configured for the experiment.
func (r *Run) Duration() time.Duration { return r.duration }

// LogPath returns the project-local log file for this run.
func (r *Run) LogPath() string { return r.logPath }

// FaultDescription returns the selected fault and its configured value.
func (r *Run) FaultDescription() string {
	switch r.experiment.Fault.Type {
	case "latency":
		return "latency delay=" + r.experiment.Fault.Delay
	case "error-rate":
		return "error-rate probability=" + strconv.FormatFloat(r.experiment.Fault.Probability, 'f', -1, 64)
	default:
		return r.experiment.Fault.Type
	}
}

// Wait blocks until the configured duration elapses, the run is stopped, the
// caller is interrupted, or a listener fails. It then shuts down both listeners.
func (r *Run) Wait(ctx context.Context) (Result, error) {
	timer := time.NewTimer(r.duration)
	defer timer.Stop()
	reason := ""
	var serveErr error
	select {
	case reason = <-r.stopRequests:
	case <-ctx.Done():
		reason = "interrupted or canceled"
	case <-timer.C:
		reason = "duration elapsed"
	case serveErr = <-r.serveErrors:
		reason = "listener failed"
	}

	r.cancelRequests()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	proxyErr := r.proxyServer.Shutdown(shutdownCtx)
	controlErr := r.controlServer.Shutdown(shutdownCtx)
	if proxyErr != nil {
		proxyErr = fmt.Errorf("shut down fault proxy: %w", proxyErr)
		_ = r.proxyServer.Close()
	}
	if controlErr != nil {
		controlErr = fmt.Errorf("shut down run-control listener: %w", controlErr)
		_ = r.controlServer.Close()
	}
	_ = r.proxyListener.Close()
	_ = r.controlListen.Close()
	stateErr := r.removeActiveState()

	result := Result{
		Experiment:     r.experiment.Name,
		Reason:         reason,
		Requests:       r.requests.Load(),
		InjectedFaults: r.injectedFaults.Load(),
		UpstreamErrors: r.upstreamErrors.Load(),
		Rejected:       r.rejected.Load(),
		LogPath:        r.logPath,
	}
	r.logger.Info("experiment run finished",
		"experiment", result.Experiment,
		"reason", result.Reason,
		"requests", result.Requests,
		"injected_faults", result.InjectedFaults,
		"upstream_errors", result.UpstreamErrors,
		"rejected", result.Rejected,
	)
	logErr := errors.Join(r.logFile.Sync(), r.logFile.Close())
	lockErr := r.stateLock.Close()
	if serveErr != nil {
		return result, errors.Join(fmt.Errorf("experiment listener failed: %w", serveErr), proxyErr, controlErr, stateErr, logErr, lockErr)
	}
	return result, errors.Join(proxyErr, controlErr, stateErr, logErr, lockErr)
}
