package cli

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/pndsdn/wosp/internal/styles"
)

type model struct {
	choices []string
	cursor  int
	prefix  string
}

func initialModel(args []string, prefix string) model {
	return model{
		choices: args,
		prefix:  prefix,
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			} else {
				m.cursor = len(m.choices) - 1
			}
		case "down", "j":
			if m.cursor < len(m.choices) {
				m.cursor = (m.cursor + 1) % len(m.choices)
			}
		case "enter", "space":
			exec.Command("code", m.prefix+m.choices[m.cursor]).Run()
			os.Exit(0)
		}
	}

	return m, nil
}

func (m model) View() tea.View {
	var s strings.Builder
	s.WriteString("Workspaces:\n")

	for i, choice := range m.choices {
		cursor := " "
		if m.cursor == i {
			cursor = styles.HoveredStyle().Render(">")
			choice = styles.HoveredStyle().Render(choice)
		}

		fmt.Fprintf(&s, "%s %s\n", cursor, choice)
	}

	s.WriteString("\nPress q to quit.\n")

	return tea.NewView(s.String())
}
