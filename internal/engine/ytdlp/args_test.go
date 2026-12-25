package ytdlp

import (
	"os"
	"strings"
	"testing"

	"github.com/Amarjyoti0Dev/DlBits/internal/core"
)

func TestBuildArgsPresetsAndOptions(t *testing.T) {
	r := NewRunner("", "", "")
	baseCfg := core.Config{
		Aria2Split:            6,
		Aria2MaxConnPerServer: 4,
		GlobalDownloadLimit:   "2M",
		ProxyURL:              "http://127.0.0.1",
		UserAgent:             "DlBitsTest/1.0",
		YtDlpAudioFormat:      "opus",
		YtDlpCookiesFile:      "/tmp/default-cookies.txt",
	}
	t.Setenv("SSL_CERT_FILE", "")

	tests := []struct {
		name       string
		job        core.Download
		cfg        core.Config
		aria2BinOK bool
		wantSeqs   [][]string
		absent     []string
		wantErr    bool
	}{
		{
			name: "empty preset defaults to best with aria2 downloader",
			job: core.Download{
				Source: "https://example.com/watch?v=1",
				Dir:    "/tmp/downloads",
				Media: core.MediaOptions{
					UseAria2Downloader: true,
					Subtitles:          true,
				},
			},
			cfg:        baseCfg,
			aria2BinOK: true,
			wantSeqs: [][]string{
				{"--newline", "--no-colors", "--no-quiet", "--progress", "--continue"},
				{"--paths=/tmp/downloads"},
				{"--output=%(title)s.%(ext)s"},
				{"--progress-template=download:DLBITS|%(progress.status)s|%(progress.downloaded_bytes)s|%(progress.total_bytes)s|%(progress.total_bytes_estimate)s|%(progress.speed)s|%(progress.eta)s|%(info.playlist_index)s|%(info.n_entries)s|%(info.title)s"},
				{"--print=after_move:DLBITS_FILE|%(filepath)s"},
				{"-f", "bv*[height<=2160]+ba/b[height<=2160]/bv*+ba/b"},
				{"--no-playlist"},
				{"--downloader=aria2c", "--downloader-args=aria2c:-x 4 -s 6"},
				{"--write-subs", "--write-auto-subs", "--sub-langs=en.*,all"},
				{"--limit-rate=2M"},
				{"--cookies=/tmp/default-cookies.txt"},
				{"--proxy=http://127.0.0.1"},
				{"--user-agent=DlBitsTest/1.0"},
				{"--", "https://example.com/watch?v=1"},
			},
		},
		{
			name: "preset best explicit without aria2 binary",
			job: core.Download{
				Source: "https://example.com/watch?v=2",
				Media: core.MediaOptions{
					Preset:             core.PresetBest,
					UseAria2Downloader: true,
					CookiesFile:        "/tmp/job-cookies.txt",
				},
			},
			cfg:        baseCfg,
			aria2BinOK: false,
			wantSeqs: [][]string{
				{"-f", "bv*[height<=2160]+ba/b[height<=2160]/bv*+ba/b"},
				{"--cookies=/tmp/job-cookies.txt"},
				{"--", "https://example.com/watch?v=2"},
			},
			absent: []string{"--downloader", "--paths"},
		},
		{
			name: "preset 1080p with playlist enabled",
			job: core.Download{
				Source: "https://example.com/playlist?list=1",
				Media: core.MediaOptions{
					Preset:   core.Preset1080p,
					Playlist: true,
				},
			},
			cfg:        core.DefaultConfig("/tmp/dl"),
			aria2BinOK: true,
			wantSeqs: [][]string{
				{"--output=%(playlist_title,playlist)s/%(title)s.%(ext)s"},
				{"-f", "bv*[height<=1080]+ba/b[height<=1080]/bv*+ba/b"},
				{"--yes-playlist"},
				{"--", "https://example.com/playlist?list=1"},
			},
			absent: []string{"--downloader", "--limit-rate", "--proxy", "--user-agent", "--cookies", "--write-subs"},
		},
		{
			name: "preset 2160p selects up to 4k",
			job: core.Download{
				Source: "https://example.com/watch?v=2160",
				Media: core.MediaOptions{
					Preset: core.Preset2160p,
				},
			},
			cfg:        core.DefaultConfig("/tmp/dl"),
			aria2BinOK: false,
			wantSeqs: [][]string{
				{"-f", "bv*[height<=2160]+ba/b[height<=2160]/bv*+ba/b"},
			},
		},
		{
			name: "preset 144p selects up to 144p",
			job: core.Download{
				Source: "https://example.com/watch?v=144",
				Media: core.MediaOptions{
					Preset: core.Preset144p,
				},
			},
			cfg:        core.DefaultConfig("/tmp/dl"),
			aria2BinOK: false,
			wantSeqs: [][]string{
				{"-f", "bv*[height<=144]+ba/b[height<=144]/bv*+ba/b"},
			},
		},
		{
			name: "preset 720p with default downloader counts",
			job: core.Download{
				Source: "https://example.com/watch?v=3",
				Media: core.MediaOptions{
					Preset:             core.Preset720p,
					UseAria2Downloader: true,
				},
			},
			cfg:        core.Config{},
			aria2BinOK: true,
			wantSeqs: [][]string{
				{"-f", "bv*[height<=720]+ba/b[height<=720]/bv*+ba/b"},
				{"--downloader=aria2c", "--downloader-args=aria2c:-x 8 -s 8"},
			},
		},
		{
			name: "preset audio falls back to config audio format",
			job: core.Download{
				Source: "https://example.com/audio/1",
				Media: core.MediaOptions{
					Preset: core.PresetAudio,
				},
			},
			cfg:        baseCfg,
			aria2BinOK: false,
			wantSeqs: [][]string{
				{"-x", "--audio-format=opus"},
			},
		},
		{
			name: "preset audio falls back to mp3 when empty",
			job: core.Download{
				Source: "https://example.com/audio/2",
				Media: core.MediaOptions{
					Preset: core.PresetAudio,
				},
			},
			cfg:        core.Config{},
			aria2BinOK: false,
			wantSeqs: [][]string{
				{"-x", "--audio-format=mp3"},
			},
		},
		{
			name: "preset audio prefers job format",
			job: core.Download{
				Source: "https://example.com/audio/3",
				Media: core.MediaOptions{
					Preset:      core.PresetAudio,
					AudioFormat: "m4a",
				},
			},
			cfg:        baseCfg,
			aria2BinOK: false,
			wantSeqs: [][]string{
				{"-x", "--audio-format=m4a"},
			},
		},
		{
			name: "preset audio rejects unsupported format",
			job: core.Download{
				Source: "https://example.com/audio/4",
				Media: core.MediaOptions{
					Preset:      core.PresetAudio,
					AudioFormat: "flac",
				},
			},
			cfg:     baseCfg,
			wantErr: true,
		},
		{
			name: "preset custom valid format id",
			job: core.Download{
				Source: "https://example.com/watch?v=4",
				Media: core.MediaOptions{
					Preset:   core.PresetCustom,
					FormatID: "137+140",
				},
			},
			cfg: core.Config{},
			wantSeqs: [][]string{
				{"-f", "137+140"},
			},
		},
		{
			name: "preset custom rejects invalid format id",
			job: core.Download{
				Source: "https://example.com/watch?v=5",
				Media: core.MediaOptions{
					Preset:   core.PresetCustom,
					FormatID: "--exec=evil",
				},
			},
			cfg:     core.Config{},
			wantErr: true,
		},
		{
			name: "rejects empty source",
			job: core.Download{
				Source: "   ",
			},
			cfg:     core.Config{},
			wantErr: true,
		},
		{
			name: "rejects leading dash source",
			job: core.Download{
				Source: "-f",
			},
			cfg:     core.Config{},
			wantErr: true,
		},
		{
			name: "rejects invalid rate limit",
			job: core.Download{
				Source: "https://example.com/watch?v=6",
			},
			cfg: core.Config{
				GlobalDownloadLimit: "badlimit",
			},
			wantErr: true,
		},
		{
			name: "rejects unsupported preset",
			job: core.Download{
				Source: "https://example.com/watch?v=7",
				Media: core.MediaOptions{
					Preset: core.MediaPreset("4k"),
				},
			},
			cfg:     core.Config{},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			args, err := r.BuildArgs(tc.job, tc.cfg, tc.aria2BinOK)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got args %q", args)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			for _, seq := range tc.wantSeqs {
				assertArgSequence(t, args, seq...)
			}
			assertArgSequence(t, args, "--no-quiet", "--progress")
			for _, absent := range tc.absent {
				assertArgMissing(t, args, absent)
			}
			if len(args) < 2 || args[len(args)-2] != "--" || args[len(args)-1] != tc.job.Source {
				t.Fatalf("expected trailing -- and source %q, got %q", tc.job.Source, args)
			}
		})
	}
}

