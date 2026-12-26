package app

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

const hookTimeout = 30 * time.Second

// RunPostDownloadHook executes the configured post-download command asynchronously
// with safe DLBITS_* environment variables so shell injection is avoided.
func RunPostDownloadHook(hookCmd string, job core.Job) {
	cmdStr := strings.TrimSpace(hookCmd)
	if cmdStr == "" {
		return
	}
	fields := strings.Fields(cmdStr)
	if len(fields) == 0 {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), hookTimeout)
		defer cancel()
		cmd := exec.CommandContext(ctx, fields[0], fields[1:]...)
		cmd.Env = append(os.Environ(),
			"DLBITS_JOB_ID="+job.ID,
			"DLBITS_TITLE="+job.Title,
			"DLBITS_DIR="+job.Spec.Dir,
			"DLBITS_FILES="+strings.Join(job.Files, string(os.PathListSeparator)),
			"DLBITS_STATUS="+string(job.Status),
			"DLBITS_ENGINE="+string(job.Spec.Engine),
		)
		_ = cmd.Run()
	}()
}
