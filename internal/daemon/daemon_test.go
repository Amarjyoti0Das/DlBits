package daemon

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/app"
	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func TestStateRoundTripAndRemove(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "daemon.json")

	tok, err := GenerateToken()
	if err != nil {
		t.Fatalf("GenerateToken: %v", err)
	}
	if len(tok) != 64 {
		t.Fatalf("token length = %d, want 64", len(tok))
	}

	want := State{
		URL:        "http://127.0.0.1:45678" + core.APIPrefix,
		Token:      tok,
		PID:        12345,
		Version:    "1.0.0",
		ConfigPath: "/tmp/config.json",
		RPCURL:     "http://127.0.0.1:6800/jsonrpc",
	}
	if err := WriteState(path, want); err != nil {
		t.Fatalf("WriteState: %v", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}
	if runtime.GOOS != "windows" {
		if mode := info.Mode().Perm(); mode != 0o600 {
			t.Fatalf("mode = %o, want 0600", mode)
		}
	}

	got, err := ReadState(path)
	if err != nil {
		t.Fatalf("ReadState: %v", err)
	}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}

	RemoveState(path, 99999)
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("RemoveState with wrong PID deleted file: %v", err)
	}
	RemoveState(path, want.PID)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("RemoveState with matching PID kept file: %v", err)
	}
}

func TestClientServiceAndSSE(t *testing.T) {
	var mu sync.Mutex
	snap := core.APISnapshotResponse{
		Downloads: []core.APIDownloadView{
			{
				Download: core.Download{
					ID:       "aria2:1",
					Title:    "file.bin",
					Status:   core.StatusActive,
					Progress: 25,
					LogTail:  []string{"started"},
				},
				CanDeleteFiles: true,
			},
		},
		Stats:  core.GlobalStats{ActiveCount: 1},
		Health: core.EngineHealth{Aria2Available: true},
		Config: core.APIConfigView{Config: core.DefaultConfig("/downloads")},
	}
	sseReady := make(chan chan string, 1)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get(core.HeaderAuthorization) != core.AuthSchemeBearer+" test-token" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"unauthorized"}`))
			return
		}
		switch r.URL.Path {
		case core.APIPrefix + "/" + core.RouteHealth:
			_ = json.NewEncoder(w).Encode(HealthInfo{
				Status:        "ok",
				Version:       "2.0.0",
				APIVersion:    1,
				AuthRequired:  true,
				HasActiveJobs: true,
			})
		case core.APIPrefix + "/" + core.RouteSnapshot:
			mu.Lock()
			_ = json.NewEncoder(w).Encode(snap)
			mu.Unlock()
		case core.APIPrefix + "/" + core.RouteEvents:
			w.Header().Set(core.HeaderContentType, core.MediaTypeEventStream)
			flusher := w.(http.Flusher)
			ch := make(chan string, 4)
			select {
			case sseReady <- ch:
			default:
			}
			mu.Lock()
			data, _ := json.Marshal(snap)
			mu.Unlock()
			_, _ = w.Write([]byte("event: snapshot\ndata: " + string(data) + "\n\n"))
			flusher.Flush()
			for {
				select {
				case <-r.Context().Done():
					return
				case msg := <-ch:
					_, _ = w.Write([]byte(msg))
					flusher.Flush()
				}
			}
		case core.APIPrefix + "/" + core.RouteDownloads + "/aria2:1/" + core.ActionPause:
			mu.Lock()
			snap.Downloads[0].Status = core.StatusPaused
			mu.Unlock()
			_, _ = w.Write([]byte(`{"ok":true}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client := NewClient(srv.URL, "test-token")
	if err := client.Connect(context.Background()); err != nil {
		t.Fatalf("Connect: %v", err)
	}
	defer client.Close()

	if !client.HasActiveJobs() || !client.HasDownload("aria2:1") || !client.CanDeleteFiles("aria2:1") {
		t.Fatalf("unexpected initial client predicates")
	}

	updates := client.Subscribe()
	defer client.Unsubscribe(updates)

	var push chan string
	select {
	case push = <-sseReady:
	case <-time.After(2 * time.Second):
		t.Fatal("SSE client did not connect")
	}

	push <- "event: job.log\ndata: {\"job_id\":\"aria2:1\",\"payload\":{\"id\":\"aria2:1\",\"lines\":[\"chunk 1\"]}}\n\n"
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		got := client.Snapshot().Downloads[0].LogTail
		if len(got) == 2 && got[1] == "chunk 1" {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if got := client.Snapshot().Downloads[0].LogTail; len(got) != 2 || got[1] != "chunk 1" {
		t.Fatalf("LogTail = %v, want [started chunk 1]", got)
	}

	if err := client.Pause("aria2:1"); err != nil {
		t.Fatalf("Pause: %v", err)
	}
	if client.Snapshot().Downloads[0].Status != core.StatusPaused {
		t.Fatalf("Status = %q, want paused", client.Snapshot().Downloads[0].Status)
	}
}

