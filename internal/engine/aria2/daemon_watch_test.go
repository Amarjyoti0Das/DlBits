package aria2

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func TestBuildGlobalOptions(t *testing.T) {
	cfg := core.Config{
		DownloadDir:            "/downloads",
		MaxConcurrentDownloads: 5,
		Aria2Split:             12,
		Aria2MaxConnPerServer:  8,
		GlobalDownloadLimit:    "10M",
		GlobalUploadLimit:      "2M",
		UserAgent:              "CustomAgent/1.0",
		ProxyURL:               "http://127.0.0.1:9000",
	}

	got := BuildGlobalOptions(cfg)
	want := map[string]string{
		"dir":                        "/downloads",
		"max-concurrent-downloads":   "5",
		"split":                      "12",
		"max-connection-per-server":  "8",
		"max-overall-download-limit": "10M",
		"max-overall-upload-limit":   "2M",
		"user-agent":                 "CustomAgent/1.0",
		"all-proxy":                  "http://127.0.0.1:9000",
	}

	if len(got) != len(want) {
		t.Fatalf("expected %d options, got %d: %v", len(want), len(got), got)
	}
	for k, wv := range want {
		gv, ok := got[k]
		if !ok || gv != wv {
			t.Errorf("option %s: want %q, got %q (present=%v)", k, wv, gv, ok)
		}
	}

	cleared := BuildGlobalOptions(core.Config{
		GlobalDownloadLimit: "0",
		GlobalUploadLimit:   "  ",
		UserAgent:           "  ",
		ProxyURL:            "",
	})
	wantCleared := map[string]string{
		"max-overall-download-limit": "0",
		"max-overall-upload-limit":   "0",
		"user-agent":                 "",
		"all-proxy":                  "",
	}
	if len(cleared) != len(wantCleared) {
		t.Fatalf("expected %d cleared options, got %d: %v", len(wantCleared), len(cleared), cleared)
	}
	for k, wv := range wantCleared {
		gv, ok := cleared[k]
		if !ok || gv != wv {
			t.Errorf("cleared option %s: want %q, got %q (present=%v)", k, wv, gv, ok)
		}
	}
}

func TestWatchUntilIdlePollsAndShutsDown(t *testing.T) {
	var tellCalls atomic.Int32
	var saveCalled atomic.Bool
	var forceShutCalled atomic.Bool

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req capturedRPC
		_ = json.NewDecoder(r.Body).Decode(&req)
		switch req.Method {
		case "aria2.tellActive":
			n := tellCalls.Add(1)
			if n <= 2 {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"jsonrpc": "2.0",
					"id":      req.ID,
					"result":  []map[string]any{{"gid": "a1", "status": "active"}},
				})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"jsonrpc": "2.0",
				"id":      req.ID,
				"result":  []map[string]any{},
			})
		case "aria2.tellWaiting":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"jsonrpc": "2.0",
				"id":      req.ID,
				"result":  []map[string]any{},
			})
		case "aria2.saveSession":
			saveCalled.Store(true)
			_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": "OK"})
		case "aria2.forceShutdown":
			forceShutCalled.Store(true)
			_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": "OK"})
		default:
			_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": "OK"})
		}
	}))
	defer srv.Close()

	if err := watchUntilIdleWithInterval(context.Background(), srv.URL, "secret", 20*time.Millisecond); err != nil {
		t.Fatalf("watchUntilIdleWithInterval: %v", err)
	}
	if tellCalls.Load() < 3 {
		t.Fatalf("expected at least 3 tellActive polls before shutdown, got %d", tellCalls.Load())
	}
	if !saveCalled.Load() || !forceShutCalled.Load() {
		t.Fatalf("expected saveSession=%v and forceShutdown=%v to both be true", saveCalled.Load(), forceShutCalled.Load())
	}
}

func TestWatchUntilIdleToleratesTransientErrors(t *testing.T) {
	var tellCalls atomic.Int32
	var forceShutCalled atomic.Bool

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req capturedRPC
		_ = json.NewDecoder(r.Body).Decode(&req)
		switch req.Method {
		case "aria2.tellActive":
			n := tellCalls.Add(1)
			if n <= 2 {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"jsonrpc": "2.0",
				"id":      req.ID,
				"result":  []map[string]any{},
			})
		case "aria2.tellWaiting":
			if tellCalls.Load() <= 2 {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"jsonrpc": "2.0",
				"id":      req.ID,
				"result":  []map[string]any{},
			})
		case "aria2.forceShutdown":
			forceShutCalled.Store(true)
			_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": "OK"})
		default:
			_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": "OK"})
		}
	}))
	defer srv.Close()

	if err := watchUntilIdleWithInterval(context.Background(), srv.URL, "secret", 20*time.Millisecond); err != nil {
		t.Fatalf("watchUntilIdleWithInterval: %v", err)
	}
	if tellCalls.Load() < 3 {
		t.Fatalf("expected recovery after 2 transient errors, got %d calls", tellCalls.Load())
	}
	if !forceShutCalled.Load() {
		t.Fatal("expected forceShutdown after recovering from transient errors")
	}
}

func TestWatchUntilIdleReturnsErrorOnPersistentFailures(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	err := watchUntilIdleWithInterval(context.Background(), srv.URL, "secret", 10*time.Millisecond)
	if err == nil {
		t.Fatal("expected error after consecutive watcher RPC failures")
	}
	if !strings.Contains(err.Error(), "consecutive poll failures") {
		t.Fatalf("unexpected watcher error: %v", err)
	}
}

