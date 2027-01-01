package aria2

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

type capturedRPC struct {
	JSONRPC string            `json:"jsonrpc"`
	ID      string            `json:"id"`
	Method  string            `json:"method"`
	Params  []json.RawMessage `json:"params"`
}

func TestClientRPCMethods(t *testing.T) {
	const secret = "my-secret"

	var (
		mu       sync.Mutex
		captured []capturedRPC
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if ct := r.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
			t.Errorf("expected application/json Content-Type, got %q", ct)
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read body: %v", err)
			http.Error(w, "read error", http.StatusInternalServerError)
			return
		}
		var req capturedRPC
		if err := json.Unmarshal(body, &req); err != nil {
			t.Errorf("unmarshal request: %v", err)
			http.Error(w, "bad json", http.StatusBadRequest)
			return
		}
		if req.JSONRPC != "2.0" {
			t.Errorf("expected jsonrpc 2.0, got %q", req.JSONRPC)
		}
		if len(req.Params) == 0 {
			t.Errorf("method %s missing token param", req.Method)
		} else {
			var tok string
			if err := json.Unmarshal(req.Params[0], &tok); err != nil || tok != "token:"+secret {
				t.Errorf("method %s expected token:%s, got %s", req.Method, secret, string(req.Params[0]))
			}
		}

		mu.Lock()
		captured = append(captured, req)
		mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		var resp any
		switch req.Method {
		case "aria2.getVersion":
			resp = map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": map[string]any{"version": "1.37.0"}}
		case "aria2.addUri":
			resp = map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": "gid-uri-1"}
		case "aria2.addTorrent":
			resp = map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": "gid-tor-1"}
		case "aria2.addMetalink":
			resp = map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": []string{"gid-ml-1"}}
		case "aria2.tellActive":
			resp = map[string]any{
				"jsonrpc": "2.0",
				"id":      req.ID,
				"result": []map[string]any{
					{
						"gid":             "bt1",
						"status":          "active",
						"totalLength":     "1000",
						"completedLength": "250",
						"downloadSpeed":   "150",
						"uploadSpeed":     "50",
						"connections":     "12",
						"numSeeders":      "4",
						"dir":             "/downloads",
						"infoHash":        "abcdef0123456789",
						"bittorrent": map[string]any{
							"info": map[string]any{
								"name": "Ubuntu \u2014 ISO",
							},
						},
						"files": []map[string]any{
							{"path": "/downloads/ubuntu.iso"},
						},
					},
				},
			}
		case "aria2.tellWaiting":
			resp = map[string]any{
				"jsonrpc": "2.0",
				"id":      req.ID,
				"result": []map[string]any{
					{
						"gid":             "http1",
						"status":          "waiting",
						"totalLength":     "2000",
						"completedLength": "500",
						"downloadSpeed":   "0",
						"uploadSpeed":     "0",
						"connections":     "0",
						"numSeeders":      "0",
						"dir":             "/downloads",
						"files": []map[string]any{
							{
								"path": "/downloads/archive.tar.gz",
								"uris": []map[string]any{
									{"uri": "https://example.com/archive.tar.gz", "status": "waiting"},
								},
							},
							{
								"path": "",
							},
						},
					},
				},
			}
		case "aria2.tellStopped":
			resp = map[string]any{
				"jsonrpc": "2.0",
				"id":      req.ID,
				"result": []map[string]any{
					{
						"gid":             "done1",
						"status":          "complete",
						"totalLength":     "500",
						"completedLength": "500",
						"dir":             "/downloads",
						"files": []map[string]any{
							{
								"path": "/downloads/done.bin",
								"uris": []map[string]any{
									{"uri": "https://example.com/done.bin"},
								},
							},
						},
					},
					{
						"gid":             "err1",
						"status":          "error",
						"totalLength":     "0",
						"completedLength": "0",
						"dir":             "/downloads",
						"errorMessage":    "\x1b[31mboom\x1b[0m \u2014 failed",
						"files":           []map[string]any{},
					},
				},
			}
		case "aria2.pause", "aria2.unpause", "aria2.forceRemove":
			resp = map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": "bt1"}
		case "aria2.removeDownloadResult", "aria2.changeGlobalOption", "aria2.saveSession", "aria2.shutdown", "aria2.forceShutdown":
			resp = map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": "OK"}
		case "aria2.changePosition":
			resp = map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": 2}
		case "aria2.getGlobalStat":
			resp = map[string]any{
				"jsonrpc": "2.0",
				"id":      req.ID,
				"result": map[string]any{
					"downloadSpeed": "1234",
					"uploadSpeed":   "567",
					"numActive":     "2",
					"numWaiting":    "3",
					"numStopped":    "4",
				},
			}
		default:
			http.Error(w, "unknown method", http.StatusBadRequest)
			return
		}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	client := NewClient(srv.URL, secret, nil)
	if client.Endpoint() != srv.URL {
		t.Fatalf("expected endpoint %q, got %q", srv.URL, client.Endpoint())
	}
	if client.httpClient == nil || client.httpClient.Timeout != 10*time.Second {
		t.Fatalf("expected default 10s timeout httpClient")
	}

	ctx := context.Background()

	ver, err := client.GetVersion(ctx)
	if err != nil || ver != "1.37.0" {
		t.Fatalf("GetVersion: ver=%q err=%v", ver, err)
	}

	gid, err := client.AddURI(ctx, "https://example.com/file.bin", map[string]string{"dir": "/tmp"})
	if err != nil || gid != "gid-uri-1" {
		t.Fatalf("AddURI: gid=%q err=%v", gid, err)
	}

	tmpDir := t.TempDir()
	torrentBytes := []byte("fake-torrent-content")
	torrentPath := filepath.Join(tmpDir, "sample.torrent")
	if err := os.WriteFile(torrentPath, torrentBytes, 0o600); err != nil {
		t.Fatalf("write torrent: %v", err)
	}
	gid, err = client.AddTorrent(ctx, torrentPath, map[string]string{"dir": "/tmp", "index-out": "1=a.txt\n2=sub/b.txt"})
	if err != nil || gid != "gid-tor-1" {
		t.Fatalf("AddTorrent: gid=%q err=%v", gid, err)
	}

	metalinkBytes := []byte("<metalink/>")
	metalinkPath := filepath.Join(tmpDir, "sample.metalink")
	if err := os.WriteFile(metalinkPath, metalinkBytes, 0o600); err != nil {
		t.Fatalf("write metalink: %v", err)
	}
	gid, err = client.AddMetalink(ctx, metalinkPath, map[string]string{"dir": "/tmp"})
	if err != nil || gid != "gid-ml-1" {
		t.Fatalf("AddMetalink: gid=%q err=%v", gid, err)
	}

	active, err := client.TellActive(ctx)
	if err != nil || len(active) != 1 {
		t.Fatalf("TellActive: len=%d err=%v", len(active), err)
	}
	bt := active[0]
	if bt.ID != "aria2:bt1" || bt.ExternalID != "bt1" || bt.Engine != core.EngineAria2 {
		t.Fatalf("unexpected bt identifiers: %+v", bt)
	}
	if bt.Status != core.StatusActive || bt.SourceKind != core.SourceMagnet {
		t.Fatalf("unexpected bt status/kind: %+v", bt)
	}
	if bt.Source != "magnet:?xt=urn:btih:abcdef0123456789" {
		t.Fatalf("unexpected bt source: %q", bt.Source)
	}
	if bt.Title != "Ubuntu - ISO" {
		t.Fatalf("expected sanitized bt title, got %q", bt.Title)
	}
	if bt.TotalBytes != 1000 || bt.CompletedBytes != 250 || bt.DownloadSpeed != 150 || bt.UploadSpeed != 50 {
		t.Fatalf("unexpected bt byte/speed fields: %+v", bt)
	}
	if bt.Connections != 12 || bt.Seeders != 4 || bt.Dir != "/downloads" {
		t.Fatalf("unexpected bt peer/dir fields: %+v", bt)
	}
	if math.Abs(bt.Progress-25.0) > 0.001 {
		t.Fatalf("expected bt progress 25, got %v", bt.Progress)
	}
	if bt.ETA != 5*time.Second {
		t.Fatalf("expected bt ETA 5s, got %v", bt.ETA)
	}
	if len(bt.Files) != 1 || bt.Files[0] != "/downloads/ubuntu.iso" {
		t.Fatalf("unexpected bt files: %v", bt.Files)
	}

	waiting, err := client.TellWaiting(ctx, 0, 50)
	if err != nil || len(waiting) != 1 {
		t.Fatalf("TellWaiting: len=%d err=%v", len(waiting), err)
	}
	hd := waiting[0]
	if hd.ID != "aria2:http1" || hd.Status != core.StatusQueued || hd.SourceKind != core.SourceHTTP {
		t.Fatalf("unexpected waiting download: %+v", hd)
	}
	if hd.Source != "https://example.com/archive.tar.gz" {
		t.Fatalf("unexpected waiting source: %q", hd.Source)
	}
	if hd.Title != "archive.tar.gz" {
		t.Fatalf("unexpected waiting title: %q", hd.Title)
	}
	if len(hd.Files) != 1 || hd.Files[0] != "/downloads/archive.tar.gz" {
		t.Fatalf("expected empty paths skipped, got %v", hd.Files)
	}

	stopped, err := client.TellStopped(ctx, 0, 100)
	if err != nil || len(stopped) != 2 {
		t.Fatalf("TellStopped: len=%d err=%v", len(stopped), err)
	}
	if stopped[0].Status != core.StatusCompleted || stopped[0].Progress != 100 {
		t.Fatalf("unexpected completed download: %+v", stopped[0])
	}
	if stopped[1].Status != core.StatusFailed || stopped[1].Title != "err1" {
		t.Fatalf("unexpected failed download: %+v", stopped[1])
	}
	if stopped[1].ErrorMessage != "boom - failed" {
		t.Fatalf("expected sanitized error message, got %q", stopped[1].ErrorMessage)
	}

	if err := client.Pause(ctx, "bt1"); err != nil {
		t.Fatalf("Pause: %v", err)
	}
	if err := client.Unpause(ctx, "bt1"); err != nil {
		t.Fatalf("Unpause: %v", err)
	}
	if err := client.ForceRemove(ctx, "bt1"); err != nil {
		t.Fatalf("ForceRemove: %v", err)
	}
	if err := client.RemoveDownloadResult(ctx, "bt1"); err != nil {
		t.Fatalf("RemoveDownloadResult: %v", err)
	}
	pos, err := client.ChangePosition(ctx, "bt1", 1, "POS_CUR")
	if err != nil || pos != 2 {
		t.Fatalf("ChangePosition POS_CUR: pos=%d err=%v", pos, err)
	}
	if _, err := client.ChangePosition(ctx, "bt1", 0, "POS_SET"); err != nil {
		t.Fatalf("ChangePosition POS_SET: %v", err)
	}
	if _, err := client.ChangePosition(ctx, "bt1", 0, "POS_END"); err != nil {
		t.Fatalf("ChangePosition POS_END: %v", err)
	}
	if _, err := client.ChangePosition(ctx, "bt1", 0, "INVALID"); err == nil {
		t.Fatalf("expected error for invalid ChangePosition how")
	}
	if err := client.ChangeGlobalOption(ctx, map[string]string{"max-concurrent-downloads": "5"}); err != nil {
		t.Fatalf("ChangeGlobalOption: %v", err)
	}
	stats, err := client.GetGlobalStat(ctx)
	if err != nil {
		t.Fatalf("GetGlobalStat: %v", err)
	}
	if stats.DownloadSpeed != 1234 || stats.UploadSpeed != 567 || stats.ActiveCount != 2 || stats.QueuedCount != 3 || stats.CompletedCount != 4 {
		t.Fatalf("unexpected stats: %+v", stats)
	}
	if err := client.SaveSession(ctx); err != nil {
		t.Fatalf("SaveSession: %v", err)
	}
	if err := client.ForceShutdown(ctx); err != nil {
		t.Fatalf("ForceShutdown: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	for _, req := range captured {
		switch req.Method {
		case "aria2.addUri":
			if len(req.Params) != 3 {
				t.Fatalf("addUri expected 3 params (token, uris, opts), got %d", len(req.Params))
			}
			var uris []string
			if err := json.Unmarshal(req.Params[1], &uris); err != nil || len(uris) != 1 || uris[0] != "https://example.com/file.bin" {
				t.Fatalf("addUri unexpected uris: %s", string(req.Params[1]))
			}
		case "aria2.addTorrent":
			if len(req.Params) != 4 {
				t.Fatalf("addTorrent expected 4 params (token, b64, uris, opts), got %d", len(req.Params))
			}
			var b64 string
			if err := json.Unmarshal(req.Params[1], &b64); err != nil || b64 != base64.StdEncoding.EncodeToString(torrentBytes) {
				t.Fatalf("addTorrent unexpected base64 payload: %s", string(req.Params[1]))
			}
			var uris []string
			if err := json.Unmarshal(req.Params[2], &uris); err != nil || len(uris) != 0 {
				t.Fatalf("addTorrent expected empty uris array, got %s", string(req.Params[2]))
			}
			var opts map[string]any
			if err := json.Unmarshal(req.Params[3], &opts); err != nil {
				t.Fatalf("addTorrent decode opts: %v", err)
			}
			rawIndexOut, ok := opts["index-out"].([]any)
			if !ok || len(rawIndexOut) != 2 || rawIndexOut[0] != "1=a.txt" || rawIndexOut[1] != "2=sub/b.txt" {
				t.Fatalf("addTorrent expected index-out array, got %#v", opts["index-out"])
			}
		case "aria2.addMetalink":
			if len(req.Params) != 3 {
				t.Fatalf("addMetalink expected 3 params (token, b64, opts), got %d", len(req.Params))
			}
			var b64 string
			if err := json.Unmarshal(req.Params[1], &b64); err != nil || b64 != base64.StdEncoding.EncodeToString(metalinkBytes) {
				t.Fatalf("addMetalink unexpected base64 payload: %s", string(req.Params[1]))
			}
		case "aria2.tellWaiting":
			if len(req.Params) != 3 {
				t.Fatalf("tellWaiting expected 3 params, got %d", len(req.Params))
			}
			if string(req.Params[1]) != "0" || string(req.Params[2]) != "50" {
				t.Fatalf("tellWaiting unexpected offset/num: %s %s", string(req.Params[1]), string(req.Params[2]))
			}
		}
	}
}

func TestClientErrorsAndNoSecret(t *testing.T) {
	t.Run("rpc error object", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var req capturedRPC
			_ = json.NewDecoder(r.Body).Decode(&req)
			if len(req.Params) != 0 {
				t.Errorf("expected no token param when secret empty, got %d params", len(req.Params))
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"jsonrpc": "2.0",
				"id":      req.ID,
				"error": map[string]any{
					"code":    1,
					"message": "bad \u2014 request",
				},
			})
		}))
		defer srv.Close()

		c := NewClient(srv.URL, "", nil)
		_, err := c.GetVersion(context.Background())
		if err == nil || !strings.Contains(err.Error(), "1") || !strings.Contains(err.Error(), "bad - request") {
			t.Fatalf("expected sanitized RPC error, got %v", err)
		}
	})

	t.Run("http non-200", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte("unauthorized"))
		}))
		defer srv.Close()

		c := NewClient(srv.URL, "bad", nil)
		_, err := c.GetVersion(context.Background())
		if err == nil || !strings.Contains(err.Error(), "401") {
			t.Fatalf("expected HTTP 401 error, got %v", err)
		}
	})
}

