package server

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Amarjyoti0Dev/DlBits/internal/app"
	"github.com/Amarjyoti0Dev/DlBits/internal/core"
)

type fakeService struct {
	mu              sync.Mutex
	snapshot        app.Snapshot
	canDelete       map[string]bool
	subscribers     []chan struct{}
	actions         []string
	statuses        []core.Status
	addInput        string
	addEngine       core.Engine
	added           []core.Download
	addErr          error
	probeURL        string
	probeResult     core.ProbeResult
	probeErr        error
	probeDirectErr  error
	actionErr       error
	updatedCfg      core.Config
	clearCount      int
	retryAll        int
	closedSubscribe bool
}

func (f *fakeService) HasActiveJobs() bool {
	return false
}

func (f *fakeService) Snapshot() app.Snapshot {
	f.mu.Lock()
	defer f.mu.Unlock()
	snap := f.snapshot
	snap.Downloads = append([]core.Download(nil), f.snapshot.Downloads...)
	return snap
}

func (f *fakeService) Subscribe() <-chan struct{} {
	ch := make(chan struct{}, 1)
	f.mu.Lock()
	closed := f.closedSubscribe
	if !closed {
		f.subscribers = append(f.subscribers, ch)
	}
	f.mu.Unlock()
	if closed {
		close(ch)
	}
	return ch
}

func (f *fakeService) Unsubscribe(target <-chan struct{}) {
	if target == nil {
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	for i, ch := range f.subscribers {
		if ch == target {
			f.subscribers = append(f.subscribers[:i], f.subscribers[i+1:]...)
			close(ch)
			return
		}
	}
}

func (f *fakeService) notify() {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, ch := range f.subscribers {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
}

func (f *fakeService) setSnapshot(snap app.Snapshot) {
	f.mu.Lock()
	f.snapshot = snap
	f.mu.Unlock()
	f.notify()
}

func (f *fakeService) record(entry string) error {
	f.mu.Lock()
	f.actions = append(f.actions, entry)
	err := f.actionErr
	f.mu.Unlock()
	return err
}

func (f *fakeService) recordedActions() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.actions...)
}

func (f *fakeService) Add(req core.AddRequest) ([]core.Download, error) {
	f.mu.Lock()
	f.addInput = req.Input
	f.addEngine = req.Engine
	added := append([]core.Download(nil), f.added...)
	err := f.addErr
	f.mu.Unlock()
	return added, err
}

func (f *fakeService) ProbeMedia(ctx context.Context, rawURL string) (core.ProbeResult, error) {
	f.mu.Lock()
	f.probeURL = rawURL
	res := f.probeResult
	err := f.probeErr
	f.mu.Unlock()
	return res, err
}

func (f *fakeService) ProbeDirect(ctx context.Context, rawURL string) (core.DirectMetadata, error) {
	f.mu.Lock()
	err := f.probeDirectErr
	f.mu.Unlock()
	if err != nil {
		return core.DirectMetadata{}, err
	}
	return core.DirectMetadata{}, nil
}

func (f *fakeService) RefreshHealth() {}

func (f *fakeService) Pause(id string) error {
	return f.record("pause:" + id)
}

func (f *fakeService) Resume(id string) error {
	return f.record("resume:" + id)
}

func (f *fakeService) Cancel(id string) error {
	return f.record("cancel:" + id)
}

func (f *fakeService) Retry(id string) error {
	return f.record("retry:" + id)
}

func (f *fakeService) Remove(id string, deleteFiles bool) error {
	return f.record(fmt.Sprintf("delete:%s:%t", id, deleteFiles))
}

func (f *fakeService) ClearByStatus(statuses ...core.Status) (int, error) {
	f.mu.Lock()
	f.statuses = append([]core.Status(nil), statuses...)
	f.clearCount++
	count := f.clearCount
	err := f.actionErr
	f.mu.Unlock()
	return count, err
}

func (f *fakeService) RetryAllFailed() (int, error) {
	f.mu.Lock()
	f.retryAll++
	count := f.retryAll
	err := f.actionErr
	f.mu.Unlock()
	return count, err
}

func (f *fakeService) MovePriority(id string, delta int) error {
	return f.record(fmt.Sprintf("priority:%s:%d", id, delta))
}

func (f *fakeService) UpdateConfig(cfg core.Config) error {
	f.mu.Lock()
	f.updatedCfg = cfg
	f.snapshot.Config = cfg
	err := f.actionErr
	f.mu.Unlock()
	return err
}

