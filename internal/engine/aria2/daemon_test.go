package aria2

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func TestDaemonExternalMode(t *testing.T) {
	var shutdownCalled atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req capturedRPC
		_ = json.NewDecoder(r.Body).Decode(&req)
		if req.Method == "aria2.shutdown" || req.Method == "aria2.forceShutdown" {
			shutdownCalled.Store(true)
		}
		if req.Method == "aria2.getVersion" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"jsonrpc": "2.0",
				"id":      req.ID,
				"result":  map[string]any{"version": "1.36.0"},
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": "OK"})
	}))
	defer srv.Close()

	d := NewDaemon(filepath.Join(t.TempDir(), "should-not-run"))
	cfg := core.DefaultConfig(t.TempDir())
	cfg.ExternalRPCURL = srv.URL
	cfg.ExternalRPCSecret = "ext-secret"

	client, health, err := d.Start(context.Background(), cfg, "")
	if err != nil {
		t.Fatalf("Start external: %v", err)
	}
	if client == nil || !health.Aria2Available || !health.Aria2External || !d.IsExternal() {
		t.Fatalf("unexpected external health/state: health=%+v external=%v", health, d.IsExternal())
	}
	if health.Aria2Message != "1.36.0" {
		t.Fatalf("unexpected external message: %q", health.Aria2Message)
	}
	if err := d.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown external: %v", err)
	}
	if d.IsExternal() {
		t.Fatal("Shutdown must clear external state")
	}
	if shutdownCalled.Load() {
		t.Fatalf("external Shutdown must never call aria2.shutdown or aria2.forceShutdown")
	}

	srv.Close()
	d2 := NewDaemon("")
	client2, health2, err2 := d2.Start(context.Background(), cfg, "")
	if err2 == nil {
		t.Fatalf("expected error for unreachable external RPC")
	}
	if client2 != nil || health2.Aria2Available || !health2.Aria2External {
		t.Fatalf("unexpected unreachable external state: client=%v health=%+v", client2, health2)
	}
	if d2.IsExternal() {
		t.Fatal("failed external probe must not mark daemon as connected to an external daemon")
	}
}

func TestDaemonMissingBinaryDegraded(t *testing.T) {
	d := NewDaemon(filepath.Join(t.TempDir(), "nonexistent-aria2c"))
	cfg := core.DefaultConfig(t.TempDir())

	client, health, err := d.Start(context.Background(), cfg, "")
	if err != nil {
		t.Fatalf("expected nil error in degraded mode, got %v", err)
	}
	if client != nil || health.Aria2Available || health.Aria2External {
		t.Fatalf("unexpected degraded health: client=%v health=%+v", client, health)
	}
	if health.Aria2Message != "aria2c binary not found" {
		t.Fatalf("unexpected degraded message: %q", health.Aria2Message)
	}
}

func ensureTestSessionFile(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatalf("create session dir: %v", err)
	}
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatalf("create session file: %v", err)
	}
}

func writeFakeAria2Wrapper(t *testing.T) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("requires unix shell script")
	}
	script := filepath.Join(t.TempDir(), "fake-aria2c")
	content := "#!/bin/sh\nexec \"" + os.Args[0] + "\" -test.run=^TestHelperAria2Process$ -- \"$@\"\n"
	if err := os.WriteFile(script, []byte(content), 0o755); err != nil {
		t.Fatalf("write fake wrapper: %v", err)
	}
	return script
}

