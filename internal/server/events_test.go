package server

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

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
