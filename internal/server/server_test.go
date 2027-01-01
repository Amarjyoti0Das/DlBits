package server

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func TestIsLoopbackHost(t *testing.T) {
	for _, host := range []string{"127.0.0.1", "::1", "[::1]", "localhost", "LOCALHOST.", "::ffff:127.0.0.1"} {
		if !core.IsLoopbackHost(host) {
			t.Errorf("core.IsLoopbackHost(%q) = false, want true", host)
		}
	}
	for _, host := range []string{"", "0.0.0.0", "::", "192.168.1.2", "example.com", "10.0.0.1"} {
		if core.IsLoopbackHost(host) {
			t.Errorf("core.IsLoopbackHost(%q) = true, want false", host)
		}
	}
}

func TestServerAuth(t *testing.T) {
	if _, err := New(newTestService(), Options{Addr: "0.0.0.0:7654"}); err == nil {
		t.Fatal("expected error for non-loopback bind without token")
	}
	if _, err := New(newTestService(), Options{Addr: "127.0.0.1:7654", Token: "bad\x07token"}); err == nil {
		t.Fatal("expected error for token with control character")
	}

	srv, err := New(newTestService(), Options{
		Program: "dlbits",
		Version: "1.2.3",
		Addr:    "127.0.0.1:7654",
		Token:   "s3cr3t",
	})
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	if !srv.AuthRequired() {
		t.Fatal("AuthRequired = false, want true")
	}
	httpSrv := httptest.NewServer(srv.Handler())
	defer httpSrv.Close()
	client := httpSrv.Client()

	for _, path := range []string{core.APIPrefix + "/" + core.RouteHealth, core.APIPrefix + "/" + core.RouteSnapshot, core.APIPrefix + "/" + core.RouteEvents} {
		status, _ := doJSON(t, client, http.MethodGet, httpSrv.URL+path, "", nil)
		if status != http.StatusUnauthorized {
			t.Errorf("GET %s without token = %d, want 401", path, status)
		}
		status, _ = doJSON(t, client, http.MethodGet, httpSrv.URL+path, "wrong", nil)
		if status != http.StatusUnauthorized {
			t.Errorf("GET %s with wrong token = %d, want 401", path, status)
		}
	}

	status, data := doJSON(t, client, http.MethodGet, httpSrv.URL+core.APIPrefix+"/"+core.RouteHealth, "s3cr3t", nil)
	if status != http.StatusOK {
		t.Fatalf("health status = %d, want 200 (%s)", status, data)
	}
	var health core.APIHealthResponse
	if err := json.Unmarshal(data, &health); err != nil {
		t.Fatalf("unmarshal health: %v", err)
	}
	if health.Version != "1.2.3" || !health.AuthRequired || health.APIVersion != APIVersion {
		t.Fatalf("unexpected health: %+v", health)
	}
}

