// Package modals defines a typed modal stack for the Charm TUI.
package modals

import (
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/Amarjyoti0Das/DlBits/internal/tui/theme"
)

// Result signals what a modal wants the parent AppModel to do.
type Result struct {
	Close     bool
	SubmitURL string
	ConfirmID string
	CycleHint string
}

// Modal is implemented by all stacked overlay dialogs.
type Modal interface {
	Title() string
	Update(msg tea.Msg) (Modal, Result, tea.Cmd)
	View(s theme.Styles, width int) string
}

// Stack holds zero or more stacked modals (top of slice is active).
type Stack []Modal

func (st *Stack) Push(m Modal) { *st = append(*st, m) }
func (st *Stack) Pop() Modal {
	if len(*st) == 0 {
		return nil
	}
	top := (*st)[len(*st)-1]
	*st = (*st)[:len(*st)-1]
	return top
}
func (st Stack) Top() Modal {
	if len(st) == 0 {
		return nil
	}
	return st[len(st)-1]
}
func (st Stack) Empty() bool { return len(st) == 0 }

// AddModal collects a URL, magnet, torrent, or batch file path to enqueue.
type AddModal struct {
	input textinput.Model
}

// NewAddModal constructs a focused AddModal.
func NewAddModal() *AddModal {
	ti := textinput.New()
	ti.Placeholder = "https://..., magnet:?..., or /path/to/urls.txt"
	ti.CharLimit = 2048
	ti.Focus()
	return &AddModal{input: ti}
}

func (m *AddModal) Title() string { return "Add Download" }

func (m *AddModal) Update(msg tea.Msg) (Modal, Result, tea.Cmd) {
	if kp, ok := msg.(tea.KeyPressMsg); ok {
		switch kp.String() {
		case "esc":
			return m, Result{Close: true}, nil
		case "enter":
			val := strings.TrimSpace(m.input.Value())
			if val == "" {
				return m, Result{Close: true}, nil
			}
			return m, Result{Close: true, SubmitURL: val}, nil
		}
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, Result{}, cmd
}

func (m *AddModal) View(s theme.Styles, width int) string {
	boxW := width - 8
	if boxW > 72 {
		boxW = 72
	}
	if boxW < 30 {
		boxW = 30
	}
	m.input.SetWidth(boxW - 6)
	body := s.Header.Render(m.Title()) + "\n\n" + m.input.View() + "\n\n" + s.StatusBar.Render("Enter: enqueue  Esc: cancel")
	return s.ModalBox.Width(boxW).Render(body)
}

// HelpModal shows keybindings for the Charm TUI.
type HelpModal struct{}

func (h *HelpModal) Title() string { return "DlBits Help" }

func (h *HelpModal) Update(msg tea.Msg) (Modal, Result, tea.Cmd) {
	if kp, ok := msg.(tea.KeyPressMsg); ok {
		switch kp.String() {
		case "esc", "?", "q", "enter":
			return h, Result{Close: true}, nil
		}
	}
	return h, Result{}, nil
}

func (h *HelpModal) View(s theme.Styles, _ int) string {
	lines := []string{
		s.Header.Render("DlBits Keybindings"),
		"",
		"a       Add URL / magnet / .torrent / .txt batch",
		"j/k     Move selection down / up",
		"1-5     Switch tabs (All, Running, Pending, Completed, Failed)",
		"o / O   Cycle sort column / reverse sort direction",
		"p       Pause / resume selected download",
		"c       Cancel selected download",
		"r       Retry selected failed/canceled download",
		"x       Delete selected download (list only)",
		"i       Toggle inspector / log tail",
		"t       Cycle theme",
		"?       Toggle help",
		"q       Quit TUI (daemon keeps running active jobs)",
	}
	return s.ModalBox.Render(strings.Join(lines, "\n"))
}

// ConfirmQuitModal prompts before quitting when active jobs exist in the daemon.
type ConfirmQuitModal struct{}

func (c *ConfirmQuitModal) Title() string { return "Quit TUI" }

func (c *ConfirmQuitModal) Update(msg tea.Msg) (Modal, Result, tea.Cmd) {
	if kp, ok := msg.(tea.KeyPressMsg); ok {
		switch kp.String() {
		case "y", "enter":
			return c, Result{Close: true, ConfirmID: "quit"}, nil
		case "n", "esc":
			return c, Result{Close: true}, nil
		}
	}
	return c, Result{}, nil
}

func (c *ConfirmQuitModal) View(s theme.Styles, _ int) string {
	body := s.Header.Render("Quit TUI?") + "\n\n" +
		"Downloads continue running in the background daemon.\n\n" +
		s.StatusBar.Render("y/Enter: quit  n/Esc: cancel")
	return s.ModalBox.Render(body)
}
