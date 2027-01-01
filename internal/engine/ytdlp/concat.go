package ytdlp

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
	"github.com/Amarjyoti0Das/DlBits/internal/engine/procutil"
)

func formatConcatList(segments []string) (string, error) {
	var b strings.Builder
	for _, seg := range segments {
		clean := strings.TrimSpace(seg)
		if clean == "" {
			continue
		}
		abs, err := filepath.Abs(clean)
		if err != nil {
			return "", fmt.Errorf("resolve segment path %q: %w", seg, err)
		}
		escaped := strings.ReplaceAll(filepath.ToSlash(abs), "'", `'\''`)
		fmt.Fprintf(&b, "file '%s'\n", escaped)
	}
	if b.Len() == 0 {
		return "", errors.New("no segment files to concatenate")
	}
	return b.String(), nil
}

func ffmpegConcatArgs(listPath, outputPath string) []string {
	args := []string{
		"-y", "-nostats",
		"-f", "concat",
		"-safe", "0",
		"-i", safeFFmpegPath(listPath),
		"-c", "copy",
	}
	if targetVideoExt(outputPath) == "mp4" {
		args = append(args, "-movflags", "+faststart")
	}
	return append(args, safeFFmpegPath(outputPath))
}

func ConcatSegments(ctx context.Context, ffmpegPath string, segments []string, outputPath string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if strings.TrimSpace(ffmpegPath) == "" {
		return errors.New("ffmpeg path is required")
	}
	if strings.TrimSpace(outputPath) == "" {
		return errors.New("output path is required")
	}
	listContent, err := formatConcatList(segments)
	if err != nil {
		return err
	}

	tmpDir := filepath.Dir(outputPath)
	listFile, err := os.CreateTemp(tmpDir, "dlbits-concat-*.txt")
	if err != nil {
		return fmt.Errorf("create concat list: %w", err)
	}
	listPath := listFile.Name()
	defer func() { _ = os.Remove(listPath) }()

	if _, err := listFile.WriteString(listContent); err != nil {
		_ = listFile.Close()
		return fmt.Errorf("write concat list: %w", err)
	}
	if err := listFile.Close(); err != nil {
		return fmt.Errorf("close concat list: %w", err)
	}

	outBuf := procutil.NewLimitedBuffer(maxMergeOutputBytes)
	cmd := exec.Command(ffmpegPath, ffmpegConcatArgs(listPath, outputPath)...)
	cmd.Stdout = outBuf
	cmd.Stderr = outBuf
	procutil.ConfigureGroup(cmd)

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("ffmpeg concat failed: %w", err)
	}
	if waitErr := waitWithContextCancel(ctx, cmd); waitErr != nil {
		removeFiles(outputPath)
		tail := core.SanitizeText(strings.TrimSpace(string(outBuf.Bytes())))
		if tail != "" {
			return fmt.Errorf("ffmpeg concat failed: %w: %s", waitErr, tail)
		}
		return fmt.Errorf("ffmpeg concat failed: %w", waitErr)
	}
	return nil
}
