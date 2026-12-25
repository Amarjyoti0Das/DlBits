package cli

import (
	"context"
	"fmt"
	"io"
	"net"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"

	"github.com/Amarjyoti0Dev/DlBits/internal/core"
	"github.com/Amarjyoti0Dev/DlBits/internal/server"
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
	token := strings.TrimSpace(opts.Token)
	if token == "" {
		token = strings.TrimSpace(os.Getenv("DLBITS_TOKEN"))
	}
	if len(opts.Args) > 0 {
		_, _ = fmt.Fprintf(stderr, "%s: serve does not accept positional URL arguments\n", name)
		return 2
	}

	mgr, shutdown, initWarnings, code := setupManager(name, opts, stderr)
	if code != 0 {
		return code
	}
	for _, warning := range initWarnings {
		_, _ = fmt.Fprintf(stderr, "%s: %s\n", name, core.SanitizeText(warning))
	}

	srv, err := server.New(mgr, server.Options{
		Program: name,
		Version: version,
		Addr:    net.JoinHostPort(host, strconv.Itoa(opts.Port)),
		Token:   token,
		Stdout:  stdout,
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
