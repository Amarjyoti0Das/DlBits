package app

import (
	"context"
	"os/exec"
	"runtime"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

// SendDesktopNotification emits a best-effort OS notification when a job finishes or fails.
func SendDesktopNotification(job core.Job) {
	title := "DlBits"
	body := job.Title
	if body == "" {
		body = core.ShortID(job.ID)
	}
	switch job.Status {
	case core.StatusCompleted:
		title = "Download completed"
	case core.StatusFailed:
		title = "Download failed"
		if job.ErrorMessage != "" {
			body += ": " + job.ErrorMessage
		}
	default:
		return
	}

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		switch runtime.GOOS {
		case "linux":
			if bin, err := exec.LookPath("notify-send"); err == nil {
				_ = exec.CommandContext(ctx, bin, title, body).Run()
			}
		case "darwin":
			if bin, err := exec.LookPath("osascript"); err == nil {
				script := `display notification "` + escapeAppleScript(body) + `" with title "` + escapeAppleScript(title) + `"`
				_ = exec.CommandContext(ctx, bin, "-e", script).Run()
			}
		}
	}()
}

func escapeAppleScript(s string) string {
	out := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == '"' || s[i] == '\\' {
			out = append(out, '\\')
		}
		out = append(out, s[i])
	}
	return string(out)
}
