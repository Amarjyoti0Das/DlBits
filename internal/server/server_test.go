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
)

func TestIsLoopbackHost(t *testing.T) {
	for _, host := range []string{"127.0.0.1", "::1", "localhost", "LOCALHOST.", "::ffff:127.0.0.1"} {
		if !IsLoopbackHost(host) {
			t.Errorf("IsLoopbackHost(%q) = false, want true", host)
		}
	}
	for _, host := range []string{"", "0.0.0.0", "::", "192.168.1.2", "example.com", "10.0.0.1"} {
		if IsLoopbackHost(host) {
			t.Errorf("IsLoopbackHost(%q) = true, want false", host)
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

	for _, path := range []string{"/api/v1/health", "/api/v1/snapshot", "/api/v1/events"} {
		status, _ := doJSON(t, client, http.MethodGet, httpSrv.URL+path, "", nil)
		if status != http.StatusUnauthorized {
			t.Errorf("GET %s without token = %d, want 401", path, status)
		}
		status, _ = doJSON(t, client, http.MethodGet, httpSrv.URL+path, "wrong", nil)
		if status != http.StatusUnauthorized {
			t.Errorf("GET %s with wrong token = %d, want 401", path, status)
		}
	}

	status, data := doJSON(t, client, http.MethodGet, httpSrv.URL+"/api/v1/health", "s3cr3t", nil)
	if status != http.StatusOK {
		t.Fatalf("health status = %d, want 200 (%s)", status, data)
	}
	var health healthResponse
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

	resp, err := http.Get(strings.TrimSuffix(addr, "/api/v1") + "/api/v1/health")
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
	streamReq, err := http.NewRequestWithContext(streamCtx, http.MethodGet, strings.TrimSuffix(addr, "/api/v1")+"/api/v1/events", nil)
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
