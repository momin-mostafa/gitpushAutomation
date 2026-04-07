package ui

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
)

var titleStyle = lipgloss.NewStyle().
	Bold(true).
	Foreground(lipgloss.Color("205"))

func (m Model) View() string {
	title := titleStyle.Render("My AI Committer")

	return fmt.Sprintf(
		"%s\n\nCounter: %d\n\n1. check git repo \n2. generate commit message from diff\nq to quit\n",
		title,
		m.counter,
	)
}
