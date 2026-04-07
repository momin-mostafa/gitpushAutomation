package ui

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
)

var titleStyle = lipgloss.NewStyle().
	Bold(true).
	Foreground(lipgloss.Color("205"))

func (m Model) View() string {
	title := titleStyle.Render("My Go TUI App")

	return fmt.Sprintf(
		"%s\n\nCounter: %d\n\n↑/k increment\n↓/j decrement\nq to quit\n",
		title,
		m.counter,
	)
}