func TestEnsureLocalReusesAndWarns(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get(core.HeaderAuthorization) != core.AuthSchemeBearer+" tok" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.URL.Path == core.APIPrefix+"/"+core.RouteHealth {
			_ = json.NewEncoder(w).Encode(HealthInfo{
				Status:        "ok",
				Version:       "1.0.0",
				HasActiveJobs: true,
			})
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	statePath := filepath.Join(t.TempDir(), "daemon.json")
	if err := WriteState(statePath, State{
		URL:        srv.URL + core.APIPrefix,
		Token:      "tok",
		PID:        42,
		Version:    "1.0.0",
		ConfigPath: "/a/config.json",
		RPCURL:     "http://127.0.0.1:6800/jsonrpc",
	}); err != nil {
		t.Fatalf("WriteState: %v", err)
	}

	st, warnings, err := EnsureLocal(context.Background(), EnsureOptions{
		StatePath:  statePath,
		Version:    "2.0.0",
		ConfigPath: "/b/config.json",
		RPCURL:     "http://127.0.0.1:6801/jsonrpc",
	})
	if err != nil {
		t.Fatalf("EnsureLocal: %v", err)
	}
	if st.PID != 42 {
		t.Fatalf("PID = %d, want 42", st.PID)
	}
	joined := strings.Join(warnings, "; ")
	for _, want := range []string{"version 1.0.0 differs from 2.0.0", "different config path", "different rpc-url"} {
		if !strings.Contains(joined, want) {
			t.Errorf("warnings %q missing %q", joined, want)
		}
	}
}

func TestStopLocalAndStatusLocal(t *testing.T) {
	shut := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case core.APIPrefix + "/" + core.RouteHealth:
			select {
			case <-shut:
				w.WriteHeader(http.StatusServiceUnavailable)
			default:
				_ = json.NewEncoder(w).Encode(HealthInfo{Status: "ok", Version: "1.0.0"})
			}
		case core.APIPrefix + "/" + core.RouteShutdown:
			close(shut)
			_, _ = w.Write([]byte(`{"ok":true}`))
		}
	}))
	defer srv.Close()

	statePath := filepath.Join(t.TempDir(), "daemon.json")
	if err := WriteState(statePath, State{URL: srv.URL + core.APIPrefix, Token: "t", PID: 100}); err != nil {
		t.Fatalf("WriteState: %v", err)
	}
	_, health, running := StatusLocal(context.Background(), statePath)
	if !running || health.Version != "1.0.0" {
		t.Fatalf("StatusLocal = (%+v, %v), want running 1.0.0", health, running)
	}
	stopped, err := StopLocal(context.Background(), statePath)
	if err != nil || !stopped {
		t.Fatalf("StopLocal = (%v, %v), want (true, nil)", stopped, err)
	}
	if _, err := os.Stat(statePath); !os.IsNotExist(err) {
		t.Fatalf("expected daemon state file removed, err=%v", err)
	}
}

func TestClientApplyLogEventCapsTail(t *testing.T) {
	c := NewClient("http://127.0.0.1:1"+core.APIPrefix, "t")
	c.snapshot = app.Snapshot{
		Downloads: []core.Download{{ID: "job-1"}},
	}
	lines := make([]string, core.MaxLogTailLines+15)
	for i := range lines {
		lines[i] = string(rune('a' + (i % 26)))
	}
	c.applyLogEvent("job-1", lines)
	snap := c.Snapshot()
	got := snap.Downloads[0].LogTail
	if len(got) != core.MaxLogTailLines {
		t.Fatalf("LogTail len = %d, want %d", len(got), core.MaxLogTailLines)
	}
	if got[0] != lines[15] || got[len(got)-1] != lines[len(lines)-1] {
		t.Fatalf("LogTail did not retain most recent lines")
	}
}

