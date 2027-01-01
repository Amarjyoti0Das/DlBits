package app

import (
	"context"
	"errors"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
	"github.com/Amarjyoti0Das/DlBits/internal/engine/ytdlp"
	"github.com/Amarjyoti0Das/DlBits/internal/storage"
)

var (
	ErrNotFound           = errors.New("download not found")
	ErrLocalPathForbidden = errors.New("local torrent and metalink paths are only allowed on loopback requests")
	errManagerStopped     = errors.New("manager is stopped")
	errYtDlpUnavailable   = errors.New("yt-dlp engine unavailable")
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
	UpdateYtDlp(ctx context.Context) (core.APIYtDlpUpdateResponse, error)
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
	GetDownload(id string) (core.Download, bool)
	CanDeleteFiles(id string) bool
	CanDeleteFilesBatch(ids []string) map[string]bool
}

type EventStreamService interface {
	EventsSince(lastSeq uint64) ([]core.DomainEvent, uint64, bool)
}

type PowerFeaturesService interface {
	Rules() []core.RoutingRule
	SetRules(rules []core.RoutingRule) error
	Schedules() []core.BandwidthSchedule
	SetSchedules(schedules []core.BandwidthSchedule) error
	Hooks() []core.HookConfig
	SetHooks(hooks []core.HookConfig) error
	SetJobSpeedLimit(id string, bytesPerSec int64) error
	ProbePlaylist(ctx context.Context, rawURL string) (core.PlaylistProbeResult, error)
}

type StorageBackend interface {
	LoadHistory() ([]core.Download, error)
	SaveHistory(items []core.Download) error
	SaveConfig(cfg core.Config) error
	EnsureSessionFile() error
	DeleteJobFiles(dir string, files []string) error
}

type IncrementalStorageBackend interface {
	SaveHistoryDelta(upserts []core.Download, priorities map[string]int, deletes []string) (bool, error)
}

type YtDlpBackend interface {
	CheckHealth() YtDlpHealth
	Probe(ctx context.Context, rawURL string, cfg core.Config) (core.ProbeResult, error)
	Resolve(ctx context.Context, rawURL string, media core.MediaOptions, cfg core.Config) (ytdlp.ResolvedMedia, error)
	FFmpegPath() (string, error)
}

type fastHealthChecker interface {
	CheckHealthFast() YtDlpHealth
}

type ytDlpUpdater interface {
	CheckLatestVersion(ctx context.Context) (string, error)
	Update(ctx context.Context) (updated bool, message string, err error)
}

type ytDlpFirstUpdateMarker interface {
	YtDlpFirstUpdateDone() bool
	MarkYtDlpFirstUpdateDone() error
}

type ytDlpAdapter struct {
	runner *ytdlp.Runner
}

func (a *ytDlpAdapter) CheckHealthFast() YtDlpHealth {
	if a.runner == nil {
		return YtDlpHealth{
			Message:       "yt-dlp runner not configured",
			FFmpegMessage: "ffmpeg not configured",
		}
	}
	ytOK, ytMsg, ffOK, ffMsg, a2BinOK := a.runner.CheckHealthFast()
	return YtDlpHealth{
		Available:       ytOK,
		Message:         ytMsg,
		FFmpegAvailable: ffOK,
		FFmpegMessage:   ffMsg,
		Aria2OnPath:     a2BinOK,
	}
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

func (a *ytDlpAdapter) Resolve(ctx context.Context, rawURL string, media core.MediaOptions, cfg core.Config) (ytdlp.ResolvedMedia, error) {
	if a.runner == nil {
		return ytdlp.ResolvedMedia{}, errors.New("yt-dlp runner not configured")
	}
	return a.runner.Resolve(ctx, rawURL, media, cfg)
}

func (a *ytDlpAdapter) FFmpegPath() (string, error) {
	if a.runner == nil {
		return "", errors.New("yt-dlp runner not configured")
	}
	return a.runner.FFmpegPath()
}

func (a *ytDlpAdapter) CheckLatestVersion(ctx context.Context) (string, error) {
	if a.runner == nil {
		return "", errors.New("yt-dlp runner not configured")
	}
	return a.runner.CheckLatestVersion(ctx)
}

func (a *ytDlpAdapter) Update(ctx context.Context) (bool, string, error) {
	if a.runner == nil {
		return false, "yt-dlp runner not configured", errors.New("yt-dlp runner not configured")
	}
	return a.runner.Update(ctx)
}

func NewYtDlpAdapter(r *ytdlp.Runner) YtDlpBackend {
	return &ytDlpAdapter{runner: r}
}

var (
	_ Service            = (*Manager)(nil)
	_ EventStreamService = (*Manager)(nil)
	_ StorageBackend     = (*storage.Store)(nil)
)
