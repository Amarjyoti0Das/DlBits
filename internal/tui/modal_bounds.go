package tui

import (
	"github.com/charmbracelet/lipgloss"
)

const modalFrameHeaderRows = 3

func (m Model) currentModalBox() string {
	switch m.modal {
	case modalAdd:
		return m.renderAddModal(m.height)
	case modalFormatPicker:
		return m.renderFormatPickerModal(m.height)
	case modalSettings:
		return m.renderSettingsModal(m.height)
	case modalDelete:
		return m.renderDeleteModal()
	case modalClear:
		return m.renderClearModal()
	case modalQuit:
		return m.renderQuitModal()
	case modalHelp:
		return m.renderHelpModal(m.height)
	case modalPalette:
		return m.renderPaletteModal(m.height)
	default:
		return ""
	}
}

func (m Model) currentModalBounds() (left, top, boxW, boxH int, ok bool) {
	box := m.currentModalBox()
	if box == "" {
		return 0, 0, 0, 0, false
	}
	boxW = lipgloss.Width(box)
	boxH = lipgloss.Height(box)
	left = max(0, (max(1, m.width)-boxW)/2)
	top = max(0, (max(1, m.height)-boxH)/2)
	return left, top, boxW, boxH, true
}