func TestEnsureLocalRestartsIdleDaemonOnVersionMismatch(t *testing.T) {
	shut := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case core.APIPrefix + "/" + core.RouteHealth:
			select {
			case <-shut:
				w.WriteHeader(http.StatusServiceUnavailable)
			default:
				_ = json.NewEncoder(w).Encode(HealthInfo{
					Status:        "ok",
					Version:       "1.0.0",
					HasActiveJobs: false,
				})
			}
		case core.APIPrefix + "/" + core.RouteShutdown:
			close(shut)
			_, _ = w.Write([]byte(`{"ok":true}`))
		}
	}))
	defer srv.Close()

	statePath := filepath.Join(t.TempDir(), "daemon.json")
	if err := WriteState(statePath, State{URL: srv.URL + core.APIPrefix, Token: "t", PID: 100, Version: "1.0.0"}); err != nil {
		t.Fatalf("WriteState: %v", err)
	}
	_, _, err := EnsureLocal(context.Background(), EnsureOptions{
		StatePath: statePath,
		Version:   "2.0.0",
	})
	if err == nil {
		t.Fatal("expected error with empty Executable after shutting down stale idle daemon")
	}
	select {
	case <-shut:
	default:
		t.Fatal("expected stale idle daemon to receive shutdown request")
	}
}

func TestReadStateMissingAndCorrupt(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "missing.json")
	if _, err := ReadState(missing); err == nil {
		t.Fatal("expected error for missing state file")
	}
	corrupt := filepath.Join(dir, "corrupt.json")
	if err := os.WriteFile(corrupt, []byte("{not-json"), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if _, err := ReadState(corrupt); err == nil {
		t.Fatal("expected error for corrupt state file")
	}
}

func TestClientActionsAndErrorPropagation(t *testing.T) {
	var lastPath atomic.Value
	var lastMethod atomic.Value
	var lastBody atomic.Value
	var failNext atomic.Bool

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lastPath.Store(r.URL.Path)
		lastMethod.Store(r.Method)
		var raw json.RawMessage
		_ = json.NewDecoder(r.Body).Decode(&raw)
		lastBody.Store(string(raw))
		if failNext.Load() {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":"bad action"}`))
			return
		}
		switch r.URL.Path {
		case core.APIPrefix + "/" + core.RouteSnapshot:
			_ = json.NewEncoder(w).Encode(core.APISnapshotResponse{})
		case core.APIPrefix + "/" + core.RouteClear:
			_ = json.NewEncoder(w).Encode(core.APIClearResponse{Cleared: 3})
		case core.APIPrefix + "/" + core.RouteRetryAll:
			_ = json.NewEncoder(w).Encode(core.APIRetryAllResponse{Retried: 2})
		case core.APIPrefix + "/" + core.RouteDownloads:
			_ = json.NewEncoder(w).Encode(core.APIAddResponse{
				Downloads: []core.Download{{ID: "j1", Title: "f.bin"}},
			})
		default:
			_, _ = w.Write([]byte(`{}`))
		}
	}))
	defer srv.Close()

	c := NewClient(srv.URL+core.APIPrefix, "tok")

	if _, err := c.Add(core.AddRequest{
		Input:                 "https://example.com/a.bin",
		UseAria2DownloaderSet: true,
		SubtitlesSet:          true,
	}); err != nil {
		t.Fatalf("Add: %v", err)
	}
	if got := lastMethod.Load().(string); got != http.MethodGet && got != http.MethodPost {
		t.Fatalf("unexpected method: %q", got)
	}

	cleared, err := c.ClearByStatus(core.StatusCompleted)
	if err != nil || cleared != 3 {
		t.Fatalf("ClearByStatus = (%d, %v), want (3, nil)", cleared, err)
	}
	retried, err := c.RetryAllFailed()
	if err != nil || retried != 2 {
		t.Fatalf("RetryAllFailed = (%d, %v), want (2, nil)", retried, err)
	}
	if err := c.Pause("aria2:1"); err != nil {
		t.Fatalf("Pause: %v", err)
	}
	if err := c.Resume("aria2:1"); err != nil {
		t.Fatalf("Resume: %v", err)
	}
	if err := c.Cancel("aria2:1"); err != nil {
		t.Fatalf("Cancel: %v", err)
	}
	if err := c.Retry("aria2:1"); err != nil {
		t.Fatalf("Retry: %v", err)
	}
	if err := c.Remove("aria2:1", true); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if err := c.MovePriority("aria2:1", -1); err != nil {
		t.Fatalf("MovePriority: %v", err)
	}

	failNext.Store(true)
	if err := c.Pause("aria2:1"); err == nil || !strings.Contains(err.Error(), "bad action") {
		t.Fatalf("expected propagated error, got %v", err)
	}
}

