package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func TestServerEndpoints(t *testing.T) {
	svc := newTestService()
	srv, err := New(svc, Options{Program: "dlbits", Version: "0.1.0", Addr: "127.0.0.1:7654"})
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	if srv.AuthRequired() {
		t.Fatal("AuthRequired = true, want false for loopback without token")
	}
	httpSrv := httptest.NewServer(srv.Handler())
	defer httpSrv.Close()
	client := httpSrv.Client()

	status, data := doJSON(t, client, http.MethodGet, httpSrv.URL+core.APIPrefix+"/"+core.RouteSnapshot, "", nil)
	if status != http.StatusOK {
		t.Fatalf("snapshot status = %d (%s)", status, data)
	}
	var snap core.APISnapshotResponse
	if err := json.Unmarshal(data, &snap); err != nil {
		t.Fatalf("unmarshal snapshot: %v", err)
	}
	if len(snap.Downloads) != 2 || !snap.Downloads[0].CanDeleteFiles || snap.Downloads[1].CanDeleteFiles {
		t.Fatalf("unexpected snapshot downloads: %+v", snap.Downloads)
	}
	if snap.Stats.ActiveCount != 1 || snap.Health.YtDlpMessage != "ok" {
		t.Fatalf("unexpected snapshot stats/health: %+v %+v", snap.Stats, snap.Health)
	}
	if !strings.Contains(string(data), `"download_speed"`) || !strings.Contains(string(data), `"aria2_available"`) {
		t.Fatalf("expected snake_case stats and health keys in %s", data)
	}

	status, data = doJSON(t, client, http.MethodGet, httpSrv.URL+core.APIPrefix+"/"+core.RouteConfig, "", nil)
	if status != http.StatusOK || !strings.Contains(string(data), `"download_dir":"/downloads"`) {
		t.Fatalf("get config = %d %s", status, data)
	}
	newCfg := core.DefaultConfig("/new/downloads")
	newCfg.MaxConcurrentDownloads = 5
	status, data = doJSON(t, client, http.MethodPut, httpSrv.URL+core.APIPrefix+"/"+core.RouteConfig, "", newCfg)
	if status != http.StatusOK || !strings.Contains(string(data), `"/new/downloads"`) {
		t.Fatalf("put config = %d %s", status, data)
	}
	if svc.updatedCfg.MaxConcurrentDownloads != 5 {
		t.Fatalf("UpdateConfig not called with new config: %+v", svc.updatedCfg)
	}

	svc.added = []core.Download{{ID: "aria2:new", Status: core.StatusQueued}}
	svc.addErr = errors.New("second URL failed")
	status, data = doJSON(t, client, http.MethodPost, httpSrv.URL+core.APIPrefix+"/"+core.RouteDownloads, "", map[string]any{
		"input":  "https://example.com/a.bin\nhttps://example.com/bad",
		"engine": "auto",
		"media":  map[string]any{"preset": "1080p"},
	})
	if status != http.StatusOK {
		t.Fatalf("add status = %d (%s)", status, data)
	}
	var added core.APIAddResponse
	if err := json.Unmarshal(data, &added); err != nil {
		t.Fatalf("unmarshal add: %v", err)
	}
	if len(added.Downloads) != 1 || added.Downloads[0].ID != "aria2:new" || added.Error != "second URL failed" {
		t.Fatalf("unexpected add response: %+v", added)
	}
	if svc.addInput == "" || svc.addEngine != core.EngineAuto {
		t.Fatalf("Add called with wrong request: input=%q engine=%q", svc.addInput, svc.addEngine)
	}

	status, data = doJSON(t, client, http.MethodPost, httpSrv.URL+core.APIPrefix+"/"+core.RouteProbe, "", map[string]string{"url": "https://example.com/watch"})
	if status != http.StatusOK || svc.probeURL != "https://example.com/watch" {
		t.Fatalf("probe = %d %s (url=%q)", status, data, svc.probeURL)
	}
	if !strings.Contains(string(data), `"webpage_url":"https://example.com/watch"`) {
		t.Fatalf("unexpected probe response: %s", data)
	}

	for _, action := range []string{core.ActionPause, core.ActionResume, core.ActionCancel, core.ActionRetry} {
		status, data = doJSON(t, client, http.MethodPost, httpSrv.URL+core.APIPrefix+"/"+core.RouteDownloads+"/aria2:abc/"+action, "", nil)
		if status != http.StatusOK {
			t.Fatalf("%s status = %d (%s)", action, status, data)
		}
	}
	actions := svc.recordedActions()
	if len(actions) != 4 || actions[0] != "pause:aria2:abc" || actions[3] != "retry:aria2:abc" {
		t.Fatalf("unexpected actions: %v", actions)
	}

	status, _ = doJSON(t, client, http.MethodPost, httpSrv.URL+core.APIPrefix+"/"+core.RouteDownloads+"/aria2:remote/"+core.ActionDelete, "", map[string]bool{"delete_files": true})
	if status != http.StatusForbidden {
		t.Fatalf("remote delete with files status = %d, want 403", status)
	}
	status, _ = doJSON(t, client, http.MethodPost, httpSrv.URL+core.APIPrefix+"/"+core.RouteDownloads+"/aria2:abc/"+core.ActionDelete, "", map[string]bool{"delete_files": true})
	if status != http.StatusOK {
		t.Fatalf("allowed delete status = %d, want 200", status)
	}

	status, data = doJSON(t, client, http.MethodPost, httpSrv.URL+core.APIPrefix+"/"+core.RouteClear, "", map[string]string{"scope": core.ClearScopeFailed})
	if status != http.StatusOK || !strings.Contains(string(data), `"cleared":1`) {
		t.Fatalf("clear = %d %s", status, data)
	}
	if len(svc.statuses) != 2 || svc.statuses[0] != core.StatusFailed || svc.statuses[1] != core.StatusCanceled {
		t.Fatalf("clear statuses = %v, want failed+canceled", svc.statuses)
	}
	status, data = doJSON(t, client, http.MethodPost, httpSrv.URL+core.APIPrefix+"/"+core.RouteRetryAll, "", nil)
	if status != http.StatusOK || !strings.Contains(string(data), `"retried":1`) {
		t.Fatalf("retry-all = %d %s", status, data)
	}
	status, _ = doJSON(t, client, http.MethodPost, httpSrv.URL+core.APIPrefix+"/"+core.RouteDownloads+"/aria2:abc/"+core.ActionPriority, "", map[string]int{"delta": -1})
	if status != http.StatusOK {
		t.Fatalf("priority status = %d, want 200", status)
	}
	last := svc.recordedActions()[len(svc.recordedActions())-1]
	if last != "priority:aria2:abc:-1" {
		t.Fatalf("priority action = %q", last)
	}

	for _, tc := range []struct {
		method string
		path   string
		body   any
		want   int
	}{
		{http.MethodGet, core.APIPrefix + "/" + core.RouteDownloads + "/aria2:abc/" + core.ActionPause, nil, http.StatusMethodNotAllowed},
		{http.MethodGet, "/unknown", nil, http.StatusNotFound},
		{http.MethodPost, core.APIPrefix + "/" + core.RouteDownloads + "/nope/" + core.ActionPause, nil, http.StatusNotFound},
		{http.MethodPost, core.APIPrefix + "/" + core.RouteDownloads, map[string]string{"unknown": "x"}, http.StatusBadRequest},
		{http.MethodPost, core.APIPrefix + "/" + core.RouteProbe, map[string]string{"url": "   "}, http.StatusBadRequest},
		{http.MethodPost, core.APIPrefix + "/" + core.RouteClear, map[string]string{"scope": "bogus"}, http.StatusBadRequest},
		{http.MethodPost, core.APIPrefix + "/" + core.RouteDownloads + "/aria2:abc/" + core.ActionPriority, map[string]int{"delta": 0}, http.StatusBadRequest},
		{http.MethodPost, core.APIPrefix + "/" + core.RouteDownloads + "/aria2:abc/" + core.ActionPause, nil, http.StatusOK},
	} {
		status, data := doJSON(t, client, tc.method, httpSrv.URL+tc.path, "", tc.body)
		if status != tc.want {
			t.Errorf("%s %s = %d, want %d (%s)", tc.method, tc.path, status, tc.want, data)
		}
	}
}