func TestClientRejectsInvalidResponses(t *testing.T) {
	cases := []struct {
		name string
		resp map[string]any
		want string
	}{
		{
			name: "mismatched id",
			resp: map[string]any{"jsonrpc": "2.0", "id": "stale", "result": map[string]any{"version": "1.37.0"}},
			want: "mismatched response id",
		},
		{
			name: "invalid version",
			resp: map[string]any{"jsonrpc": "1.0", "result": map[string]any{"version": "1.37.0"}},
			want: "invalid jsonrpc version",
		},
		{
			name: "null result",
			resp: map[string]any{"jsonrpc": "2.0", "result": nil},
			want: "missing result",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var req capturedRPC
				_ = json.NewDecoder(r.Body).Decode(&req)
				resp := make(map[string]any, len(tc.resp)+1)
				for k, v := range tc.resp {
					resp[k] = v
				}
				if _, ok := resp["id"]; !ok {
					resp["id"] = req.ID
				}
				_ = json.NewEncoder(w).Encode(resp)
			}))
			defer srv.Close()

			c := NewClient(srv.URL, "", nil)
			_, err := c.GetVersion(context.Background())
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected %q error, got %v", tc.want, err)
			}
		})
	}
}

func TestClientHTTP400NotFoundWrapsErrNotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req capturedRPC
		_ = json.NewDecoder(r.Body).Decode(&req)
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"jsonrpc": "2.0",
			"id":      req.ID,
			"error": map[string]any{
				"code":    1,
				"message": "GID#abc123 is not found",
			},
		})
	}))
	defer srv.Close()

	c := NewClient(srv.URL, "", nil)
	err := c.ForceRemove(context.Background(), "abc123")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestClientSetSpeedLimitCallsChangeOption(t *testing.T) {
	var gotMethod string
	var gotGID string
	var gotOpts map[string]string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req capturedRPC
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("decode req: %v", err)
			http.Error(w, "bad req", http.StatusBadRequest)
			return
		}
		gotMethod = req.Method
		if len(req.Params) >= 2 {
			_ = json.Unmarshal(req.Params[0], &gotGID)
			_ = json.Unmarshal(req.Params[1], &gotOpts)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"jsonrpc": "2.0",
			"id":      req.ID,
			"result":  "OK",
		})
	}))
	defer srv.Close()

	c := NewClient(srv.URL, "", nil)
	if err := c.SetSpeedLimit("gid-99", 512000); err != nil {
		t.Fatalf("SetSpeedLimit failed: %v", err)
	}
	if gotMethod != rpcChangeOption {
		t.Fatalf("method = %q, want %q", gotMethod, rpcChangeOption)
	}
	if gotGID != "gid-99" {
		t.Fatalf("gid = %q, want gid-99", gotGID)
	}
	if gotOpts["max-download-limit"] != "512000" {
		t.Fatalf("max-download-limit = %q, want 512000", gotOpts["max-download-limit"])
	}
}