func TestDaemonManagedLifecycleAndShutdown(t *testing.T) {
	t.Run("graceful", func(t *testing.T) {
		tmp := t.TempDir()
		argvFile := filepath.Join(tmp, "argv.json")
		rpcLogFile := filepath.Join(tmp, "rpc.log")
		sessionPath := filepath.Join(tmp, "nested", "aria2.session")
		ensureTestSessionFile(t, sessionPath)
		dlDir := filepath.Join(tmp, "downloads")

		t.Setenv("ARIA2_TEST_HELPER", "1")
		t.Setenv("ARIA2_TEST_MODE", "graceful")
		t.Setenv("ARIA2_TEST_ARGV_FILE", argvFile)
		t.Setenv("ARIA2_TEST_RPC_LOG", rpcLogFile)

		wrapper := writeFakeAria2Wrapper(t)
		d := NewDaemon(wrapper)
		cfg := core.Config{
			DownloadDir:            dlDir,
			MaxConcurrentDownloads: 4,
			Aria2Split:             6,
			Aria2MaxConnPerServer:  8,
			GlobalDownloadLimit:    "5M",
			GlobalUploadLimit:      "0",
			UserAgent:              "DlBitsTest/1.0",
			ProxyURL:               "http://127.0.0.1",
		}

		client, health, err := d.Start(context.Background(), cfg, sessionPath)
		if err != nil {
			t.Fatalf("Start managed: %v", err)
		}
		if client == nil || !health.Aria2Available || health.Aria2External || d.IsExternal() {
			t.Fatalf("unexpected managed health: health=%+v external=%v", health, d.IsExternal())
		}
		if health.Aria2Message != "1.37.0" {
			t.Fatalf("unexpected managed message: %q", health.Aria2Message)
		}
		again, againHealth, againErr := d.Start(context.Background(), cfg, sessionPath)
		if againErr != nil || again != client || !againHealth.Aria2Available {
			t.Fatalf("expected existing client on repeated Start: client=%v health=%+v err=%v", again, againHealth, againErr)
		}

		argvBytes, err := os.ReadFile(argvFile)
		if err != nil {
			t.Fatalf("read argv: %v", err)
		}
		var argv []string
		if err := json.Unmarshal(argvBytes, &argv); err != nil {
			t.Fatalf("unmarshal argv: %v", err)
		}
		flags := make(map[string]string, len(argv))
		for _, a := range argv {
			if k, v, ok := strings.Cut(a, "="); ok {
				flags[k] = v
			}
		}

		want := map[string]string{
			"--enable-rpc":                  "true",
			"--rpc-listen-all":              "false",
			"--seed-time":                   "0",
			"--enable-dht":                  "true",
			"--enable-dht6":                 "true",
			"--enable-peer-exchange":        "true",
			"--bt-enable-lpd":               "true",
			"--follow-torrent":              "mem",
			"--bt-save-metadata":            "true",
			"--bt-load-saved-metadata":      "true",
			"--bt-remove-unselected-file":   "true",
			"--bt-max-peers":                "128",
			"--bt-request-peer-speed-limit": "10M",
			"--bt-detach-seed-only":         "true",
			"--bt-tracker-connect-timeout":  "3",
			"--bt-tracker-timeout":          "3",
			"--bt-tracker-interval":         "30",
			"--bt-tracker":                  strings.Join(defaultBtTrackers, ","),
			"--file-allocation":             "none",
			"--dht-entry-point":             "router.bittorrent.com:6881",
			"--dht-entry-point6":            "router.bittorrent.com:6881",
			"--disk-cache":                  "64M",
			"--dht-file-path":               filepath.Join(filepath.Dir(sessionPath), "dht.dat"),
			"--continue":                    "true",
			"--auto-file-renaming":          "true",
			"--dir":                         dlDir,
			"--max-concurrent-downloads":    "4",
			"--split":                       "6",
			"--max-connection-per-server":   "8",
			"--save-session":                sessionPath,
			"--input-file":                  sessionPath,
			"--save-session-interval":       sessionSaveIntervalSec,
			"--max-overall-download-limit":  "5M",
			"--user-agent":                  "DlBitsTest/1.0",
		}
		for k, v := range want {
			got, ok := flags[k]
			if !ok || got != v {
				t.Errorf("flag %s: want %q, got %q (present=%v)", k, v, got, ok)
			}
		}
		if _, ok := flags["--rpc-secret"]; ok {
			t.Errorf("expected --rpc-secret not to be passed on argv")
		}
		if _, ok := flags["--all-proxy"]; ok {
			t.Errorf("expected --all-proxy not to be passed on argv")
		}
		if confPath, ok := flags["--conf-path"]; !ok || confPath == "" {
			t.Errorf("expected --conf-path flag, got %q (present=%v)", confPath, ok)
		}
		if _, ok := flags["--max-overall-upload-limit"]; ok {
			t.Errorf("expected --max-overall-upload-limit omitted when 0")
		}

		if err := d.Shutdown(context.Background()); err != nil {
			t.Fatalf("Shutdown: %v", err)
		}
		if err := d.Shutdown(context.Background()); err != nil {
			t.Fatalf("second Shutdown should be idempotent: %v", err)
		}

		logBytes, err := os.ReadFile(rpcLogFile)
		if err != nil {
			t.Fatalf("read rpc log: %v", err)
		}
		rpcLog := string(logBytes)
		if !strings.Contains(rpcLog, "aria2.saveSession") || !strings.Contains(rpcLog, "aria2.forceShutdown") {
			t.Fatalf("expected saveSession and forceShutdown in rpc log, got %q", rpcLog)
		}
	})

	t.Run("ignore_shutdown_sigterm_escalation", func(t *testing.T) {
		tmp := t.TempDir()
		pidFile := filepath.Join(tmp, "child.pid")

		t.Setenv("ARIA2_TEST_HELPER", "1")
		t.Setenv("ARIA2_TEST_MODE", "ignore_shutdown")
		t.Setenv("ARIA2_TEST_PID_FILE", pidFile)

		wrapper := writeFakeAria2Wrapper(t)
		d := NewDaemon(wrapper)
		_, health, err := d.Start(context.Background(), core.DefaultConfig(tmp), "")
		if err != nil || !health.Aria2Available {
			t.Fatalf("Start: health=%+v err=%v", health, err)
		}

		if err := d.Shutdown(context.Background()); err != nil {
			t.Fatalf("Shutdown: %v", err)
		}
		assertPIDGone(t, pidFile)
	})

	t.Run("ignore_sigterm_sigkill_escalation", func(t *testing.T) {
		tmp := t.TempDir()
		pidFile := filepath.Join(tmp, "child.pid")

		t.Setenv("ARIA2_TEST_HELPER", "1")
		t.Setenv("ARIA2_TEST_MODE", "ignore_sigterm")
		t.Setenv("ARIA2_TEST_PID_FILE", pidFile)

		wrapper := writeFakeAria2Wrapper(t)
		d := NewDaemon(wrapper)
		_, health, err := d.Start(context.Background(), core.DefaultConfig(tmp), "")
		if err != nil || !health.Aria2Available {
			t.Fatalf("Start: health=%+v err=%v", health, err)
		}

		if err := d.Shutdown(context.Background()); err != nil {
			t.Fatalf("Shutdown: %v", err)
		}
		assertPIDGone(t, pidFile)
	})

	t.Run("port_race_retry", func(t *testing.T) {
		tmp := t.TempDir()
		attemptsFile := filepath.Join(tmp, "attempts")

		t.Setenv("ARIA2_TEST_HELPER", "1")
		t.Setenv("ARIA2_TEST_MODE", "fail_once")
		t.Setenv("ARIA2_TEST_ATTEMPTS_FILE", attemptsFile)

		wrapper := writeFakeAria2Wrapper(t)
		d := NewDaemon(wrapper)
		_, health, err := d.Start(context.Background(), core.DefaultConfig(tmp), "")
		if err != nil || !health.Aria2Available {
			t.Fatalf("Start with retry: health=%+v err=%v", health, err)
		}
		defer func() {
			_ = d.Shutdown(context.Background())
		}()

		rawAttempts, err := os.ReadFile(attemptsFile)
		if err != nil {
			t.Fatalf("read attempts: %v", err)
		}
		if strings.TrimSpace(string(rawAttempts)) != "2" {
			t.Fatalf("expected 2 launch attempts, got %q", string(rawAttempts))
		}
	})
}

