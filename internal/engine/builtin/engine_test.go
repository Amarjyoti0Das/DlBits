package builtin

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
	"github.com/Amarjyoti0Das/DlBits/internal/engine"
)

func TestSegmentedHTTPDownloadAndPartStaging(t *testing.T) {
	payload := bytes.Repeat([]byte("0123456789abcdef"), (3<<20)/16)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Accept-Ranges", "bytes")
		w.Header().Set("ETag", `"v1"`)
		if r.Method == http.MethodHead {
			w.Header().Set("Content-Length", strconv.Itoa(len(payload)))
			w.WriteHeader(http.StatusOK)
			return
		}
		rng := r.Header.Get("Range")
		if strings.HasPrefix(rng, "bytes=") {
			parts := strings.Split(strings.TrimPrefix(rng, "bytes="), "-")
			start, _ := strconv.Atoi(parts[0])
			end := len(payload) - 1
			if len(parts) > 1 && parts[1] != "" {
				end, _ = strconv.Atoi(parts[1])
			}
			w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, len(payload)))
			w.Header().Set("Content-Length", strconv.Itoa(end-start+1))
			w.WriteHeader(http.StatusPartialContent)
			_, _ = w.Write(payload[start : end+1])
			return
		}
		w.Header().Set("Content-Length", strconv.Itoa(len(payload)))
		_, _ = w.Write(payload)
	}))
	defer srv.Close()

	dir := t.TempDir()
	eng := NewEngine()
	cfg := core.DefaultConfig(dir)
	cfg.Aria2.Split = 4
	cfg.Aria2.MaxConnPerServer = 4
	if err := eng.Start(context.Background(), cfg); err != nil {
		t.Fatal(err)
	}
	defer eng.Shutdown(context.Background())

	job := core.Job{
		ID: "job-seg-1",
		Spec: core.JobSpec{
			Source:     srv.URL + "/data.bin",
			SourceKind: core.SourceHTTP,
			Engine:     core.EngineBuiltin,
			Dir:        dir,
			OutputName: "data.bin",
		},
	}
	limiter := engine.NewBandwidthLimiter(0)
	if _, err := eng.Submit(context.Background(), job, limiter); err != nil {
		t.Fatal(err)
	}

	deadline := time.After(10 * time.Second)
	for {
		select {
		case ev := <-eng.Events():
			if ev.Status == core.StatusFailed {
				t.Fatalf("download failed: %s", ev.Error)
			}
			if ev.Status == core.StatusCompleted {
				got, err := os.ReadFile(filepath.Join(dir, "data.bin"))
				if err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(got, payload) {
					t.Fatalf("payload mismatch: got %d bytes, want %d", len(got), len(payload))
				}
				if _, err := os.Stat(filepath.Join(dir, "data.bin.part")); !os.IsNotExist(err) {
					t.Fatal("expected .part staging file removed after rename")
				}
				return
			}
		case <-deadline:
			t.Fatal("timed out waiting for segmented download")
		}
	}
}