func TestClearScopeMapping(t *testing.T) {
	if got := clearScope([]core.Status{core.StatusCompleted}); got != core.ClearScopeCompleted {
		t.Fatalf("got %q want %q", got, core.ClearScopeCompleted)
	}
	if got := clearScope([]core.Status{core.StatusFailed}); got != core.ClearScopeFailed {
		t.Fatalf("got %q want %q", got, core.ClearScopeFailed)
	}
	if got := clearScope([]core.Status{core.StatusCanceled}); got != core.ClearScopeFailed {
		t.Fatalf("got %q want %q", got, core.ClearScopeFailed)
	}
	if got := clearScope([]core.Status{core.StatusCompleted, core.StatusFailed}); got != core.ClearScopeAll {
		t.Fatalf("got %q want %q", got, core.ClearScopeAll)
	}
	if got := clearScope(nil); got != core.ClearScopeAll {
		t.Fatalf("got %q want %q", got, core.ClearScopeAll)
	}
}

func TestStreamEventsSendsLastEventIDAndSkipsMalformed(t *testing.T) {
	var seenLastID atomic.Value
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/"+core.RouteEvents) {
			seenLastID.Store(r.Header.Get("Last-Event-ID"))
		} else {
			w.Header().Set(core.HeaderContentType, "application/json")
			_, _ = w.Write([]byte("{}"))
			return
		}
		w.Header().Set(core.HeaderContentType, core.MediaTypeEventStream)
		_, _ = w.Write([]byte(": keepalive\n\n"))
		_, _ = w.Write([]byte("id: not-a-number\nevent: snapshot\ndata: {bad json\n\n"))
		_, _ = w.Write([]byte("id: 42\nevent: " + core.SSEEventSpecJobUpdated + "\ndata: {\"type\":\"" + core.SSEEventSpecJobUpdated + "\"}\n\n"))
	}))
	defer srv.Close()

	c := NewClient(srv.URL+core.APIPrefix, "tok")
	var lastID atomic.Uint64
	lastID.Store(7)
	ch := c.Subscribe()
	defer c.Unsubscribe(ch)

	ctx, cancel := context.WithCancel(context.Background())
	refreshCh, waitRefresh := c.startSSERefreshWorker(ctx)
	defer func() {
		cancel()
		waitRefresh()
	}()
	if err := c.streamEventsOnce(ctx, &lastID, refreshCh); err != nil {
		t.Fatalf("streamEventsOnce: %v", err)
	}
	if got := seenLastID.Load().(string); got != "7" {
		t.Fatalf("Last-Event-ID = %q, want 7", got)
	}
	if got := lastID.Load(); got != 42 {
		t.Fatalf("updated lastID = %d, want 42", got)
	}
	select {
	case <-ch:
	case <-time.After(time.Second):
		t.Fatal("expected notification for job_updated event")
	}
}

func TestClientAddForwardsMetadataFields(t *testing.T) {
	var got core.APIAddRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case core.APIPrefix + "/" + core.RouteDownloads:
			if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
				t.Errorf("decode add request: %v", err)
			}
			_ = json.NewEncoder(w).Encode(core.APIAddResponse{})
		case core.APIPrefix + "/" + core.RouteSnapshot:
			_ = json.NewEncoder(w).Encode(core.APISnapshotResponse{})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c := NewClient(srv.URL+core.APIPrefix, "tok")
	_, err := c.Add(core.AddRequest{
		Input:      "https://example.com/video.mp4",
		Dir:        "/tmp/dl",
		Engine:     core.EngineAria2,
		Title:      "Sample Video",
		TotalBytes: 123456,
		Format:     "1080p MP4",
	})
	if err != nil {
		t.Fatalf("Client.Add: %v", err)
	}
	if got.Title != "Sample Video" || got.TotalBytes != 123456 || got.Format != "1080p MP4" {
		t.Fatalf("forwarded metadata mismatch: %+v", got)
	}
}
