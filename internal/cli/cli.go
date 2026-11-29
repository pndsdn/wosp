package cli

import (
	"os"

	"github.com/pndsdn/wosp/internal/config"

	tea "charm.land/bubbletea/v2"
)

var conf = config.Init()

func WospLs(args []string) {
	p := tea.NewProgram(initInlineModel(conf.WospWorkspacesDir))
	if _, err := p.Run(); err != nil {
		os.Exit(1)
	}
}