func TestDaemonStartIdempotentManagedAndRejectsExternalWhileRunning(t *testing.T) {
	tmp := t.TempDir()
	pidFile := filepath.Join(tmp, "child.pid")

	t.Setenv("ARIA2_TEST_HELPER", "1")
	t.Setenv("ARIA2_TEST_MODE", "graceful")
	t.Setenv("ARIA2_TEST_PID_FILE", pidFile)

	wrapper := writeFakeAria2Wrapper(t)
	d := NewDaemon(wrapper)
	cfg := core.DefaultConfig(tmp)

	if _, health, err := d.Start(context.Background(), cfg, ""); err != nil || !health.Aria2Available {
		t.Fatalf("initial Start: health=%+v err=%v", health, err)
	}
	defer func() {
		_ = d.Shutdown(context.Background())
	}()

	first, _, err := d.Start(context.Background(), cfg, "")
	if err != nil {
		t.Fatalf("initial Start returned client: %v", err)
	}
	again, againHealth, err := d.Start(context.Background(), cfg, "")
	if err != nil || again != first || !againHealth.Aria2Available || againHealth.Aria2External {
		t.Fatalf("expected existing managed client on repeated Start: client=%v health=%+v err=%v", again, againHealth, err)
	}

	extSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req capturedRPC
		_ = json.NewDecoder(r.Body).Decode(&req)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"jsonrpc": "2.0",
			"id":      req.ID,
			"result":  map[string]any{"version": "1.37.0"},
		})
	}))
	defer extSrv.Close()

	extCfg := cfg
	extCfg.ExternalRPCURL = extSrv.URL
	if _, _, err := d.Start(context.Background(), extCfg, ""); err == nil {
		t.Fatalf("expected error on external Start while managed daemon is running")
	}
	if d.IsExternal() {
		t.Fatalf("rejected external Start must not flip IsExternal")
	}

	rawPID, err := os.ReadFile(pidFile)
	if err != nil {
		t.Fatalf("read pid file: %v", err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(rawPID)))
	if err != nil {
		t.Fatalf("parse pid: %v", err)
	}
	if runtime.GOOS != "windows" && !isProcessAlive(pid) {
		t.Fatalf("expected managed pid %d to remain alive until Shutdown", pid)
	}

	if err := d.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}
	assertPIDGone(t, pidFile)
}

