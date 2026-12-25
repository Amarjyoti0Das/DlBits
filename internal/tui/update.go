package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = max(1, msg.Width)
		m.height = max(1, msg.Height)
		m.resizeInputs()
		m.clampSelection()
		m.clampSettingsOffset()
		m.clampFormatOffset()
		m.clampPaletteOffset()
		return m, nil

	case subEventMsg, spinnerTickMsg, toastClearMsg, addResultMsg, actionResultMsg,
		probeResultMsg, addNameProbeMsg, addMetaProbeResultMsg, settingsResultMsg, themeSaveMsg:
		return m.handleAsyncMsg(msg)

	case clipboardPasteMsg:
		return m.handleClipboardPaste(msg)

	case tea.MouseMsg:
		return m.updateMouse(msg)

	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			if m.modal == modalQuit || m.svc == nil || !m.svc.HasActiveJobs() {
				return m, m.quitCmd()
			}
			m.add.cancelProbe()
			m.urlActive = false
			m.searchActive = false
			m.blurAllInputs()
			m.modal = modalQuit
			return m, nil
		}
		switch m.modal {
		case modalAdd:
			return m.updateAddModal(msg)
		case modalFormatPicker:
			return m.updateFormatPickerModal(msg)
		case modalSettings:
			return m.updateSettingsModal(msg)
		case modalDelete:
			return m.updateDeleteModal(msg)
		case modalClear:
			return m.updateClearModal(msg)
		case modalQuit:
			return m.updateQuitModal(msg)
		case modalHelp:
			return m.updateHelpModal(msg)
		case modalPalette:
			return m.updatePaletteModal(msg)
		default:
			if m.urlActive {
				return m.updateQuickURL(msg)
			}
			if m.searchActive {
				return m.updateSearch(msg)
			}
			return m.updateNormal(msg)
		}
	}

	return m, nil
}

func (m *Model) resizeInputs() {
	urlInputW, _, _ := m.quickURLBarLayout(max(40, m.width))
	setInputWidth(&m.quickURLInput, max(8, urlInputW-lipgloss.Width(m.quickURLInput.Prompt)-1), quickURLPlaceholder)

	searchW := max(12, m.width-12)
	setInputWidth(&m.searchInput, searchW, "Search title, URL, ID, engine")

	addW := m.modalInputWidth()
	setInputWidth(&m.add.urlInput, addW, addURLPlaceholder)
	setInputWidth(&m.add.dirInput, addW, addDirPlaceholder)
	setInputWidth(&m.add.nameInput, addW, addNamePlaceholder)

	setW := m.settingsInputWidth()
	for i, spec := range settingsFieldSpecs {
		if spec.isToggle {
			continue
		}
		if ti, ok := m.settings.inputs[i]; ok {
			setInputWidth(&ti, setW, spec.placeholder)
			m.settings.inputs[i] = ti
		}
	}
	palW := max(16, min(68, m.modalBoxWidth())-8)
	setInputWidth(&m.palette.input, palW, "Type a command...")
}

func (m *Model) blurAllInputs() {
	m.quickURLInput.Blur()
	m.searchInput.Blur()
	m.palette.input.Blur()
	m.add.urlInput.Blur()
	m.add.dirInput.Blur()
	m.add.nameInput.Blur()
	for i, ti := range m.settings.inputs {
		ti.Blur()
		m.settings.inputs[i] = ti
	}
}

func (m Model) updateNormal(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	m.clearToast()
	if msg.Paste {
		m.searchActive = false
		m.searchInput.Blur()
		m.urlActive = true
		m.quickURLInput.Focus()
		return m.applyPastedText(pasteTargetQuickURL, string(msg.Runes))
	}
	key := msg.String()
	if next, cmd, handled := m.handleNormalViewKey(key); handled {
		return next, cmd
	}
	if next, cmd, handled := m.handleNormalNavKey(key); handled {
		return next, cmd
	}
	if next, cmd, handled := m.handleNormalActionKey(key); handled {
		return next, cmd
	}
	return m, nil
}

func (m Model) handleNormalViewKey(key string) (tea.Model, tea.Cmd, bool) {
	switch key {
	case "q":
		next, cmd := m.requestQuit()
		return next, cmd, true
	case "m", ":":
		m.initPalette()
		m.modal = modalPalette
		return m, nil, true
	case "?":
		next, cmd := m.openHelpModal()
		return next, cmd, true
	case "s":
		next, cmd := m.openSettingsModal()
		return next, cmd, true
	case "t":
		return m, m.cycleThemeCmd(), true
	case "o":
		m.cycleNextSort()
		return m, m.setToast("Sorted by "+m.sortLabel(), toastInfo), true
	case "O":
		m.toggleSortDir()
		return m, m.setToast("Sorted by "+m.sortLabel(), toastInfo), true
	case "u":
		next, cmd := m.focusQuickURL()
		return next, cmd, true
	case "v", "ctrl+v":
		next, cmd := m.pasteQuickURL()
		return next, cmd, true
	case "a":
		next, cmd := m.openAddModal()
		return next, cmd, true
	case "/":
		next, cmd := m.focusSearch()
		return next, cmd, true
	case "i", "enter":
		next, cmd := m.toggleInspector()
		return next, cmd, true
	}
	return m, nil, false
}

