package ui

import tea "charm.land/bubbletea/v2"

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {

		case "enter":
			m.playlist.history = append(m.playlist.history, m.playlist.CurrentTrackPosition)
			m.playlist.CurrentTrackPosition = m.playlist.List.Index()

		case "ctrl+c":
			return m, tea.Quit

		case "tab":
			m.focus = (m.focus + 1) % 2
			return m, nil

		case "n":
			m.playlist.NextTrack()

		case "p":
			m.playlist.PrevTrack()

		case "z":
			m.playlist.ToggleShuffle()

		case " ":
			m.playlist.paused = !m.playlist.paused

		case "r":
			m.playlist.repeat = !m.playlist.repeat

		case "1":
			m.showList = !m.showList
		}
	case tea.WindowSizeMsg:
		m.window.height = msg.Height
		m.window.width = msg.Width
		m.playlist.List.SetSize(msg.Width/2, msg.Height/2)
	}

	if m.focus == focusLeft {
		var cmd tea.Cmd
		m.playlist.List, cmd = m.playlist.List.Update(msg)
		return m, cmd
	}
	return m, nil
}