func (f *fakeService) HasDownload(id string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, dl := range f.snapshot.Downloads {
		if dl.ID == id {
			return true
		}
	}
	return false
}

func (f *fakeService) CanDeleteFiles(id string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	allowed, ok := f.canDelete[id]
	return ok && allowed
}

func newTestService() *fakeService {
	cfg := core.DefaultConfig("/downloads")
	return &fakeService{
		snapshot: app.Snapshot{
			Downloads: []core.Download{
				{ID: "aria2:abc", Source: "https://example.com/a.bin", Status: core.StatusActive, LogTail: []string{"line 1"}},
				{ID: "aria2:remote", Source: "https://example.com/b.bin", Status: core.StatusCompleted},
			},
			Stats:  core.GlobalStats{ActiveCount: 1, CompletedCount: 1, DownloadSpeed: 2048},
			Health: core.EngineHealth{Aria2Available: true, YtDlpAvailable: true, YtDlpMessage: "ok"},
			Config: cfg,
		},
		canDelete: map[string]bool{"aria2:abc": true},
		probeResult: core.ProbeResult{
			Title:      "Example Video",
			Ext:        "mp4",
			WebpageURL: "https://example.com/watch",
			EntryCount: 1,
			Formats:    []core.MediaFormat{{FormatID: "18", Ext: "mp4", Resolution: "360p"}},
		},
	}
}

func doJSON(t *testing.T, client *http.Client, method, url, token string, body any) (int, []byte) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		reader = bytes.NewReader(data)
	}
	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, url, err)
	}
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	return resp.StatusCode, data
}

func TestIsLoopbackHost(t *testing.T) {
	for _, host := range []string{"127.0.0.1", "::1", "localhost", "LOCALHOST.", "::ffff:127.0.0.1"} {
		if !IsLoopbackHost(host) {
			t.Errorf("IsLoopbackHost(%q) = false, want true", host)
		}
	}
	for _, host := range []string{"", "0.0.0.0", "::", "192.168.1.2", "example.com", "10.0.0.1"} {
		if IsLoopbackHost(host) {
			t.Errorf("IsLoopbackHost(%q) = true, want false", host)
		}
	}
}

func TestServerAuth(t *testing.T) {
	if _, err := New(newTestService(), Options{Addr: "0.0.0.0:7654"}); err == nil {
		t.Fatal("expected error for non-loopback bind without token")
	}
	if _, err := New(newTestService(), Options{Addr: "127.0.0.1:7654", Token: "bad\x07token"}); err == nil {
		t.Fatal("expected error for token with control character")
	}

	srv, err := New(newTestService(), Options{
		Program: "dlbits",
		Version: "1.2.3",
		Addr:    "127.0.0.1:7654",
		Token:   "s3cr3t",
	})
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	if !srv.AuthRequired() {
		t.Fatal("AuthRequired = false, want true")
	}
	httpSrv := httptest.NewServer(srv.Handler())
	defer httpSrv.Close()
	client := httpSrv.Client()

	for _, path := range []string{"/api/v1/health", "/api/v1/snapshot", "/api/v1/events"} {
		status, _ := doJSON(t, client, http.MethodGet, httpSrv.URL+path, "", nil)
		if status != http.StatusUnauthorized {
			t.Errorf("GET %s without token = %d, want 401", path, status)
		}
		status, _ = doJSON(t, client, http.MethodGet, httpSrv.URL+path, "wrong", nil)
		if status != http.StatusUnauthorized {
			t.Errorf("GET %s with wrong token = %d, want 401", path, status)
		}
	}

	status, data := doJSON(t, client, http.MethodGet, httpSrv.URL+"/api/v1/health", "s3cr3t", nil)
	if status != http.StatusOK {
		t.Fatalf("health status = %d, want 200 (%s)", status, data)
	}
	var health healthResponse
	if err := json.Unmarshal(data, &health); err != nil {
		t.Fatalf("unmarshal health: %v", err)
	}
	if health.Version != "1.2.3" || !health.AuthRequired || health.APIVersion != APIVersion {
		t.Fatalf("unexpected health: %+v", health)
	}
}

