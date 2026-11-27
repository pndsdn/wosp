package styles

import (
	"charm.land/lipgloss/v2"
)

func HoveredStyle() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(lipgloss.BrightGreen)
}
