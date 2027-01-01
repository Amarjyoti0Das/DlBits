package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Amarjyoti0Das/DlBits/internal/app"
	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

type subEventMsg struct{}

type spinnerTickMsg struct {
	gen uint64
}

type toastClearMsg struct {
	seq uint64
}

type addResultMsg struct {
	gen   uint64
	added []core.Download
	err   error
}

type actionResultMsg struct {
	label string
	err   error
}

type probeIntent int

const (
	probeIntentFormats probeIntent = iota
	probeIntentName
)

type probeResultMsg struct {
	gen    uint64
	intent probeIntent
	result core.ProbeResult
	err    error
}

type addNameProbeMsg struct {
	gen uint64
	url string
}

type settingsResultMsg struct {
	gen uint64
	cfg core.Config
	err error
}

type themeSaveMsg struct {
	err error
}

type ytDlpUpdateResultMsg struct {
	res core.APIYtDlpUpdateResponse
	err error
}

func waitForSubCmd(ch <-chan struct{}) tea.Cmd {
	if ch == nil {
		return nil
	}
	return func() tea.Msg {
		_, ok := <-ch
		if !ok {
			return nil
		}
		return subEventMsg{}
	}
}

func spinnerTickCmd(gen uint64) tea.Cmd {
	return tea.Tick(spinnerInterval, func(time.Time) tea.Msg {
		return spinnerTickMsg{gen: gen}
	})
}

func addCmd(svc app.Service, req core.AddRequest, gen uint64) tea.Cmd {
	return func() tea.Msg {
		if svc == nil {
			return addResultMsg{gen: gen}
		}
		added, err := svc.Add(req)
		return addResultMsg{gen: gen, added: added, err: err}
	}
}

func nameProbeCmd(gen uint64, rawURL string) tea.Cmd {
	return tea.Tick(nameProbeDelay, func(time.Time) tea.Msg {
		return addNameProbeMsg{gen: gen, url: rawURL}
	})
}

func probeMediaCmd(ctx context.Context, svc app.Service, rawURL string, gen uint64, intent probeIntent) tea.Cmd {
	return func() tea.Msg {
		if svc == nil {
			return probeResultMsg{gen: gen, intent: intent}
		}
		if ctx == nil {
			ctx = context.Background()
		}
		probeCtx, cancel := context.WithTimeout(ctx, probeTimeout)
		defer cancel()
		res, err := svc.ProbeMedia(probeCtx, rawURL)
		return probeResultMsg{gen: gen, intent: intent, result: res, err: err}
	}
}

type addMetaProbeResultMsg struct {
	gen      uint64
	fileName string
	size     int64
	summary  string
	err      error
}

func directMetadataProbeCmd(ctx context.Context, svc app.Service, rawURL string, gen uint64) tea.Cmd {
	return func() tea.Msg {
		if svc == nil {
			return addMetaProbeResultMsg{gen: gen}
		}
		if ctx == nil {
			ctx = context.Background()
		}
		probeCtx, cancel := context.WithTimeout(ctx, probeTimeout)
		defer cancel()
		meta, err := svc.ProbeDirect(probeCtx, rawURL)
		if err != nil {
			return addMetaProbeResultMsg{gen: gen, err: err}
		}
		var parts []string
		if meta.FileName != "" {
			parts = append(parts, meta.FileName)
		}
		if meta.Size > 0 {
			parts = append(parts, core.FormatBytes(meta.Size))
		}
		return addMetaProbeResultMsg{
			gen:      gen,
			fileName: meta.FileName,
			size:     meta.Size,
			summary:  strings.Join(parts, " \u00b7 "),
		}
	}
}

func actionCmd(label string, fn func() error) tea.Cmd {
	return func() tea.Msg {
		err := fn()
		return actionResultMsg{label: label, err: err}
	}
}

func countActionCmd(verb string, fn func() (int, error)) tea.Cmd {
	return func() tea.Msg {
		n, err := fn()
		return actionResultMsg{label: fmt.Sprintf("%s %d download(s)", verb, n), err: err}
	}
}

func updateConfigCmd(svc app.Service, cfg core.Config, gen uint64) tea.Cmd {
	return func() tea.Msg {
		if svc == nil {
			return settingsResultMsg{gen: gen, cfg: cfg}
		}
		err := svc.UpdateConfig(cfg)
		return settingsResultMsg{gen: gen, cfg: cfg, err: err}
	}
}

func saveThemeCmd(svc app.Service, cfg core.Config) tea.Cmd {
	return func() tea.Msg {
		if svc == nil {
			return themeSaveMsg{}
		}
		err := svc.UpdateConfig(cfg)
		return themeSaveMsg{err: err}
	}
}

func updateYtDlpCmd(svc app.Service) tea.Cmd {
	return func() tea.Msg {
		if svc == nil {
			return ytDlpUpdateResultMsg{err: fmt.Errorf("service unavailable")}
		}
		res, err := svc.UpdateYtDlp(context.Background())
		return ytDlpUpdateResultMsg{res: res, err: err}
	}
}