func TestServerEndpoints(t *testing.T) {
	svc := newTestService()
	srv, err := New(svc, Options{Program: "dlbits", Version: "0.1.0", Addr: "127.0.0.1:7654"})
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	if srv.AuthRequired() {
		t.Fatal("AuthRequired = true, want false for loopback without token")
	}
	httpSrv := httptest.NewServer(srv.Handler())
	defer httpSrv.Close()
	client := httpSrv.Client()

	status, data := doJSON(t, client, http.MethodGet, httpSrv.URL+"/api/v1/snapshot", "", nil)
	if status != http.StatusOK {
		t.Fatalf("snapshot status = %d (%s)", status, data)
	}
	var snap snapshotResponse
	if err := json.Unmarshal(data, &snap); err != nil {
		t.Fatalf("unmarshal snapshot: %v", err)
	}
	if len(snap.Downloads) != 2 || !snap.Downloads[0].CanDeleteFiles || snap.Downloads[1].CanDeleteFiles {
		t.Fatalf("unexpected snapshot downloads: %+v", snap.Downloads)
	}
	if snap.Stats.ActiveCount != 1 || snap.Health.YtDlpMessage != "ok" {
		t.Fatalf("unexpected snapshot stats/health: %+v %+v", snap.Stats, snap.Health)
	}
	if !strings.Contains(string(data), `"download_speed"`) || !strings.Contains(string(data), `"aria2_available"`) {
		t.Fatalf("expected snake_case stats and health keys in %s", data)
	}

	status, data = doJSON(t, client, http.MethodGet, httpSrv.URL+"/api/v1/config", "", nil)
	if status != http.StatusOK || !strings.Contains(string(data), `"download_dir":"/downloads"`) {
		t.Fatalf("get config = %d %s", status, data)
	}
	newCfg := core.DefaultConfig("/new/downloads")
	newCfg.MaxConcurrentDownloads = 5
	status, data = doJSON(t, client, http.MethodPut, httpSrv.URL+"/api/v1/config", "", newCfg)
	if status != http.StatusOK || !strings.Contains(string(data), `"/new/downloads"`) {
		t.Fatalf("put config = %d %s", status, data)
	}
	if svc.updatedCfg.MaxConcurrentDownloads != 5 {
		t.Fatalf("UpdateConfig not called with new config: %+v", svc.updatedCfg)
	}

	svc.added = []core.Download{{ID: "aria2:new", Status: core.StatusQueued}}
	svc.addErr = errors.New("second URL failed")
	status, data = doJSON(t, client, http.MethodPost, httpSrv.URL+"/api/v1/downloads", "", map[string]any{
		"input":  "https://example.com/a.bin\nhttps://example.com/bad",
		"engine": "auto",
		"media":  map[string]any{"preset": "1080p"},
	})
	if status != http.StatusOK {
		t.Fatalf("add status = %d (%s)", status, data)
	}
	var added addResponse
	if err := json.Unmarshal(data, &added); err != nil {
		t.Fatalf("unmarshal add: %v", err)
	}
	if len(added.Downloads) != 1 || added.Downloads[0].ID != "aria2:new" || added.Error != "second URL failed" {
		t.Fatalf("unexpected add response: %+v", added)
	}
	if svc.addInput == "" || svc.addEngine != core.EngineAuto {
		t.Fatalf("Add called with wrong request: input=%q engine=%q", svc.addInput, svc.addEngine)
	}

	status, data = doJSON(t, client, http.MethodPost, httpSrv.URL+"/api/v1/probe", "", map[string]string{"url": "https://example.com/watch"})
	if status != http.StatusOK || svc.probeURL != "https://example.com/watch" {
		t.Fatalf("probe = %d %s (url=%q)", status, data, svc.probeURL)
	}
	if !strings.Contains(string(data), `"webpage_url":"https://example.com/watch"`) {
		t.Fatalf("unexpected probe response: %s", data)
	}

	for _, action := range []string{"pause", "resume", "cancel", "retry"} {
		status, data = doJSON(t, client, http.MethodPost, httpSrv.URL+"/api/v1/downloads/aria2:abc/"+action, "", nil)
		if status != http.StatusOK {
			t.Fatalf("%s status = %d (%s)", action, status, data)
		}
	}
	actions := svc.recordedActions()
	if len(actions) != 4 || actions[0] != "pause:aria2:abc" || actions[3] != "retry:aria2:abc" {
		t.Fatalf("unexpected actions: %v", actions)
	}

	status, _ = doJSON(t, client, http.MethodPost, httpSrv.URL+"/api/v1/downloads/aria2:remote/delete", "", map[string]bool{"delete_files": true})
	if status != http.StatusForbidden {
		t.Fatalf("remote delete with files status = %d, want 403", status)
	}
	status, _ = doJSON(t, client, http.MethodPost, httpSrv.URL+"/api/v1/downloads/aria2:abc/delete", "", map[string]bool{"delete_files": true})
	if status != http.StatusOK {
		t.Fatalf("allowed delete status = %d, want 200", status)
	}

	status, data = doJSON(t, client, http.MethodPost, httpSrv.URL+"/api/v1/clear", "", map[string]string{"scope": "failed"})
	if status != http.StatusOK || !strings.Contains(string(data), `"cleared":1`) {
		t.Fatalf("clear = %d %s", status, data)
	}
	if len(svc.statuses) != 2 || svc.statuses[0] != core.StatusFailed || svc.statuses[1] != core.StatusCanceled {
		t.Fatalf("clear statuses = %v, want failed+canceled", svc.statuses)
	}
	status, data = doJSON(t, client, http.MethodPost, httpSrv.URL+"/api/v1/retry-all", "", nil)
	if status != http.StatusOK || !strings.Contains(string(data), `"retried":1`) {
		t.Fatalf("retry-all = %d %s", status, data)
	}
	status, _ = doJSON(t, client, http.MethodPost, httpSrv.URL+"/api/v1/downloads/aria2:abc/priority", "", map[string]int{"delta": -1})
	if status != http.StatusOK {
		t.Fatalf("priority status = %d, want 200", status)
	}
	last := svc.recordedActions()[len(svc.recordedActions())-1]
	if last != "priority:aria2:abc:-1" {
		t.Fatalf("priority action = %q", last)
	}

	for _, tc := range []struct {
		method string
		path   string
		body   any
		want   int
	}{
		{http.MethodGet, "/api/v1/downloads/aria2:abc/pause", nil, http.StatusMethodNotAllowed},
		{http.MethodGet, "/unknown", nil, http.StatusNotFound},
		{http.MethodPost, "/api/v1/downloads/nope/pause", nil, http.StatusNotFound},
		{http.MethodPost, "/api/v1/downloads", map[string]string{"unknown": "x"}, http.StatusBadRequest},
		{http.MethodPost, "/api/v1/probe", map[string]string{"url": "   "}, http.StatusBadRequest},
		{http.MethodPost, "/api/v1/clear", map[string]string{"scope": "bogus"}, http.StatusBadRequest},
		{http.MethodPost, "/api/v1/downloads/aria2:abc/priority", map[string]int{"delta": 0}, http.StatusBadRequest},
		{http.MethodPost, "/api/v1/downloads/aria2:abc/pause", nil, http.StatusOK},
	} {
		status, data := doJSON(t, client, tc.method, httpSrv.URL+tc.path, "", tc.body)
		if status != tc.want {
			t.Errorf("%s %s = %d, want %d (%s)", tc.method, tc.path, status, tc.want, data)
		}
	}
}

