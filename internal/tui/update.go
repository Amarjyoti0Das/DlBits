package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/Amarjyoti0Dev/DlBits/internal/core"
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

	switch key {
	case "q":
		return m.requestQuit()

	case "m", ":":
		m.initPalette()
		m.modal = modalPalette
		return m, nil

	case "?":
		return m.openHelpModal()

	case "s":
		return m.openSettingsModal()

	case "t":
		return m, m.cycleThemeCmd()

	case "o":
		m.cycleNextSort()
		return m, m.setToast("Sorted by "+m.sortLabel(), toastInfo)

	case "O":
		m.toggleSortDir()
		return m, m.setToast("Sorted by "+m.sortLabel(), toastInfo)

	case "u":
		return m.focusQuickURL()

	case "v", "ctrl+v":
		return m.pasteQuickURL()

	case "a":
		return m.openAddModal()

	case "/":
		return m.focusSearch()

	case "j", "down":
		items := m.filteredDownloads()
		if len(items) > 0 && m.selected < len(items)-1 {
			m.selected++
			m.logScroll = 0
		}
		m.clampSelection()
		return m, nil

	case "k", "up":
		if m.selected > 0 {
			m.selected--
			m.logScroll = 0
		}
		m.clampSelection()
		return m, nil

	case "g", "home":
		m.selected = 0
		m.logScroll = 0
		m.clampSelection()
		return m, nil

	case "G", "end":
		items := m.filteredDownloads()
		if len(items) > 0 {
			m.selected = len(items) - 1
			m.logScroll = 0
		}
		m.clampSelection()
		return m, nil

	case "esc":
		if m.searchInput.Value() != "" {
			m.searchInput.SetValue("")
			m.selected = 0
			m.tableOffset = 0
			m.clampSelection()
		}
		return m, nil

	case "h", "left":
		n := len(dashboardTabDefs)
		m.switchTab(tabID((int(m.tab) + n - 1) % n))
		return m, nil

	case "l", "right":
		m.switchTab(tabID((int(m.tab) + 1) % len(dashboardTabDefs)))
		return m, nil

	case "1":
		m.switchTab(tabAll)
		return m, nil
	case "2":
		m.switchTab(tabActive)
		return m, nil
	case "3":
		m.switchTab(tabQueued)
		return m, nil
	case "4":
		m.switchTab(tabDone)
		return m, nil
	case "5":
		m.switchTab(tabFailed)
		return m, nil

	case "i", "enter":
		return m.toggleInspector()

	case " ":
		if dl, ok := m.selectedDownload(); ok && len(dl.Subfiles) > 1 {
			if m.collapsed == nil {
				m.collapsed = make(map[string]bool)
			}
			m.collapsed[dl.ID] = !m.collapsed[dl.ID]
		}
		return m, nil

	case "[":
		m.scrollInspectorLog(1)
		return m, nil

	case "]":
		m.scrollInspectorLog(-1)
		return m, nil

	case "pgup":
		if m.inspectorOpen {
			m.scrollInspectorLog(1)
			return m, nil
		}
		step := max(1, m.tableBodyHeight()-1)
		m.selected = max(0, m.selected-step)
		m.logScroll = 0
		m.clampSelection()
		return m, nil

	case "pgdown":
		if m.inspectorOpen {
			m.scrollInspectorLog(-1)
			return m, nil
		}
		items := m.filteredDownloads()
		if len(items) > 0 {
			step := max(1, m.tableBodyHeight()-1)
			m.selected = min(len(items)-1, m.selected+step)
			m.logScroll = 0
			m.clampSelection()
		}
		return m, nil

	case "p":
		return m.actionTogglePause()

	case "c":
		return m.actionCancel()

	case "r":
		return m.actionRetry()

	case "x":
		return m.actionDelete()

	case "X":
		return m.actionClear()

	case "R":
		return m.actionRetryAllFailed()

	case "K":
		return m.actionMovePriority(-1)

	case "J":
		return m.actionMovePriority(1)
	}

	return m, nil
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
