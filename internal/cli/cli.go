package cli

import (
	"fmt"
	"github.com/pndsdn/wosp/internal/config"
	"os"
	"strings"

	tea "charm.land/bubbletea/v2"
)

var EXT string = ".code-workspace"

func ListWorkspaces(args []string) {
	conf := config.Init()
	entries, err := os.ReadDir(conf.WospWorkspacesDir)
	if err != nil {
		os.Exit(1)
	}
	var workspaces []string
	for _, entry := range entries {
		if !entry.Type().IsRegular() {
			continue
		}

		if strings.Contains(entry.Name(), EXT) {
			workspaces = append(workspaces, entry.Name())
		}
	}
	p := tea.NewProgram(initialModel(workspaces, conf.WospWorkspacesDir))
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}
