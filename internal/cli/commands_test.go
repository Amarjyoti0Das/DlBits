package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func TestHeadlessCommandsAgainstServer(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == core.APIPrefix+"/"+core.RouteSnapshot:
			_ = json.NewEncoder(w).Encode(core.APISnapshotResponse{
				Downloads: []core.APIDownloadView{
					{Download: core.Download{ID: "job-1", Title: "file.iso", Status: core.StatusActive, Progress: 50}},
				},
			})
		case r.URL.Path == core.APIPrefix+"/"+core.RouteDownloads && r.Method == http.MethodPost:
			_ = json.NewEncoder(w).Encode(core.APIAddResponse{
				Downloads: []core.Download{{ID: "job-2", Title: "new.bin", Status: core.StatusQueued}},
			})
		case strings.HasPrefix(r.URL.Path, core.APIPrefix+"/"+core.RouteDownloads+"/job-1/"):
			_, _ = w.Write([]byte(`{"ok":true}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	var out, errBuf bytes.Buffer
	code := Run("dlbits", "1.0.0", []string{"list", "--server", srv.URL, "--json"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("list exit=%d stderr=%s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "job-1") {
		t.Fatalf("expected job-1 in list output, got %s", out.String())
	}

	out.Reset()
	errBuf.Reset()
	code = Run("dlbits", "1.0.0", []string{"add", "--server", srv.URL, "--json", "https://example.com/new.bin"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("add exit=%d stderr=%s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "job-2") {
		t.Fatalf("expected job-2 in add output, got %s", out.String())
	}

	out.Reset()
	errBuf.Reset()
	code = Run("dlbits", "1.0.0", []string{"pause", "--server", srv.URL, "--json", "job-1"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("pause exit=%d stderr=%s", code, errBuf.String())
	}
}

func TestAllowShellHooksRejectedInTUIMode(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := Run("dlbits", "1.0.0", []string{"--allow-shell-hooks"}, &out, &errBuf)
	if code != 2 {
		t.Fatalf("expected exit 2 for --allow-shell-hooks in TUI mode, got %d stderr=%s", code, errBuf.String())
	}
}
