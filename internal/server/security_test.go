package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestUnauthenticatedRejectsNonLoopbackHost(t *testing.T) {
	srv, err := New(newTestService(), Options{Addr: "127.0.0.1:0"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	handler := srv.routes()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	req.Host = "evil.example:7654"
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-loopback Host, got %d (%s)", rec.Code, rec.Body.String())
	}

	okReq := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	okReq.Host = "127.0.0.1:7654"
	okRec := httptest.NewRecorder()
	handler.ServeHTTP(okRec, okReq)
	if okRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for loopback Host, got %d (%s)", okRec.Code, okRec.Body.String())
	}
}

func TestProbeDirectEndpoint(t *testing.T) {
	srv, err := New(newTestService(), Options{Addr: "127.0.0.1:0"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	body, _ := json.Marshal(probeRequest{URL: "https://example.com/file.bin"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/probe-direct", bytes.NewReader(body))
	req.Host = "127.0.0.1:7654"
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for probe-direct, got %d (%s)", rec.Code, rec.Body.String())
	}

	emptyBody, _ := json.Marshal(probeRequest{URL: "   "})
	emptyReq := httptest.NewRequest(http.MethodPost, "/api/v1/probe-direct", bytes.NewReader(emptyBody))
	emptyReq.Host = "127.0.0.1:7654"
	emptyReq.Header.Set("Content-Type", "application/json")
	emptyRec := httptest.NewRecorder()
	srv.routes().ServeHTTP(emptyRec, emptyReq)
	if emptyRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for empty url, got %d", emptyRec.Code)
	}
}

func TestLoopbackCSRFAndContentTypeProtection(t *testing.T) {
	srv, err := New(newTestService(), Options{Addr: "127.0.0.1:0"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	handler := srv.routes()

	textReq := httptest.NewRequest(http.MethodPost, "/api/v1/clear", bytes.NewBufferString(`{"scope":"all"}`))
	textReq.Host = "127.0.0.1:7654"
	textReq.Header.Set("Content-Type", "text/plain")
	textRec := httptest.NewRecorder()
	handler.ServeHTTP(textRec, textReq)
	if textRec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("expected 415 for text/plain POST, got %d (%s)", textRec.Code, textRec.Body.String())
	}

	originReq := httptest.NewRequest(http.MethodPost, "/api/v1/clear", bytes.NewBufferString(`{"scope":"all"}`))
	originReq.Host = "127.0.0.1:7654"
	originReq.Header.Set("Content-Type", "application/json")
	originReq.Header.Set("Origin", "https://evil.example")
	originRec := httptest.NewRecorder()
	handler.ServeHTTP(originRec, originReq)
	if originRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for cross-origin Origin, got %d (%s)", originRec.Code, originRec.Body.String())
	}

	fetchSiteReq := httptest.NewRequest(http.MethodPost, "/api/v1/clear", bytes.NewBufferString(`{"scope":"all"}`))
	fetchSiteReq.Host = "127.0.0.1:7654"
	fetchSiteReq.Header.Set("Content-Type", "application/json")
	fetchSiteReq.Header.Set("Sec-Fetch-Site", "cross-site")
	fetchSiteRec := httptest.NewRecorder()
	handler.ServeHTTP(fetchSiteRec, fetchSiteReq)
	if fetchSiteRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for cross-site Sec-Fetch-Site, got %d (%s)", fetchSiteRec.Code, fetchSiteRec.Body.String())
	}
}

func TestUpdateConfigDoesNotForwardSecretOnURLChange(t *testing.T) {
	svc := newTestService()
	svc.snapshot.Config.ExternalRPCURL = "http://127.0.0.1:6800/jsonrpc"
	svc.snapshot.Config.ExternalRPCSecret = "old-secret"
	srv, err := New(svc, Options{Addr: "127.0.0.1:0"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	next := svc.snapshot.Config
	next.ExternalRPCURL = "http://192.168.1.50:6800/jsonrpc"
	next.ExternalRPCSecret = ""
	body, _ := json.Marshal(next)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/config", bytes.NewReader(body))
	req.Host = "127.0.0.1:7654"
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 updating config, got %d (%s)", rec.Code, rec.Body.String())
	}
	if svc.updatedCfg.ExternalRPCSecret != "" {
		t.Fatalf("expected secret cleared when RPC URL changed, got %q", svc.updatedCfg.ExternalRPCSecret)
	}
}

func TestNonLoopbackRejectsLocalTorrentProbe(t *testing.T) {
	srv, err := New(newTestService(), Options{Addr: "0.0.0.0:7654", Token: "secret-token"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	body, _ := json.Marshal(probeRequest{URL: "/etc/secret.torrent"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/probe-direct", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer secret-token")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-loopback local torrent probe, got %d (%s)", rec.Code, rec.Body.String())
	}
}
