package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Amarjyoti0Dev/DlBits/internal/app"
	"github.com/Amarjyoti0Dev/DlBits/internal/core"
	"github.com/Amarjyoti0Dev/DlBits/internal/engine/aria2"
	"github.com/Amarjyoti0Dev/DlBits/internal/engine/ytdlp"
	"github.com/Amarjyoti0Dev/DlBits/internal/server"
	"github.com/Amarjyoti0Dev/DlBits/internal/storage"
	"github.com/Amarjyoti0Dev/DlBits/internal/tui"
)

const shutdownTimeout = 10 * time.Second

func setupManager(name string, opts cliOptions, stderr io.Writer) (*app.Manager, func(), []string, int) {
	paths, err := storage.ResolvePaths(opts.Config)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "%s: %s\n", name, core.SanitizeText(err.Error()))
		return nil, nil, nil, 1
	}

	store := storage.NewStore(paths)
	var warnings []string

	cfg, err := store.LoadConfig()
	if err != nil {
		if strings.TrimSpace(opts.Config) != "" {
			_, _ = fmt.Fprintf(stderr, "%s: %s\n", name, core.SanitizeText(err.Error()))
			return nil, nil, nil, 1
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
		_, _ = fmt.Fprintf(stderr, "%s: invalid configuration: %s\n", name, core.SanitizeText(err.Error()))
		return nil, nil, nil, 2
	}

	a2Daemon := aria2.NewDaemon("")
	ytRunner := ytdlp.NewRunner("", "", "")
	mgr := app.NewManager(cfg, store, app.NewAria2Adapter(a2Daemon), app.NewYtDlpAdapter(ytRunner), paths.SessionFile)
	mgr.SetSessionOverrides(overrides)

	shutdown := func() {
		shutCtx, shutCancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer shutCancel()
		if shutErr := mgr.Shutdown(shutCtx); shutErr != nil {
			_, _ = fmt.Fprintf(stderr, "%s: shutdown failed: %s\n", name, core.SanitizeText(shutErr.Error()))
		}
	}
	return mgr, shutdown, warnings, 0
}

func Run(programName, version string, args []string, stdout, stderr io.Writer) int {
	name := resolveProgramName(programName)
	if len(args) == 1 && args[0] == "--internal-watch-aria2" {
		return runWatchAria2(name, os.Stdin, stderr)
	}

	serve := len(args) > 0 && args[0] == "serve"
	if serve {
		args = args[1:]
	}

	opts, err := parseFlags(name, args, stderr)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	if opts.ShowVersion {
		_, _ = fmt.Fprintf(stdout, "%s %s\n", name, core.SanitizeText(version))
		return 0
	}

	if serve {
		return runServe(name, version, opts, stdout, stderr)
	}

	if opts.Host != server.DefaultHost || opts.Port != server.DefaultPort || strings.TrimSpace(opts.Token) != "" {
		_, _ = fmt.Fprintf(stderr, "%s: --host, --port, and --token require the serve subcommand\n", name)
		return 2
	}

	mgr, shutdown, initWarnings, code := setupManager(name, opts, stderr)
	if code != 0 {
		return code
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGHUP, syscall.SIGINT)
	defer stop()

	if err := mgr.Start(ctx); err != nil {
		_, _ = fmt.Fprintf(stderr, "%s: start failed: %s\n", name, core.SanitizeText(err.Error()))
		shutdown()
		return 1
	}

	cfg := mgr.Snapshot().Config
	media := core.MediaOptionsFromConfig(cfg)
	for _, arg := range opts.Args {
		if _, addErr := mgr.Add(core.AddRequest{
			Input:                 arg,
			Dir:                   cfg.DownloadDir,
			Engine:                core.EngineAuto,
			Media:                 media,
			UseAria2DownloaderSet: true,
			SubtitlesSet:          true,
		}); addErr != nil {
			initWarnings = append(initWarnings, core.SanitizeText(addErr.Error()))
		}
	}

	model := tui.NewModel(mgr)
	if len(initWarnings) > 0 {
		model = model.WithInitialToast(strings.Join(initWarnings, "; "))
	}

	_, runErr := tea.NewProgram(model, tea.WithAltScreen(), tea.WithMouseAllMotion(), tea.WithContext(ctx)).Run()
	shutdown()

	if runErr != nil && (!errors.Is(runErr, tea.ErrProgramKilled) || ctx.Err() == nil) {
		_, _ = fmt.Fprintf(stderr, "%s: %s\n", name, core.SanitizeText(runErr.Error()))
		return 1
	}
	return 0
}
