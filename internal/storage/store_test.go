package storage_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
	"github.com/Amarjyoti0Das/DlBits/internal/storage"
)

func TestResolvePathsXDG(t *testing.T) {
	home := t.TempDir()
	xdgConfig := filepath.Join(t.TempDir(), "cfg")
	xdgData := filepath.Join(t.TempDir(), "data")

	t.Run("uses XDG env vars", func(t *testing.T) {
		t.Setenv("HOME", home)
		t.Setenv("USERPROFILE", home)
		t.Setenv("XDG_CONFIG_HOME", xdgConfig)
		t.Setenv("XDG_DATA_HOME", xdgData)

		paths, err := storage.ResolvePaths("")
		if err != nil {
			t.Fatalf("ResolvePaths returned error: %v", err)
		}

		wantConfig := filepath.Join(xdgConfig, "dlbits", "config.json")
		wantData := filepath.Join(xdgData, "dlbits")
		wantHistory := filepath.Join(wantData, "history.json")
		wantSession := filepath.Join(wantData, "aria2.session")
		wantDownloads := filepath.Join(home, "Downloads")

		if paths.ConfigFile != wantConfig {
			t.Errorf("ConfigFile = %q, want %q", paths.ConfigFile, wantConfig)
		}
		if paths.DataDir != wantData {
			t.Errorf("DataDir = %q, want %q", paths.DataDir, wantData)
		}
		if paths.HistoryFile != wantHistory {
			t.Errorf("HistoryFile = %q, want %q", paths.HistoryFile, wantHistory)
		}
		if paths.SessionFile != wantSession {
			t.Errorf("SessionFile = %q, want %q", paths.SessionFile, wantSession)
		}
		if paths.DefaultDownloadDir != wantDownloads {
			t.Errorf("DefaultDownloadDir = %q, want %q", paths.DefaultDownloadDir, wantDownloads)
		}
	})

	t.Run("falls back to HOME defaults and cleans override", func(t *testing.T) {
		t.Setenv("HOME", home)
		t.Setenv("USERPROFILE", home)
		t.Setenv("XDG_CONFIG_HOME", "")
		t.Setenv("XDG_DATA_HOME", "")

		paths, err := storage.ResolvePaths("")
		if err != nil {
			t.Fatalf("ResolvePaths returned error: %v", err)
		}
		wantConfig := filepath.Join(home, ".config", "dlbits", "config.json")
		wantData := filepath.Join(home, ".local", "share", "dlbits")
		if paths.ConfigFile != wantConfig {
			t.Errorf("ConfigFile = %q, want %q", paths.ConfigFile, wantConfig)
		}
		if paths.DataDir != wantData {
			t.Errorf("DataDir = %q, want %q", paths.DataDir, wantData)
		}

		override := filepath.Join(home, "custom", "dir", "..", "cfg.json")
		overridePaths, err := storage.ResolvePaths(" " + override + " ")
		if err != nil {
			t.Fatalf("ResolvePaths(override) returned error: %v", err)
		}
		wantOverride := filepath.Join(home, "custom", "cfg.json")
		if overridePaths.ConfigFile != wantOverride {
			t.Errorf("override ConfigFile = %q, want %q", overridePaths.ConfigFile, wantOverride)
		}

		relPaths, err := storage.ResolvePaths("relative/config.json")
		if err != nil {
			t.Fatalf("ResolvePaths(relative) returned error: %v", err)
		}
		if !filepath.IsAbs(relPaths.ConfigFile) {
			t.Errorf("relative override ConfigFile = %q, want absolute path", relPaths.ConfigFile)
		}
	})

	t.Run("ignores relative XDG env vars", func(t *testing.T) {
		t.Setenv("HOME", home)
		t.Setenv("USERPROFILE", home)
		t.Setenv("XDG_CONFIG_HOME", "relative/cfg")
		t.Setenv("XDG_DATA_HOME", "relative/data")

		paths, err := storage.ResolvePaths("")
		if err != nil {
			t.Fatalf("ResolvePaths returned error: %v", err)
		}
		wantConfig := filepath.Join(home, ".config", "dlbits", "config.json")
		wantData := filepath.Join(home, ".local", "share", "dlbits")
		if paths.ConfigFile != wantConfig {
			t.Errorf("ConfigFile = %q, want %q", paths.ConfigFile, wantConfig)
		}
		if paths.DataDir != wantData {
			t.Errorf("DataDir = %q, want %q", paths.DataDir, wantData)
		}
	})
}

