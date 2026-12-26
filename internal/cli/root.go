package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/Amarjyoti0Das/DlBits/internal/api/gen"
	"github.com/Amarjyoti0Das/DlBits/internal/app"
	"github.com/Amarjyoti0Das/DlBits/internal/client"
	"github.com/Amarjyoti0Das/DlBits/internal/core"
	"github.com/Amarjyoti0Das/DlBits/internal/daemon"
	"github.com/Amarjyoti0Das/DlBits/internal/engine"
	"github.com/Amarjyoti0Das/DlBits/internal/engine/aria2"
	"github.com/Amarjyoti0Das/DlBits/internal/engine/builtin"
	"github.com/Amarjyoti0Das/DlBits/internal/engine/ytdlp"
	"github.com/Amarjyoti0Das/DlBits/internal/server"
	"github.com/Amarjyoti0Das/DlBits/internal/storage"
	"github.com/Amarjyoti0Das/DlBits/internal/tui"
)

type rootFlags struct {
	configPath string
	connectURL string
	token      string
	insecure   bool
	jsonOut    bool
}

// Run executes the Cobra CLI using programName (e.g. dlbits or dlb alias via os.Args[0]).
func Run(programName, version string, args []string, stdout, stderr io.Writer) int {
	name := strings.TrimSuffix(filepath.Base(programName), ".exe")
	if name == "" || name == "." {
		name = core.AppDirName
	}
	cmd := newRootCommand(name, version, stdout, stderr)
	cmd.SetArgs(args)
	if err := cmd.Execute(); err != nil {
		_, _ = fmt.Fprintf(stderr, "%s: %s\n", name, core.SanitizeText(err.Error()))
		return 1
	}
	return 0
}

func newRootCommand(name, version string, stdout, stderr io.Writer) *cobra.Command {
	var rf rootFlags
	root := &cobra.Command{
		Use:           name,
		Short:         "DlBits download manager daemon, CLI, and TUI",
		Version:       version,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runTUI(cmd.Context(), name, rf, args, stdout)
		},
	}
	root.SetOut(stdout)
	root.SetErr(stderr)
	root.PersistentFlags().StringVar(&rf.configPath, "config", "", "Override config.toml path")
	root.PersistentFlags().StringVar(&rf.connectURL, "connect", "", "Connect to a remote dlbits daemon URL")
	root.PersistentFlags().StringVar(&rf.token, "token", "", "Bearer token for remote daemon auth")
	root.PersistentFlags().BoolVar(&rf.insecure, "insecure", false, "Skip TLS verification for self-signed remote daemons")
	root.PersistentFlags().BoolVar(&rf.jsonOut, "json", false, "Emit JSON output")

	root.AddCommand(
		newTUICmd(name, &rf, stdout),
		newAddCmd(&rf, stdout),
		newListCmd(&rf, stdout),
		newStatusCmd(&rf, stdout),
		newJobVerbCmd("pause", "Pause a download", &rf, stdout, (*client.Client).Pause),
		newJobVerbCmd("resume", "Resume a paused download", &rf, stdout, (*client.Client).Resume),
		newJobVerbCmd("cancel", "Cancel a download", &rf, stdout, (*client.Client).Cancel),
		newJobVerbCmd("retry", "Retry a failed or canceled download", &rf, stdout, (*client.Client).Retry),
		newRemoveCmd(&rf, stdout),
		newLogsCmd(&rf, stdout),
		newConfigCmd(&rf, stdout),
		newDaemonCmd(name, version, &rf, stdout),
	)
	return root
}

func connectClient(ctx context.Context, rf rootFlags) (*client.Client, error) {
	if rf.connectURL != "" {
		tok := rf.token
		if tok == "" {
			tok = os.Getenv("DLBITS_TOKEN")
		}
		return client.New(client.Options{
			BaseURL:            rf.connectURL,
			Token:              tok,
			InsecureSkipVerify: rf.insecure,
		}), nil
	}
	paths, err := storage.ResolvePaths(rf.configPath)
	if err != nil {
		return nil, err
	}
	cli, _, err := daemon.EnsureRunning(ctx, paths, rf.configPath)
	return cli, err
}

