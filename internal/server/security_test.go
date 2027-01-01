package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

type panicRefreshService struct {
	*fakeService
}

func (p *panicRefreshService) RefreshHealth() {
	panic("boom")
}

func TestUnauthenticatedRejectsNonLoopbackHost(t *testing.T) {
	srv, err := New(newTestService(), Options{Addr: "127.0.0.1:0"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	handler := srv.routes()

	req := httptest.NewRequest(http.MethodGet, core.APIPrefix+"/"+core.RouteHealth, nil)
	req.Host = "evil.example:7654"
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-loopback Host, got %d (%s)", rec.Code, rec.Body.String())
	}

	okReq := httptest.NewRequest(http.MethodGet, core.APIPrefix+"/"+core.RouteHealth, nil)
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
	body, _ := json.Marshal(core.APIProbeRequest{URL: "https://example.com/file.bin"})
	req := httptest.NewRequest(http.MethodPost, core.APIPrefix+"/"+core.RouteProbeDirect, bytes.NewReader(body))
	req.Host = "127.0.0.1:7654"
	req.Header.Set(core.HeaderContentType, core.MediaTypeJSON)
	rec := httptest.NewRecorder()
	srv.routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for probe-direct, got %d (%s)", rec.Code, rec.Body.String())
	}

	emptyBody, _ := json.Marshal(core.APIProbeRequest{URL: "   "})
	emptyReq := httptest.NewRequest(http.MethodPost, core.APIPrefix+"/"+core.RouteProbeDirect, bytes.NewReader(emptyBody))
	emptyReq.Host = "127.0.0.1:7654"
	emptyReq.Header.Set(core.HeaderContentType, core.MediaTypeJSON)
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

	textReq := httptest.NewRequest(http.MethodPost, core.APIPrefix+"/"+core.RouteClear, bytes.NewBufferString(`{"scope":"all"}`))
	textReq.Host = "127.0.0.1:7654"
	textReq.Header.Set(core.HeaderContentType, "text/plain")
	textRec := httptest.NewRecorder()
	handler.ServeHTTP(textRec, textReq)
	if textRec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("expected 415 for text/plain POST, got %d (%s)", textRec.Code, textRec.Body.String())
	}

	originReq := httptest.NewRequest(http.MethodPost, core.APIPrefix+"/"+core.RouteClear, bytes.NewBufferString(`{"scope":"all"}`))
	originReq.Host = "127.0.0.1:7654"
	originReq.Header.Set(core.HeaderContentType, core.MediaTypeJSON)
	originReq.Header.Set("Origin", "https://evil.example")
	originRec := httptest.NewRecorder()
	handler.ServeHTTP(originRec, originReq)
	if originRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for cross-origin Origin, got %d (%s)", originRec.Code, originRec.Body.String())
	}

	fetchSiteReq := httptest.NewRequest(http.MethodPost, core.APIPrefix+"/"+core.RouteClear, bytes.NewBufferString(`{"scope":"all"}`))
	fetchSiteReq.Host = "127.0.0.1:7654"
	fetchSiteReq.Header.Set(core.HeaderContentType, core.MediaTypeJSON)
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
	req := httptest.NewRequest(http.MethodPut, core.APIPrefix+"/"+core.RouteConfig, bytes.NewReader(body))
	req.Host = "127.0.0.1:7654"
	req.Header.Set(core.HeaderContentType, core.MediaTypeJSON)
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
	body, _ := json.Marshal(core.APIProbeRequest{URL: "/etc/secret.torrent"})
	req := httptest.NewRequest(http.MethodPost, core.APIPrefix+"/"+core.RouteProbeDirect, bytes.NewReader(body))
	req.Header.Set(core.HeaderAuthorization, core.AuthSchemeBearer+" secret-token")
	req.Header.Set(core.HeaderContentType, core.MediaTypeJSON)
	rec := httptest.NewRecorder()
	srv.routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-loopback local torrent probe, got %d (%s)", rec.Code, rec.Body.String())
	}
}

