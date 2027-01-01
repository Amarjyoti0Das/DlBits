package ytdlp

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func TestProbeCacheStoreWriteTempAndExpiry(t *testing.T) {
	c := newProbeCache()
	now := time.Now()
	payload := []byte(`{"title":"Demo","formats":[{"format_id":"18"}]}`)
	rawURL := "https://youtube.com/watch?v=cache1"

	c.store(rawURL, payload, now)
	payload[0] = 'X'

	path, cleanup, ok := c.writeTempFile(" "+rawURL+" ", now.Add(time.Minute))
	if !ok {
		t.Fatal("expected cached entry to be found")
	}
	got, err := os.ReadFile(path)
	if err != nil {
		cleanup()
		t.Fatalf("read temp info json: %v", err)
	}
	if string(got) != `{"title":"Demo","formats":[{"format_id":"18"}]}` {
		cleanup()
		t.Fatalf("unexpected temp info json content: %q", string(got))
	}
	cleanup()
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("expected temp file to be removed after cleanup, stat err=%v", err)
	}

	if _, _, ok := c.writeTempFile(rawURL, now.Add(probeCacheTTL+time.Second)); ok {
		t.Fatal("expected expired entry not to be returned")
	}
}

func TestProbeCacheEvictsOldest(t *testing.T) {
	c := newProbeCache()
	now := time.Now()
	for i := 0; i <= probeCacheMaxEntries; i++ {
		u := fmt.Sprintf("https://youtube.com/watch?v=item%d", i)
		c.store(u, []byte(`{"id":"ok"}`), now.Add(time.Duration(i)*time.Second))
	}

	first := "https://youtube.com/watch?v=item0"
	if _, _, ok := c.writeTempFile(first, now.Add(time.Minute)); ok {
		t.Fatalf("expected oldest entry %s to be evicted", first)
	}

	last := fmt.Sprintf("https://youtube.com/watch?v=item%d", probeCacheMaxEntries)
	_, cleanup, ok := c.writeTempFile(last, now.Add(time.Minute))
	if !ok {
		t.Fatalf("expected newest entry %s to remain cached", last)
	}
	cleanup()
}

func TestProbeCacheGetReturnsCopyAndExpires(t *testing.T) {
	c := newProbeCache()
	now := time.Now()
	rawURL := "https://youtube.com/watch?v=get1"
	payload := []byte(`{"title":"Fast"}`)
	c.store(rawURL, payload, now)

	got, ok := c.get(" "+rawURL+" ", now.Add(time.Minute))
	if !ok {
		t.Fatal("expected cache hit")
	}
	if string(got) != `{"title":"Fast"}` {
		t.Fatalf("got %q, want %q", string(got), `{"title":"Fast"}`)
	}
	got[0] = 'X'

	got2, ok := c.get(rawURL, now.Add(2*time.Minute))
	if !ok || string(got2) != `{"title":"Fast"}` {
		t.Fatalf("expected cache entry to remain unmutated, got (%q, %v)", string(got2), ok)
	}

	if _, ok := c.get(rawURL, now.Add(probeCacheTTL+time.Second)); ok {
		t.Fatal("expected expired entry to miss")
	}
}

func TestProbeCacheKeyIsolatesContext(t *testing.T) {
	url := "https://youtube.com/watch?v=auth1"
	kBase := probeCacheKey(url, "", "", "")
	kCookie := probeCacheKey(url, "/tmp/cookies.txt", "", "")
	kProxy := probeCacheKey(url, "", "http://127.0.0.1:8080", "")
	kUA := probeCacheKey(url, "", "", "CustomAgent/1.0")
	if kBase == kCookie || kBase == kProxy || kBase == kUA || kCookie == kProxy || kCookie == kUA || kProxy == kUA {
		t.Fatalf("expected distinct cache keys for differing probe contexts")
	}
	if kAgain := probeCacheKey(" "+url+" ", " /tmp/cookies.txt ", "", ""); kAgain != kCookie {
		t.Fatalf("expected trimmed inputs to produce identical cache key")
	}
}

