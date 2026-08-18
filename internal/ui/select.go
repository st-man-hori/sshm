// Package ui provides small interactive terminal helpers: a filterable
// list selector, a default-prefilled text prompt, and a yes/no confirm.
package ui

import (
	"errors"
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"golang.org/x/term"
)

// ErrCancelled is returned by Select when the user aborts (Esc / Ctrl-C).
var ErrCancelled = errors.New("cancelled")

// Item is one row offered to Select.
type Item struct {
	Label string // primary text, e.g. the host alias
	Sub   string // secondary text, e.g. description or HostName
}

const maxVisibleRows = 10

// Accent picks the highlight color Select renders with, so the three kinds
// of flow read as visually distinct: read-only (connect), state-changing
// (edit), and destructive (remove).
type Accent int

const (
	AccentDefault Accent = iota // connect — read-only
	AccentModify                // edit — changes an existing entry
	AccentWarning               // remove — destructive
)

func (a Accent) color() lipgloss.Color {
	switch a {
	case AccentModify:
		return colorModify
	case AccentWarning:
		return colorWarning
	default:
		return colorAccent
	}
}

// onColor is the selected-row text color for this accent. Orange/yellow are
// light hues, so white text on them reads poorly — black holds contrast
// there, while the violet and blue accents are dark enough for white text
// to work.
func (a Accent) onColor() lipgloss.Color {
	if a == AccentWarning {
		return colorOnWarning
	}
	return colorOnAccent
}

// Colors are fixed (not lipgloss.AdaptiveColor) on purpose: resolving an
// adaptive color queries the terminal's background over OSC 11 and blocks
// for up to 5s if nothing answers (e.g. tmux/screen without passthrough),
// which would make every sshm invocation feel like it hangs.
var (
	colorAccent    = lipgloss.Color("135") // violet — connect
	colorModify    = lipgloss.Color("39")  // sky blue — edit
	colorWarning   = lipgloss.Color("214") // orange — remove
	colorMuted     = lipgloss.Color("8")
	colorOnAccent  = lipgloss.Color("15") // white text on violet/blue
	colorOnWarning = lipgloss.Color("16") // black text on orange

	labelStyle = lipgloss.NewStyle().Bold(true)
	subStyle   = lipgloss.NewStyle().Foreground(colorMuted)
	mutedStyle = lipgloss.NewStyle().Foreground(colorMuted).Italic(true)
	helpStyle  = lipgloss.NewStyle().Foreground(colorMuted)
)

type accentStyles struct {
	prompt   lipgloss.Style
	pointer  lipgloss.Style
	cursor   lipgloss.Style
	selected lipgloss.Style
}

func stylesFor(accent Accent) accentStyles {
	c := accent.color()
	return accentStyles{
		prompt:   lipgloss.NewStyle().Bold(true).Foreground(c),
		pointer:  lipgloss.NewStyle().Bold(true).Foreground(c),
		cursor:   lipgloss.NewStyle().Foreground(c),
		selected: lipgloss.NewStyle().Bold(true).Foreground(accent.onColor()).Background(c).Padding(0, 1),
	}
}

type selectModel struct {
	items    []Item
	prompt   string
	styles   accentStyles
	query    string
	cursor   int
	filtered []int
	chosen   int
	err      error
}

func newSelectModel(items []Item, prompt string, accent Accent) *selectModel {
	m := &selectModel{items: items, prompt: prompt, styles: stylesFor(accent), chosen: -1}
	m.filter()
	return m
}

func (m *selectModel) filter() {
	q := strings.ToLower(m.query)
	idxs := make([]int, 0, len(m.items))
	for i, it := range m.items {
		if q == "" || strings.Contains(strings.ToLower(it.Label+" "+it.Sub), q) {
			idxs = append(idxs, i)
		}
	}
	m.filtered = idxs
	if m.cursor >= len(m.filtered) {
		m.cursor = 0
	}
}

func (m *selectModel) Init() tea.Cmd { return nil }

func (m *selectModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	keyMsg, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}

	switch keyMsg.Type {
	case tea.KeyCtrlC, tea.KeyEsc:
		m.err = ErrCancelled
		return m, tea.Quit
	case tea.KeyEnter:
		if len(m.filtered) == 0 || m.cursor >= len(m.filtered) {
			return m, nil
		}
		m.chosen = m.filtered[m.cursor]
		return m, tea.Quit
	case tea.KeyUp, tea.KeyCtrlP:
		if m.cursor > 0 {
			m.cursor--
		}
	case tea.KeyDown, tea.KeyCtrlN:
		if m.cursor < len(m.filtered)-1 && m.cursor < maxVisibleRows-1 {
			m.cursor++
		}
	case tea.KeyBackspace:
		if len(m.query) > 0 {
			runes := []rune(m.query)
			m.query = string(runes[:len(runes)-1])
			m.cursor = 0
			m.filter()
		}
	case tea.KeyCtrlU:
		m.query = ""
		m.cursor = 0
		m.filter()
	case tea.KeyRunes:
		m.query += string(keyMsg.Runes)
		m.cursor = 0
		m.filter()
	}
	return m, nil
}

func (m *selectModel) View() string {
	var b strings.Builder

	b.WriteString(m.styles.prompt.Render(m.prompt))
	b.WriteString("\n")

	b.WriteString(m.styles.pointer.Render("❯ "))
	b.WriteString(m.query)
	b.WriteString(m.styles.cursor.Render("█"))
	b.WriteString("\n\n")

	if len(m.filtered) == 0 {
		b.WriteString(mutedStyle.Render("  no matches"))
		b.WriteString("\n")
	}

	for i, idx := range m.filtered {
		if i >= maxVisibleRows {
			b.WriteString(mutedStyle.Render(fmt.Sprintf("  … %d more", len(m.filtered)-maxVisibleRows)))
			b.WriteString("\n")
			break
		}

		it := m.items[idx]
		if i == m.cursor {
			line := it.Label
			if it.Sub != "" {
				line += "  " + it.Sub
			}
			b.WriteString(m.styles.pointer.Render("❯ "))
			b.WriteString(m.styles.selected.Render(line))
		} else {
			line := labelStyle.Render(it.Label)
			if it.Sub != "" {
				line += "  " + subStyle.Render(it.Sub)
			}
			b.WriteString("  ")
			b.WriteString(line)
		}
		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(helpStyle.Render("↑/↓ move   enter select   esc cancel"))

	return b.String()
}

// Select shows an interactive, type-to-filter list and returns the index
// of the chosen item within items (not within the filtered view).
func Select(items []Item, prompt string, accent Accent) (int, error) {
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return -1, errors.New("this command requires an interactive terminal")
	}

	m := newSelectModel(items, prompt, accent)
	finalModel, err := tea.NewProgram(m).Run()
	if err != nil {
		return -1, err
	}

	fm := finalModel.(*selectModel)
	if fm.err != nil {
		return -1, fm.err
	}
	if fm.chosen < 0 {
		return -1, ErrCancelled
	}
	return fm.chosen, nil
}
