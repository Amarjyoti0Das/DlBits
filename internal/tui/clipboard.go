package tui

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
	"runtime"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

type pasteTarget int

const (
	pasteTargetQuickURL pasteTarget = iota
	pasteTargetAddModal
)

type clipboardPasteMsg struct {
	target pasteTarget
	text   string
	err    error
}

const clipboardTimeout = 2 * time.Second

var clipboardReader = defaultReadClipboard

func pasteClipboardCmd(target pasteTarget) tea.Cmd {
	reader := clipboardReader
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), clipboardTimeout)
		defer cancel()
		text, err := reader(ctx)
		return clipboardPasteMsg{
			target: target,
			text:   text,
			err:    err,
		}
	}
}

func defaultReadClipboard(ctx context.Context) (string, error) {
	switch runtime.GOOS {
	case "darwin":
		return runClipboardCmd(ctx, "pbpaste")
	case "windows":
		return runClipboardCmd(ctx, "powershell.exe", "-NoProfile", "-Command", "Get-Clipboard")
	default:
		type clipCmd struct {
			name string
			args []string
		}
		candidates := []clipCmd{
			{"wl-paste", []string{"--no-newline"}},
			{"xclip", []string{"-o", "-selection", "clipboard", "-t", "UTF8_STRING"}},
			{"xclip", []string{"-o", "-selection", "clipboard"}},
			{"xsel", []string{"--clipboard", "--output"}},
			{"termux-clipboard-get", nil},
			{"powershell.exe", []string{"-NoProfile", "-Command", "Get-Clipboard"}},
		}
		var lastErr error
		for _, c := range candidates {
			if _, err := exec.LookPath(c.name); err != nil {
				continue
			}
			out, err := runClipboardCmd(ctx, c.name, c.args...)
			if err == nil {
				return out, nil
			}
			lastErr = err
		}
		if lastErr != nil {
			if isEmptyClipboardErr(lastErr) {
				return "", nil
			}
			return "", lastErr
		}
		return "", errors.New("no clipboard tool found (install wl-paste, xclip, or xsel; or use Ctrl+Shift+V)")
	}
}

func isEmptyClipboardErr(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "target string not available") ||
		strings.Contains(msg, "target utf8_string not available") ||
		strings.Contains(msg, "nothing is copied")
}

type limitedClipBuffer struct {
	buf       bytes.Buffer
	limit     int
	truncated bool
}

func (b *limitedClipBuffer) Write(p []byte) (int, error) {
	rem := b.limit - b.buf.Len()
	if rem <= 0 {
		b.truncated = true
		return len(p), nil
	}
	if len(p) > rem {
		b.buf.Write(p[:rem])
		b.truncated = true
		return len(p), nil
	}
	b.buf.Write(p)
	return len(p), nil
}

func runClipboardCmd(ctx context.Context, name string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	stdout := &limitedClipBuffer{limit: core.MaxBodyBytes}
	stderr := &limitedClipBuffer{limit: 4096}
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.buf.String())
		if msg != "" {
			return "", errors.New(msg)
		}
		return "", err
	}
	if stdout.truncated {
		return "", errors.New("clipboard content exceeds size limit")
	}
	return stdout.buf.String(), nil
}
