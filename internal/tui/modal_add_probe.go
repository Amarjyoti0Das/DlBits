package tui

import (
	"context"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func (m *Model) addDetectionBadge() (string, string) {
	raw := m.addRawInput()
	if strings.TrimSpace(raw) == "" {
		return "[detect: waiting for input]", badgeKindMuted
	}
	lines := core.ParseBatchLines(raw)
	if len(lines) == 0 {
		return "[detect: waiting for input]", badgeKindMuted
	}
	if len(lines) > 1 {
		return "[batch: " + strconv.Itoa(len(lines)) + " entries]", badgeKindWarn
	}
	if core.IsBatchFilePath(lines[0]) {
		return "[batch file: .txt]", badgeKindWarn
	}
	kind, eng, err := core.ClassifySource(lines[0], m.add.engine)
	if err != nil {
		return "[detect: invalid source]", badgeKindErr
	}
	prefix := string(core.EngineAuto)
	switch m.add.engine {
	case core.EngineAria2:
		prefix = core.Aria2Binary
	case core.EngineYtDlp:
		prefix = "ytdlp"
	}
	return "[" + prefix + " -> " + string(eng) + " (" + string(kind) + ")]", badgeKindOK
}

func (m *Model) addSingleClassifiedSource() (core.SourceKind, core.Engine, string, bool) {
	lines := core.ParseBatchLines(m.addRawInput())
	if len(lines) != 1 || core.IsBatchFilePath(lines[0]) {
		return "", "", "", false
	}
	eng := m.addEffectiveEngine()
	if eng != core.EngineYtDlp && eng != core.EngineAria2 {
		return "", "", "", false
	}
	kind, _, err := core.ClassifySource(lines[0], eng)
	if err != nil {
		return "", "", "", false
	}
	return kind, eng, lines[0], true
}

func (m *Model) addRenameEligible() bool {
	kind, eng, _, ok := m.addSingleClassifiedSource()
	if !ok {
		return false
	}
	if eng == core.EngineAria2 {
		return kind == core.SourceHTTP
	}
	return kind == core.SourceMediaURL
}

func (m *Model) addProbeNameEligible() bool {
	kind, _, _, ok := m.addSingleClassifiedSource()
	if !ok {
		return false
	}
	return kind == core.SourceMediaURL || kind == core.SourceHTTP || kind == core.SourceTorrentFile || kind == core.SourceMagnet
}

func (m *Model) scheduleAddNameFetch() tea.Cmd {
	m.add.cancelProbe()
	m.add.nameEdited = false
	m.add.bestRes = ""
	m.add.probe = nil
	m.add.directMeta = nil
	eligible := m.addRenameEligible()
	probeEligible := m.addProbeNameEligible()
	suggested := ""
	url := ""
	lines := core.ParseBatchLines(m.addRawInput())
	if len(lines) == 1 {
		url = lines[0]
	}
	if eligible && url != "" {
		suggested = core.FileNameFromURL(url)
	}
	m.add.nameInput.SetValue(suggested)
	m.add.nameInput.CursorEnd()
	if !probeEligible {
		m.syncAddNameVisibility()
		return nil
	}
	return nameProbeCmd(m.add.probeGen, url)
}

func (m *Model) syncAddNameVisibility() {
	if m.addRenameEligible() {
		return
	}
	m.add.cancelProbe()
	for _, f := range m.addVisibleFields() {
		if f == m.add.focus {
			return
		}
	}
	m.add.focus = addFieldURL
	m.syncAddFocus()
}

func (m Model) startAddNameProbe(gen uint64, rawURL string) (Model, tea.Cmd) {
	if gen != m.add.probeGen || m.modal != modalAdd || m.add.probing || m.add.nameEdited || !m.addProbeNameEligible() {
		return m, nil
	}
	lines := core.ParseBatchLines(m.addRawInput())
	if len(lines) != 1 || strings.TrimSpace(lines[0]) != strings.TrimSpace(rawURL) {
		return m, nil
	}
	if m.addEffectiveEngine() == core.EngineYtDlp && m.add.playlist {
		return m, nil
	}
	probeCtx, probeCancel := context.WithCancel(context.Background())
	m.add.probeCancel = probeCancel
	m.add.probing = true
	m.add.probeIntent = probeIntentName
	m.add.inlineMsg = "Fetching file details..."
	m.add.inlineIsErr = false
	if m.addEffectiveEngine() == core.EngineYtDlp {
		return m, tea.Batch(probeMediaCmd(probeCtx, m.svc, rawURL, gen, probeIntentName), m.ensureSpinnerCmd())
	}
	return m, tea.Batch(directMetadataProbeCmd(probeCtx, m.svc, rawURL, gen), m.ensureSpinnerCmd())
}

func (m Model) triggerProbe() (tea.Model, tea.Cmd) {
	if m.addEffectiveEngine() != core.EngineYtDlp {
		m.add.inlineMsg = "Fetch formats is available for yt-dlp media."
		m.add.inlineIsErr = true
		return m, nil
	}
	if m.add.playlist {
		m.add.inlineMsg = "Fetch formats is available in Single mode only; playlists use quality presets."
		m.add.inlineIsErr = false
		return m, nil
	}
	if m.add.probing {
		return m, nil
	}
	lines := core.ParseBatchLines(m.addRawInput())
	if len(lines) != 1 {
		m.add.inlineMsg = "Enter a single media URL to fetch formats."
		m.add.inlineIsErr = true
		return m, nil
	}
	url := lines[0]
	m.add.cancelProbe()
	probeCtx, probeCancel := context.WithCancel(context.Background())
	m.add.probeCancel = probeCancel
	m.add.probing = true
	m.add.probeIntent = probeIntentFormats
	gen := m.add.probeGen
	m.add.inlineMsg = core.LabelFetchingFormats
	m.add.inlineIsErr = false
	return m, tea.Batch(probeMediaCmd(probeCtx, m.svc, url, gen, probeIntentFormats), m.ensureSpinnerCmd())
}
