package styles

import (
	"charm.land/lipgloss/v2"
)

type Styles struct {
	Hovered lipgloss.Style
}

func Init() Styles {
	return Styles{
		Hovered: lipgloss.NewStyle().Foreground(lipgloss.BrightGreen),
	}
}
