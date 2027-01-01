package daemon

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

const (
	DefaultManagedIdleTimeout = 60 * time.Second
	defaultProbeTimeoutShort  = 2 * time.Second
	defaultHealthCheckWait    = 500 * time.Millisecond
	defaultStartupTimeout     = 10 * time.Second
	defaultShutdownWait       = 5 * time.Second
	pollInterval              = 100 * time.Millisecond
)

type EnsureOptions struct {
	Executable  string
	StatePath   string
	LogPath     string
	Version     string
	ConfigPath  string
	DownloadDir string
	RPCURL      string
	RPCSecret   string
	IdleTimeout time.Duration
}

func StatusLocal(ctx context.Context, statePath string) (State, HealthInfo, bool) {
	st, err := ReadState(statePath)
	if err != nil {
		return State{}, HealthInfo{}, false
	}
	probeCtx, cancel := context.WithTimeout(ctx, defaultProbeTimeoutShort)
	defer cancel()
	client := NewClient(st.URL, st.Token)
	defer client.httpClient.CloseIdleConnections()
	health, err := client.Health(probeCtx)
	if err != nil {
		return st, HealthInfo{}, false
	}
	return st, health, true
}

func StopLocal(ctx context.Context, statePath string) (bool, error) {
	st, err := ReadState(statePath)
	if err != nil {
		return false, nil
	}
	probeCtx, cancel := context.WithTimeout(ctx, defaultProbeTimeoutShort)
	client := NewClient(st.URL, st.Token)
	defer client.httpClient.CloseIdleConnections()
	_, healthErr := client.Health(probeCtx)
	cancel()
	if healthErr != nil {
		if st.PID > 0 && isProcessAlive(st.PID) {
			if termErr := terminateProcess(st.PID, defaultShutdownWait); termErr != nil {
				return true, termErr
			}
			RemoveState(statePath, st.PID)
			return true, nil
		}
		RemoveState(statePath, st.PID)
		return false, nil
	}
	shutCtx, shutCancel := context.WithTimeout(ctx, defaultProbeTimeoutShort)
	shutErr := client.Shutdown(shutCtx)
	shutCancel()
	if shutErr == nil {
		deadline := time.Now().Add(defaultShutdownWait)
		for time.Now().Before(deadline) {
			pCtx, pCancel := context.WithTimeout(ctx, defaultHealthCheckWait)
			_, err := client.Health(pCtx)
			pCancel()
			if err != nil {
				RemoveState(statePath, st.PID)
				return true, nil
			}
			select {
			case <-ctx.Done():
				return true, ctx.Err()
			case <-time.After(pollInterval):
			}
		}
	}
	if st.PID > 0 && isProcessAlive(st.PID) {
		if termErr := terminateProcess(st.PID, defaultShutdownWait); termErr != nil {
			if shutErr != nil {
				return true, shutErr
			}
			return true, termErr
		}
		RemoveState(statePath, st.PID)
		return true, nil
	}
	if shutErr != nil {
		return false, shutErr
	}
	return true, errors.New("timed out waiting for daemon shutdown")
}

func RestartLocal(ctx context.Context, opts EnsureOptions) (State, []string, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if strings.TrimSpace(opts.StatePath) == "" {
		return State{}, nil, errors.New("daemon state path is empty")
	}
	var warnings []string
	if _, err := StopLocal(ctx, opts.StatePath); err != nil {
		warnings = append(warnings, "previous daemon stop warning: "+err.Error())
	}
	st, ensureWarnings, err := EnsureLocal(ctx, opts)
	warnings = append(warnings, ensureWarnings...)
	return st, warnings, err
}

