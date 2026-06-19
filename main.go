package main

import (
	"os"

	"playlist/ui"

	tea "charm.land/bubbletea/v2"
)

func main() {
	m, err := ui.NewModel()
	if err != nil {
		os.Exit(1)
	}
	if _, err := tea.NewProgram(m).Run(); err != nil {
		os.Exit(1)
	}
}
