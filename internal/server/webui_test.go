package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWebUIServed(t *testing.T) {
	srv, err := New(newTestService(), Options{Addr: "127.0.0.1:0", Token: "secret"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	handler := srv.Handler()

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Host = "127.0.0.1:7654"
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET / status=%d want 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "DlBits") {
		t.Fatalf("GET / missing DlBits content")
	}

	assets := []string{
		"/app.js",
		"/api.js",
		"/state.js",
		"/render.js",
		"/inspector.js",
		"/modals.js",
		"/tokens.css",
		"/layout.css",
		"/sidebar.css",
		"/table.css",
		"/inspector.css",
		"/modals.css",
	}
	for _, asset := range assets {
		reqAsset := httptest.NewRequest(http.MethodGet, asset, nil)
		reqAsset.Host = "127.0.0.1:7654"
		recAsset := httptest.NewRecorder()
		handler.ServeHTTP(recAsset, reqAsset)
		if recAsset.Code != http.StatusOK {
			t.Fatalf("GET %s status=%d want 200", asset, recAsset.Code)
		}
	}

	reqMissing := httptest.NewRequest(http.MethodGet, "/nonexistent", nil)
	reqMissing.Host = "127.0.0.1:7654"
	recMissing := httptest.NewRecorder()
	handler.ServeHTTP(recMissing, reqMissing)
	if recMissing.Code != http.StatusUnauthorized {
		t.Fatalf("GET /nonexistent without token status=%d want 401", recMissing.Code)
	}

	reqMissingAuth := httptest.NewRequest(http.MethodGet, "/nonexistent", nil)
	reqMissingAuth.Host = "127.0.0.1:7654"
	reqMissingAuth.Header.Set("Authorization", "Bearer secret")
	recMissingAuth := httptest.NewRecorder()
	handler.ServeHTTP(recMissingAuth, reqMissingAuth)
	if recMissingAuth.Code != http.StatusNotFound {
		t.Fatalf("GET /nonexistent with token status=%d want 404", recMissingAuth.Code)
	}

	reqDotfile := httptest.NewRequest(http.MethodGet, "/.hidden", nil)
	reqDotfile.Host = "127.0.0.1:7654"
	reqDotfile.Header.Set("Authorization", "Bearer secret")
	recDotfile := httptest.NewRecorder()
	handler.ServeHTTP(recDotfile, reqDotfile)
	if recDotfile.Code != http.StatusNotFound {
		t.Fatalf("GET /.hidden with token status=%d want 404", recDotfile.Code)
	}
}

func TestBrowserManifestValid(t *testing.T) {
	manifestPath := filepath.Join("..", "..", "browser", "manifest.json")
	raw, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatalf("read manifest: %v", err)
	}
	var manifest struct {
		ManifestVersion int      `json:"manifest_version"`
		Name            string   `json:"name"`
		Permissions     []string `json:"permissions"`
		Background      struct {
			ServiceWorker string `json:"service_worker"`
		} `json:"background"`
	}
	if err := json.Unmarshal(raw, &manifest); err != nil {
		t.Fatalf("parse manifest: %v", err)
	}
	if manifest.ManifestVersion != 3 {
		t.Fatalf("manifest_version = %d, want 3", manifest.ManifestVersion)
	}
	if strings.TrimSpace(manifest.Name) == "" {
		t.Fatalf("manifest name must not be empty")
	}
	hasPerm := make(map[string]bool, len(manifest.Permissions))
	for _, p := range manifest.Permissions {
		hasPerm[p] = true
	}
	for _, req := range []string{"contextMenus", "nativeMessaging"} {
		if !hasPerm[req] {
			t.Fatalf("manifest missing required permission %q", req)
		}
	}
	if strings.TrimSpace(manifest.Background.ServiceWorker) == "" {
		t.Fatalf("manifest missing background.service_worker")
	}
	swPath := filepath.Join("..", "..", "browser", manifest.Background.ServiceWorker)
	if _, err := os.Stat(swPath); err != nil {
		t.Fatalf("service worker %q missing: %v", swPath, err)
	}
}