func TestSaveAndLoadConfigAtomic(t *testing.T) {
	base := t.TempDir()
	paths := storage.Paths{
		ConfigFile:         filepath.Join(base, "config", "dlbits", "config.json"),
		DataDir:            filepath.Join(base, "data", "dlbits"),
		HistoryFile:        filepath.Join(base, "data", "dlbits", "history.json"),
		SessionFile:        filepath.Join(base, "data", "dlbits", "aria2.session"),
		DefaultDownloadDir: filepath.Join(base, "Downloads"),
	}
	store := storage.NewStore(paths)
	if store.Paths() != paths {
		t.Fatalf("store.Paths() = %+v, want %+v", store.Paths(), paths)
	}

	cfg := core.DefaultConfig(filepath.Join(base, "custom-dl"))
	cfg.MaxConcurrentDownloads = 5
	cfg.Aria2Split = 12
	cfg.Aria2MaxConnPerServer = 6
	cfg.GlobalDownloadLimit = "10M"
	cfg.GlobalUploadLimit = "2M"
	cfg.UserAgent = "DlBitsTest/1.0"
	cfg.ProxyURL = "http://127.0.0.1"
	cfg.ExternalRPCURL = "http://127.0.0.1/jsonrpc"
	cfg.ExternalRPCSecret = "secret-token"
	cfg.YtDlpUseAria2 = false
	cfg.YtDlpAudioFormat = "opus"
	cfg.YtDlpSubtitles = true
	cfg.YtDlpCookiesFile = "/path/to/cookies.txt"

	if err := store.SaveConfig(cfg); err != nil {
		t.Fatalf("SaveConfig returned error: %v", err)
	}

	info, err := os.Stat(paths.ConfigFile)
	if err != nil {
		t.Fatalf("stat ConfigFile: %v", err)
	}
	if runtime.GOOS != "windows" {
		if mode := info.Mode().Perm(); mode != 0o600 {
			t.Errorf("ConfigFile mode = %#o, want 0600", mode)
		}
	}

	entries, err := os.ReadDir(filepath.Dir(paths.ConfigFile))
	if err != nil {
		t.Fatalf("ReadDir config dir: %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != "config.json" {
		t.Errorf("unexpected files in config dir: %v", entries)
	}

	raw, err := os.ReadFile(paths.ConfigFile)
	if err != nil {
		t.Fatalf("ReadFile ConfigFile: %v", err)
	}
	if len(raw) == 0 || raw[len(raw)-1] != '\n' {
		t.Errorf("ConfigFile should end with trailing newline")
	}

	loaded, err := store.LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig returned error: %v", err)
	}
	if loaded != cfg {
		t.Errorf("LoadConfig() = %+v, want %+v", loaded, cfg)
	}

	invalid := cfg
	invalid.Aria2Split = 999
	if err := store.SaveConfig(invalid); err == nil {
		t.Fatalf("expected error saving invalid config")
	}
	afterInvalid, err := store.LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig after rejected save: %v", err)
	}
	if afterInvalid != cfg {
		t.Errorf("rejected SaveConfig mutated existing file: got %+v, want %+v", afterInvalid, cfg)
	}
}

