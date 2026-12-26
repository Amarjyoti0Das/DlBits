package server

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/api/gen"
	"github.com/Amarjyoti0Das/DlBits/internal/app"
	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func newTestServer(t *testing.T) (*Server, *app.Actor, *httptest.Server) {
	t.Helper()
	cfg := core.DefaultConfig(t.TempDir())
	cfg.Server.CORSOrigins = []string{"chrome-extension://*"}
	actor := app.NewActor(app.Options{Config: cfg, DisableNotify: true})
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	if err := actor.Start(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = actor.Shutdown(context.Background()) })

	srv, err := New(actor, Options{Program: "dlbits", Version: "1.0.0", Token: "test-token"})
	if err != nil {
		t.Fatal(err)
	}
	srv.hub.Start()
	t.Cleanup(srv.hub.Stop)
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	return srv, actor, ts
}

func TestAuthCORSAndEndpoints(t *testing.T) {
	_, _, ts := newTestServer(t)

	res, err := http.Get(ts.URL + gen.RouteHealth)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", res.StatusCode)
	}

	req, _ := http.NewRequest(http.MethodOptions, ts.URL+gen.RouteCapture, nil)
	req.Header.Set("Origin", "chrome-extension://abcdef")
	res, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusNoContent || res.Header.Get("Access-Control-Allow-Origin") != "chrome-extension://abcdef" {
		t.Fatalf("unexpected CORS preflight: status=%d allow=%q", res.StatusCode, res.Header.Get("Access-Control-Allow-Origin"))
	}

	patchBody := bytes.NewBufferString(`{"max_concurrent_downloads":5}`)
	req, _ = http.NewRequest(http.MethodPatch, ts.URL+gen.RouteConfig, patchBody)
	req.Header.Set("Authorization", "Bearer test-token")
	req.Header.Set("Content-Type", "application/json")
	res, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 PATCH config, got %d", res.StatusCode)
	}

	classifyBody := bytes.NewBufferString(`{"input":"/tmp/urls.txt","engine":"auto"}`)
	req, _ = http.NewRequest(http.MethodPost, ts.URL+gen.RouteClassify, classifyBody)
	req.Header.Set("Authorization", "Bearer test-token")
	req.Header.Set("Content-Type", "application/json")
	res, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	var c core.Classification
	_ = json.NewDecoder(res.Body).Decode(&c)
	res.Body.Close()
	if !c.Valid || !c.IsBatchFile {
		t.Fatalf("expected batch_file classification, got %+v", c)
	}
}

func TestDeltaSSEInitialSnapshot(t *testing.T) {
	_, _, ts := newTestServer(t)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, ts.URL+gen.RouteEvents, nil)
	req.Header.Set("Authorization", "Bearer test-token")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()

	scanner := bufio.NewScanner(res.Body)
	foundSnapshot := false
	for scanner.Scan() {
		if strings.HasPrefix(scanner.Text(), "event: snapshot") {
			foundSnapshot = true
			break
		}
	}
	if !foundSnapshot {
		t.Fatal("expected initial snapshot SSE event")
	}
}