func TestAppendProbeOptionsUsesFastTimeoutsAndRetries(t *testing.T) {
	args, err := appendProbeOptions([]string{"--dump-single-json"}, "", "", "")
	if err != nil {
		t.Fatalf("appendProbeOptions failed: %v", err)
	}
	for _, want := range []string{
		"--retries=" + probeYtDlpRetries,
		"--fragment-retries=" + probeYtDlpFragmentRetries,
		"--extractor-retries=" + probeYtDlpExtractorRetries,
		"--socket-timeout=" + probeYtDlpSocketTimeout,
		"--retry-sleep=" + probeYtDlpRetrySleep,
	} {
		if !slices.Contains(args, want) {
			t.Fatalf("expected %s in probe args %v", want, args)
		}
	}
}

func TestIsTransientProbeError(t *testing.T) {
	if isTransientProbeError(nil) {
		t.Fatal("expected nil error not to be transient")
	}
	if isTransientProbeError(context.Canceled) {
		t.Fatal("expected context.Canceled not to be transient")
	}
	for _, err := range []error{
		context.DeadlineExceeded,
		errors.New("ERROR: Unable to download webpage: timed out"),
		errors.New("HTTP Error 503: Service Unavailable"),
		errors.New("HTTP Error 429: Too Many Requests"),
		errors.New("connection reset by peer"),
		errors.New("TLS handshake timeout"),
	} {
		if !isTransientProbeError(err) {
			t.Fatalf("expected %q to be transient", err)
		}
	}
	for _, err := range []error{
		errors.New("ERROR: Video unavailable"),
		errors.New("ERROR: Private video"),
		errors.New("ERROR: Unsupported URL"),
	} {
		if isTransientProbeError(err) {
			t.Fatalf("expected %q not to be transient", err)
		}
	}
}

func TestProbeRetriesOnceOnTransientFailure(t *testing.T) {
	dir := t.TempDir()
	countFile := filepath.Join(dir, "count")
	fakeYtDlp := writeFakeScript(t, dir, "yt-dlp", `#!/bin/sh
c=0
if [ -f "`+countFile+`" ]; then
  c=$(cat "`+countFile+`")
fi
c=$((c + 1))
printf '%s' "$c" > "`+countFile+`"
if [ "$c" -eq 1 ]; then
  printf 'ERROR: Unable to download webpage: timed out\n' >&2
  exit 1
fi
printf '{"title":"Recovered","webpage_url":"https://example.com/v/retry","formats":[{"format_id":"18","ext":"mp4","width":640,"height":360,"vcodec":"avc1","acodec":"mp4a"}]}\n'
`)

	r := NewRunner(fakeYtDlp, "", "")
	res, err := r.Probe(context.Background(), "https://example.com/v/retry", core.Config{})
	if err != nil {
		t.Fatalf("Probe returned error: %v", err)
	}
	if res.Title != "Recovered" {
		t.Fatalf("got title %q, want %q", res.Title, "Recovered")
	}
	rawCount, err := os.ReadFile(countFile)
	if err != nil {
		t.Fatalf("read count file: %v", err)
	}
	if strings.TrimSpace(string(rawCount)) != "2" {
		t.Fatalf("expected 2 invocations, got %q", string(rawCount))
	}
	if _, ok := r.cachedProbeJSON("https://example.com/v/retry", "", "", ""); !ok {
		t.Fatal("expected retried probe result to be cached")
	}
}

func TestProbeDoesNotRetryPermanentFailure(t *testing.T) {
	dir := t.TempDir()
	countFile := filepath.Join(dir, "count")
	fakeYtDlp := writeFakeScript(t, dir, "yt-dlp", `#!/bin/sh
c=0
if [ -f "`+countFile+`" ]; then
  c=$(cat "`+countFile+`")
fi
c=$((c + 1))
printf '%s' "$c" > "`+countFile+`"
printf 'ERROR: Video unavailable\n' >&2
exit 1
`)

	r := NewRunner(fakeYtDlp, "", "")
	if _, err := r.Probe(context.Background(), "https://example.com/v/perm", core.Config{}); err == nil {
		t.Fatal("expected permanent probe failure to return error")
	}
	rawCount, err := os.ReadFile(countFile)
	if err != nil {
		t.Fatalf("read count file: %v", err)
	}
	if strings.TrimSpace(string(rawCount)) != "1" {
		t.Fatalf("expected 1 invocation for permanent error, got %q", string(rawCount))
	}
}