func EnsureLocal(ctx context.Context, opts EnsureOptions) (State, []string, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if strings.TrimSpace(opts.StatePath) == "" {
		return State{}, nil, errors.New("daemon state path is empty")
	}
	var warnings []string
	if dir := filepath.Dir(opts.StatePath); dir != "" {
		_ = os.MkdirAll(dir, 0o700)
	}
	unlock, lockErr := acquireEnsureLock(opts.StatePath + ".lock")
	if lockErr == nil {
		defer unlock()
	} else {
		warnings = append(warnings, "could not acquire daemon lock: "+lockErr.Error())
	}

	st, health, running := StatusLocal(ctx, opts.StatePath)
	if running {
		versionMismatch := opts.Version != "" && health.Version != "" && health.Version != opts.Version
		if versionMismatch {
			if !health.HasActiveJobs {
				if _, err := StopLocal(ctx, opts.StatePath); err == nil {
					running = false
				} else {
					warnings = append(warnings, "could not restart older daemon: "+err.Error())
				}
			} else {
				warnings = append(warnings, fmt.Sprintf("running daemon version %s differs from %s; reusing active daemon", health.Version, opts.Version))
			}
		}
	}
	if running {
		if opts.ConfigPath != "" && st.ConfigPath != "" && opts.ConfigPath != st.ConfigPath {
			warnings = append(warnings, "reusing running daemon with different config path")
		}
		if opts.RPCURL != "" && opts.RPCURL != st.RPCURL {
			warnings = append(warnings, "reusing running daemon with different rpc-url")
		}
		return st, warnings, nil
	}

	if (st.PID > 0 && !isProcessAlive(st.PID)) || st.URL != "" {
		RemoveState(opts.StatePath, st.PID)
	}

	if strings.TrimSpace(opts.Executable) == "" {
		return State{}, warnings, errors.New("daemon executable path is empty")
	}

	args := buildManagedServeArgs(opts)
	var extraEnv []string
	if opts.RPCSecret != "" {
		extraEnv = append(extraEnv, core.EnvRPCSecret+"="+opts.RPCSecret)
	}
	stderrPath := strings.TrimSpace(opts.LogPath)
	tempStderr := false
	if stderrPath == "" {
		stderrPath = opts.StatePath + ".stderr"
		tempStderr = true
		_ = os.Remove(stderrPath)
	}
	var startOffset int64
	if !tempStderr {
		if info, statErr := os.Stat(stderrPath); statErr == nil {
			startOffset = info.Size()
		}
	} else {
		defer func() {
			_ = os.Remove(stderrPath)
		}()
	}
	if err := SpawnDetachedEnvWithStderr(opts.Executable, args, extraEnv, stderrPath); err != nil {
		return State{}, warnings, err
	}

	deadline := time.Now().Add(defaultStartupTimeout)
	for time.Now().Before(deadline) {
		cand, _, ok := StatusLocal(ctx, opts.StatePath)
		if ok && cand.URL != "" {
			return cand, warnings, nil
		}
		select {
		case <-ctx.Done():
			return State{}, warnings, ctx.Err()
		case <-time.After(pollInterval):
		}
	}
	if snippet := readStderrSnippet(stderrPath, startOffset); snippet != "" {
		return State{}, warnings, fmt.Errorf("timed out waiting for local daemon startup: %s", snippet)
	}
	return State{}, warnings, errors.New("timed out waiting for local daemon startup")
}

func readStderrSnippet(path string, offset int64) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer func() {
		_ = f.Close()
	}()
	if offset > 0 {
		if info, statErr := f.Stat(); statErr == nil && info.Size() > offset {
			_, _ = f.Seek(offset, io.SeekStart)
		}
	}
	buf := make([]byte, 1024)
	n, _ := f.Read(buf)
	if n <= 0 {
		return ""
	}
	snippet := core.SanitizeText(strings.TrimSpace(string(buf[:n])))
	if len(snippet) > 512 {
		snippet = snippet[:512]
	}
	return snippet
}

func buildManagedServeArgs(opts EnsureOptions) []string {
	idle := opts.IdleTimeout
	if idle <= 0 {
		idle = DefaultManagedIdleTimeout
	}
	args := []string{
		"serve",
		"--managed",
		"--host", core.DefaultHost,
		"--port", "0",
		"--idle-timeout", idle.String(),
	}
	if strings.TrimSpace(opts.ConfigPath) != "" {
		args = append(args, "--config", strings.TrimSpace(opts.ConfigPath))
	}
	if strings.TrimSpace(opts.DownloadDir) != "" {
		args = append(args, "--dir", strings.TrimSpace(opts.DownloadDir))
	}
	if strings.TrimSpace(opts.RPCURL) != "" {
		args = append(args, "--rpc-url", strings.TrimSpace(opts.RPCURL))
	}
	return args
}
