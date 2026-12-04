// Package engine manages the project-local state for active runs.
package engine

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/HobiqoraLabs/ChaosLab/internal/definition"
	"github.com/HobiqoraLabs/ChaosLab/internal/project"
)

const activeRunRelativePath = ".chaos/state/active-run.json"
const activeRunLockRelativePath = ".chaos/state/active-run.lock"
const activeRunStateVersion = 2

type activeRunState struct {
	Version    int       `json:"version"`
	Experiment string    `json:"experiment"`
	ProxyURL   string    `json:"proxy_url"`
	ProxyToken string    `json:"proxy_token"`
	ControlURL string    `json:"control_url"`
	Token      string    `json:"token"`
	LogPath    string    `json:"log_path"`
	StartedAt  time.Time `json:"started_at"`
}

// StopResult reports whether Stop sent a request or recovered state left by an exited run.
type StopResult struct {
	LogPath           string
	StaleStateRemoved bool
}

// Stop requests shutdown of the active run recorded for this project.
func Stop(projectCtx project.Context) (StopResult, error) {
	activePath := filepath.Join(projectCtx.Root, filepath.FromSlash(activeRunRelativePath))
	if _, err := os.Stat(activePath); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return StopResult{}, fmt.Errorf("no active Chaos Lab run in project %q", projectCtx.Config.Name)
		}
		return StopResult{}, fmt.Errorf("inspect active run state: %w", err)
	}
	stateLock, locked, err := acquireRunStateLock(filepath.Join(projectCtx.Root, filepath.FromSlash(activeRunLockRelativePath)))
	if err != nil {
		return StopResult{}, fmt.Errorf("check active run lock: %w", err)
	}
	if locked {
		defer stateLock.Close()
	}
	data, err := os.ReadFile(activePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return StopResult{}, fmt.Errorf("no active Chaos Lab run in project %q", projectCtx.Config.Name)
		}
		return StopResult{}, fmt.Errorf("read active run state: %w", err)
	}
	var state activeRunState
	if err := json.Unmarshal(data, &state); err != nil {
		return StopResult{}, fmt.Errorf("parse active run state %s: %w", activePath, err)
	}
	if (state.Version != 1 && state.Version != activeRunStateVersion) || state.Token == "" {
		return StopResult{}, fmt.Errorf("active run state %s has an unsupported or incomplete format", activePath)
	}
	if locked && state.Version == activeRunStateVersion {
		if err := removeStaleActiveState(activePath, state); err != nil {
			return StopResult{}, err
		}
		if err := stateLock.Close(); err != nil {
			return StopResult{LogPath: state.LogPath, StaleStateRemoved: true}, fmt.Errorf("release stale run lock: %w", err)
		}
		return StopResult{LogPath: state.LogPath, StaleStateRemoved: true}, nil
	}
	controlURL, err := url.Parse(state.ControlURL)
	if err != nil || controlURL.Scheme != "http" || controlURL.User != nil ||
		!definition.IsLoopbackHost(controlURL.Hostname()) || controlURL.Path != "/stop" ||
		controlURL.RawQuery != "" || controlURL.ForceQuery || controlURL.Fragment != "" || controlURL.RawFragment != "" {
		return StopResult{}, fmt.Errorf("active run state %s contains an invalid local control address", activePath)
	}
	request, err := http.NewRequest(http.MethodPost, controlURL.String(), nil)
	if err != nil {
		return StopResult{}, fmt.Errorf("prepare stop request: %w", err)
	}
	request.Header.Set("Authorization", "Bearer "+state.Token)
	client := &http.Client{
		Timeout: 3 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	response, err := client.Do(request)
	if err != nil {
		if state.Version == 1 {
			return StopResult{}, fmt.Errorf("could not contact this older run; its state cannot be safely verified automatically; inspect run log %s and remove stale state %s only after confirming its process has stopped: %w", state.LogPath, activePath, err)
		}
		return StopResult{}, fmt.Errorf("could not contact the active run; its state was preserved; inspect run log %s: %w", state.LogPath, err)
	}
	defer response.Body.Close()
	if _, err := io.Copy(io.Discard, io.LimitReader(response.Body, 4096)); err != nil {
		return StopResult{}, fmt.Errorf("read stop response: %w", err)
	}
	if response.StatusCode != http.StatusAccepted {
		return StopResult{}, fmt.Errorf("active run rejected the stop request with HTTP %s", response.Status)
	}
	return StopResult{LogPath: state.LogPath}, nil
}

func removeStaleActiveState(path string, expected activeRunState) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read stale active run state: %w", err)
	}
	var current activeRunState
	if err := json.Unmarshal(data, &current); err != nil {
		return fmt.Errorf("parse stale active run state: %w", err)
	}
	if current.Version != expected.Version || current.Token != expected.Token {
		return fmt.Errorf("active run state changed while stale state was being recovered; left %s untouched", path)
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove stale active run state: %w", err)
	}
	return nil
}

func (r *Run) removeActiveState() error {
	data, err := os.ReadFile(r.activePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("read active run state during cleanup: %w", err)
	}
	var state activeRunState
	if err := json.Unmarshal(data, &state); err != nil {
		return fmt.Errorf("parse active run state during cleanup: %w", err)
	}
	if state.Token != r.state.Token {
		return fmt.Errorf("active run state changed while this run was active; left %s untouched", r.activePath)
	}
	if err := os.Remove(r.activePath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove active run state: %w", err)
	}
	return nil
}

func writeActiveState(path string, state activeRunState) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return fmt.Errorf("another run is active or left state at %s; use `chaos experiment stop` or inspect that state before starting another", path)
		}
		return fmt.Errorf("create active run state: %w", err)
	}
	encodeErr := json.NewEncoder(file).Encode(state)
	syncErr := file.Sync()
	closeErr := file.Close()
	if err := errors.Join(encodeErr, syncErr, closeErr); err != nil {
		_ = os.Remove(path)
		return fmt.Errorf("write active run state: %w", err)
	}
	return nil
}

func ensureRuntimeFilesIgnored(projectRoot string) error {
	path := filepath.Join(projectRoot, ".chaos", ".gitignore")
	content, err := os.ReadFile(path)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("read Chaos Lab runtime ignore file: %w", err)
		}
	}
	hasLogs, hasState := false, false
	for _, line := range strings.Split(string(content), "\n") {
		line = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "/"))
		if line == "logs/" {
			hasLogs = true
		}
		if line == "state/" {
			hasState = true
		}
	}
	if hasLogs && hasState {
		return nil
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o644)
	if err != nil {
		return fmt.Errorf("open Chaos Lab runtime ignore file: %w", err)
	}
	var additions strings.Builder
	if len(content) > 0 {
		if !strings.HasSuffix(string(content), "\n") {
			additions.WriteByte('\n')
		}
		additions.WriteByte('\n')
	}
	additions.WriteString("# Local run logs and temporary control state.\n")
	if !hasLogs {
		additions.WriteString("/logs/\n")
	}
	if !hasState {
		additions.WriteString("/state/\n")
	}
	_, writeErr := file.WriteString(additions.String())
	closeErr := file.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		return fmt.Errorf("write Chaos Lab runtime ignore file: %w", err)
	}
	return nil
}