func runTUI(ctx context.Context, name string, rf rootFlags, args []string, stdout io.Writer) error {
	if ctx == nil {
		ctx = context.Background()
	}
	cli, err := connectClient(ctx, rf)
	if err != nil {
		return err
	}
	for _, src := range args {
		_, _ = cli.Add(ctx, gen.AddJobsRequest{Input: src})
	}
	_ = name
	_ = stdout
	return tui.Run(ctx, cli)
}

func newTUICmd(name string, rf *rootFlags, stdout io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "tui [URL_OR_FILE...]",
		Short: "Open the terminal UI",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runTUI(cmd.Context(), name, *rf, args, stdout)
		},
	}
}

func newAddCmd(rf *rootFlags, stdout io.Writer) *cobra.Command {
	var (
		dir         string
		eng         string
		preset      string
		formatID    string
		audioFormat string
		outputName  string
		category    string
		subtitles   bool
		playlist    bool
	)
	cmd := &cobra.Command{
		Use:   "add <URL_OR_FILE...>",
		Short: "Enqueue one or more downloads",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cli, err := connectClient(cmd.Context(), *rf)
			if err != nil {
				return err
			}
			req := gen.AddJobsRequest{
				Input:       strings.Join(args, "\n"),
				Dir:         dir,
				Engine:      eng,
				Preset:      preset,
				FormatID:    formatID,
				AudioFormat: audioFormat,
				OutputName:  outputName,
				Category:    category,
			}
			if cmd.Flags().Changed("subtitles") {
				req.Subtitles = &subtitles
			}
			if cmd.Flags().Changed("playlist") {
				req.Playlist = &playlist
			}
			jobs, err := cli.Add(cmd.Context(), req)
			if rf.jsonOut {
				_ = writeJSONOut(stdout, jobs)
				return err
			}
			for _, j := range jobs {
				_, _ = fmt.Fprintf(stdout, "%s  %s  %s\n", core.ShortID(j.ID), j.Spec.Engine, j.Title)
			}
			return err
		},
	}
	cmd.Flags().StringVar(&dir, "dir", "", "Download directory")
	cmd.Flags().StringVar(&eng, "engine", "auto", "Engine (auto, aria2, builtin, ytdlp)")
	cmd.Flags().StringVar(&preset, "preset", "", "Media quality preset")
	cmd.Flags().StringVar(&formatID, "format", "", "Specific yt-dlp format ID")
	cmd.Flags().StringVar(&audioFormat, "audio-format", "", "Audio format (mp3, opus, m4a)")
	cmd.Flags().StringVar(&outputName, "name", "", "Custom output filename")
	cmd.Flags().StringVar(&category, "category", "", "Job category label")
	cmd.Flags().BoolVar(&subtitles, "subtitles", false, "Download subtitles")
	cmd.Flags().BoolVar(&playlist, "playlist", false, "Download full playlist")
	return cmd
}

