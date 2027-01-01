package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestProbeDirectSuccessWithContentDisposition(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodHead {
			t.Errorf("expected HEAD request, got %s", r.Method)
		}
		w.Header().Set("Content-Disposition", `attachment; filename="report.pdf"`)
		w.Header().Set("Content-Length", "4096")
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	m := &Manager{}
	meta, err := m.ProbeDirect(context.Background(), srv.URL+"/download?id=1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if meta.FileName != "report.pdf" {
		t.Fatalf("expected filename report.pdf, got %q", meta.FileName)
	}
	if meta.Size != 4096 {
		t.Fatalf("expected size 4096, got %d", meta.Size)
	}
}

func TestProbeDirectFallbackFileName(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "1234")
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	m := &Manager{}
	meta, err := m.ProbeDirect(context.Background(), srv.URL+"/files/archive.tar.gz")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if meta.FileName != "archive.tar.gz" {
		t.Fatalf("expected filename archive.tar.gz, got %q", meta.FileName)
	}
	if meta.Size != 1234 {
		t.Fatalf("expected size 1234, got %d", meta.Size)
	}
}

func TestProbeDirectHTTPErrorStatuses(t *testing.T) {
	for _, code := range []int{http.StatusNotFound, http.StatusMethodNotAllowed, http.StatusInternalServerError} {
		t.Run(strconv.Itoa(code), func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Length", "999")
				w.WriteHeader(code)
			}))
			defer srv.Close()

			m := &Manager{}
			meta, err := m.ProbeDirect(context.Background(), srv.URL+"/missing.bin")
			if err == nil {
				t.Fatalf("expected error for HTTP %d, got nil", code)
			}
			if !strings.Contains(err.Error(), strconv.Itoa(code)) {
				t.Fatalf("expected error to mention status %d, got %q", code, err.Error())
			}
			if meta.FileName != "" || meta.Size != 0 {
				t.Fatalf("expected empty metadata on error, got %+v", meta)
			}
		})
	}
}

func TestProbeDirectRangeFallbackWhenHeadRejectedOrMissingLength(t *testing.T) {
	srv405 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		if r.Header.Get("Range") != "bytes=0-0" {
			t.Errorf("expected Range bytes=0-0, got %q", r.Header.Get("Range"))
		}
		w.Header().Set("Content-Disposition", `attachment; filename="range.iso"`)
		w.Header().Set("Content-Range", "bytes 0-0/12345")
		w.WriteHeader(http.StatusPartialContent)
		_, _ = w.Write([]byte("x"))
	}))
	defer srv405.Close()

	m := &Manager{}
	meta, err := m.ProbeDirect(context.Background(), srv405.URL+"/dl")
	if err != nil {
		t.Fatalf("405 fallback failed: %v", err)
	}
	if meta.Size != 12345 || meta.FileName != "range.iso" {
		t.Fatalf("unexpected 405 fallback meta: %+v", meta)
	}

	srvNoLen := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead {
			w.Header().Set("Content-Length", "0")
			w.WriteHeader(http.StatusOK)
			return
		}
		w.Header().Set("Content-Range", "bytes 0-0/54321")
		w.WriteHeader(http.StatusPartialContent)
		_, _ = w.Write([]byte("y"))
	}))
	defer srvNoLen.Close()

	meta, err = m.ProbeDirect(context.Background(), srvNoLen.URL+"/big.bin")
	if err != nil {
		t.Fatalf("missing length fallback failed: %v", err)
	}
	if meta.Size != 54321 {
		t.Fatalf("expected fallback size 54321, got %d", meta.Size)
	}
}

func TestProbeDirectLocalTorrentReturnsPayloadSize(t *testing.T) {
	dir := t.TempDir()
	torrentPath := filepath.Join(dir, "sample.torrent")
	raw := []byte("d4:infod6:lengthi1048576e4:name10:ubuntu.iso12:piece lengthi16384e6:pieces20:12345678901234567890ee")
	if err := os.WriteFile(torrentPath, raw, 0o600); err != nil {
		t.Fatalf("write torrent: %v", err)
	}

	m := &Manager{}
	meta, err := m.ProbeDirect(context.Background(), torrentPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if meta.FileName != "ubuntu.iso" {
		t.Fatalf("expected name ubuntu.iso, got %q", meta.FileName)
	}
	if meta.Size != 1048576 {
		t.Fatalf("expected payload size 1048576, got %d", meta.Size)
	}
}