func TestWatchUntilIdleStopsOnSingleEndpointFailure(t *testing.T) {
	var polls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req capturedRPC
		_ = json.NewDecoder(r.Body).Decode(&req)
		switch req.Method {
		case "aria2.tellActive":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"jsonrpc": "2.0",
				"id":      req.ID,
				"result":  []map[string]any{{"gid": "a1", "status": "active"}},
			})
		case "aria2.tellWaiting":
			polls.Add(1)
			w.WriteHeader(http.StatusInternalServerError)
		default:
			_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": "OK"})
		}
	}))
	defer srv.Close()

	err := watchUntilIdleWithInterval(context.Background(), srv.URL, "secret", 10*time.Millisecond)
	if err == nil || !strings.Contains(err.Error(), "consecutive poll failures") {
		t.Fatalf("expected watcher to stop after repeated single-endpoint failures, got %v", err)
	}
	if polls.Load() != watchMaxConsecutiveFailures {
		t.Fatalf("expected %d poll failures, got %d", watchMaxConsecutiveFailures, polls.Load())
	}
}

func TestDaemonManagedLaunchRedactsRPCSecret(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires unix shell script")
	}
	tmp := t.TempDir()
	script := filepath.Join(tmp, "secret-echo-aria2c")
	content := "#!/bin/sh\nprintf '%s\\n' \"$@\" >&2\nexit 1\n"
	if err := os.WriteFile(script, []byte(content), 0o755); err != nil {
		t.Fatalf("write fake aria2c: %v", err)
	}

	d := NewDaemon(script)
	_, health, err := d.Start(context.Background(), core.DefaultConfig(tmp), "")
	if err == nil {
		t.Fatal("expected managed start to fail")
	}
	if strings.Contains(health.Aria2Message, "--rpc-secret=") {
		t.Fatalf("expected --rpc-secret omitted from argv, got %q", health.Aria2Message)
	}
	if !strings.Contains(health.Aria2Message, "--conf-path=") {
		t.Fatalf("expected --conf-path in args, got %q", health.Aria2Message)
	}
	if regexp.MustCompile(`[0-9a-f]{64}`).MatchString(health.Aria2Message) {
		t.Fatalf("unexpected rpc secret in health message: %q", health.Aria2Message)
	}
	const sampleSecret = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	if got := redactStderr("--rpc-secret="+sampleSecret+"\n", sampleSecret); !strings.Contains(got, "[redacted]") || strings.Contains(got, sampleSecret) {
		t.Fatalf("expected redacted stderr, got %q", got)
	}
}

func TestRealAria2DaemonSmoke(t *testing.T) {
	bin, err := exec.LookPath("aria2c")
	if err != nil {
		t.Skip("aria2c binary not installed")
	}

	tmp := t.TempDir()
	sessionPath := filepath.Join(tmp, "aria2.session")
	ensureTestSessionFile(t, sessionPath)
	cfg := core.DefaultConfig(tmp)

	daemon := NewDaemon(bin)
	startCtx, startCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer startCancel()

	client, health, err := daemon.Start(startCtx, cfg, sessionPath)
	if err != nil {
		t.Fatalf("daemon.Start failed: %v (health=%+v)", err, health)
	}
	defer func() {
		shutCtx, shutCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer shutCancel()
		_ = daemon.Shutdown(shutCtx)
	}()

	if client == nil {
		t.Fatal("daemon.Start returned nil client")
	}
	if !health.Aria2Available {
		t.Fatalf("Aria2Available = false, want true (health=%+v)", health)
	}
	if health.Aria2External {
		t.Fatalf("Aria2External = true, want false (health=%+v)", health)
	}

	rpcCtx, rpcCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer rpcCancel()

	ver, err := client.GetVersion(rpcCtx)
	if err != nil {
		t.Fatalf("GetVersion failed: %v", err)
	}
	if strings.TrimSpace(ver) == "" {
		t.Fatal("GetVersion returned empty version")
	}

	stats, err := client.GetGlobalStat(rpcCtx)
	if err != nil {
		t.Fatalf("GetGlobalStat failed: %v", err)
	}
	if stats.ActiveCount != 0 || stats.QueuedCount != 0 {
		t.Fatalf("unexpected initial counts: %+v", stats)
	}

	shutCtx, shutCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutCancel()
	if err := daemon.Shutdown(shutCtx); err != nil {
		t.Fatalf("daemon.Shutdown failed: %v", err)
	}

	postCtx, postCancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer postCancel()
	if _, err := client.GetVersion(postCtx); err == nil {
		t.Fatal("expected GetVersion to fail after daemon shutdown")
	}
}

func TestDaemonBeginStartRejectsWhenDetaching(t *testing.T) {
	d := NewDaemon("")
	d.mu.Lock()
	d.detaching = true
	d.cmd = &exec.Cmd{}
	d.waitDone = make(chan struct{})
	d.client = NewClient("http://127.0.0.1:6800/jsonrpc", "secret", nil)
	d.endpoint = "http://127.0.0.1:6800/jsonrpc"
	d.secret = "secret"
	d.mu.Unlock()

	client, _, _, _, _, _, err := d.beginStart(context.Background(), core.DefaultConfig("/dl"))
	if err == nil || client != nil {
		t.Fatalf("expected error and nil client when detaching, got client=%v err=%v", client, err)
	}
}
