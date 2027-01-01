package cli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
	"github.com/Amarjyoti0Das/DlBits/internal/daemon"
	"github.com/Amarjyoti0Das/DlBits/internal/storage"
)

type daemonCLIOutput struct {
	Running       bool     `json:"running"`
	URL           string   `json:"url,omitempty"`
	Token         string   `json:"token,omitempty"`
	PID           int      `json:"pid,omitempty"`
	Version       string   `json:"version,omitempty"`
	Managed       bool     `json:"managed,omitempty"`
	UptimeSeconds int      `json:"uptime_seconds,omitempty"`
	HasActiveJobs bool     `json:"has_active_jobs,omitempty"`
	ActiveMerges  int      `json:"active_merges,omitempty"`
	LogPath       string   `json:"log_path,omitempty"`
	Warnings      []string `json:"warnings,omitempty"`
}

func runDaemon(name, version string, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		_, _ = fmt.Fprintf(stderr, "%s: daemon requires a subcommand (ensure, status, stop, restart, logs)\n", name)
		return 2
	}
	sub := args[0]
	opts, err := parseFlags(name+" daemon "+sub, args[1:], stderr)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	var paths storage.Paths
	if sub == "status" || sub == "stop" || sub == "logs" {
		resolved, err := storage.ResolvePaths(opts.Config)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "%s: %s\n", name, core.SanitizeText(err.Error()))
			return 1
		}
		paths = resolved
	} else {
		var code int
		var store *storage.Store
		paths, store, _, _, _, code = validateCLIPathsAndConfig(name, opts, stderr)
		if code != 0 {
			return code
		}
		_ = store.Close()
	}

	ctx := context.Background()
	switch sub {
	case "ensure", "restart":
		exe, exeErr := os.Executable()
		if exeErr != nil {
			_, _ = fmt.Fprintf(stderr, "%s: resolve executable: %s\n", name, core.SanitizeText(exeErr.Error()))
			return 1
		}
		ensureOpts := daemon.EnsureOptions{
			Executable:  exe,
			StatePath:   paths.DaemonStateFile,
			LogPath:     paths.DaemonLogFile,
			Version:     version,
			ConfigPath:  paths.ConfigFile,
			DownloadDir: strings.TrimSpace(opts.Dir),
			RPCURL:      strings.TrimSpace(opts.RPCURL),
			RPCSecret:   opts.RPCSecret,
			IdleTimeout: opts.IdleTimeout,
		}
		var (
			st       daemon.State
			warnings []string
			err      error
		)
		if sub == "restart" {
			st, warnings, err = daemon.RestartLocal(ctx, ensureOpts)
		} else {
			st, warnings, err = daemon.EnsureLocal(ctx, ensureOpts)
		}
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "%s: daemon %s failed: %s\n", name, sub, core.SanitizeText(err.Error()))
			return 1
		}
		return writeJSONLine(stdout, stderr, name, daemonCLIOutput{
			Running:  true,
			URL:      st.URL,
			Token:    st.Token,
			PID:      st.PID,
			Version:  st.Version,
			LogPath:  paths.DaemonLogFile,
			Warnings: warnings,
		})
	case "status":
		st, health, running := daemon.StatusLocal(ctx, paths.DaemonStateFile)
		out := daemonCLIOutput{Running: running, LogPath: paths.DaemonLogFile}
		if running {
			out.URL = st.URL
			out.Token = st.Token
			out.PID = st.PID
			out.Version = health.Version
			out.Managed = health.Managed
			out.UptimeSeconds = health.UptimeSeconds
			out.HasActiveJobs = health.HasActiveJobs
			out.ActiveMerges = health.ActiveMerges
		}
		return writeJSONLine(stdout, stderr, name, out)
	case "stop":
		stopped, err := daemon.StopLocal(ctx, paths.DaemonStateFile)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "%s: daemon stop failed: %s\n", name, core.SanitizeText(err.Error()))
			return 1
		}
		return writeJSONLine(stdout, stderr, name, map[string]bool{"stopped": stopped})
	case "logs":
		lines, err := daemon.ReadLogTail(paths.DaemonLogFile, daemon.DefaultLogTail)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				return 0
			}
			_, _ = fmt.Fprintf(stderr, "%s: read daemon logs: %s\n", name, core.SanitizeText(err.Error()))
			return 1
		}
		for _, line := range lines {
			_, _ = fmt.Fprintln(stdout, line)
		}
		return 0
	default:
		_, _ = fmt.Fprintf(stderr, "%s: unknown daemon subcommand %q (expected ensure, status, stop, restart, logs)\n", name, core.SanitizeText(sub))
		return 2
	}
}

func writeJSONLine(stdout, stderr io.Writer, name string, value any) int {
	data, err := json.Marshal(value)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "%s: marshal output: %s\n", name, core.SanitizeText(err.Error()))
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "%s\n", data)
	return 0
}
