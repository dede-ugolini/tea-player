package main

import (
	"os"

	"playlist/ui"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type window struct {
	height int
	width  int
}

type Focus int

const (
	focusLeft = iota
	focusRight
)

type model struct {
	playlist ui.Playlist
	window   window
	focus    Focus
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "enter":
			m.playlist.SetCurrentTrack(m.playlist.SelectedTrack())
		case "ctrl+c":
			return m, tea.Quit

		case "tab":
			m.focus = (m.focus + 1) % 2
			if m.focus == focusLeft {
				m.playlist.List.FilterInput.Blur()
			}
			return m, nil
		}
	case tea.WindowSizeMsg:
		m.window.height = msg.Height
		m.window.width = msg.Width
		m.playlist.List.SetSize(msg.Width/2, msg.Height/2)
	}

	var cmd tea.Cmd
	m.playlist.List, cmd = m.playlist.List.Update(msg)
	return m, cmd
}

func (m model) View() tea.View {
	list := lipgloss.NewStyle().Margin(1, 2).Render(m.playlist.List.View())
	selectTrack := lipgloss.NewStyle()
	if m.focus == focusRight {
		selectTrack = selectTrack.Foreground(lipgloss.ANSIColor(8))
	} else {
		selectTrack = selectTrack.Foreground(lipgloss.ANSIColor(10))
	}
	view := tea.NewView(lipgloss.JoinHorizontal(lipgloss.Left, list, selectTrack.Render("Hello")))
	view.AltScreen = true
	return view
}

func main() {
	p, err := ui.NewPlaylist(".")
	if err != nil {
		os.Exit(1)
	}
	m := model{playlist: p, window: window{}, focus: 0}
	if _, err := tea.NewProgram(m).Run(); err != nil {
		os.Exit(1)
	}
}
