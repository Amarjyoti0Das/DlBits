package cli

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
	"github.com/Amarjyoti0Das/DlBits/internal/daemon"
	"github.com/Amarjyoti0Das/DlBits/internal/server"
)

func runServe(name, version string, opts cliOptions, stdout, stderr io.Writer) int {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGHUP, syscall.SIGINT)
	defer stop()
	return startServe(ctx, name, version, opts, stdout, stderr)
}

func startServe(ctx context.Context, name, version string, opts cliOptions, stdout, stderr io.Writer) int {
	host := strings.TrimSpace(opts.Host)
	if host == "" {
		_, _ = fmt.Fprintf(stderr, "%s: serve host cannot be empty\n", name)
		return 2
	}
	if opts.Port < 0 || opts.Port > 65535 {
		_, _ = fmt.Fprintf(stderr, "%s: serve port must be between 0 and 65535\n", name)
		return 2
	}
	if opts.IdleTimeout < 0 {
		_, _ = fmt.Fprintf(stderr, "%s: serve idle-timeout cannot be negative\n", name)
		return 2
	}
	token := strings.TrimSpace(opts.Token)
	if len(opts.Args) > 0 {
		_, _ = fmt.Fprintf(stderr, "%s: serve does not accept positional URL arguments\n", name)
		return 2
	}

	mgr, paths, shutdown, initWarnings, code := setupManager(name, opts, stderr)
	if code != 0 {
		return code
	}
	for _, warning := range initWarnings {
		_, _ = fmt.Fprintf(stderr, "%s: %s\n", name, core.SanitizeText(warning))
	}

	idleTimeout := opts.IdleTimeout
	var onReady func(boundAddr string)
	if opts.Managed {
		if token == "" {
			var err error
			token, err = daemon.GenerateToken()
			if err != nil {
				shutdown()
				_, _ = fmt.Fprintf(stderr, "%s: %s\n", name, core.SanitizeText(err.Error()))
				return 1
			}
		}
		if !opts.IdleTimeoutSet {
			idleTimeout = daemon.DefaultManagedIdleTimeout
		}
		pid := os.Getpid()
		configPath := paths.ConfigFile
		rpcURL := strings.TrimSpace(opts.RPCURL)
		onReady = func(boundAddr string) {
			st := daemon.State{
				URL:        "http://" + boundAddr + core.APIPrefix,
				Token:      token,
				PID:        pid,
				Version:    version,
				ConfigPath: configPath,
				RPCURL:     rpcURL,
			}
			if err := daemon.WriteState(paths.DaemonStateFile, st); err != nil {
				_, _ = fmt.Fprintf(stderr, "%s: failed to write daemon state: %s\n", name, core.SanitizeText(err.Error()))
			}
		}
		defer daemon.RemoveState(paths.DaemonStateFile, pid)
	}

	var logger *slog.Logger
	var logOut io.Writer = stderr
	if opts.Managed {
		if lw, lwErr := daemon.OpenRotatingLog(paths.DaemonLogFile, daemon.DefaultMaxLogBytes); lwErr == nil {
			defer func() { _ = lw.Close() }()
			logOut = lw
		}
		logger = slog.New(slog.NewJSONHandler(logOut, nil))
	} else {
		logger = slog.New(slog.NewTextHandler(stderr, nil))
	}

	srv, err := server.New(mgr, server.Options{
		Program:         name,
		Version:         version,
		Addr:            net.JoinHostPort(host, strconv.Itoa(opts.Port)),
		Token:           token,
		Stdout:          stdout,
		Logger:          logger,
		IdleTimeout:     idleTimeout,
		AllowShutdown:   opts.Managed,
		AllowShellHooks: opts.AllowShellHooks,
		Managed:         opts.Managed,
		PID:             os.Getpid(),
		OnReady:         onReady,
	})
	if err != nil {
		shutdown()
		_, _ = fmt.Fprintf(stderr, "%s: %s\n", name, core.SanitizeText(err.Error()))
		return 2
	}

	if err := mgr.Start(ctx); err != nil {
		_, _ = fmt.Fprintf(stderr, "%s: start failed: %s\n", name, core.SanitizeText(err.Error()))
		shutdown()
		return 1
	}

	runErr := srv.Run(ctx)
	shutdown()
	if runErr != nil {
		_, _ = fmt.Fprintf(stderr, "%s: serve failed: %s\n", name, core.SanitizeText(runErr.Error()))
		return 1
	}
	return 0
}