func TestServerSSEEvents(t *testing.T) {
	svc := newTestService()
	srv, err := New(svc, Options{Program: "dlbits", Version: "0.1.0", Addr: "127.0.0.1:7654"})
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	httpSrv := httptest.NewServer(srv.Handler())
	defer httpSrv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, httpSrv.URL+"/api/v1/events", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("connect SSE: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if got := resp.Header.Get("Content-Type"); got != "text/event-stream" {
		t.Fatalf("Content-Type = %q, want text/event-stream", got)
	}

	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 4096), 1<<20)
	readEvent := func() (string, string) {
		t.Helper()
		event := ""
		for scanner.Scan() {
			line := scanner.Text()
			if strings.HasPrefix(line, "event: ") {
				event = strings.TrimPrefix(line, "event: ")
			} else if strings.HasPrefix(line, "data: ") {
				return event, strings.TrimPrefix(line, "data: ")
			}
		}
		t.Fatalf("SSE stream ended before event: %v", scanner.Err())
		return "", ""
	}

	event, data := readEvent()
	if event != "snapshot" {
		t.Fatalf("first event = %q, want snapshot", event)
	}
	var initial snapshotResponse
	if err := json.Unmarshal([]byte(data), &initial); err != nil {
		t.Fatalf("unmarshal initial snapshot: %v", err)
	}
	if len(initial.Downloads) != 2 || initial.Downloads[0].LogTail[0] != "line 1" {
		t.Fatalf("unexpected initial snapshot: %+v", initial.Downloads)
	}

	logOnly := svc.Snapshot()
	logOnly.Downloads[0].LogTail = append(logOnly.Downloads[0].LogTail, "line 2")
	svc.setSnapshot(logOnly)

	event, data = readEvent()
	if event != "log" {
		t.Fatalf("log-only update emitted %q, want log", event)
	}
	var log logEvent
	if err := json.Unmarshal([]byte(data), &log); err != nil {
		t.Fatalf("unmarshal log event: %v", err)
	}
	if log.ID != "aria2:abc" || len(log.Lines) != 1 || log.Lines[0] != "line 2" {
		t.Fatalf("unexpected log event: %+v", log)
	}

	combined := svc.Snapshot()
	combined.Downloads[0].LogTail = append(combined.Downloads[0].LogTail, "line 3")
	combined.Stats.DownloadSpeed = 4096
	svc.setSnapshot(combined)

	event, data = readEvent()
	if event != "snapshot" {
		t.Fatalf("combined update emitted %q, want snapshot", event)
	}
	var updated snapshotResponse
	if err := json.Unmarshal([]byte(data), &updated); err != nil {
		t.Fatalf("unmarshal snapshot event: %v", err)
	}
	if updated.Stats.DownloadSpeed != 4096 || len(updated.Downloads[0].LogTail) != 3 || updated.Downloads[0].LogTail[2] != "line 3" {
		t.Fatalf("unexpected snapshot event: %+v", updated)
	}
	cancel()
}

