package cli

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/Amarjyoti0Das/DlBits/internal/app"
	"github.com/Amarjyoti0Das/DlBits/internal/core"
	"github.com/Amarjyoti0Das/DlBits/internal/engine/aria2"
	"github.com/Amarjyoti0Das/DlBits/internal/engine/ytdlp"
	"github.com/Amarjyoti0Das/DlBits/internal/storage"
)

func validateCLIPathsAndConfig(name string, opts cliOptions, stderr io.Writer) (storage.Paths, *storage.Store, core.Config, core.Config, []string, int) {
	paths, err := storage.ResolvePaths(opts.Config)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "%s: %s\n", name, core.SanitizeText(err.Error()))
		return storage.Paths{}, nil, core.Config{}, core.Config{}, nil, 1
	}

	store := storage.NewStore(paths)
	var warnings []string
	if err := store.EnableSQLite(); err != nil {
		warnings = append(warnings, "SQLite unavailable: "+core.SanitizeText(err.Error()))
	}

	cfg, err := store.LoadConfig()
	if err != nil {
		if strings.TrimSpace(opts.Config) != "" {
			_ = store.Close()
			_, _ = fmt.Fprintf(stderr, "%s: %s\n", name, core.SanitizeText(err.Error()))
			return storage.Paths{}, nil, core.Config{}, core.Config{}, nil, 1
		}
		cfg = core.DefaultConfig(paths.DefaultDownloadDir)
		warnings = append(warnings, "Config load failed, using defaults: "+core.SanitizeText(err.Error()))
	}

	overrides := core.Config{
		DownloadDir:       strings.TrimSpace(opts.Dir),
		ExternalRPCURL:    strings.TrimSpace(opts.RPCURL),
		ExternalRPCSecret: opts.RPCSecret,
	}
	effective := app.ApplyConfigOverrides(cfg, overrides)

	if err := core.ValidateConfig(effective); err != nil {
		_ = store.Close()
		_, _ = fmt.Fprintf(stderr, "%s: invalid configuration: %s\n", name, core.SanitizeText(err.Error()))
		return storage.Paths{}, nil, core.Config{}, core.Config{}, nil, 2
	}
	return paths, store, cfg, overrides, warnings, 0
}

func setupManager(name string, opts cliOptions, stderr io.Writer) (*app.Manager, storage.Paths, func(), []string, int) {
	paths, store, cfg, overrides, warnings, code := validateCLIPathsAndConfig(name, opts, stderr)
	if code != 0 {
		return nil, storage.Paths{}, nil, nil, code
	}
	a2Daemon := aria2.NewDaemon("")
	ytRunner := ytdlp.NewRunner("", "", "")
	mgr := app.NewManager(cfg, store, app.NewAria2Adapter(a2Daemon), app.NewYtDlpAdapter(ytRunner), paths.SessionFile)
	mgr.SetSessionOverrides(overrides)
	mgr.SetAllowShellHooks(opts.AllowShellHooks)

	shutdown := func() {
		shutCtx, shutCancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer shutCancel()
		if shutErr := mgr.Shutdown(shutCtx); shutErr != nil {
			_, _ = fmt.Fprintf(stderr, "%s: shutdown failed: %s\n", name, core.SanitizeText(shutErr.Error()))
		}
		_ = store.Close()
	}
	return mgr, paths, shutdown, warnings, 0
}
