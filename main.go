package main

import (
	"os"

	"playlist/ui"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type model struct {
	playlist *ui.Playlist
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
	case tea.WindowSizeMsg:
		m.playlist.List.SetSize(msg.Width, msg.Height)
	}

	var cmd tea.Cmd
	m.playlist.List, cmd = m.playlist.List.Update(msg)
	return m, cmd
}

func (m model) View() tea.View {
	v := tea.NewView(lipgloss.NewStyle().Margin(1, 2).Render(m.playlist.List.View()))
	v.AltScreen = true
	return v
}

func main() {
	p, err := ui.NewPlaylist(".")
	if err != nil {
		os.Exit(1)
	}
	m := model{playlist: p}
	if _, err := tea.NewProgram(m).Run(); err != nil {
		os.Exit(1)
	}
}
