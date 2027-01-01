package server

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"testing"

	"github.com/Amarjyoti0Das/DlBits/internal/app"
	"github.com/Amarjyoti0Das/DlBits/internal/core"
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

func (f *fakeService) UpdateYtDlp(ctx context.Context) (core.APIYtDlpUpdateResponse, error) {
	return core.APIYtDlpUpdateResponse{Updated: false, Message: "yt-dlp is already up to date"}, nil
}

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

func (f *fakeService) GetDownload(id string) (core.Download, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, dl := range f.snapshot.Downloads {
		if dl.ID == id {
			return core.CloneDownload(dl), true
		}
	}
	return core.Download{}, false
}

func (f *fakeService) CanDeleteFiles(id string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	allowed, ok := f.canDelete[id]
	return ok && allowed
}

func (f *fakeService) CanDeleteFilesBatch(ids []string) map[string]bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make(map[string]bool, len(ids))
	for _, id := range ids {
		if allowed, ok := f.canDelete[id]; ok && allowed {
			out[id] = true
		}
	}
	return out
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