func TestServerRunAndShutdown(t *testing.T) {
	svc := newTestService()
	var out syncBuffer
	srv, err := New(svc, Options{Program: "dlbits", Version: "0.1.0", Addr: "127.0.0.1:0", Stdout: &out})
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.Run(ctx)
	}()

	var addr string
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		line := strings.TrimSpace(out.String())
		if line != "" {
			parts := strings.Fields(line)
			if len(parts) >= 4 && strings.HasPrefix(parts[3], "http://") {
				addr = parts[3]
				break
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	if addr == "" {
		cancel()
		<-errCh
		t.Fatalf("server did not print bind address: %q", out.String())
	}

	resp, err := http.Get(strings.TrimSuffix(addr, core.APIPrefix) + core.APIPrefix + "/" + core.RouteHealth)
	if err != nil {
		cancel()
		<-errCh
		t.Fatalf("GET health: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		cancel()
		<-errCh
		t.Fatalf("GET health status = %d, want 200", resp.StatusCode)
	}

	streamCtx, streamCancel := context.WithCancel(context.Background())
	defer streamCancel()
	streamReq, err := http.NewRequestWithContext(streamCtx, http.MethodGet, strings.TrimSuffix(addr, core.APIPrefix)+core.APIPrefix+"/"+core.RouteEvents, nil)
	if err != nil {
		cancel()
		<-errCh
		t.Fatalf("new SSE request: %v", err)
	}
	streamResp, err := http.DefaultClient.Do(streamReq)
	if err != nil {
		cancel()
		<-errCh
		t.Fatalf("GET events: %v", err)
	}
	streamDone := make(chan struct{})
	go func() {
		_, _ = io.Copy(io.Discard, streamResp.Body)
		_ = streamResp.Body.Close()
		close(streamDone)
	}()
	buf := make([]byte, 1)
	if _, err := io.ReadFull(streamResp.Body, buf); err != nil {
		cancel()
		<-errCh
		t.Fatalf("read first SSE byte: %v", err)
	}

	cancel()
	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("Run returned error on shutdown: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Run did not shut down promptly with an active SSE client")
	}
	select {
	case <-streamDone:
	case <-time.After(3 * time.Second):
		t.Fatal("SSE stream did not close on shutdown")
	}
}

func TestServerManagedShutdownAndIdleTimeout(t *testing.T) {
	t.Run("shutdown endpoint disabled by default", func(t *testing.T) {
		srv, err := New(newTestService(), Options{Addr: "127.0.0.1:7654"})
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		httpSrv := httptest.NewServer(srv.Handler())
		defer httpSrv.Close()
		status, _ := doJSON(t, httpSrv.Client(), http.MethodPost, httpSrv.URL+core.APIPrefix+"/"+core.RouteShutdown, "", nil)
		if status != http.StatusNotFound {
			t.Fatalf("POST /api/v1/shutdown = %d, want 404", status)
		}
	})

	t.Run("shutdown endpoint requires auth and stops server", func(t *testing.T) {
		var out syncBuffer
		srv, err := New(newTestService(), Options{
			Addr:          "127.0.0.1:0",
			Token:         "secret",
			AllowShutdown: true,
			Stdout:        &out,
		})
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		errCh := make(chan error, 1)
		go func() {
			errCh <- srv.Run(context.Background())
		}()
		deadline := time.Now().Add(5 * time.Second)
		var baseURL string
		for time.Now().Before(deadline) {
			parts := strings.Fields(strings.TrimSpace(out.String()))
			if len(parts) >= 4 && strings.HasPrefix(parts[3], "http://") {
				baseURL = parts[3]
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
		if baseURL == "" {
			t.Fatal("server did not start")
		}
		req, _ := http.NewRequest(http.MethodPost, baseURL+"/shutdown", nil)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("unauth shutdown: %v", err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("unauth shutdown = %d, want 401", resp.StatusCode)
		}

		req, _ = http.NewRequest(http.MethodPost, baseURL+"/shutdown", nil)
		req.Header.Set(core.HeaderAuthorization, core.AuthSchemeBearer+" secret")
		resp, err = http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("auth shutdown: %v", err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("auth shutdown = %d, want 200", resp.StatusCode)
		}
		select {
		case err := <-errCh:
			if err != nil {
				t.Fatalf("Run error: %v", err)
			}
		case <-time.After(3 * time.Second):
			t.Fatal("server did not exit after /api/v1/shutdown")
		}
	})

	t.Run("idle timeout exits when no SSE clients or active jobs", func(t *testing.T) {
		srv, err := New(newTestService(), Options{
			Addr:        "127.0.0.1:0",
			IdleTimeout: 120 * time.Millisecond,
		})
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		errCh := make(chan error, 1)
		go func() {
			errCh <- srv.Run(context.Background())
		}()
		select {
		case err := <-errCh:
			if err != nil {
				t.Fatalf("Run error: %v", err)
			}
		case <-time.After(3 * time.Second):
			t.Fatal("server did not auto-exit after idle timeout")
		}
	})
}
