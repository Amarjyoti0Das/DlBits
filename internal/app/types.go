package app

import (
	"context"
	"errors"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
	"github.com/Amarjyoti0Das/DlBits/internal/engine/ytdlp"
	"github.com/Amarjyoti0Das/DlBits/internal/storage"
)

var (
	ErrNotFound         = errors.New("download not found")
	errManagerStopped   = errors.New("manager is stopped")
	errYtDlpUnavailable = errors.New("yt-dlp engine unavailable")
)

type Snapshot struct {
	Downloads []core.Download
	Stats     core.GlobalStats
	Health    core.EngineHealth
	Config    core.Config
}

type YtDlpHealth struct {
	Available       bool
	Message         string
	FFmpegAvailable bool
	FFmpegMessage   string
	Aria2OnPath     bool
}

type Service interface {
	Snapshot() Snapshot
	Subscribe() <-chan struct{}
	Unsubscribe(ch <-chan struct{})
	Add(req core.AddRequest) ([]core.Download, error)
	ProbeMedia(ctx context.Context, rawURL string) (core.ProbeResult, error)
	ProbeDirect(ctx context.Context, rawURL string) (core.DirectMetadata, error)
	RefreshHealth()
	Pause(id string) error
	Resume(id string) error
	Cancel(id string) error
	Retry(id string) error
	Remove(id string, deleteFiles bool) error
	ClearByStatus(statuses ...core.Status) (int, error)
	RetryAllFailed() (int, error)
	MovePriority(id string, delta int) error
	UpdateConfig(cfg core.Config) error
	HasActiveJobs() bool
	HasDownload(id string) bool
	CanDeleteFiles(id string) bool
	CanDeleteFilesBatch(ids []string) map[string]bool
}

type StorageBackend interface {
	LoadHistory() ([]core.Download, error)
	SaveHistory(items []core.Download) error
	SaveConfig(cfg core.Config) error
	EnsureSessionFile() error
	DeleteJobFiles(dir string, files []string) error
}

type YtDlpHandle interface {
	Pause() error
	Cancel() error
	Wait() error
}

type YtDlpBackend interface {
	CheckHealth() YtDlpHealth
	Probe(ctx context.Context, rawURL string, cfg core.Config) (core.ProbeResult, error)
	Start(ctx context.Context, job core.Download, cfg core.Config, aria2BinOK bool, cb ytdlp.Callbacks) (YtDlpHandle, error)
}

type ytDlpAdapter struct {
	runner *ytdlp.Runner
}

func (a *ytDlpAdapter) CheckHealth() YtDlpHealth {
	if a.runner == nil {
		return YtDlpHealth{
			Message:       "yt-dlp runner not configured",
			FFmpegMessage: "ffmpeg not configured",
		}
	}
	ytOK, ytMsg, ffOK, ffMsg, a2BinOK := a.runner.CheckHealth()
	return YtDlpHealth{
		Available:       ytOK,
		Message:         ytMsg,
		FFmpegAvailable: ffOK,
		FFmpegMessage:   ffMsg,
		Aria2OnPath:     a2BinOK,
	}
}

func (a *ytDlpAdapter) Probe(ctx context.Context, rawURL string, cfg core.Config) (core.ProbeResult, error) {
	if a.runner == nil {
		return core.ProbeResult{}, errors.New("yt-dlp runner not configured")
	}
	return a.runner.Probe(ctx, rawURL, cfg)
}

func (a *ytDlpAdapter) Start(ctx context.Context, job core.Download, cfg core.Config, aria2BinOK bool, cb ytdlp.Callbacks) (YtDlpHandle, error) {
	if a.runner == nil {
		return nil, errors.New("yt-dlp runner not configured")
	}
	return a.runner.Start(ctx, job, cfg, aria2BinOK, cb)
}

func NewYtDlpAdapter(r *ytdlp.Runner) YtDlpBackend {
	return &ytDlpAdapter{runner: r}
}

var (
	_ Service        = (*Manager)(nil)
	_ StorageBackend = (*storage.Store)(nil)
)
