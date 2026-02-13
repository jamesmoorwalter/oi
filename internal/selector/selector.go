package selector

import (
	"fmt"
	"io"
	"oi/internal/resolver"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	mainPrimary   = lipgloss.Color("#7D56F4")
	mainAccent    = lipgloss.Color("#04B575")
	mainDim       = lipgloss.Color("#626262")
	mainHighlight = lipgloss.Color("#FFD54F")

	fullContainerStyle = lipgloss.NewStyle().Margin(1, 2)
	titleLabelStyle    = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#FFF")).
				Background(mainPrimary).
				Padding(0, 1).
				Bold(true)

	checkpointIconStyle = lipgloss.NewStyle().Foreground(mainAccent)
	folderIconStyle     = lipgloss.NewStyle().Foreground(mainDim)

	activeItemStyle = lipgloss.NewStyle().
			Foreground(mainPrimary).
			Bold(true).
			PaddingLeft(1)

	inactiveItemStyle = lipgloss.NewStyle().
				PaddingLeft(3)

	pathStyle = lipgloss.NewStyle().
			Foreground(mainDim).
			Italic(true)

	helpStyle = lipgloss.NewStyle().
			Foreground(mainDim).
			MarginTop(1).
			Italic(true)
)

type navState struct {
	choices []resolver.Match
	cursor  int
	title   string
}

type model struct {
	resolver *resolver.Resolver
	choices  []resolver.Match
	cursor   int
	selected *resolver.Match
	aborted  bool
	history  []navState
	title    string
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q", "esc":
			m.aborted = true
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			} else {
				m.cursor = len(m.choices) - 1
			}
		case "down", "j":
			if m.cursor < len(m.choices)-1 {
				m.cursor++
			} else {
				m.cursor = 0
			}
		case "enter":
			m.selected = &m.choices[m.cursor]
			return m, tea.Quit

		// Drill down / Enter directory
		case "right", "l":
			if len(m.choices) == 0 {
				return m, nil
			}
			sel := m.choices[m.cursor]
			// Only drill down if it's a directory (which currently all matches are effectively)
			// Check if we can list it
			newChoices, err := m.resolver.ListDirectory(sel.Path)
			if err == nil && len(newChoices) > 0 {
				// Push to history
				m.history = append(m.history, navState{
					choices: m.choices,
					cursor:  m.cursor,
					title:   m.title,
				})
				// Update state
				m.choices = newChoices
				m.cursor = 0
				m.title = sel.Label // Update title to folder name
			}

		// Go back
		case "left", "h":
			if len(m.history) > 0 {
				// Pop from history
				prev := m.history[len(m.history)-1]
				m.history = m.history[:len(m.history)-1]

				m.choices = prev.choices
				m.cursor = prev.cursor
				m.title = prev.title
			}

		// Numeric selection (1-9)
		default:
			if len(msg.String()) == 1 {
				r := msg.String()[0]
				if r >= '1' && r <= '9' {
					idx := int(r - '1')
					if idx < len(m.choices) {
						m.selected = &m.choices[idx]
						return m, tea.Quit
					}
				}
			}
		}
	}
	return m, nil
}

func (m model) View() string {
	s := strings.Builder{}

	// Header
	headerTitle := "Where to?"
	if m.title != "" {
		headerTitle = m.title
	}
	s.WriteString(titleLabelStyle.Render(" OI ") + " " + lipgloss.NewStyle().Foreground(mainPrimary).Render(headerTitle) + "\n\n")

	for i, choice := range m.choices {
		var icon string
		if choice.IsCheckpoint {
			icon = checkpointIconStyle.Render("📍")
		} else {
			icon = folderIconStyle.Render("📁")
		}

		// Calculate index label (1-9)
		idxLabel := " "
		if i < 9 {
			idxLabel = fmt.Sprintf("%d", i+1)
		}

		if m.cursor == i {
			// Active item
			indicator := lipgloss.NewStyle().Foreground(mainHighlight).Render("➤")
			line := fmt.Sprintf("%s %s %s  %s", indicator, idxLabel, icon, choice.Label)
			s.WriteString(activeItemStyle.Render(line))
			s.WriteString("\n   " + pathStyle.Render(choice.Path) + "\n")
		} else {
			// Inactive item
			line := fmt.Sprintf("  %s %s  %s", idxLabel, icon, choice.Label)
			s.WriteString(inactiveItemStyle.Render(line))
			s.WriteString("\n")
		}
	}

	// Footer
	help := helpStyle.Render("↑/↓: navigate • →: enter • ←: back • 1-9: quick select")
	s.WriteString(help + "\n")

	return fullContainerStyle.Render(s.String())
}

func Select(choices []resolver.Match, r *resolver.Resolver, output io.Writer) (*resolver.Match, bool) {
	if len(choices) == 0 {
		return nil, false
	}
	// If only 1 choice, usually we auto-select, BUT if we support navigation,
	// maybe the user wants to drill down even if there's only 1 match?
	// For now let's keep auto-select for single match to preserve speed.
	// User can always use 'oi <dir>' to list specific directory if they want to browse.
	if len(choices) == 1 {
		return &choices[0], true
	}

	m := model{
		resolver: r,
		choices:  choices,
		history:  make([]navState, 0),
	}
	p := tea.NewProgram(m, tea.WithOutput(output))
	finalModel, err := p.Run()
	if err != nil {
		return nil, false
	}

	res := finalModel.(model)
	if res.aborted {
		return nil, false
	}
	return res.selected, true
}
