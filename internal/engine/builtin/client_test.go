package builtin

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Amarjyoti0Dev/DlBits/internal/core"
)

func TestClientDownloadsHTTPFile(t *testing.T) {
	payload := []byte("hello dlbits standalone engine")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream")
		_, _ = w.Write(payload)
	}))
	defer srv.Close()

	dir := t.TempDir()
	client := NewClient()
	defer client.Shutdown()

	gid, err := client.AddURI(context.Background(), srv.URL+"/sample.bin", map[string]string{
		"dir": dir,
		"out": "sample.bin",
	})
	if err != nil {
		t.Fatalf("AddURI failed: %v", err)
	}

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		stopped, err := client.TellStopped(context.Background(), 0, 10)
		if err != nil {
			t.Fatalf("TellStopped failed: %v", err)
		}
		for _, dl := range stopped {
			if dl.ExternalID == gid {
				if dl.Status != core.StatusCompleted {
					t.Fatalf("status = %s, want %s (err=%s)", dl.Status, core.StatusCompleted, dl.ErrorMessage)
				}
				if dl.Progress != 100 {
					t.Fatalf("progress = %v, want 100", dl.Progress)
				}
				got, readErr := os.ReadFile(filepath.Join(dir, "sample.bin"))
				if readErr != nil {
					t.Fatalf("read downloaded file: %v", readErr)
				}
				if string(got) != string(payload) {
					t.Fatalf("content = %q, want %q", got, payload)
				}
				return
			}
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatal("timed out waiting for built-in HTTP download to complete")
}

func TestClientRejectsUnsupportedSchemesAndTorrents(t *testing.T) {
	client := NewClient()
	defer client.Shutdown()

	if _, err := client.AddURI(context.Background(), "magnet:?xt=urn:btih:abc", nil); err == nil {
		t.Fatal("expected error for magnet URI")
	}
	if _, err := client.AddURI(context.Background(), "https://example.com/file.torrent", nil); err == nil {
		t.Fatal("expected error for remote .torrent URL")
	}
	if _, err := client.AddTorrent(context.Background(), "/tmp/a.torrent", nil); err == nil {
		t.Fatal("expected error for AddTorrent")
	}
	if _, err := client.AddMetalink(context.Background(), "/tmp/a.metalink", nil); err == nil {
		t.Fatal("expected error for AddMetalink")
	}
}

func TestParseContentRangeTotal(t *testing.T) {
	if got, ok := parseContentRangeTotal("bytes */42"); !ok || got != 42 {
		t.Fatalf("got (%d, %v), want (42, true)", got, ok)
	}
	if got, ok := parseContentRangeTotal("bytes 0-9/10"); !ok || got != 10 {
		t.Fatalf("got (%d, %v), want (10, true)", got, ok)
	}
	for _, raw := range []string{"", "bytes */*", "items */42", "bytes */bad"} {
		if _, ok := parseContentRangeTotal(raw); ok {
			t.Fatalf("expected invalid Content-Range for %q", raw)
		}
	}
}