func TestLoadConfigAndHistoryResilience(t *testing.T) {
	base := t.TempDir()
	paths := storage.Paths{
		ConfigFile:         filepath.Join(base, "config", "config.json"),
		DataDir:            filepath.Join(base, "data"),
		HistoryFile:        filepath.Join(base, "data", "history.json"),
		SessionFile:        filepath.Join(base, "data", "aria2.session"),
		DefaultDownloadDir: filepath.Join(base, "Downloads"),
	}
	store := storage.NewStore(paths)

	cfg, err := store.LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig missing file error: %v", err)
	}
	if cfg != core.DefaultConfig(paths.DefaultDownloadDir) {
		t.Errorf("LoadConfig missing file = %+v, want defaults %+v", cfg, core.DefaultConfig(paths.DefaultDownloadDir))
	}
	if _, err := os.Stat(paths.ConfigFile); !os.IsNotExist(err) {
		t.Errorf("LoadConfig must not create missing ConfigFile, stat err = %v", err)
	}

	history, err := store.LoadHistory()
	if err != nil {
		t.Fatalf("LoadHistory missing file error: %v", err)
	}
	if history == nil || len(history) != 0 {
		t.Errorf("LoadHistory missing file = %#v, want empty non-nil slice", history)
	}
	if _, err := os.Stat(paths.HistoryFile); !os.IsNotExist(err) {
		t.Errorf("LoadHistory must not create missing HistoryFile, stat err = %v", err)
	}

	if err := os.MkdirAll(filepath.Dir(paths.ConfigFile), 0o700); err != nil {
		t.Fatalf("mkdir config dir: %v", err)
	}
	partial := []byte(`{"aria2_split": 16}` + "\n")
	if err := os.WriteFile(paths.ConfigFile, partial, 0o600); err != nil {
		t.Fatalf("write partial config: %v", err)
	}
	merged, err := store.LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig partial file error: %v", err)
	}
	wantMerged := core.DefaultConfig(paths.DefaultDownloadDir)
	wantMerged.Aria2Split = 16
	if merged != wantMerged {
		t.Errorf("LoadConfig partial = %+v, want %+v", merged, wantMerged)
	}

	corruptCfg := []byte("{not valid json")
	if err := os.WriteFile(paths.ConfigFile, corruptCfg, 0o600); err != nil {
		t.Fatalf("write corrupt config: %v", err)
	}
	if _, err := store.LoadConfig(); err == nil {
		t.Fatalf("expected error for corrupt config JSON")
	}
	stillCorruptCfg, err := os.ReadFile(paths.ConfigFile)
	if err != nil {
		t.Fatalf("read corrupt config back: %v", err)
	}
	if string(stillCorruptCfg) != string(corruptCfg) {
		t.Errorf("LoadConfig mutated corrupt config file")
	}

	if err := os.MkdirAll(paths.DataDir, 0o700); err != nil {
		t.Fatalf("mkdir data dir: %v", err)
	}
	corruptHist := []byte("[{broken")
	if err := os.WriteFile(paths.HistoryFile, corruptHist, 0o600); err != nil {
		t.Fatalf("write corrupt history: %v", err)
	}
	if _, err := store.LoadHistory(); err == nil {
		t.Fatalf("expected error for corrupt history JSON")
	}
	stillCorruptHist, err := os.ReadFile(paths.HistoryFile)
	if err != nil {
		t.Fatalf("read corrupt history back: %v", err)
	}
	if string(stillCorruptHist) != string(corruptHist) {
		t.Errorf("LoadHistory mutated corrupt history file")
	}

	if err := store.SaveHistory(nil); err != nil {
		t.Fatalf("SaveHistory(nil) returned error: %v", err)
	}
	emptyRaw, err := os.ReadFile(paths.HistoryFile)
	if err != nil {
		t.Fatalf("read empty history: %v", err)
	}
	if strings.TrimSpace(string(emptyRaw)) != "[]" {
		t.Errorf("SaveHistory(nil) wrote %q, want []", string(emptyRaw))
	}
	histInfo, err := os.Stat(paths.HistoryFile)
	if err != nil {
		t.Fatalf("stat HistoryFile: %v", err)
	}
	if runtime.GOOS != "windows" {
		if mode := histInfo.Mode().Perm(); mode != 0o600 {
			t.Errorf("HistoryFile mode = %#o, want 0600", mode)
		}
	}

	now := time.Now().UTC().Truncate(time.Second)
	items := []core.Download{
		{
			ID:        "local-1",
			Source:    "https://example.com/a.zip",
			Title:     "a.zip",
			Status:    core.StatusCompleted,
			AddedAt:   now,
			UpdatedAt: now,
		},
		{
			ID:           "ext-1",
			Source:       "https://example.com/b.zip",
			Title:        "b.zip",
			Status:       core.StatusActive,
			ExternalOnly: true,
			AddedAt:      now,
			UpdatedAt:    now,
		},
	}
	if err := store.SaveHistory(items); err != nil {
		t.Fatalf("SaveHistory returned error: %v", err)
	}
	rawHist, err := os.ReadFile(paths.HistoryFile)
	if err != nil {
		t.Fatalf("read saved history: %v", err)
	}
	if !json.Valid(rawHist) || rawHist[len(rawHist)-1] != '\n' {
		t.Errorf("saved history must be valid JSON ending with newline")
	}
	loadedHist, err := store.LoadHistory()
	if err != nil {
		t.Fatalf("LoadHistory returned error: %v", err)
	}
	if len(loadedHist) != 1 || loadedHist[0].ID != "local-1" {
		t.Errorf("LoadHistory() = %+v, want only local-1", loadedHist)
	}
}

