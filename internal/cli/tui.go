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

	"github.com/Amarjyoti0Das/DlBits/internal/core"
	"github.com/Amarjyoti0Das/DlBits/internal/daemon"
	"github.com/Amarjyoti0Das/DlBits/internal/server"
	"github.com/Amarjyoti0Das/DlBits/internal/tui"
)

const shutdownTimeout = 10 * time.Second

func Run(programName, version string, args []string, stdout, stderr io.Writer) int {
	name := resolveProgramName(programName)
	if len(args) == 1 && args[0] == core.Aria2InternalWatchFlag {
		return runWatchAria2(name, os.Stdin, stderr)
	}
	if len(args) > 0 && args[0] == "daemon" {
		return runDaemon(name, version, args[1:], stdout, stderr)
	}
	if len(args) > 0 && args[0] == "native-host" {
		return runNativeHost(name, version, os.Stdin, stdout, stderr)
	}
	if len(args) > 0 && isHeadlessCommand(args[0]) {
		return runHeadlessCommand(name, version, args[0], args[1:], stdout, stderr)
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

	if opts.Host != server.DefaultHost || opts.Port != server.DefaultPort || opts.Managed || opts.IdleTimeoutSet || opts.AllowShellHooks {
		_, _ = fmt.Fprintf(stderr, "%s: --host, --port, --managed, --idle-timeout, and --allow-shell-hooks require the serve subcommand\n", name)
		return 2
	}
	if strings.TrimSpace(opts.Server) == "" && opts.TokenSet {
		_, _ = fmt.Fprintf(stderr, "%s: --host, --port, and --token require the serve subcommand\n", name)
		return 2
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGHUP, syscall.SIGINT)
	defer stop()

	var serverURL, serverToken, statePath string
	var initWarnings []string
	if strings.TrimSpace(opts.Server) != "" {
		serverURL = strings.TrimSpace(opts.Server)
		serverToken = strings.TrimSpace(opts.Token)
	} else {
		paths, store, _, _, warnings, code := validateCLIPathsAndConfig(name, opts, stderr)
		if code != 0 {
			return code
		}
		_ = store.Close()
		initWarnings = append(initWarnings, warnings...)
		exe, exeErr := os.Executable()
		if exeErr != nil {
			_, _ = fmt.Fprintf(stderr, "%s: resolve executable: %s\n", name, core.SanitizeText(exeErr.Error()))
			return 1
		}
		st, ensureWarnings, ensureErr := daemon.EnsureLocal(ctx, daemon.EnsureOptions{
			Executable:  exe,
			StatePath:   paths.DaemonStateFile,
			LogPath:     paths.DaemonLogFile,
			Version:     version,
			ConfigPath:  paths.ConfigFile,
			DownloadDir: strings.TrimSpace(opts.Dir),
			RPCURL:      strings.TrimSpace(opts.RPCURL),
			RPCSecret:   opts.RPCSecret,
		})
		if ensureErr != nil {
			_, _ = fmt.Fprintf(stderr, "%s: start daemon failed: %s\n", name, core.SanitizeText(ensureErr.Error()))
			return 1
		}
		initWarnings = append(initWarnings, ensureWarnings...)
		serverURL = st.URL
		serverToken = st.Token
		statePath = paths.DaemonStateFile
	}

	client := daemon.NewClient(serverURL, serverToken)
	if statePath != "" {
		client.WithStatePath(statePath)
	}
	if err := client.Connect(ctx); err != nil {
		client.Close()
		_, _ = fmt.Fprintf(stderr, "%s: connect to daemon failed: %s\n", name, core.SanitizeText(err.Error()))
		return 1
	}
	defer client.Close()

	cfg := client.Snapshot().Config
	downloadDir := strings.TrimSpace(opts.Dir)
	if downloadDir == "" {
		downloadDir = cfg.DownloadDir
	}
	media := core.MediaOptionsFromConfig(cfg)
	for _, arg := range opts.Args {
		if _, addErr := client.Add(core.AddRequest{
			Input:                 arg,
			Dir:                   downloadDir,
			Engine:                core.EngineAuto,
			Media:                 media,
			UseAria2DownloaderSet: true,
			SubtitlesSet:          true,
		}); addErr != nil {
			initWarnings = append(initWarnings, core.SanitizeText(addErr.Error()))
		}
	}

	model := tui.NewModel(client)
	if len(initWarnings) > 0 {
		model = model.WithInitialToast(strings.Join(initWarnings, "; "))
	}

	_, runErr := tea.NewProgram(model, tea.WithAltScreen(), tea.WithMouseAllMotion(), tea.WithContext(ctx)).Run()

	if runErr != nil && (!errors.Is(runErr, tea.ErrProgramKilled) || ctx.Err() == nil) {
		_, _ = fmt.Fprintf(stderr, "%s: %s\n", name, core.SanitizeText(runErr.Error()))
		return 1
	}
	return 0
}
