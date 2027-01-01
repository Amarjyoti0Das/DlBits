package server

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

type streamFakeService struct {
	*fakeService
	mu     sync.Mutex
	events []core.DomainEvent
}

func (s *streamFakeService) push(ev core.DomainEvent) {
	s.mu.Lock()
	if ev.Seq == 0 {
		ev.Seq = uint64(len(s.events) + 1)
	}
	s.events = append(s.events, ev)
	s.mu.Unlock()
	s.fakeService.notify()
}

func (s *streamFakeService) EventsSince(lastSeq uint64) ([]core.DomainEvent, uint64, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.events) == 0 {
		return nil, 0, lastSeq == 0
	}
	cur := s.events[len(s.events)-1].Seq
	if lastSeq == 0 {
		return nil, cur, true
	}
	if lastSeq == cur {
		return nil, cur, false
	}
	var out []core.DomainEvent
	for _, ev := range s.events {
		if ev.Seq > lastSeq {
			out = append(out, ev)
		}
	}
	return out, cur, false
}

func TestServerSSEEvents(t *testing.T) {
	svc := &streamFakeService{
		fakeService: newTestService(),
		events: []core.DomainEvent{
			{Seq: 1, Type: core.SSEEventSpecHealthUpdated},
		},
	}
	srv, err := New(svc, Options{Program: "dlbits", Version: "0.1.0", Addr: "127.0.0.1:7654"})
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	httpSrv := httptest.NewServer(srv.Handler())
	defer httpSrv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, httpSrv.URL+core.APIPrefix+"/"+core.RouteEvents, nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("connect SSE: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if got := resp.Header.Get(core.HeaderContentType); got != core.MediaTypeEventStream {
		t.Fatalf("Content-Type = %q, want %s", got, core.MediaTypeEventStream)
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
	if event != core.SSEEventSnapshot {
		t.Fatalf("first event = %q, want %s", event, core.SSEEventSnapshot)
	}
	var initial core.APISnapshotResponse
	if err := json.Unmarshal([]byte(data), &initial); err != nil {
		t.Fatalf("unmarshal initial snapshot: %v", err)
	}
	if len(initial.Downloads) != 2 || initial.Downloads[0].LogTail[0] != "line 1" {
		t.Fatalf("unexpected initial snapshot: %+v", initial.Downloads)
	}

	svc.push(core.DomainEvent{
		Type:  core.SSEEventSpecJobLog,
		JobID: "aria2:abc",
		Payload: core.LogEventPayload{
			ID:    "aria2:abc",
			Lines: []string{"line 2"},
		},
	})

	event, data = readEvent()
	if event != core.SSEEventSpecJobLog {
		t.Fatalf("log event emitted %q, want %s", event, core.SSEEventSpecJobLog)
	}
	var ev core.DomainEvent
	if err := json.Unmarshal([]byte(data), &ev); err != nil {
		t.Fatalf("unmarshal domain event: %v", err)
	}
	if ev.JobID != "aria2:abc" || ev.Type != core.SSEEventSpecJobLog {
		t.Fatalf("unexpected domain event: %+v", ev)
	}

	svc.push(core.DomainEvent{
		Type:  core.SSEEventSpecStatsUpdated,
		JobID: "",
	})
	event, _ = readEvent()
	if event != core.SSEEventSpecStatsUpdated {
		t.Fatalf("stats event emitted %q, want %s", event, core.SSEEventSpecStatsUpdated)
	}
	cancel()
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

	resp, err := http.Get(httpSrv.URL + core.APIPrefix + "/" + core.RouteEvents)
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

func TestServerSSELastEventIDReplay(t *testing.T) {
	base := newTestService()
	base.closedSubscribe = true
	svc := &streamFakeService{
		fakeService: base,
		events: []core.DomainEvent{
			{Seq: 1, Type: core.SSEEventSpecJobAdded, JobID: "j1"},
			{Seq: 2, Type: core.SSEEventSpecJobUpdated, JobID: "j1"},
		},
	}
	srv, err := New(svc, Options{Program: "dlbits", Version: "0.1.0", Addr: "127.0.0.1:7654"})
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	httpSrv := httptest.NewServer(srv.Handler())
	defer httpSrv.Close()

	req, err := http.NewRequest(http.MethodGet, httpSrv.URL+core.APIPrefix+"/"+core.RouteEvents, nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Last-Event-ID", "1")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("connect SSE: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read SSE: %v", err)
	}
	body := string(data)
	if !strings.Contains(body, "id: 2\nevent: job.updated") {
		t.Fatalf("expected replayed delta event id 2, got %q", body)
	}
}