func TestEnsureSessionFilePreservesExisting(t *testing.T) {
	base := t.TempDir()
	paths := storage.Paths{
		ConfigFile:         filepath.Join(base, "config.json"),
		DataDir:            filepath.Join(base, "data", "dlbits"),
		HistoryFile:        filepath.Join(base, "data", "dlbits", "history.json"),
		SessionFile:        filepath.Join(base, "data", "dlbits", "aria2.session"),
		DefaultDownloadDir: filepath.Join(base, "Downloads"),
	}
	store := storage.NewStore(paths)

	if err := store.EnsureSessionFile(); err != nil {
		t.Fatalf("EnsureSessionFile create error: %v", err)
	}
	info, err := os.Stat(paths.SessionFile)
	if err != nil {
		t.Fatalf("stat SessionFile: %v", err)
	}
	if runtime.GOOS != "windows" {
		if mode := info.Mode().Perm(); mode != 0o600 {
			t.Errorf("SessionFile mode = %#o, want 0600", mode)
		}
	}
	dirInfo, err := os.Stat(paths.DataDir)
	if err != nil {
		t.Fatalf("stat DataDir: %v", err)
	}
	if runtime.GOOS != "windows" {
		if mode := dirInfo.Mode().Perm(); mode != 0o700 {
			t.Errorf("DataDir mode = %#o, want 0700", mode)
		}
	}

	sentinel := []byte("https://example.com/keep.iso\n  gid=1234567890abcdef\n")
	if err := os.WriteFile(paths.SessionFile, sentinel, 0o600); err != nil {
		t.Fatalf("write sentinel session: %v", err)
	}
	if err := store.EnsureSessionFile(); err != nil {
		t.Fatalf("EnsureSessionFile existing error: %v", err)
	}
	got, err := os.ReadFile(paths.SessionFile)
	if err != nil {
		t.Fatalf("read SessionFile: %v", err)
	}
	if string(got) != string(sentinel) {
		t.Errorf("EnsureSessionFile modified existing session: got %q, want %q", string(got), string(sentinel))
	}
}

func TestDeleteJobFilesDeletesTrackedAndSidecars(t *testing.T) {
	dir := t.TempDir()
	store := storage.NewStore(storage.Paths{DefaultDownloadDir: dir})

	tracked := filepath.Join(dir, "video.mp4")
	aria2Sidecar := tracked + ".aria2"
	partSidecar := tracked + ".part"
	partAria2Sidecar := tracked + ".part.aria2"
	ytdlSidecar := tracked + ".ytdl"
	tempSidecar := tracked + ".temp"
	fragSidecar := tracked + ".part-Frag1"
	nested := filepath.Join(dir, "sub", "archive.tar")
	nestedPart := nested + ".part"
	sibling := filepath.Join(dir, "keep.txt")

	if err := os.MkdirAll(filepath.Dir(nested), 0o700); err != nil {
		t.Fatalf("mkdir sub: %v", err)
	}
	for _, p := range []string{tracked, aria2Sidecar, partSidecar, partAria2Sidecar, ytdlSidecar, tempSidecar, fragSidecar, nested, nestedPart, sibling} {
		if err := os.WriteFile(p, []byte("data"), 0o600); err != nil {
			t.Fatalf("write %q: %v", p, err)
		}
	}

	missing := filepath.Join(dir, "missing.bin")
	if err := store.DeleteJobFiles(dir, []string{"", tracked, "sub/archive.tar", missing}); err != nil {
		t.Fatalf("DeleteJobFiles returned error: %v", err)
	}

	for _, removed := range []string{tracked, aria2Sidecar, partSidecar, partAria2Sidecar, ytdlSidecar, tempSidecar, fragSidecar, nested, nestedPart} {
		if _, err := os.Stat(removed); !os.IsNotExist(err) {
			t.Errorf("expected %q to be deleted, stat err = %v", removed, err)
		}
	}
	if _, err := os.Stat(sibling); err != nil {
		t.Errorf("expected sibling %q to remain intact, stat err = %v", sibling, err)
	}

	if err := store.DeleteJobFiles(filepath.Join(dir, "does-not-exist"), []string{"a.bin"}); err != nil {
		t.Errorf("expected nil error for nonexistent dir, got: %v", err)
	}
}

