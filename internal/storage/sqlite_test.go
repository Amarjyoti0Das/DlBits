package storage

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func TestSQLiteMigrationsAndCRUD(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), core.FileDB)
	db, err := OpenSQLite(dbPath)
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	defer func() { _ = db.Close() }()

	ver, err := db.SchemaVersion()
	if err != nil {
		t.Fatalf("SchemaVersion: %v", err)
	}
	if ver != sqliteSchemaVersion {
		t.Fatalf("got schema version %d, want %d", ver, sqliteSchemaVersion)
	}

	now := time.Now().UTC().Truncate(time.Second)
	want := []core.Download{
		{
			ID:             "job-1",
			Engine:         core.EngineAria2,
			Status:         core.StatusCompleted,
			Title:          "archive.tar.gz",
			Source:         "https://example.com/archive.tar.gz",
			Dir:            "/tmp/dl",
			TotalBytes:     1024,
			CompletedBytes: 1024,
			Progress:       100,
			AddedAt:        now,
			UpdatedAt:      now,
			Subfiles: []core.Subfile{
				{ID: "sub-1", Title: "part1", TotalBytes: 1024, CompletedBytes: 1024, Progress: 100, Status: core.StatusCompleted},
			},
		},
		{
			ID:           "ext-1",
			ExternalOnly: true,
			Title:        "skip-me",
		},
	}
	if err := db.SaveDownloads(want); err != nil {
		t.Fatalf("SaveDownloads: %v", err)
	}
	got, err := db.LoadDownloads()
	if err != nil {
		t.Fatalf("LoadDownloads: %v", err)
	}
	if len(got) != 1 || got[0].ID != "job-1" || len(got[0].Subfiles) != 1 {
		t.Fatalf("unexpected loaded downloads: %+v", got)
	}
}

func TestSQLiteRulesSchedulesHooksCRUD(t *testing.T) {
	db, err := OpenSQLite(filepath.Join(t.TempDir(), core.FileDB))
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	defer func() { _ = db.Close() }()

	rules := []core.RoutingRule{{ID: "r1", Name: "ISOs", Enabled: true, Priority: 5, Extensions: []string{"iso"}, Category: "iso"}}
	if err := db.SaveRoutingRules(rules); err != nil {
		t.Fatalf("SaveRoutingRules: %v", err)
	}
	gotRules, err := db.LoadRoutingRules()
	if err != nil || len(gotRules) != 1 || gotRules[0].ID != "r1" {
		t.Fatalf("LoadRoutingRules: %+v err=%v", gotRules, err)
	}

	scheds := []core.BandwidthSchedule{{ID: "s1", Name: "Day", Enabled: true, StartMinute: 540, EndMinute: 1020, MaxBytesPerSec: 1024}}
	if err := db.SaveBandwidthSchedules(scheds); err != nil {
		t.Fatalf("SaveBandwidthSchedules: %v", err)
	}
	gotScheds, err := db.LoadBandwidthSchedules()
	if err != nil || len(gotScheds) != 1 || gotScheds[0].ID != "s1" {
		t.Fatalf("LoadBandwidthSchedules: %+v err=%v", gotScheds, err)
	}

	hooks := []core.HookConfig{{ID: "h1", Name: "Notify", Event: core.HookOnCompleted, Enabled: true, Command: "echo ok"}}
	if err := db.SaveHooks(hooks); err != nil {
		t.Fatalf("SaveHooks: %v", err)
	}
	gotHooks, err := db.LoadHooks()
	if err != nil || len(gotHooks) != 1 || gotHooks[0].ID != "h1" {
		t.Fatalf("LoadHooks: %+v err=%v", gotHooks, err)
	}
}

func TestSQLiteSchemaV1Indexes(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), core.FileDB)
	db, err := OpenSQLite(dbPath)
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	defer func() { _ = db.Close() }()

	ver, err := db.SchemaVersion()
	if err != nil || ver != sqliteSchemaVersion {
		t.Fatalf("got version %d err=%v, want %d", ver, err, sqliteSchemaVersion)
	}
	var idxCount int
	if err := db.db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='index' AND name IN ('idx_download_logs_job','idx_downloads_status_created','idx_downloads_updated')").Scan(&idxCount); err != nil || idxCount != 3 {
		t.Fatalf("expected 3 schema v1 indexes, got %d err=%v", idxCount, err)
	}
}

