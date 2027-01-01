package engine

import (
	"context"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

type Downloader interface {
	AddURI(ctx context.Context, uri string, opts map[string]string) (string, error)
	AddTorrent(ctx context.Context, torrentPath string, opts map[string]string) (string, error)
	AddTorrentData(ctx context.Context, data []byte, opts map[string]string) (string, error)
	AddMetalink(ctx context.Context, metalinkPath string, opts map[string]string) (string, error)
	TellActive(ctx context.Context) ([]core.Download, error)
	TellWaiting(ctx context.Context, offset, num int) ([]core.Download, error)
	TellStopped(ctx context.Context, offset, num int) ([]core.Download, error)
	Pause(ctx context.Context, gid string) error
	Unpause(ctx context.Context, gid string) error
	ForceRemove(ctx context.Context, gid string) error
	RemoveDownloadResult(ctx context.Context, gid string) error
	ChangePosition(ctx context.Context, gid string, pos int, how string) (int, error)
	ChangeGlobalOption(ctx context.Context, opts map[string]string) error
	GetGlobalStat(ctx context.Context) (core.GlobalStats, error)
	SaveSession(ctx context.Context) error
}

type MediaResolver interface {
	Probe(ctx context.Context, rawURL string, cfg core.Config) (core.ProbeResult, error)
	ProbePlaylist(ctx context.Context, rawURL string, cfg core.Config) (core.PlaylistProbeResult, error)
	CheckLatestVersion(ctx context.Context) (string, error)
	Update(ctx context.Context) (updated bool, message string, err error)
}

type PostProcessor interface {
	FFmpegPath() (string, error)
}