func newListCmd(rf *rootFlags, stdout io.Writer) *cobra.Command {
	var statusFilter, engineFilter, search string
	cmd := &cobra.Command{
		Use:     "ls",
		Aliases: []string{"list"},
		Short:   "List downloads",
		RunE: func(cmd *cobra.Command, _ []string) error {
			cli, err := connectClient(cmd.Context(), *rf)
			if err != nil {
				return err
			}
			snap, err := cli.Snapshot(cmd.Context())
			if err != nil {
				return err
			}
			var filtered []core.Job
			q := strings.ToLower(strings.TrimSpace(search))
			for _, j := range snap.Jobs {
				if statusFilter != "" && !strings.EqualFold(string(j.Status), statusFilter) {
					continue
				}
				if engineFilter != "" && !strings.EqualFold(string(j.Spec.Engine), engineFilter) {
					continue
				}
				if q != "" && !strings.Contains(strings.ToLower(j.Title+" "+j.Spec.Source+" "+j.ID), q) {
					continue
				}
				filtered = append(filtered, j)
			}
			if rf.jsonOut {
				return writeJSONOut(stdout, filtered)
			}
			for _, j := range filtered {
				_, _ = fmt.Fprintf(stdout, "%-10s  %-9s  %-7s  %5.1f%%  %10s  %s\n",
					core.ShortID(j.ID), j.Status, j.Spec.Engine, j.Progress.Progress, core.FormatSpeed(j.Progress.DownloadSpeed), j.Title)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&statusFilter, "status", "", "Filter by status")
	cmd.Flags().StringVar(&engineFilter, "engine", "", "Filter by engine")
	cmd.Flags().StringVar(&search, "search", "", "Search title, source, or ID")
	return cmd
}

func newStatusCmd(rf *rootFlags, stdout io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "status <id>",
		Short: "Show detailed status for a download",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cli, err := connectClient(cmd.Context(), *rf)
			if err != nil {
				return err
			}
			j, err := cli.Job(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			if rf.jsonOut {
				return writeJSONOut(stdout, j)
			}
			_, _ = fmt.Fprintf(stdout, "ID: %s\nTitle: %s\nStatus: %s\nEngine: %s\nProgress: %.1f%% (%s / %s)\nSpeed: %s\nDir: %s\n",
				j.ID, j.Title, j.Status, j.Spec.Engine, j.Progress.Progress,
				core.FormatBytes(j.Progress.CompletedBytes), core.FormatBytes(j.Progress.TotalBytes),
				core.FormatSpeed(j.Progress.DownloadSpeed), j.Spec.Dir)
			return nil
		},
	}
}

func newJobVerbCmd(use, short string, rf *rootFlags, stdout io.Writer, fn func(*client.Client, context.Context, string) error) *cobra.Command {
	return &cobra.Command{
		Use:   use + " <id>",
		Short: short,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cli, err := connectClient(cmd.Context(), *rf)
			if err != nil {
				return err
			}
			if err := fn(cli, cmd.Context(), args[0]); err != nil {
				return err
			}
			if rf.jsonOut {
				return writeJSONOut(stdout, map[string]any{"ok": true, "id": args[0]})
			}
			_, _ = fmt.Fprintf(stdout, "%s: %s\n", use, args[0])
			return nil
		},
	}
}

func newRemoveCmd(rf *rootFlags, stdout io.Writer) *cobra.Command {
	var deleteFiles bool
	cmd := &cobra.Command{
		Use:     "rm <id>",
		Aliases: []string{"delete"},
		Short:   "Remove a download",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cli, err := connectClient(cmd.Context(), *rf)
			if err != nil {
				return err
			}
			if err := cli.Delete(cmd.Context(), args[0], deleteFiles); err != nil {
				return err
			}
			if rf.jsonOut {
				return writeJSONOut(stdout, map[string]any{"deleted": args[0]})
			}
			_, _ = fmt.Fprintf(stdout, "removed: %s\n", args[0])
			return nil
		},
	}
	cmd.Flags().BoolVar(&deleteFiles, "delete-files", false, "Delete tracked files on disk")
	return cmd
}

func newLogsCmd(rf *rootFlags, stdout io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "logs <id>",
		Short: "Print recent log lines for a download",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cli, err := connectClient(cmd.Context(), *rf)
			if err != nil {
				return err
			}
			logs, err := cli.Logs(cmd.Context(), args[0], 0)
			if err != nil {
				return err
			}
			if rf.jsonOut {
				return writeJSONOut(stdout, logs)
			}
			for _, l := range logs {
				_, _ = fmt.Fprintln(stdout, l.Line)
			}
			return nil
		},
	}
}

func newConfigCmd(rf *rootFlags, stdout io.Writer) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Inspect config.toml path or active daemon configuration",
	}
	cmd.AddCommand(
		&cobra.Command{
			Use:   "path",
			Short: "Print config.toml and database paths",
			RunE: func(_ *cobra.Command, _ []string) error {
				paths, err := storage.ResolvePaths(rf.configPath)
				if err != nil {
					return err
				}
				if rf.jsonOut {
					return writeJSONOut(stdout, paths)
				}
				_, _ = fmt.Fprintf(stdout, "config: %s\ndb: %s\nsocket: %s\n", paths.ConfigFile, paths.DBFile, paths.SocketPath)
				return nil
			},
		},
		&cobra.Command{
			Use:   "get",
			Short: "Print active daemon config (secrets masked)",
			RunE: func(cmd *cobra.Command, _ []string) error {
				cli, err := connectClient(cmd.Context(), *rf)
				if err != nil {
					return err
				}
				cfg, err := cli.Config(cmd.Context())
				if err != nil {
					return err
				}
				return writeJSONOut(stdout, cfg)
			},
		},
	)
	return cmd
}