func TestHandlerPanicRecoveryReturns500(t *testing.T) {
	srv, err := New(&panicRefreshService{fakeService: newTestService()}, Options{Addr: "127.0.0.1:0"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, core.APIPrefix+"/"+core.RouteHealthRefresh, nil)
	req.Host = "127.0.0.1:7654"
	rec := httptest.NewRecorder()
	srv.routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 on handler panic, got %d (%s)", rec.Code, rec.Body.String())
	}
	var got struct {
		Error string `json:"error"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode error response: %v", err)
	}
	if got.Error != "internal server error" {
		t.Fatalf("expected internal server error message, got %q", got.Error)
	}
}

func TestSecurityHeadersAndCrossPortOriginRejected(t *testing.T) {
	srv, err := New(newTestService(), Options{Addr: "127.0.0.1:0"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	handler := srv.routes()

	req := httptest.NewRequest(http.MethodGet, core.APIPrefix+"/"+core.RouteHealth, nil)
	req.Host = "127.0.0.1:7654"
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if got := rec.Header().Get("Referrer-Policy"); got != "no-referrer" {
		t.Errorf("Referrer-Policy = %q, want no-referrer", got)
	}
	if got := rec.Header().Get("X-Frame-Options"); got != "DENY" {
		t.Errorf("X-Frame-Options = %q, want DENY", got)
	}
	if got := rec.Header().Get("Content-Security-Policy"); got == "" {
		t.Error("expected Content-Security-Policy header to be set")
	}

	crossPort := httptest.NewRequest(http.MethodPost, core.APIPrefix+"/"+core.RouteClear, bytes.NewBufferString(`{"scope":"all"}`))
	crossPort.Host = "127.0.0.1:7654"
	crossPort.Header.Set(core.HeaderContentType, core.MediaTypeJSON)
	crossPort.Header.Set("Origin", "http://127.0.0.1:9999")
	crossPortRec := httptest.NewRecorder()
	handler.ServeHTTP(crossPortRec, crossPort)
	if crossPortRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for cross-port loopback Origin, got %d", crossPortRec.Code)
	}

	sameOrigin := httptest.NewRequest(http.MethodPost, core.APIPrefix+"/"+core.RouteClear, bytes.NewBufferString(`{"scope":"all"}`))
	sameOrigin.Host = "127.0.0.1:7654"
	sameOrigin.Header.Set(core.HeaderContentType, core.MediaTypeJSON)
	sameOrigin.Header.Set("Origin", "http://127.0.0.1:7654")
	sameOriginRec := httptest.NewRecorder()
	handler.ServeHTTP(sameOriginRec, sameOrigin)
	if sameOriginRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for same-origin loopback Origin, got %d", sameOriginRec.Code)
	}
}

type powerFakeService struct {
	*fakeService
	rules []core.RoutingRule
	hooks []core.HookConfig
}

func (p *powerFakeService) Rules() []core.RoutingRule                   { return p.rules }
func (p *powerFakeService) SetRules(rules []core.RoutingRule) error     { p.rules = rules; return nil }
func (p *powerFakeService) Schedules() []core.BandwidthSchedule         { return nil }
func (p *powerFakeService) SetSchedules([]core.BandwidthSchedule) error { return nil }
func (p *powerFakeService) Hooks() []core.HookConfig                    { return p.hooks }
func (p *powerFakeService) SetHooks(hooks []core.HookConfig) error      { p.hooks = hooks; return nil }
func (p *powerFakeService) SetJobSpeedLimit(string, int64) error        { return nil }
func (p *powerFakeService) ProbePlaylist(context.Context, string) (core.PlaylistProbeResult, error) {
	return core.PlaylistProbeResult{}, nil
}

func TestShellHookGatingAndNonLoopbackRestrictions(t *testing.T) {
	baseDir := t.TempDir()
	outsideDir := t.TempDir()
	svc := &powerFakeService{fakeService: newTestService()}
	svc.snapshot.Config.DownloadDir = baseDir

	shellHooksBody, _ := json.Marshal([]core.HookConfig{
		{ID: "h1", Event: core.HookOnCompleted, Enabled: true, Command: "echo hi"},
	})

	srvDefault, err := New(svc, Options{Addr: "127.0.0.1:0"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	req := httptest.NewRequest(http.MethodPut, core.APIPrefix+"/"+core.RouteHooks, bytes.NewReader(shellHooksBody))
	req.Host = "127.0.0.1:7654"
	req.Header.Set(core.HeaderContentType, core.MediaTypeJSON)
	rec := httptest.NewRecorder()
	srvDefault.routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 without AllowShellHooks, got %d (%s)", rec.Code, rec.Body.String())
	}

	srvAllow, err := New(svc, Options{Addr: "127.0.0.1:0", AllowShellHooks: true})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	req = httptest.NewRequest(http.MethodPut, core.APIPrefix+"/"+core.RouteHooks, bytes.NewReader(shellHooksBody))
	req.Host = "127.0.0.1:7654"
	req.Header.Set(core.HeaderContentType, core.MediaTypeJSON)
	rec = httptest.NewRecorder()
	srvAllow.routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 with AllowShellHooks on loopback, got %d (%s)", rec.Code, rec.Body.String())
	}

	srvRemote, err := New(svc, Options{Addr: "0.0.0.0:7654", Token: "secret-tok", AllowShellHooks: true})
	if err != nil {
		t.Fatalf("New remote: %v", err)
	}
	handler := srvRemote.routes()

	req = httptest.NewRequest(http.MethodPut, core.APIPrefix+"/"+core.RouteHooks, bytes.NewReader(shellHooksBody))
	req.Header.Set(core.HeaderAuthorization, "Bearer secret-tok")
	req.Header.Set(core.HeaderContentType, core.MediaTypeJSON)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for command hooks on non-loopback, got %d (%s)", rec.Code, rec.Body.String())
	}

	badCfg := svc.snapshot.Config
	badCfg.DownloadDir = outsideDir
	badCfgBody, _ := json.Marshal(badCfg)
	req = httptest.NewRequest(http.MethodPut, core.APIPrefix+"/"+core.RouteConfig, bytes.NewReader(badCfgBody))
	req.Header.Set(core.HeaderAuthorization, "Bearer secret-tok")
	req.Header.Set(core.HeaderContentType, core.MediaTypeJSON)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for DownloadDir change on non-loopback, got %d (%s)", rec.Code, rec.Body.String())
	}

	badCookiesCfg := svc.snapshot.Config
	badCookiesCfg.YtDlpCookiesFile = filepath.Join(outsideDir, "cookies.txt")
	badCookiesBody, _ := json.Marshal(badCookiesCfg)
	req = httptest.NewRequest(http.MethodPut, core.APIPrefix+"/"+core.RouteConfig, bytes.NewReader(badCookiesBody))
	req.Header.Set(core.HeaderAuthorization, "Bearer secret-tok")
	req.Header.Set(core.HeaderContentType, core.MediaTypeJSON)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for YtDlpCookiesFile change on non-loopback, got %d (%s)", rec.Code, rec.Body.String())
	}

	badRulesBody, _ := json.Marshal([]core.RoutingRule{
		{ID: "r1", Name: "escape", Enabled: true, Dir: outsideDir},
	})
	req = httptest.NewRequest(http.MethodPut, core.APIPrefix+"/"+core.RouteRules, bytes.NewReader(badRulesBody))
	req.Header.Set(core.HeaderAuthorization, "Bearer secret-tok")
	req.Header.Set(core.HeaderContentType, core.MediaTypeJSON)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for escaping rule dir on non-loopback, got %d (%s)", rec.Code, rec.Body.String())
	}

	okRulesBody, _ := json.Marshal([]core.RoutingRule{
		{ID: "r1", Name: "ok", Enabled: true, Dir: filepath.Join(baseDir, "sub")},
	})
	req = httptest.NewRequest(http.MethodPut, core.APIPrefix+"/"+core.RouteRules, bytes.NewReader(okRulesBody))
	req.Header.Set(core.HeaderAuthorization, "Bearer secret-tok")
	req.Header.Set(core.HeaderContentType, core.MediaTypeJSON)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for confined rule dir on non-loopback, got %d (%s)", rec.Code, rec.Body.String())
	}
}
