package config

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

// Styles (borrowing from selector for consistency)
var (
	titleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFF")).
			Background(lipgloss.Color("#7D56F4")). // mainPrimary
			Padding(0, 1).
			Bold(true).
			MarginBottom(1)

	activeItemStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#7D56F4")). // mainPrimary
			Bold(true).
			PaddingLeft(1)

	inactiveItemStyle = lipgloss.NewStyle().
				PaddingLeft(2)

	statusEnabled  = lipgloss.NewStyle().Foreground(lipgloss.Color("#04B575")).SetString("ON")  // mainAccent
	statusDisabled = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF5252")).SetString("OFF") // Red
)

type menuItem struct {
	label       string
	description string
}

type menuModel struct {
	config   *Config
	cursor   int
	items    []menuItem
	quitting bool
}

func NewMenuModel(cfg *Config) menuModel {
	return menuModel{
		config: cfg,
		items: []menuItem{
			{label: "Learning (recommended)", description: "Prioritize frequently used paths based on usage history."},
			{label: "Back-Jump Mode", description: "Configure 'oi' (no args) behavior: Stack or Toggle."},
			{label: "Auto-LS", description: "Automatically list directory contents after jumping."},
			{label: "Interactive Jump", description: "Show menu for ambiguous matches. (Set OFF for auto-jump)"},
			{label: "Clear before LS", description: "Clear terminal screen before listing directory contents."},
			{label: "Default File App", description: "Set the application to open files with (e.g. Antigravity)."},
			{label: "Selector Mode", description: "always: TUI bei jedem Mehrfachtreffer. smart: nur bei Unentschieden."},
			{label: "Ambiguity Threshold", description: "Score-Differenz unter der die TUI bei 'smart' erscheint (default: 200)."},
		},
	}
}

func (m menuModel) Init() tea.Cmd {
	return nil
}

func (m menuModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q", "esc":
			m.quitting = true
			return m, tea.Quit

		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			} else {
				m.cursor = len(m.items) - 1
			}

		case "down", "j":
			if m.cursor < len(m.items)-1 {
				m.cursor++
			} else {
				m.cursor = 0
			}

		case "enter", " ":
			// Toggle selection
			switch m.cursor {
			case 0:
				m.config.LearningEnabled = !m.config.LearningEnabled
			case 1:
				// Cycle BackJumpMode
				switch m.config.BackJumpMode {
				case "stack":
					m.config.BackJumpMode = "toggle"
				case "toggle":
					m.config.BackJumpMode = "off"
				default:
					m.config.BackJumpMode = "stack"
				}
			case 2:
				m.config.AutoLS = !m.config.AutoLS
			case 3:
				m.config.Interactive = !m.config.Interactive
			case 4:
				m.config.ClearBeforeLS = !m.config.ClearBeforeLS
			case 5:
				// Toggle "*" app between Antigravity and TextEdit for demo
				if m.config.FileAssociations["*"] == "Antigravity" {
					m.config.FileAssociations["*"] = "TextEdit"
				} else {
					m.config.FileAssociations["*"] = "Antigravity"
				}
			case 6:
				if m.config.SelectorMode == "always" {
					m.config.SelectorMode = "smart"
				} else {
					m.config.SelectorMode = "always"
				}
			case 7:
				switch m.config.AmbiguityThreshold {
				case 100:
					m.config.AmbiguityThreshold = 200
				case 200:
					m.config.AmbiguityThreshold = 500
				case 500:
					m.config.AmbiguityThreshold = 1000
				default:
					m.config.AmbiguityThreshold = 100
				}
			}
			// Save immediately on toggle
			_ = m.config.Save()
		}
	}
	return m, nil
}

func (m menuModel) View() string {
	if m.quitting {
		return "Config saved.\n"
	}

	s := titleStyle.Render(" OI ") + " " + lipgloss.NewStyle().Foreground(lipgloss.Color("#7D56F4")).Render("Configuration") + "\n\n"

	for i, item := range m.items {
		var indicator string
		if m.cursor == i {
			indicator = lipgloss.NewStyle().Foreground(lipgloss.Color("#FFD54F")).Render("➤") // mainHighlight
		} else {
			indicator = " "
		}

		var status string
		switch i {
		case 0:
			if m.config.LearningEnabled {
				status = statusEnabled.String()
			} else {
				status = statusDisabled.String()
			}
		case 1:
			// Display BackJumpMode
			switch m.config.BackJumpMode {
			case "stack":
				status = lipgloss.NewStyle().Foreground(lipgloss.Color("#04B575")).SetString("STACK").String()
			case "toggle":
				status = lipgloss.NewStyle().Foreground(lipgloss.Color("#04B575")).SetString("TOGGLE").String()
			default:
				status = statusDisabled.String()
			}
		case 2:
			if m.config.AutoLS {
				status = statusEnabled.String()
			} else {
				status = statusDisabled.String()
			}
		case 3:
			if m.config.Interactive {
				status = statusEnabled.String()
			} else {
				status = statusDisabled.String()
			}
		case 4:
			if m.config.ClearBeforeLS {
				status = statusEnabled.String()
			} else {
				status = statusDisabled.String()
			}
		case 5:
			status = lipgloss.NewStyle().Foreground(lipgloss.Color("#7D56F4")).Render(m.config.FileAssociations["*"])
		case 6:
			status = lipgloss.NewStyle().Foreground(lipgloss.Color("#7D56F4")).Render(m.config.SelectorMode)
		case 7:
			status = lipgloss.NewStyle().Foreground(lipgloss.Color("#7D56F4")).Render(
				fmt.Sprintf("%d", m.config.AmbiguityThreshold),
			)
		}

		// Spacer
		spacer := " "
		if m.cursor != i {
			spacer = "  "
		}

		label := item.label
		fullLine := fmt.Sprintf("%s%s%-20s %s", indicator, spacer, label, status)

		if m.cursor == i {
			s += activeItemStyle.Render(fullLine) + "\n"
		} else {
			// Fix alignment
			s += inactiveItemStyle.Render(fmt.Sprintf("%s  %-20s %s", "", label, status)) + "\n"
		}
	}

	// Description Pane
	desc := m.items[m.cursor].description
	// Dynamic description for BackJumpMode
	if m.cursor == 1 {
		switch m.config.BackJumpMode {
		case "stack":
			desc = "Standard behavior: Unwind history one by one (LIFO)."
		case "toggle":
			desc = "Swap behavior: Jump between current and previous directory."
		case "off":
			desc = "Back-jump disabled."
		}
	}

	s += "\n" + lipgloss.NewStyle().Foreground(lipgloss.Color("#626262")).Italic(true).Render(desc) + "\n"

	s += "\n" + lipgloss.NewStyle().Foreground(lipgloss.Color("#444")).Render("(space/enter to toggle, q to quit)")
	return s
}

func ShowMenu(cfg *Config) error {
	// Force color output even if stdout is not a TTY (wrapper capture)
	lipgloss.SetColorProfile(termenv.TrueColor)

	p := tea.NewProgram(NewMenuModel(cfg), tea.WithOutput(os.Stderr))
	_, err := p.Run()
	return err
}