func TestEmitNewLogsWithCappedTail(t *testing.T) {
	view := func(tail []string) []downloadView {
		return []downloadView{{Download: core.Download{ID: "aria2:abc", LogTail: tail}}}
	}
	initial := []string{"line 1", "line 2", "line 3"}
	cursors := map[string]logCursor{"aria2:abc": cloneLogTail(initial)}
	var emitted [][]string
	write := func(event string, value any) error {
		if event != "log" {
			t.Fatalf("event = %q, want log", event)
		}
		emitted = append(emitted, value.(logEvent).Lines)
		return nil
	}

	rolled := []string{"line 2", "line 3", "line 4"}
	if err := emitNewLogs(write, cursors, view(rolled)); err != nil {
		t.Fatalf("emitNewLogs: %v", err)
	}
	if len(emitted) != 1 || len(emitted[0]) != 1 || emitted[0][0] != "line 4" {
		t.Fatalf("rolled tail emitted %v, want [[line 4]]", emitted)
	}

	if err := emitNewLogs(write, cursors, view(rolled)); err != nil {
		t.Fatalf("emitNewLogs: %v", err)
	}
	if len(emitted) != 1 {
		t.Fatalf("unchanged tail emitted %v, want no events", emitted)
	}

	repeated := []string{"line 3", "line 4", "line 4"}
	if err := emitNewLogs(write, cursors, view(repeated)); err != nil {
		t.Fatalf("emitNewLogs: %v", err)
	}
	if len(emitted) != 2 || len(emitted[1]) != 1 || emitted[1][0] != "line 4" {
		t.Fatalf("repeated line tail emitted %v, want [[line 4]]", emitted)
	}

	writeErr := errors.New("stream broken")
	failing := func(string, any) error { return writeErr }
	if err := emitNewLogs(failing, cursors, view(append(rolled, "line 5"))); !errors.Is(err, writeErr) {
		t.Fatalf("expected write error to propagate, got %v", err)
	}
}

func TestLogOverlapLinearSuffix(t *testing.T) {
	cases := []struct {
		name string
		prev []string
		next []string
		want int
	}{
		{name: "empty", prev: nil, next: []string{"a"}, want: 0},
		{name: "full", prev: []string{"a", "b"}, next: []string{"a", "b"}, want: 2},
		{name: "prefix shorter", prev: []string{"a", "b", "c"}, next: []string{"b", "c"}, want: 2},
		{name: "suffix shorter", prev: []string{"b", "c"}, next: []string{"b", "c", "a"}, want: 2},
		{name: "repeated lines", prev: []string{"a", "a", "a"}, next: []string{"a", "a", "b"}, want: 2},
		{name: "no overlap", prev: []string{"a", "b"}, next: []string{"c", "d"}, want: 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := logOverlap(tc.prev, tc.next); got != tc.want {
				t.Fatalf("logOverlap(%q, %q) = %d, want %d", tc.prev, tc.next, got, tc.want)
			}
		})
	}
}

