package app

import (
	"context"
	"net/http"
	"net/http/httptest"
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