func TestDaemonConcurrentStartAndShutdown(t *testing.T) {
	t.Run("concurrent_start_start", func(t *testing.T) {
		tmp := t.TempDir()
		pidsFile := filepath.Join(tmp, "pids.log")

		t.Setenv("ARIA2_TEST_HELPER", "1")
		t.Setenv("ARIA2_TEST_MODE", "delay_ready")
		t.Setenv("ARIA2_TEST_PIDS_FILE", pidsFile)

		wrapper := writeFakeAria2Wrapper(t)
		d := NewDaemon(wrapper)
		cfg := core.DefaultConfig(tmp)

		gate := make(chan struct{})
		errs := make(chan error, 2)
		var wg sync.WaitGroup
		for i := 0; i < 2; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-gate
				_, _, err := d.Start(context.Background(), cfg, "")
				errs <- err
			}()
		}
		close(gate)
		wg.Wait()
		close(errs)

		successCount := 0
		errCount := 0
		for err := range errs {
			if err == nil {
				successCount++
			} else {
				errCount++
			}
		}
		if successCount != 1 || errCount != 1 {
			t.Fatalf("expected exactly 1 success and 1 error, got success=%d err=%d", successCount, errCount)
		}

		if err := d.Shutdown(context.Background()); err != nil {
			t.Fatalf("Shutdown: %v", err)
		}

		raw, err := os.ReadFile(pidsFile)
		if err != nil {
			t.Fatalf("read pids file: %v", err)
		}
		lines := strings.Fields(string(raw))
		if len(lines) != 1 {
			t.Fatalf("expected exactly 1 child pid spawned, got %v", lines)
		}
		assertPIDGone(t, pidsFile)
	})

	t.Run("concurrent_start_shutdown", func(t *testing.T) {
		tmp := t.TempDir()
		pidFile := filepath.Join(tmp, "child.pid")
		startedFile := filepath.Join(tmp, "started")

		t.Setenv("ARIA2_TEST_HELPER", "1")
		t.Setenv("ARIA2_TEST_MODE", "delay_ready")
		t.Setenv("ARIA2_TEST_PID_FILE", pidFile)
		t.Setenv("ARIA2_TEST_STARTED_FILE", startedFile)

		wrapper := writeFakeAria2Wrapper(t)
		d := NewDaemon(wrapper)

		startErrCh := make(chan error, 1)
		go func() {
			_, _, err := d.Start(context.Background(), core.DefaultConfig(tmp), "")
			startErrCh <- err
		}()

		waitDeadline := time.Now().Add(3 * time.Second)
		for {
			if _, err := os.Stat(startedFile); err == nil {
				break
			}
			if time.Now().After(waitDeadline) {
				t.Fatalf("timed out waiting for fake aria2c process to start")
			}
			time.Sleep(10 * time.Millisecond)
		}

		if err := d.Shutdown(context.Background()); err != nil {
			t.Fatalf("Shutdown during Start: %v", err)
		}
		assertPIDGone(t, pidFile)

		startErr := <-startErrCh
		if startErr == nil {
			t.Fatalf("expected Start canceled by Shutdown to return an error")
		}
	})
}

func TestDaemonDetachAndWatchGuards(t *testing.T) {
	d := NewDaemon("")
	if err := d.DetachAndWatch(); err != nil {
		t.Fatalf("DetachAndWatch on idle daemon: %v", err)
	}

	d.mu.Lock()
	d.starting = true
	d.mu.Unlock()
	if err := d.DetachAndWatch(); err == nil {
		t.Fatal("expected error from DetachAndWatch while daemon is starting")
	}
}