func (m Model) handleNormalNavKey(key string) (tea.Model, tea.Cmd, bool) {
	switch key {
	case "j", "down":
		m.moveSelection(1)
	case "k", "up":
		m.moveSelection(-1)
	case "g", "home":
		m.selected = 0
		m.logScroll = 0
		m.clampSelection()
	case "G", "end":
		items := m.filteredDownloads()
		if len(items) > 0 {
			m.selected = len(items) - 1
			m.logScroll = 0
		}
		m.clampSelection()
	case "esc":
		if m.searchInput.Value() != "" {
			m.searchInput.SetValue("")
			m.selected = 0
			m.tableOffset = 0
			m.clampSelection()
		}
	case "h", "left":
		n := len(dashboardTabDefs)
		m.switchTab(tabID((int(m.tab) + n - 1) % n))
	case "l", "right":
		m.switchTab(tabID((int(m.tab) + 1) % len(dashboardTabDefs)))
	case "1":
		m.switchTab(tabAll)
	case "2":
		m.switchTab(tabActive)
	case "3":
		m.switchTab(tabQueued)
	case "4":
		m.switchTab(tabDone)
	case "5":
		m.switchTab(tabFailed)
	case " ":
		if dl, ok := m.selectedDownload(); ok && len(dl.Subfiles) > 1 {
			if m.collapsed == nil {
				m.collapsed = make(map[string]bool)
			}
			m.collapsed[dl.ID] = !m.collapsed[dl.ID]
		}
	case "[":
		m.scrollInspectorLog(1)
	case "]":
		m.scrollInspectorLog(-1)
	case "pgup":
		if m.inspectorOpen {
			m.scrollInspectorLog(1)
		} else {
			m.moveSelection(-max(1, m.tableBodyHeight()-1))
		}
	case "pgdown":
		if m.inspectorOpen {
			m.scrollInspectorLog(-1)
		} else {
			m.moveSelection(max(1, m.tableBodyHeight()-1))
		}
	default:
		return m, nil, false
	}
	return m, nil, true
}

func (m Model) handleNormalActionKey(key string) (tea.Model, tea.Cmd, bool) {
	switch key {
	case "p":
		next, cmd := m.actionTogglePause()
		return next, cmd, true
	case "c":
		next, cmd := m.actionCancel()
		return next, cmd, true
	case "r":
		next, cmd := m.actionRetry()
		return next, cmd, true
	case "x":
		next, cmd := m.actionDelete()
		return next, cmd, true
	case "X":
		next, cmd := m.actionClear()
		return next, cmd, true
	case "R":
		next, cmd := m.actionRetryAllFailed()
		return next, cmd, true
	case "K":
		next, cmd := m.actionMovePriority(-1)
		return next, cmd, true
	case "J":
		next, cmd := m.actionMovePriority(1)
		return next, cmd, true
	}
	return m, nil, false
}

func (m *Model) cycleThemeCmd() tea.Cmd {
	next := cycleSlice(core.ThemeNames(), m.themeName, 1)
	m.applyTheme(next)
	m.snap.Config.Theme = next
	toastCmd := m.setToast("Theme: "+next, toastInfo)
	if m.svc == nil {
		return toastCmd
	}
	cfg := m.snap.Config
	cfg.Theme = next
	return tea.Batch(toastCmd, saveThemeCmd(m.svc, cfg))
}

func (m *Model) moveSelection(delta int) {
	items := m.filteredDownloads()
	if len(items) == 0 {
		m.clampSelection()
		return
	}
	next := clampInt(m.selected+delta, 0, len(items)-1)
	if next != m.selected {
		m.selected = next
		m.logScroll = 0
	}
	m.clampSelection()
}

func (m *Model) switchTab(tab tabID) {
	m.tab = tab
	m.selected = 0
	m.tableOffset = 0
	m.logScroll = 0
	m.clampSelection()
}

func cycleSlice[T comparable](items []T, cur T, delta int) T {
	if len(items) == 0 {
		return cur
	}
	idx := 0
	for i, item := range items {
		if item == cur {
			idx = i
			break
		}
	}
	idx = (idx + delta + len(items)) % len(items)
	return items[idx]
}

func shortID(id string) string {
	return core.ShortID(core.SanitizeText(id))
}