func newDaemonCmd(name, version string, rf *rootFlags, stdout io.Writer) *cobra.Command {
	var (
		host          string
		port          int
		token         string
		tlsCert       string
		tlsKey        string
		tlsSelfSigned bool
		rpcURL        string
		rpcSecret     string
		idleTimeout   int
	)
	cmd := &cobra.Command{
		Use:   "daemon",
		Short: "Manage the single-instance DlBits daemon",
	}
	runDaemon := func(cmd *cobra.Command, _ []string) error {
		ctx, stop := signal.NotifyContext(cmd.Context(), syscall.SIGTERM, syscall.SIGHUP, syscall.SIGINT)
		defer stop()

		paths, err := storage.ResolvePaths(rf.configPath)
		if err != nil {
			return err
		}
		lock, err := storage.AcquireLock(paths.LockFile)
		if err != nil {
			return err
		}
		defer func() { _ = lock.Release() }()

		store := storage.NewStore(paths)
		cfg, err := store.LoadConfig()
		if err != nil {
			return err
		}
		if rpcURL != "" {
			cfg.Aria2.ExternalRPCURL = rpcURL
		}
		if rpcSecret != "" {
			cfg.Aria2.ExternalRPCSecret = rpcSecret
		}
		if cmd.Flags().Changed("idle-timeout") {
			cfg.General.IdleExitSeconds = idleTimeout
		}

		db, warn, err := storage.OpenDB(paths.DBFile)
		if err != nil {
			return err
		}
		defer func() { _ = db.Close() }()
		if warn != "" {
			_, _ = fmt.Fprintf(os.Stderr, "%s: %s\n", name, warn)
		}

		a2 := aria2.NewEngine("", paths.SessionFile)
		bi := builtin.NewEngine()
		yt := ytdlp.NewEngine("", "", "")
		actor := app.NewActor(app.Options{
			Config:        cfg,
			Store:         store,
			DB:            db,
			Engines:       []engine.Engine{a2, bi, yt},
			Prober:        yt,
			HealthRefresh: yt,
		})
		if err := actor.Start(ctx); err != nil {
			return err
		}

		effToken := token
		if effToken == "" {
			effToken = os.Getenv("DLBITS_TOKEN")
		}
		runCtx, cancelRun := context.WithCancel(ctx)
		defer cancelRun()

		srv, err := server.New(actor, server.Options{
			Program:       name,
			Version:       version,
			Addr:          net.JoinHostPort(host, strconv.Itoa(port)),
			SocketPath:    paths.SocketPath,
			Token:         effToken,
			TLSCertFile:   tlsCert,
			TLSKeyFile:    tlsKey,
			TLSSelfSigned: tlsSelfSigned,
			TLSStateDir:   filepath.Join(paths.DataDir, "tls"),
			Stdout:        stdout,
			OnShutdown:    cancelRun,
		})
		if err != nil {
			_ = actor.Shutdown(context.Background())
			return err
		}

		// Idle auto-exit controller.
		if cfg.General.IdleExitSeconds > 0 {
			go func() {
				var idleSince time.Time
				ticker := time.NewTicker(5 * time.Second)
				defer ticker.Stop()
				for {
					select {
					case <-runCtx.Done():
						return
					case <-ticker.C:
						if actor.HasActiveJobs() || srv.SSEClientCount() > 0 {
							idleSince = time.Time{}
							continue
						}
						if idleSince.IsZero() {
							idleSince = time.Now()
							continue
						}
						if time.Since(idleSince) >= time.Duration(cfg.General.IdleExitSeconds)*time.Second {
							cancelRun()
							return
						}
					}
				}
			}()
		}

		// Write descriptor after listener starts binding.
		go func() {
			time.Sleep(100 * time.Millisecond)
			addr := srv.BoundAddr()
			scheme := "http"
			if (tlsCert != "" && tlsKey != "") || tlsSelfSigned {
				scheme = "https"
			}
			_ = daemon.WriteDescriptor(paths.RuntimeStateFile, daemon.Descriptor{
				PID:        os.Getpid(),
				URL:        scheme + "://" + addr,
				SocketPath: paths.SocketPath,
				Token:      srv.Token(),
				Version:    version,
				StartedAt:  time.Now().UTC(),
			})
		}()
		defer daemon.RemoveDescriptor(paths.RuntimeStateFile)

		err = srv.Run(runCtx)
		shutCtx, cancelShut := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancelShut()
		_ = actor.Shutdown(shutCtx)
		return err
	}

	addServeFlags := func(c *cobra.Command, defaultPort int) {
		c.Flags().StringVar(&host, "host", server.DefaultHost, "Bind host")
		c.Flags().IntVar(&port, "port", defaultPort, "Bind port (0 for ephemeral)")
		c.Flags().StringVar(&token, "token", "", "Bearer auth token (auto-generated if omitted)")
		c.Flags().StringVar(&tlsCert, "tls-cert", "", "TLS certificate file")
		c.Flags().StringVar(&tlsKey, "tls-key", "", "TLS private key file")
		c.Flags().BoolVar(&tlsSelfSigned, "tls-self-signed", false, "Generate/use a local self-signed TLS cert")
		c.Flags().StringVar(&rpcURL, "rpc-url", "", "External aria2c RPC URL")
		c.Flags().StringVar(&rpcSecret, "rpc-secret", "", "External aria2c RPC secret")
		c.Flags().IntVar(&idleTimeout, "idle-timeout", core.DefaultIdleExitSeconds, "Idle exit seconds (0 disables)")
	}

	runCmd := &cobra.Command{Use: "run", Short: "Run the daemon in the foreground", RunE: runDaemon}
	addServeFlags(runCmd, 0)
	serveCmd := &cobra.Command{Use: "serve", Short: "Serve /api/v1 HTTP/TLS + Delta SSE", RunE: runDaemon}
	addServeFlags(serveCmd, server.DefaultPort)

	statusCmd := &cobra.Command{
		Use:   "status",
		Short: "Check daemon status",
		RunE: func(cmd *cobra.Command, _ []string) error {
			paths, err := storage.ResolvePaths(rf.configPath)
			if err != nil {
				return err
			}
			desc, err := daemon.ReadDescriptor(paths.RuntimeStateFile)
			if err != nil {
				return fmt.Errorf("daemon not running")
			}
			if rf.jsonOut {
				return writeJSONOut(stdout, desc)
			}
			_, _ = fmt.Fprintf(stdout, "running (pid=%d, url=%s, version=%s)\n", desc.PID, desc.URL, desc.Version)
			return nil
		},
	}

	stopCmd := &cobra.Command{
		Use:   "stop",
		Short: "Gracefully stop the running local daemon",
		RunE: func(cmd *cobra.Command, _ []string) error {
			paths, err := storage.ResolvePaths(rf.configPath)
			if err != nil {
				return err
			}
			desc, err := daemon.ReadDescriptor(paths.RuntimeStateFile)
			if err != nil {
				return nil
			}
			cli := client.New(client.Options{BaseURL: desc.URL, SocketPath: desc.SocketPath, Token: desc.Token})
			return cli.ShutdownDaemon(cmd.Context())
		},
	}

	startCmd := &cobra.Command{
		Use:   "start",
		Short: "Ensure the local background daemon is running",
		RunE: func(cmd *cobra.Command, _ []string) error {
			paths, err := storage.ResolvePaths(rf.configPath)
			if err != nil {
				return err
			}
			_, desc, err := daemon.EnsureRunning(cmd.Context(), paths, rf.configPath)
			if err != nil {
				return err
			}
			if rf.jsonOut {
				return writeJSONOut(stdout, desc)
			}
			_, _ = fmt.Fprintf(stdout, "started (pid=%d, url=%s)\n", desc.PID, desc.URL)
			return nil
		},
	}

	cmd.AddCommand(runCmd, serveCmd, startCmd, stopCmd, statusCmd)
	return cmd
}

func writeJSONOut(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}