func TestOpenUniqueDestFileAutoRenames(t *testing.T) {
	dir := t.TempDir()
	orig := filepath.Join(dir, "file.bin")
	if err := os.WriteFile(orig, []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	f, got, err := openUniqueDestFile(orig, os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatalf("openUniqueDestFile failed: %v", err)
	}
	_ = f.Close()
	want := filepath.Join(dir, "file.1.bin")
	if got != want {
		t.Fatalf("openUniqueDestFile = %q, want %q", got, want)
	}
}

func TestClientRange416VerifiesTotal(t *testing.T) {
	cases := []struct {
		name         string
		contentRange string
		wantStatus   core.Status
	}{
		{name: "matching total completes", contentRange: "bytes */5", wantStatus: core.StatusCompleted},
		{name: "mismatching total fails", contentRange: "bytes */9", wantStatus: core.StatusFailed},
		{name: "missing total fails", contentRange: "bytes */*", wantStatus: core.StatusFailed},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Range", tc.contentRange)
				w.WriteHeader(http.StatusRequestedRangeNotSatisfiable)
			}))
			defer srv.Close()

			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "part.bin"), []byte("12345"), 0o644); err != nil {
				t.Fatal(err)
			}

			client := NewClient()
			defer client.Shutdown()
			gid, err := newGID()
			if err != nil {
				t.Fatal(err)
			}
			destPath := filepath.Join(dir, "part.bin")
			client.mu.Lock()
			client.jobs[gid] = &jobEntry{
				dl: core.Download{
					ID:             core.Aria2IDPrefix + gid,
					ExternalID:     gid,
					Source:         srv.URL + "/part.bin",
					SourceKind:     core.SourceHTTP,
					Engine:         core.EngineAria2,
					Title:          "part.bin",
					Dir:            dir,
					Files:          []string{destPath},
					Status:         core.StatusQueued,
					CompletedBytes: 5,
				},
				destPath: destPath,
				started:  true,
			}
			client.scheduleLocked()
			client.mu.Unlock()

			deadline := time.Now().Add(5 * time.Second)
			for time.Now().Before(deadline) {
				stopped, err := client.TellStopped(context.Background(), 0, 10)
				if err != nil {
					t.Fatal(err)
				}
				for _, dl := range stopped {
					if dl.ExternalID == gid {
						if dl.Status != tc.wantStatus {
							t.Fatalf("status = %s, want %s (err=%s)", dl.Status, tc.wantStatus, dl.ErrorMessage)
						}
						return
					}
				}
				time.Sleep(20 * time.Millisecond)
			}
			t.Fatal("timed out waiting for 416 handling")
		})
	}
}

func TestClientListByStatusOrdersByOrderField(t *testing.T) {
	client := NewClient()
	defer client.Shutdown()
	client.jobs["b"] = &jobEntry{dl: core.Download{ID: "b", Status: core.StatusQueued}, order: 20}
	client.jobs["a"] = &jobEntry{dl: core.Download{ID: "a", Status: core.StatusQueued}, order: 10}
	client.jobs["c"] = &jobEntry{dl: core.Download{ID: "c", Status: core.StatusQueued}, order: 5}

	if _, err := client.ChangePosition(context.Background(), "b", 0, "POS_SET"); err != nil {
		t.Fatal(err)
	}
	got := client.listByStatus(core.StatusQueued)
	if len(got) != 3 || got[0].ID != "b" || got[1].ID != "c" || got[2].ID != "a" {
		t.Fatalf("unexpected order: %+v", got)
	}
}

func TestClientDoesNotResumeUnrelatedPreExistingFile(t *testing.T) {
	gotRange := ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotRange = r.Header.Get("Range")
		_, _ = w.Write([]byte("new-content"))
	}))
	defer srv.Close()

	dir := t.TempDir()
	orig := filepath.Join(dir, "data.bin")
	if err := os.WriteFile(orig, []byte("old-file"), 0o644); err != nil {
		t.Fatal(err)
	}

	client := NewClient()
	defer client.Shutdown()
	gid, err := client.AddURI(context.Background(), srv.URL+"/data.bin", map[string]string{
		"dir": dir,
		"out": "data.bin",
	})
	if err != nil {
		t.Fatalf("AddURI failed: %v", err)
	}

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		stopped, err := client.TellStopped(context.Background(), 0, 10)
		if err != nil {
			t.Fatal(err)
		}
		for _, dl := range stopped {
			if dl.ExternalID == gid {
				if gotRange != "" {
					t.Fatalf("unexpected Range header %q for fresh job", gotRange)
				}
				if dl.Status != core.StatusCompleted || dl.Progress != 100 {
					t.Fatalf("status=%s progress=%v, want completed/100", dl.Status, dl.Progress)
				}
				oldData, err := os.ReadFile(orig)
				if err != nil || string(oldData) != "old-file" {
					t.Fatalf("pre-existing file modified: %q err=%v", oldData, err)
				}
				return
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("timed out waiting for download")
}

func TestClientChangePositionValidationAndEnd(t *testing.T) {
	client := NewClient()
	defer client.Shutdown()

	if _, err := client.ChangePosition(context.Background(), "missing", 0, "INVALID"); err == nil {
		t.Fatal("expected error for invalid position mode")
	}
	if _, err := client.ChangePosition(context.Background(), "missing", 0, core.PositionEnd); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
