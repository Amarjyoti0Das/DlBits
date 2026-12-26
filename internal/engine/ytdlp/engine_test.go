package ytdlp

import (
	"slices"
	"testing"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func TestBuildArgsSingleProcess(t *testing.T) {
	eng := NewEngine("/usr/bin/yt-dlp", "/usr/bin/aria2c", "/usr/bin/ffmpeg")
	cfg := core.DefaultConfig("/tmp/dl")
	cfg.General.GlobalDownloadLimit = "2M"
	job := core.Job{
		ID: "yt-1",
		Spec: core.JobSpec{
			Source:     "https://youtube.com/watch?v=abc",
			SourceKind: core.SourceMediaURL,
			Engine:     core.EngineYtDlp,
			Dir:        "/tmp/dl",
			OutputName: "myvideo.mp4",
			Media: core.MediaOptions{
				Preset:             core.Preset1080p,
				Subtitles:          true,
				UseAria2Downloader: true,
			},
		},
	}
	args := eng.BuildArgs(job, cfg)
	for _, required := range []string{"--concurrent-fragments", "--limit-rate", "2M", "--write-subs", "--", job.Spec.Source} {
		if !slices.Contains(args, required) {
			t.Fatalf("expected arg %q in %v", required, args)
		}
	}
}
