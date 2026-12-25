package cli

import (
	"context"
	"fmt"
	"io"
	"os/signal"
	"strings"
	"syscall"

	"github.com/Amarjyoti0Dev/DlBits/internal/core"
	"github.com/Amarjyoti0Dev/DlBits/internal/engine/aria2"
)

func runWatchAria2(programName string, stdin io.Reader, stderr io.Writer) int {
	raw, err := io.ReadAll(io.LimitReader(stdin, core.WatcherMaxLineBytes))
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "%s: internal watcher read failed: %s\n", programName, core.SanitizeText(err.Error()))
		return 1
	}
	lines := strings.Split(strings.TrimRight(string(raw), "\r\n"), "\n")
	endpoint := ""
	secret := ""
	if len(lines) >= 1 {
		endpoint = strings.TrimSpace(lines[0])
	}
	if len(lines) >= 2 {
		secret = strings.TrimRight(lines[1], "\r")
	}
	if endpoint == "" {
		_, _ = fmt.Fprintf(stderr, "%s: internal watcher requires RPC endpoint\n", programName)
		return 2
	}
	watchCtx, watchStop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGHUP, syscall.SIGINT)
	defer watchStop()
	if err := aria2.WatchUntilIdle(watchCtx, endpoint, secret); err != nil {
		_, _ = fmt.Fprintf(stderr, "%s: internal watcher failed: %s\n", programName, core.SanitizeText(err.Error()))
		return 1
	}
	return 0
}
