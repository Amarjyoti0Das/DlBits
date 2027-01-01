package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

type formatPickerState struct {
	probe  core.ProbeResult
	cursor int
	offset int
}

func (m *Model) formatPickerVisibleRows() int {
	return max(4, min(12, m.height-10))
}

func (m *Model) moveFormatCursor(delta int) {
	m.formats.cursor, m.formats.offset = moveViewportCursor(
		m.formats.cursor,
		m.formats.offset,
		len(m.formats.probe.Formats),
		m.formatPickerVisibleRows(),
		delta,
	)
}

func (m *Model) clampFormatOffset() {
	m.moveFormatCursor(0)
}

func (m Model) updateFormatPickerModal(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	total := len(m.formats.probe.Formats)
	switch msg.String() {
	case keyEsc, keyQuit:
		m.modal = modalAdd
		m.syncAddFocus()
		return m, nil
	case keyVimDown, keyDown:
		m.moveFormatCursor(1)
		return m, nil
	case keyVimUp, keyUp:
		m.moveFormatCursor(-1)
		return m, nil
	case keyVimTop, keyHome:
		m.formats.cursor = 0
		m.formats.offset = 0
		return m, nil
	case keyVimEnd, keyEnd:
		if total > 0 {
			m.formats.cursor = total - 1
			m.clampFormatOffset()
		}
		return m, nil
	case keyEnter:
		if total > 0 {
			idx := clampInt(m.formats.cursor, 0, total-1)
			chosen := m.formats.probe.Formats[idx].FormatID
			m.add.formatID = core.SanitizeText(chosen)
			m.add.preset = core.PresetCustom
			m.add.inlineMsg = "Selected format: " + m.add.formatID
			m.add.inlineIsErr = false
		}
		m.modal = modalAdd
		m.syncAddFocus()
		return m, nil
	}
	return m, nil
}

func (m Model) renderFormatPickerModal(h int) string {
	boxW := m.modalBoxWidth()
	innerW := max(20, m.modalInnerWidth(boxW))

	title := core.SanitizeText(m.formats.probe.Title)
	if title == "" {
		title = core.SanitizeText(m.formats.probe.WebpageURL)
	}
	total := len(m.formats.probe.Formats)
	visible := m.formatPickerVisibleRows()
	cur := 0
	off := 0
	end := 0
	if total > 0 {
		cur = clampInt(m.formats.cursor, 0, total-1)
		off = clampInt(m.formats.offset, 0, max(0, total-visible))
		end = min(total, off+visible)
	}

	headerTitle := "Format Picker: " + title
	meta := ""
	if total > visible {
		meta = fmt.Sprintf("(%d-%d/%d)", off+1, end, total)
	}
	body := make([]string, 0, (end-off)+1)

	header := padRightASCII("ID", 8) + " " +
		padRightASCII("EXT", 5) + " " +
		padRightASCII("RES", 11) + " " +
		padLeftASCII("FPS", 4) + " " +
		padLeftASCII("SIZE", 10) + " " +
		padRightASCII("CODECS", 14) + " " +
		"NOTE"
	body = append(body, m.styles.tableHeader.Render(truncateDisplay("  "+header, innerW)))

	if total == 0 {
		body = append(body, m.styles.muted.Render(truncateDisplay("No formats available.", innerW)))
	} else {
		for i := off; i < end; i++ {
			f := m.formats.probe.Formats[i]
			cursor := " "
			if i == cur {
				cursor = "\u276f"
			}
			fps := "-"
			if f.FPS > 0 {
				fps = fmt.Sprintf("%.0f", f.FPS)
			}
			size := "-"
			if f.Filesize > 0 {
				size = core.FormatBytes(f.Filesize)
			}
			codecs := core.SanitizeText(nonEmptyOrDash(f.VCodec) + "/" + nonEmptyOrDash(f.ACodec))
			note := core.SanitizeText(f.FormatNote)
			row := cursor + " " +
				padRightASCII(core.SanitizeText(f.FormatID), 8) + " " +
				padRightASCII(core.SanitizeText(f.Ext), 5) + " " +
				padRightASCII(core.SanitizeText(nonEmptyOrDash(f.Resolution)), 11) + " " +
				padLeftASCII(fps, 4) + " " +
				padLeftASCII(size, 10) + " " +
				padRightASCII(codecs, 14) + " " +
				note
			row = truncateDisplay(row, innerW)
			if i == cur {
				body = append(body, m.styles.menuSelected.Render(padRightASCII(row, innerW)))
			} else {
				body = append(body, row)
			}
		}
	}

	return m.renderModalFrame(headerTitle, meta, body, [][2]string{{"j/k", "move"}, {"Enter", "select"}, {"Esc", "back"}}, boxW, h)
}

func (m Model) clickFormatPicker(y, top int) (tea.Model, tea.Cmd) {
	total := len(m.formats.probe.Formats)
	if total == 0 {
		return m, nil
	}
	row := y - top - (modalFrameHeaderRows + 1)
	if row < 0 {
		return m, nil
	}
	visible := m.formatPickerVisibleRows()
	off := clampInt(m.formats.offset, 0, max(0, total-visible))
	idx := off + row
	if row < visible && idx < total {
		m.formats.cursor = idx
		return m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	}
	return m, nil
}