func TestSaveDownloadsPreservesLogs(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), core.FileDB)
	db, err := OpenSQLite(dbPath)
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	defer func() { _ = db.Close() }()

	items := []core.Download{
		{ID: "job1", Engine: core.EngineAria2, Status: core.StatusActive, Title: "one.iso", Source: "https://example.com/1"},
		{ID: "job2", Engine: core.EngineYtDlp, Status: core.StatusQueued, Title: "two.mp4", Source: "https://example.com/2"},
	}
	if err := db.SaveDownloads(items); err != nil {
		t.Fatalf("initial SaveDownloads: %v", err)
	}
	if _, err := db.db.Exec(
		"INSERT INTO download_logs(download_id, ts, line) VALUES(?, ?, ?)",
		"job1", time.Now().UTC().UnixNano(), "started download",
	); err != nil {
		t.Fatalf("insert log: %v", err)
	}

	items[0].Status = core.StatusCompleted
	items[0].Progress = 100
	if err := db.SaveDownloads(items[:1]); err != nil {
		t.Fatalf("second SaveDownloads: %v", err)
	}
	var line string
	if err := db.db.QueryRow("SELECT line FROM download_logs WHERE download_id = ?", "job1").Scan(&line); err != nil {
		t.Fatalf("query log: %v", err)
	}
	if line != "started download" {
		t.Fatalf("expected preserved log for job1, got %q", line)
	}
	loaded, err := db.LoadDownloads()
	if err != nil {
		t.Fatalf("LoadDownloads: %v", err)
	}
	if len(loaded) != 1 || loaded[0].ID != "job1" || loaded[0].Status != core.StatusCompleted {
		t.Fatalf("expected only updated job1, got %+v", loaded)
	}
}

func TestSQLiteSaveDownloadsDelta(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), core.FileDB)
	db, err := OpenSQLite(dbPath)
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	defer func() { _ = db.Close() }()

	now := time.Now().UTC().Truncate(time.Second)
	a := core.Download{ID: "job-a", Engine: core.EngineAria2, Status: core.StatusActive, Title: "a.bin", Source: "https://example.com/a", AddedAt: now, UpdatedAt: now}
	b := core.Download{ID: "job-b", Engine: core.EngineYtDlp, Status: core.StatusQueued, Title: "b.mp4", Source: "https://example.com/b", AddedAt: now, UpdatedAt: now}
	if err := db.SaveDownloadsDelta([]core.Download{a, b}, map[string]int{"job-a": 0, "job-b": 1}, nil); err != nil {
		t.Fatalf("initial delta: %v", err)
	}
	a.Progress = 75
	a.Status = core.StatusPaused
	if err := db.SaveDownloadsDelta([]core.Download{a}, map[string]int{"job-a": 0}, []string{"job-b"}); err != nil {
		t.Fatalf("update+delete delta: %v", err)
	}
	loaded, err := db.LoadDownloads()
	if err != nil {
		t.Fatalf("LoadDownloads: %v", err)
	}
	if len(loaded) != 1 || loaded[0].ID != "job-a" || loaded[0].Status != core.StatusPaused || loaded[0].Progress != 75 {
		t.Fatalf("unexpected delta result: %+v", loaded)
	}
}

func TestSQLiteConfigAndMigration(t *testing.T) {
	base := t.TempDir()
	paths := Paths{
		ConfigFile:         filepath.Join(base, "config.json"),
		DBFile:             filepath.Join(base, core.FileDB),
		DefaultDownloadDir: filepath.Join(base, "downloads"),
	}
	store := NewStore(paths)
	if err := store.EnableSQLite(); err != nil {
		t.Fatalf("EnableSQLite: %v", err)
	}
	defer func() { _ = store.Close() }()

	cfg := core.DefaultConfig(paths.DefaultDownloadDir)
	cfg.Theme = "tokyo"
	if err := writeJSONAtomic(paths.ConfigFile, "config", cfg); err != nil {
		t.Fatalf("write legacy config: %v", err)
	}
	loaded, err := store.LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig migration: %v", err)
	}
	if loaded.Theme != "tokyo" {
		t.Fatalf("got theme %q, want tokyo", loaded.Theme)
	}

	loaded.Theme = "nord"
	if err := store.SaveConfig(loaded); err != nil {
		t.Fatalf("SaveConfig sqlite: %v", err)
	}
	reloaded, err := store.LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig after sqlite save: %v", err)
	}
	if reloaded.Theme != "nord" {
		t.Fatalf("got theme %q, want nord", reloaded.Theme)
	}
}