func TestDeleteJobFilesRejectsTraversalAndSymlinkEscape(t *testing.T) {
	root := t.TempDir()
	jobDir := filepath.Join(root, "downloads")
	outsideDir := filepath.Join(root, "outside")
	if err := os.MkdirAll(jobDir, 0o700); err != nil {
		t.Fatalf("mkdir jobDir: %v", err)
	}
	if err := os.MkdirAll(outsideDir, 0o700); err != nil {
		t.Fatalf("mkdir outsideDir: %v", err)
	}

	outsideFile := filepath.Join(outsideDir, "secret.txt")
	if err := os.WriteFile(outsideFile, []byte("secret"), 0o600); err != nil {
		t.Fatalf("write outsideFile: %v", err)
	}
	directOutside := filepath.Join(root, "outside.txt")
	if err := os.WriteFile(directOutside, []byte("outside"), 0o600); err != nil {
		t.Fatalf("write directOutside: %v", err)
	}

	symlinkFile := filepath.Join(jobDir, "escape.txt")
	if err := os.Symlink(outsideFile, symlinkFile); err != nil {
		t.Fatalf("symlink file: %v", err)
	}
	symlinkSubdir := filepath.Join(jobDir, "linked_outside")
	if err := os.Symlink(outsideDir, symlinkSubdir); err != nil {
		t.Fatalf("symlink subdir: %v", err)
	}
	symlinkSidecar := filepath.Join(jobDir, "innocent.mp4.aria2")
	if err := os.Symlink(outsideFile, symlinkSidecar); err != nil {
		t.Fatalf("symlink sidecar: %v", err)
	}
	innocentFile := filepath.Join(jobDir, "innocent.mp4")
	if err := os.WriteFile(innocentFile, []byte("ok"), 0o600); err != nil {
		t.Fatalf("write innocentFile: %v", err)
	}
	innerSubdir := filepath.Join(jobDir, "nested_dir")
	if err := os.MkdirAll(innerSubdir, 0o700); err != nil {
		t.Fatalf("mkdir innerSubdir: %v", err)
	}
	symlinkToInnerDir := filepath.Join(jobDir, "link_to_inner_dir")
	if err := os.Symlink(innerSubdir, symlinkToInnerDir); err != nil {
		t.Fatalf("symlink innerSubdir: %v", err)
	}

	store := storage.NewStore(storage.Paths{DefaultDownloadDir: jobDir})

	cases := []struct {
		name  string
		dir   string
		files []string
	}{
		{name: "empty dir", dir: "", files: []string{"a.txt"}},
		{name: "relative traversal", dir: jobDir, files: []string{"../outside.txt"}},
		{name: "absolute outside", dir: jobDir, files: []string{outsideFile}},
		{name: "dir itself", dir: jobDir, files: []string{jobDir}},
		{name: "dot dir itself", dir: jobDir, files: []string{"."}},
		{name: "subdir inside jobDir", dir: jobDir, files: []string{innerSubdir}},
		{name: "symlink to inner dir", dir: jobDir, files: []string{symlinkToInnerDir}},
		{name: "symlink file escape", dir: jobDir, files: []string{symlinkFile}},
		{name: "symlink subdir escape", dir: jobDir, files: []string{filepath.Join(symlinkSubdir, "secret.txt")}},
		{name: "symlink sidecar escape", dir: jobDir, files: []string{innocentFile}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := store.DeleteJobFiles(tc.dir, tc.files); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	for _, intact := range []string{outsideFile, directOutside, jobDir, innerSubdir, symlinkToInnerDir, symlinkFile, symlinkSidecar} {
		if _, err := os.Lstat(intact); err != nil {
			t.Errorf("expected %q to remain intact, lstat err = %v", intact, err)
		}
	}
}
