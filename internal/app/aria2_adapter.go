package app

import (
	"context"
	"errors"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
	"github.com/Amarjyoti0Das/DlBits/internal/engine"
	enginearia2 "github.com/Amarjyoti0Das/DlBits/internal/engine/aria2"
)

type Aria2Client interface {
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

type Aria2Backend interface {
	Start(ctx context.Context, cfg core.Config, sessionPath string) (Aria2Client, core.EngineHealth, error)
	Shutdown(ctx context.Context) error
	DetachAndWatch() error
	IsExternal() bool
	Version() string
}

type aria2Adapter struct {
	daemon *enginearia2.Daemon
}

func NewAria2Adapter(d *enginearia2.Daemon) Aria2Backend {
	return &aria2Adapter{daemon: d}
}

func (a *aria2Adapter) Version() string {
	if a.daemon == nil {
		return ""
	}
	return a.daemon.Version()
}

func (a *aria2Adapter) Start(ctx context.Context, cfg core.Config, sessionPath string) (Aria2Client, core.EngineHealth, error) {
	if a.daemon == nil {
		return nil, core.EngineHealth{
			Aria2Available: false,
			Aria2External:  false,
			Aria2Message:   "aria2 daemon not configured",
		}, errors.New("aria2 daemon not configured")
	}
	return a.daemon.Start(ctx, cfg, sessionPath)
}

func (a *aria2Adapter) Shutdown(ctx context.Context) error {
	if a.daemon == nil {
		return nil
	}
	return a.daemon.Shutdown(ctx)
}

func (a *aria2Adapter) DetachAndWatch() error {
	if a.daemon == nil {
		return nil
	}
	return a.daemon.DetachAndWatch()
}

func (a *aria2Adapter) IsExternal() bool {
	if a.daemon == nil {
		return false
	}
	return a.daemon.IsExternal()
}

func aria2StartFailureMessage(health core.EngineHealth, err error) string {
	msg := core.SanitizeText(health.Aria2Message)
	if msg == "" {
		msg = core.SanitizeText(err.Error())
	}
	return msg
}

var (
	_ Aria2Client       = (*enginearia2.Client)(nil)
	_ engine.Downloader = (*enginearia2.Client)(nil)
)