func TestThemesClassifyAndClearContract(t *testing.T) {
	srv, err := New(newTestService(), Options{Addr: "127.0.0.1:0"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	resp, err := http.Get(ts.URL + core.APIPrefix + "/" + core.RouteThemes)
	if err != nil {
		t.Fatalf("GET themes: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET themes status = %d, want 200", resp.StatusCode)
	}
	var themes core.ThemeRegistry
	if err := json.NewDecoder(resp.Body).Decode(&themes); err != nil {
		t.Fatalf("decode themes: %v", err)
	}
	if len(themes.Order) == 0 || themes.Order[0] != "auto" {
		t.Fatalf("unexpected themes payload: %+v", themes)
	}

	clsResp, err := http.Post(ts.URL+core.APIPrefix+"/"+core.RouteClassify, core.MediaTypeJSON, strings.NewReader(`{"input":"https://example.com/archive.zip","engine":"auto"}`))
	if err != nil {
		t.Fatalf("POST classify: %v", err)
	}
	defer clsResp.Body.Close()
	if clsResp.StatusCode != http.StatusOK {
		t.Fatalf("POST classify status = %d, want 200", clsResp.StatusCode)
	}
	var cls core.Classification
	if err := json.NewDecoder(clsResp.Body).Decode(&cls); err != nil {
		t.Fatalf("decode classify: %v", err)
	}
	if !cls.Valid || cls.Engine != core.EngineAria2 || cls.SuggestedName != "archive.zip" {
		t.Fatalf("unexpected classify response: %+v", cls)
	}

	clearResp, err := http.Post(ts.URL+core.APIPrefix+"/"+core.RouteClear, core.MediaTypeJSON, strings.NewReader(`{"scope":"finished"}`))
	if err != nil {
		t.Fatalf("POST clear: %v", err)
	}
	defer clearResp.Body.Close()
	if clearResp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected removed 'finished' alias to return 400, got %d", clearResp.StatusCode)
	}
}

func TestConfigMasksPreservesAndClearsExternalRPCSecret(t *testing.T) {
	svc := newTestService()
	svc.snapshot.Config.ExternalRPCSecret = "super-secret"
	srv, err := New(svc, Options{Addr: "127.0.0.1:0"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	ts := httptest.NewServer(srv.routes())
	defer ts.Close()

	resp, err := http.Get(ts.URL + core.APIPrefix + "/" + core.RouteConfig)
	if err != nil {
		t.Fatalf("GET config: %v", err)
	}
	defer resp.Body.Close()
	var got struct {
		ExternalRPCSecret    string `json:"external_rpc_secret"`
		ExternalRPCSecretSet bool   `json:"external_rpc_secret_set"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("decode GET config: %v", err)
	}
	if got.ExternalRPCSecret != "" || !got.ExternalRPCSecretSet {
		t.Fatalf("expected masked secret with set=true, got %+v", got)
	}

	req, err := http.NewRequest(http.MethodPut, ts.URL+core.APIPrefix+"/"+core.RouteConfig, strings.NewReader(`{"download_dir":"/tmp/dl"}`))
	if err != nil {
		t.Fatalf("NewRequest preserve: %v", err)
	}
	req.Header.Set(core.HeaderContentType, core.MediaTypeJSON)
	putResp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("PUT preserve: %v", err)
	}
	putResp.Body.Close()
	if svc.snapshot.Config.ExternalRPCSecret != "super-secret" {
		t.Fatalf("expected secret to be preserved when omitted, got %q", svc.snapshot.Config.ExternalRPCSecret)
	}

	clearReq, err := http.NewRequest(http.MethodPut, ts.URL+core.APIPrefix+"/"+core.RouteConfig, strings.NewReader(`{"download_dir":"/tmp/dl","clear_external_rpc_secret":true}`))
	if err != nil {
		t.Fatalf("NewRequest clear: %v", err)
	}
	clearReq.Header.Set(core.HeaderContentType, core.MediaTypeJSON)
	clearResp, err := http.DefaultClient.Do(clearReq)
	if err != nil {
		t.Fatalf("PUT clear: %v", err)
	}
	clearResp.Body.Close()
	if svc.snapshot.Config.ExternalRPCSecret != "" {
		t.Fatalf("expected secret to be cleared, got %q", svc.snapshot.Config.ExternalRPCSecret)
	}
}

func TestProbeDirectPropagatesError(t *testing.T) {
	svc := newTestService()
	svc.probeDirectErr = errors.New("probe failed with HTTP 404")
	srv, err := New(svc, Options{Addr: "127.0.0.1:0"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	ts := httptest.NewServer(srv.routes())
	defer ts.Close()

	resp, err := http.Post(ts.URL+core.APIPrefix+"/"+core.RouteProbeDirect, core.MediaTypeJSON, strings.NewReader(`{"url":"https://example.com/missing.bin"}`))
	if err != nil {
		t.Fatalf("POST probe-direct: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}
	var got struct {
		Error string `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("decode error response: %v", err)
	}
	if got.Error != "probe failed with HTTP 404" {
		t.Fatalf("expected structured error message, got %q", got.Error)
	}
}

func TestUpdateYtDlpEndpoint(t *testing.T) {
	svc := newTestService()
	srv, err := New(svc, Options{Addr: "127.0.0.1:0"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	ts := httptest.NewServer(srv.routes())
	defer ts.Close()

	resp, err := http.Post(ts.URL+core.APIPrefix+"/"+core.RouteYtdlpUpdate, core.MediaTypeJSON, strings.NewReader(`{}`))
	if err != nil {
		t.Fatalf("POST ytdlp/update: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	var got core.APIYtDlpUpdateResponse
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.Message == "" {
		t.Fatal("expected non-empty message")
	}
}