func TestOutputTemplatesAndBuildArgsOutputName(t *testing.T) {
	r := NewRunner("", "", "")
	job := core.Download{
		Source: "https://example.com/watch?v=name",
		Dir:    "/tmp/downloads",
		Media: core.MediaOptions{
			Preset:     core.PresetBest,
			OutputName: "My Clip [abc].mp4",
		},
	}
	single, video, audio := outputTemplates(job.Media)
	if single != "My Clip [abc].%(ext)s" || video != "My Clip [abc].fvideo.%(ext)s" || audio != "My Clip [abc].faudio.%(ext)s" {
		t.Fatalf("unexpected templates: %q, %q, %q", single, video, audio)
	}
	args, err := r.BuildArgs(job, core.Config{}, false)
	if err != nil {
		t.Fatalf("BuildArgs failed: %v", err)
	}
	assertArgSequence(t, args, "--output=My Clip [abc].%(ext)s")
	if strings.Contains(strings.Join(args, " "), "%(title)s") {
		t.Fatalf("expected custom output name to replace default template: %q", args)
	}

	job.Media.OutputName = "../../evil%(title)s.mp4"
	single, _, _ = outputTemplates(job.Media)
	if strings.Contains(single, "%(title)s") || strings.ContainsAny(single, "/\\") {
		t.Fatalf("expected sanitized template without path separators or injected fields, got %q", single)
	}
	defaultSingle, _, _ := outputTemplates(core.MediaOptions{})
	if defaultSingle != outputTemplate {
		t.Fatalf("expected default template %q, got %q", outputTemplate, defaultSingle)
	}
}

func TestBuildArgsUsesResolvedEnvAria2Bin(t *testing.T) {
	bin := t.TempDir() + "/libaria2c.so"
	if err := os.WriteFile(bin, []byte("stub"), 0o755); err != nil {
		t.Fatalf("write stub: %v", err)
	}
	t.Setenv("DLBITS_ARIA2_BIN", bin)
	t.Setenv("SSL_CERT_FILE", "")
	r := NewRunner("", "", "")
	args, err := r.BuildArgs(core.Download{
		Source: "https://example.com/watch?v=1",
		Media:  core.MediaOptions{UseAria2Downloader: true},
	}, core.DefaultConfig("/tmp/dl"), true)
	if err != nil {
		t.Fatalf("BuildArgs: %v", err)
	}
	assertArgSequence(t, args, "--downloader="+bin, "--downloader-args=aria2c:-x 8 -s 8")
}

func TestIsAria2Exit22(t *testing.T) {
	if !isAria2Exit22("ERROR: aria2c exited with code 22") {
		t.Fatal("expected exit code 22 detection")
	}
	if isAria2Exit22("ERROR: aria2c exited with code 1") {
		t.Fatal("unexpected match for exit code 1")
	}
}