func TestSSEClosedUpdatesChannelEndsStream(t *testing.T) {
	svc := newTestService()
	svc.closedSubscribe = true
	srv, err := New(svc, Options{Program: "dlbits", Version: "0.1.0", Addr: "127.0.0.1:7654"})
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	httpSrv := httptest.NewServer(srv.Handler())
	defer httpSrv.Close()

	resp, err := http.Get(httpSrv.URL + "/api/v1/events")
	if err != nil {
		t.Fatalf("connect SSE: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read SSE: %v", err)
	}
	if !strings.Contains(string(data), "event: snapshot") {
		t.Fatalf("expected initial snapshot before stream close, got %q", data)
	}
	if count := strings.Count(string(data), "event: snapshot"); count != 1 {
		t.Fatalf("expected exactly one snapshot event on closed channel, got %d: %q", count, data)
	}
}

type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.buf.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.buf.String()
}

func TestServerRunAndShutdown(t *testing.T) {
	svc := newTestService()
	var out syncBuffer
	srv, err := New(svc, Options{Program: "dlbits", Version: "0.1.0", Addr: "127.0.0.1:0", Stdout: &out})
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.Run(ctx)
	}()

	var addr string
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		line := strings.TrimSpace(out.String())
		if line != "" {
			parts := strings.Fields(line)
			if len(parts) >= 4 && strings.HasPrefix(parts[3], "http://") {
				addr = parts[3]
				break
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	if addr == "" {
		cancel()
		<-errCh
		t.Fatalf("server did not print bind address: %q", out.String())
	}

	resp, err := http.Get(strings.TrimSuffix(addr, "/api/v1") + "/api/v1/health")
	if err != nil {
		cancel()
		<-errCh
		t.Fatalf("GET health: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		cancel()
		<-errCh
		t.Fatalf("GET health status = %d, want 200", resp.StatusCode)
	}

	streamCtx, streamCancel := context.WithCancel(context.Background())
	defer streamCancel()
	streamReq, err := http.NewRequestWithContext(streamCtx, http.MethodGet, strings.TrimSuffix(addr, "/api/v1")+"/api/v1/events", nil)
	if err != nil {
		cancel()
		<-errCh
		t.Fatalf("new SSE request: %v", err)
	}
	streamResp, err := http.DefaultClient.Do(streamReq)
	if err != nil {
		cancel()
		<-errCh
		t.Fatalf("GET events: %v", err)
	}
	streamDone := make(chan struct{})
	go func() {
		_, _ = io.Copy(io.Discard, streamResp.Body)
		_ = streamResp.Body.Close()
		close(streamDone)
	}()
	buf := make([]byte, 1)
	if _, err := io.ReadFull(streamResp.Body, buf); err != nil {
		cancel()
		<-errCh
		t.Fatalf("read first SSE byte: %v", err)
	}

	cancel()
	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("Run returned error on shutdown: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Run did not shut down promptly with an active SSE client")
	}
	select {
	case <-streamDone:
	case <-time.After(3 * time.Second):
		t.Fatal("SSE stream did not close on shutdown")
	}
}

func TestThemesClassifyAndClearContract(t *testing.T) {
	srv, err := New(newTestService(), Options{Addr: "127.0.0.1:0"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/api/v1/themes")
	if err != nil {
		t.Fatalf("GET themes: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET themes status = %d, want 200", resp.StatusCode)
	}
	var themes core.ThemeRegistry
	if err := json.NewDecoder(resp.Body).Decode(&themes); err != nil {
		t.Fatalf("decode themes: %v", err)
	}
	if len(themes.Order) == 0 || themes.Order[0] != "auto" {
		t.Fatalf("unexpected themes payload: %+v", themes)
	}

	clsResp, err := http.Post(ts.URL+"/api/v1/classify", "application/json", strings.NewReader(`{"input":"https://example.com/archive.zip","engine":"auto"}`))
	if err != nil {
		t.Fatalf("POST classify: %v", err)
	}
	defer clsResp.Body.Close()
	if clsResp.StatusCode != http.StatusOK {
		t.Fatalf("POST classify status = %d, want 200", clsResp.StatusCode)
	}
	var cls core.Classification
	if err := json.NewDecoder(clsResp.Body).Decode(&cls); err != nil {
		t.Fatalf("decode classify: %v", err)
	}
	if !cls.Valid || cls.Engine != core.EngineAria2 || cls.SuggestedName != "archive.zip" {
		t.Fatalf("unexpected classify response: %+v", cls)
	}

	clearResp, err := http.Post(ts.URL+"/api/v1/clear", "application/json", strings.NewReader(`{"scope":"finished"}`))
	if err != nil {
		t.Fatalf("POST clear: %v", err)
	}
	defer clearResp.Body.Close()
	if clearResp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected removed 'finished' alias to return 400, got %d", clearResp.StatusCode)
	}
}

func TestDownloadViewsEqualIgnoringLogs(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	a := downloadView{Download: core.Download{ID: "1", UpdatedAt: t0, LogTail: []string{"a"}}}
	b := downloadView{Download: core.Download{ID: "1", UpdatedAt: t0.Add(time.Second), LogTail: []string{"a", "b"}}}
	if !downloadViewsEqualIgnoringLogs(a, b) {
		t.Fatal("expected views differing only in UpdatedAt and LogTail to be equal")
	}
	pct := 50.0
	c := downloadView{Download: core.Download{ID: "1", UpdatedAt: t0, IsMerging: true, MergeProgress: &pct}}
	if downloadViewsEqualIgnoringLogs(a, c) {
		t.Fatal("expected merge state change to break equality")
	}
}

func TestConfigMasksPreservesAndClearsExternalRPCSecret(t *testing.T) {
	svc := newTestService()
	svc.snapshot.Config.ExternalRPCSecret = "super-secret"
	srv, err := New(svc, Options{Addr: "127.0.0.1:0"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	ts := httptest.NewServer(srv.routes())
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/api/v1/config")
	if err != nil {
		t.Fatalf("GET config: %v", err)
	}
	defer resp.Body.Close()
	var got struct {
		ExternalRPCSecret    string `json:"external_rpc_secret"`
		ExternalRPCSecretSet bool   `json:"external_rpc_secret_set"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("decode GET config: %v", err)
	}
	if got.ExternalRPCSecret != "" || !got.ExternalRPCSecretSet {
		t.Fatalf("expected masked secret with set=true, got %+v", got)
	}

	req, err := http.NewRequest(http.MethodPut, ts.URL+"/api/v1/config", strings.NewReader(`{"download_dir":"/tmp/dl"}`))
	if err != nil {
		t.Fatalf("NewRequest preserve: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	putResp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("PUT preserve: %v", err)
	}
	putResp.Body.Close()
	if svc.snapshot.Config.ExternalRPCSecret != "super-secret" {
		t.Fatalf("expected secret to be preserved when omitted, got %q", svc.snapshot.Config.ExternalRPCSecret)
	}

	clearReq, err := http.NewRequest(http.MethodPut, ts.URL+"/api/v1/config", strings.NewReader(`{"download_dir":"/tmp/dl","clear_external_rpc_secret":true}`))
	if err != nil {
		t.Fatalf("NewRequest clear: %v", err)
	}
	clearReq.Header.Set("Content-Type", "application/json")
	clearResp, err := http.DefaultClient.Do(clearReq)
	if err != nil {
		t.Fatalf("PUT clear: %v", err)
	}
	clearResp.Body.Close()
	if svc.snapshot.Config.ExternalRPCSecret != "" {
		t.Fatalf("expected secret to be cleared, got %q", svc.snapshot.Config.ExternalRPCSecret)
	}
}

func TestProbeDirectPropagatesError(t *testing.T) {
	svc := newTestService()
	svc.probeDirectErr = errors.New("probe failed with HTTP 404")
	srv, err := New(svc, Options{Addr: "127.0.0.1:0"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	ts := httptest.NewServer(srv.routes())
	defer ts.Close()

	resp, err := http.Post(ts.URL+"/api/v1/probe-direct", "application/json", strings.NewReader(`{"url":"https://example.com/missing.bin"}`))
	if err != nil {
		t.Fatalf("POST probe-direct: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}
	var got struct {
		Error string `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("decode error response: %v", err)
	}
	if got.Error != "probe failed with HTTP 404" {
		t.Fatalf("expected structured error message, got %q", got.Error)
	}
}
