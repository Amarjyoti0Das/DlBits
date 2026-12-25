package builtin

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func TestParseContentRangeStart(t *testing.T) {
	cases := []struct {
		header string
		start  int64
		total  int64
		ok     bool
	}{
		{"bytes 100-199/500", 100, 500, true},
		{"bytes 0-9/*", 0, 0, true},
		{"bytes */500", 0, 0, false},
		{"items 0-9/10", 0, 0, false},
		{"bytes 10-5/100", 0, 0, false},
		{"bytes 0-10/10", 0, 0, false},
		{"", 0, 0, false},
	}
	for _, tc := range cases {
		start, total, ok := parseContentRangeStart(tc.header)
		if ok != tc.ok || (ok && (start != tc.start || total != tc.total)) {
			t.Errorf("parseContentRangeStart(%q) = (%d, %d, %v), want (%d, %d, %v)", tc.header, start, total, ok, tc.start, tc.total, tc.ok)
		}
	}
}

func TestAddURIRejectsEmptyHost(t *testing.T) {
	c := NewClient()
	defer c.Shutdown()
	if _, err := c.AddURI(context.Background(), "http:///foo", nil); err == nil {
		t.Fatal("expected error for URL without host")
	}
}

func TestRunAttemptRangeNotSatisfiable(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, "done.bin")
	if err := os.WriteFile(dest, []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}

	matchingSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Range", "bytes */5")
		w.WriteHeader(http.StatusRequestedRangeNotSatisfiable)
	}))
	defer matchingSrv.Close()

	c := NewClient()
	defer c.Shutdown()
	entry := &jobEntry{
		destPath: dest,
		started:  true,
		dl: core.Download{
			Source:         matchingSrv.URL,
			Dir:            dir,
			Status:         core.StatusActive,
			CompletedBytes: 5,
		},
	}
	done, retryable, _, err := c.runAttempt(context.Background(), entry)
	if !done || retryable || err != nil {
		t.Fatalf("matching 416 = (%v, %v, %v), want (true, false, nil)", done, retryable, err)
	}
	if entry.dl.Status != core.StatusCompleted || entry.dl.Progress != 100 || entry.dl.TotalBytes != 5 {
		t.Fatalf("unexpected completed download state: %+v", entry.dl)
	}

	mismatchSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Range", "bytes */10")
		w.WriteHeader(http.StatusRequestedRangeNotSatisfiable)
	}))
	defer mismatchSrv.Close()

	entry2 := &jobEntry{
		destPath: dest,
		started:  true,
		dl: core.Download{
			Source:         mismatchSrv.URL,
			Dir:            dir,
			Status:         core.StatusActive,
			CompletedBytes: 5,
		},
	}
	done, retryable, _, err = c.runAttempt(context.Background(), entry2)
	if done || retryable || err == nil {
		t.Fatalf("mismatched 416 = (%v, %v, %v), want (false, false, error)", done, retryable, err)
	}
}

func TestNegotiateTransferResponseRejectsBadPartialContent(t *testing.T) {
	resp := &http.Response{
		StatusCode: http.StatusPartialContent,
		Header:     http.Header{"Content-Range": []string{"bytes 0-4/10"}},
	}
	if _, _, _, _, err := negotiateTransferResponse(resp, 5); err == nil {
		t.Fatal("expected error for mismatched Content-Range start offset")
	}

	invalidResp := &http.Response{
		StatusCode: http.StatusPartialContent,
		Header:     http.Header{"Content-Range": []string{"invalid"}},
	}
	if _, _, _, _, err := negotiateTransferResponse(invalidResp, 5); err == nil {
		t.Fatal("expected error for invalid Content-Range header")
	}
}

