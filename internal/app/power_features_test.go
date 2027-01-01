package app

import (
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func TestManagerPowerFeaturesCRUDAndRouting(t *testing.T) {
	mgr := NewManager(core.DefaultConfig(t.TempDir()), nil, nil, nil, "")
	rules := []core.RoutingRule{
		{
			ID:         "r1",
			Name:       "Archives",
			Enabled:    true,
			Priority:   1,
			Extensions: []string{"zip"},
			Category:   "archives",
			Tags:       []string{"compressed"},
			SpeedLimit: 256_000,
		},
	}
	if err := mgr.SetRules(rules); err != nil {
		t.Fatalf("SetRules: %v", err)
	}
	if got := mgr.Rules(); len(got) != 1 || got[0].ID != "r1" {
		t.Fatalf("unexpected rules: %+v", got)
	}

	scheds := []core.BandwidthSchedule{
		{
			ID:             "s1",
			Name:           "Always cap",
			Enabled:        true,
			StartMinute:    0,
			EndMinute:      0,
			MaxBytesPerSec: 1_000_000,
		},
	}
	if err := mgr.SetSchedules(scheds); err != nil {
		t.Fatalf("SetSchedules: %v", err)
	}
	if capBPS := mgr.ActiveScheduledSpeedLimit(time.Now()); capBPS != 1_000_000 {
		t.Fatalf("ActiveScheduledSpeedLimit=%d want 1000000", capBPS)
	}

	hooks := []core.HookConfig{
		{
			ID:      "h1",
			Name:    "Test",
			Event:   core.HookOnCompleted,
			Enabled: false,
			Command: "echo done",
		},
	}
	if err := mgr.SetHooks(hooks); err != nil {
		t.Fatalf("SetHooks: %v", err)
	}
	if got := mgr.Hooks(); len(got) != 1 || got[0].ID != "h1" {
		t.Fatalf("unexpected hooks: %+v", got)
	}

	mgr.mu.Lock()
	mgr.reg.Upsert(&core.Download{ID: "job-1", Engine: core.EngineAria2, Status: core.StatusActive})
	mgr.mu.Unlock()
	if err := mgr.SetJobSpeedLimit("job-1", 512_000); err != nil {
		t.Fatalf("SetJobSpeedLimit: %v", err)
	}
	snap := mgr.Snapshot()
	if len(snap.Downloads) != 1 || snap.Downloads[0].SpeedLimit != 512_000 {
		t.Fatalf("expected speed limit 512000, got %+v", snap.Downloads)
	}
}

func TestShellHooksDisabledByDefault(t *testing.T) {
	dir := t.TempDir()
	marker := filepath.Join(dir, "ran")
	mgr := NewManager(core.DefaultConfig(dir), nil, nil, nil, "")
	hook := core.HookConfig{
		ID:      "h-shell",
		Event:   core.HookOnCompleted,
		Enabled: true,
		Command: "touch " + marker,
	}
	mgr.runSingleHook(t.Context(), hook, []byte(`{}`))
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("shell hook executed while allowShellHooks was false")
	}
}

func TestSafeWebhookBlocksLinkLocalAndRedirects(t *testing.T) {
	blocked := []string{
		"169.254.169.254",
		"fe80::1",
		"0.0.0.0",
		"::",
		"127.0.0.1",
		"::1",
		"192.168.1.10",
		"10.0.0.5",
		"172.16.0.1",
		"fc00::1",
		"fd12:3456::1",
	}
	for _, s := range blocked {
		if !isBlockedWebhookIP(net.ParseIP(s)) {
			t.Errorf("expected %s to be blocked", s)
		}
	}
	allowed := []string{"93.184.216.34", "1.1.1.1", "2606:2800:220:1:248:1893:25c8:1946"}
	for _, s := range allowed {
		if isBlockedWebhookIP(net.ParseIP(s)) {
			t.Errorf("expected %s to be allowed", s)
		}
	}

	client := newSafeWebhookClient(2 * time.Second)
	if err := client.CheckRedirect(nil, nil); err != http.ErrUseLastResponse {
		t.Fatalf("CheckRedirect = %v, want http.ErrUseLastResponse", err)
	}
	if _, err := client.Post("http://169.254.169.254/latest/meta-data/", core.MediaTypeJSON, nil); err == nil {
		t.Fatal("expected error when dialing link-local metadata IP")
	}
	if _, err := client.Post("http://127.0.0.1:1/", core.MediaTypeJSON, nil); err == nil {
		t.Fatal("expected error when dialing loopback IP")
	}
	_ = httptest.NewRecorder()
}

func TestIsPathConfinedToDir(t *testing.T) {
	base := t.TempDir()
	outside := t.TempDir()
	if !IsPathConfinedToDir(base, base) {
		t.Fatal("base dir should be confined to itself")
	}
	sub := filepath.Join(base, "videos", "nested")
	if !IsPathConfinedToDir(base, sub) {
		t.Fatal("non-existent nested subdir should be confined")
	}
	if IsPathConfinedToDir(base, outside) {
		t.Fatal("outside dir should not be confined")
	}
	if IsPathConfinedToDir(base, filepath.Join(base, "..", "escape")) {
		t.Fatal("traversal path should not be confined")
	}
	link := filepath.Join(base, "escape-link")
	if err := os.Symlink(outside, link); err == nil {
		if IsPathConfinedToDir(base, link) {
			t.Fatal("symlink escaping base dir should not be confined")
		}
		if IsPathConfinedToDir(base, filepath.Join(link, "new-sub")) {
			t.Fatal("subdir beneath escaping symlink should not be confined")
		}
	}
}

func TestAddRejectsCookiesAndOutsideDirOnNonLoopback(t *testing.T) {
	base := t.TempDir()
	outside := t.TempDir()
	mgr := NewManager(core.DefaultConfig(base), nil, nil, nil, "")

	if _, err := mgr.Add(core.AddRequest{
		Input:              "https://example.com/file.bin",
		DisallowLocalPaths: true,
		Media:              core.MediaOptions{CookiesFile: filepath.Join(base, "cookies.txt")},
	}); err == nil {
		t.Fatal("expected error for cookies_file when DisallowLocalPaths is true")
	}

	if _, err := mgr.Add(core.AddRequest{
		Input:              "https://example.com/file.bin",
		Dir:                outside,
		DisallowLocalPaths: true,
	}); err == nil {
		t.Fatal("expected error for dir outside DownloadDir when DisallowLocalPaths is true")
	}
}