func assertPIDGone(t *testing.T, pidFile string) {
	t.Helper()
	raw, err := os.ReadFile(pidFile)
	if err != nil {
		t.Fatalf("read pid file: %v", err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(raw)))
	if err != nil {
		t.Fatalf("parse pid: %v", err)
	}
	deadline := time.Now().Add(1 * time.Second)
	for {
		if !isProcessAlive(pid) {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("expected pid %d to be terminated", pid)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestHelperAria2Process(t *testing.T) {
	if os.Getenv("ARIA2_TEST_HELPER") != "1" {
		return
	}

	mode := os.Getenv("ARIA2_TEST_MODE")
	if mode == "fail_once" {
		attemptsFile := os.Getenv("ARIA2_TEST_ATTEMPTS_FILE")
		count := 0
		if raw, err := os.ReadFile(attemptsFile); err == nil {
			count, _ = strconv.Atoi(strings.TrimSpace(string(raw)))
		}
		count++
		_ = os.WriteFile(attemptsFile, []byte(strconv.Itoa(count)), 0o600)
		if count == 1 {
			_, _ = os.Stderr.WriteString("simulated port conflict\n")
			os.Exit(1)
		}
	}

	var args []string
	for i, a := range os.Args {
		if a == "--" {
			args = os.Args[i+1:]
			break
		}
	}

	if argvFile := os.Getenv("ARIA2_TEST_ARGV_FILE"); argvFile != "" {
		data, _ := json.Marshal(args)
		_ = os.WriteFile(argvFile, data, 0o600)
	}
	if pidFile := os.Getenv("ARIA2_TEST_PID_FILE"); pidFile != "" {
		_ = os.WriteFile(pidFile, []byte(strconv.Itoa(os.Getpid())), 0o600)
	}
	if pidsFile := os.Getenv("ARIA2_TEST_PIDS_FILE"); pidsFile != "" {
		f, err := os.OpenFile(pidsFile, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
		if err == nil {
			_, _ = f.WriteString(strconv.Itoa(os.Getpid()) + "\n")
			_ = f.Close()
		}
	}
	if startedFile := os.Getenv("ARIA2_TEST_STARTED_FILE"); startedFile != "" {
		_ = os.WriteFile(startedFile, []byte("1"), 0o600)
	}

	var port string
	var secret string
	for _, a := range args {
		if k, v, ok := strings.Cut(a, "="); ok {
			switch k {
			case "--rpc-listen-port":
				port = v
			case "--rpc-secret":
				secret = v
			case "--conf-path":
				if data, err := os.ReadFile(v); err == nil {
					for _, line := range strings.Split(string(data), "\n") {
						if ck, cv, ok := strings.Cut(strings.TrimSpace(line), "="); ok && ck == "rpc-secret" {
							secret = cv
						}
					}
				}
			}
		}
	}

	if mode == "ignore_sigterm" {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGTERM)
	}

	ln, err := net.Listen("tcp", "127.0.0.1:"+port)
	if err != nil {
		_, _ = os.Stderr.WriteString(err.Error() + "\n")
		os.Exit(2)
	}

	done := make(chan struct{})
	var once sync.Once
	rpcLogFile := os.Getenv("ARIA2_TEST_RPC_LOG")
	var logMu sync.Mutex

	mux := http.NewServeMux()
	mux.HandleFunc("/jsonrpc", func(w http.ResponseWriter, r *http.Request) {
		var req capturedRPC
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "bad json", http.StatusBadRequest)
			return
		}
		if secret != "" {
			if len(req.Params) == 0 {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			var tok string
			if err := json.Unmarshal(req.Params[0], &tok); err != nil || tok != "token:"+secret {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
		}
		if rpcLogFile != "" {
			logMu.Lock()
			f, err := os.OpenFile(rpcLogFile, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
			if err == nil {
				_, _ = f.WriteString(req.Method + "\n")
				_ = f.Close()
			}
			logMu.Unlock()
		}

		w.Header().Set("Content-Type", "application/json")
		switch req.Method {
		case "aria2.getVersion":
			if mode == "delay_ready" {
				select {
				case <-time.After(250 * time.Millisecond):
				case <-r.Context().Done():
					return
				}
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"jsonrpc": "2.0",
				"id":      req.ID,
				"result":  map[string]any{"version": "1.37.0"},
			})
		case "aria2.saveSession":
			_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": "OK"})
		case "aria2.shutdown", "aria2.forceShutdown":
			_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": "OK"})
			if mode == "graceful" || mode == "fail_once" || mode == "delay_ready" {
				go func() {
					time.Sleep(20 * time.Millisecond)
					once.Do(func() { close(done) })
				}()
			}
		default:
			_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": "OK"})
		}
	})

	srv := &http.Server{Handler: mux}
	go func() {
		_ = srv.Serve(ln)
	}()

	<-done
	_ = srv.Close()
	os.Exit(0)
}