func TestCopyAndTrackProgressUnexpectedEOF(t *testing.T) {
	dir := t.TempDir()
	f, err := os.Create(filepath.Join(dir, "partial.bin"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	c := NewClient()
	defer c.Shutdown()
	entry := &jobEntry{
		dl: core.Download{Status: core.StatusActive},
	}
	downloaded, retryable, err := c.copyAndTrackProgress(context.Background(), entry, bytes.NewReader([]byte("abc")), f, 0, 10)
	if downloaded != 3 || !retryable || !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("got (%d, %v, %v), want (3, true, ErrUnexpectedEOF)", downloaded, retryable, err)
	}
}

func TestThrottleRespectsContextCancel(t *testing.T) {
	c := NewClient()
	defer c.Shutdown()
	c.mu.Lock()
	c.rateLimitBPS = 10
	c.limiterNext = time.Now().Add(5 * time.Second)
	c.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	err := c.throttle(ctx, 10)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected context.DeadlineExceeded, got %v", err)
	}
}

func TestParseRetryAfter(t *testing.T) {
	now := time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		header string
		want   time.Duration
	}{
		{"", 0},
		{"0", 0},
		{"-5", 0},
		{"3", 3 * time.Second},
		{"999", maxRetryBackoff},
		{now.Add(4 * time.Second).Format(http.TimeFormat), 4 * time.Second},
		{now.Add(2 * time.Minute).Format(http.TimeFormat), maxRetryBackoff},
		{now.Add(-5 * time.Second).Format(http.TimeFormat), 0},
		{"invalid", 0},
	}
	for _, tc := range cases {
		if got := parseRetryAfter(tc.header, now); got != tc.want {
			t.Errorf("parseRetryAfter(%q) = %v, want %v", tc.header, got, tc.want)
		}
	}
}

func TestRunAttemptSendsIfRangeOnResume(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, "file.bin")
	var gotRanges []string
	var gotIfRanges []string
	step := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotRanges = append(gotRanges, r.Header.Get("Range"))
		gotIfRanges = append(gotIfRanges, r.Header.Get("If-Range"))
		step++
		if step == 1 {
			w.Header().Set("ETag", `"v1"`)
			w.Header().Set("Last-Modified", "Wed, 21 Oct 2015 07:28:00 GMT")
			w.Header().Set("Content-Length", "10")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("hello"))
			return
		}
		w.Header().Set("Content-Range", "bytes 5-9/10")
		w.WriteHeader(http.StatusPartialContent)
		_, _ = w.Write([]byte("world"))
	}))
	defer srv.Close()

	c := NewClient()
	defer c.Shutdown()
	entry := &jobEntry{
		destPath:    dest,
		explicitOut: true,
		dl: core.Download{
			Source: srv.URL,
			Dir:    dir,
			Status: core.StatusActive,
		},
	}

	done, retryable, _, err := c.runAttempt(context.Background(), entry)
	if done || !retryable || err == nil {
		t.Fatalf("first attempt = (%v, %v, %v), want (false, true, err)", done, retryable, err)
	}
	if entry.etag != `"v1"` {
		t.Fatalf("expected captured ETag, got %q", entry.etag)
	}

	done, retryable, _, err = c.runAttempt(context.Background(), entry)
	if !done || retryable || err != nil {
		t.Fatalf("second attempt = (%v, %v, %v), want (true, false, nil)", done, retryable, err)
	}
	if len(gotIfRanges) != 2 || gotIfRanges[0] != "" || gotIfRanges[1] != `"v1"` {
		t.Fatalf("unexpected If-Range headers: %v", gotIfRanges)
	}
	if gotRanges[1] != "bytes=5-" {
		t.Fatalf("unexpected Range header: %q", gotRanges[1])
	}
	data, err := os.ReadFile(dest)
	if err != nil || string(data) != "helloworld" {
		t.Fatalf("unexpected file contents: %q, err=%v", string(data), err)
	}
}

func TestChangeGlobalOptionResetsLimiterNext(t *testing.T) {
	c := NewClient()
	defer c.Shutdown()
	c.mu.Lock()
	c.rateLimitBPS = 10
	c.limiterNext = time.Now().Add(time.Minute)
	c.mu.Unlock()

	if err := c.ChangeGlobalOption(context.Background(), map[string]string{"max-overall-download-limit": "1M"}); err != nil {
		t.Fatal(err)
	}
	c.mu.Lock()
	next := c.limiterNext
	c.mu.Unlock()
	if !next.IsZero() {
		t.Fatalf("expected limiterNext to reset on rate limit change, got %v", next)
	}
}
