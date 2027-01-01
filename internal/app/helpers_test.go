package app_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/Amarjyoti0Das/DlBits/internal/app"
	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

type testManagerConfig struct {
	cfg         core.Config
	store       *fakeStore
	a2Client    *fakeAria2Client
	a2Health    *core.EngineHealth
	a2External  bool
	a2StartErr  error
	ytBackend   *fakeYtBackend
	sessionPath string
}

type testManagerFixture struct {
	mgr       *app.Manager
	dir       string
	cfg       core.Config
	store     *fakeStore
	a2Client  *fakeAria2Client
	a2Backend *fakeAria2Backend
	ytBackend *fakeYtBackend
}

func newTestManager(t *testing.T, opts testManagerConfig) *testManagerFixture {
	t.Helper()
	dir := t.TempDir()
	cfg := opts.cfg
	if cfg.DownloadDir == "" {
		cfg = core.DefaultConfig(dir)
	}
	store := opts.store
	if store == nil {
		store = &fakeStore{}
	}
	a2Client := opts.a2Client
	if a2Client == nil {
		a2Client = &fakeAria2Client{}
	}
	health := core.EngineHealth{Aria2Available: true}
	if opts.a2Health != nil {
		health = *opts.a2Health
	}
	a2Backend := &fakeAria2Backend{
		client:   a2Client,
		health:   health,
		external: opts.a2External,
		startErr: opts.a2StartErr,
	}
	ytBackend := opts.ytBackend
	if ytBackend == nil {
		ytBackend = newFakeYtBackend()
	}
	sessionPath := opts.sessionPath
	if sessionPath == "" {
		sessionPath = filepath.Join(dir, "session.txt")
	}
	return &testManagerFixture{
		mgr:       app.NewManager(cfg, store, a2Backend, ytBackend, sessionPath),
		dir:       dir,
		cfg:       cfg,
		store:     store,
		a2Client:  a2Client,
		a2Backend: a2Backend,
		ytBackend: ytBackend,
	}
}

func (f *testManagerFixture) start(t *testing.T) *testManagerFixture {
	t.Helper()
	if err := f.mgr.Start(context.Background()); err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	t.Cleanup(func() {
		_ = f.mgr.Shutdown(context.Background())
	})
	return f
}
