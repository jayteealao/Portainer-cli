package tui

import tea "github.com/charmbracelet/bubbletea"

// Start launches the minimal TUI placeholder.
func Start() error {
	p := tea.NewProgram(model{})
	return p.Start()
}

type model struct{}

func (model) Init() tea.Cmd { return nil }

func (model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg.(type) {
	case tea.KeyMsg:
		return nil, tea.Quit
	}
	return model{}, nil
}

func (model) View() string {
	return "portctl TUI coming soon\nPress any key to exit."
}
