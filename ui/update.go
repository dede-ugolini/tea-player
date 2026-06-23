package ui

import (
	"time"

	tea "charm.land/bubbletea/v2"
)

func (m *Model) handleKeyEnter() {
	if m.focus == focusProgressBar {
		switch m.playlist.focus {

		case focusShuffle:
			m.playlist.ToggleShuffle()

		case focusBackward:
			m.playlist.PrevTrack()
			if err := m.player.Play(m.playlist.CurrentTrack().Path()); err != nil {
				m.err = err
			}

		case focusPlayPause:
			m.player.TogglePause()

		case focusForward:
			m.playlist.NextTrack()
			if err := m.player.Play(m.playlist.CurrentTrack().Path()); err != nil {
				m.err = err
			}

		case focusRepeat:
			m.playlist.ToggleRepeat()
		}
	} else {
		m.playlist.history = append(m.playlist.history, m.playlist.CurrentTrackPosition)
		m.playlist.CurrentTrackPosition = m.playlist.List.Index()

		err := m.player.Play(m.playlist.CurrentTrack().Path())
		if err != nil {
			m.err = err
		}
	}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tickMsg:
		if m.player.TrackDone() {
			if !m.playlist.repeat {
				m.playlist.NextTrack()
			}
			err := m.player.Play(m.playlist.CurrentTrack().Path())
			if err != nil {
				m.err = err
			}
		}

		return m, tick()

	case tea.KeyPressMsg:
		switch msg.String() {

		case "enter":
			m.handleKeyEnter()

		case "q", "ctrl+c":
			m.player.Close()
			return m, tea.Quit

		case "tab":
			m.focus = (m.focus + 1) % 2
			return m, nil

		case "n":
			m.playlist.NextTrack()
			m.playlist.forwardFlashUntil = time.Now().Add(300 * time.Millisecond)
			if err := m.player.Play(m.playlist.CurrentTrack().Path()); err != nil {
				m.err = err
			}

		case "p":
			m.playlist.PrevTrack()
			m.playlist.backwardFlashUntil = time.Now().Add(300 * time.Millisecond)
			if err := m.player.Play(m.playlist.CurrentTrack().Path()); err != nil {
				m.err = err
			}

		case "z":
			m.playlist.ToggleShuffle()

		case "space":
			m.player.TogglePause()

		case "s":
			m.player.Stop()

		case "r":
			m.playlist.repeat = !m.playlist.repeat

		case "+", "=":
			m.player.SetVolume(m.player.Volume() + 5)

		case "-":
			m.player.SetVolume(m.player.Volume() - 5)

		case "right":
			if m.focus == focusProgressBar && m.playlist.focus == focusSeekBar {
				if err := m.player.Seek(5 * time.Second); err != nil {
					m.err = err
				}
			} else if m.focus == focusProgressBar {
				m.playlist.focus = (m.playlist.focus + 1) % 5
			}

		case "left":
			if m.focus == focusProgressBar && m.playlist.focus == focusSeekBar {
				if err := m.player.Seek(-5 * time.Second); err != nil {
					m.err = err
				}
			} else if m.focus == focusProgressBar {
				m.playlist.focus = (m.playlist.focus - 1 + 6) % 6
			}

		case "pgdown":
			if m.focus == focusProgressBar && m.playlist.focus == focusSeekBar {
				if err := m.player.Seek(30 * time.Second); err != nil {
					m.err = err
				}
			}

		case "pgup":
			if m.focus == focusProgressBar && m.playlist.focus == focusSeekBar {
				if err := m.player.Seek(-30 * time.Second); err != nil {
					m.err = err
				}
			}

		case "up":
			if m.focus == focusProgressBar && m.playlist.focus != focusSeekBar {
				m.playlist.focus = focusSeekBar
			}

		case "down":
			if m.focus == focusProgressBar && m.playlist.focus == focusSeekBar {
				m.playlist.focus = focusShuffle
			}

		case "shift+up":
			m.vis.height = max(m.vis.height+3, 1)

		case "shift+down":
			m.vis.height = max(m.vis.height-3, 1)

		case "shift+left":
			m.vis.width = max(m.vis.width-1, 1)

		case "shift+right":
			m.vis.width = max(m.vis.width+1, 1)

		case "1":
			m.showList = !m.showList
		}
	case tea.WindowSizeMsg:
		m.window.height = msg.Height
		m.window.width = msg.Width
		m.playlist.List.SetSize(msg.Width/2, msg.Height/2)
		m.ready = true
	}

	if m.focus == focusLeft {
		var cmd tea.Cmd
		m.playlist.List, cmd = m.playlist.List.Update(msg)
		return m, cmd
	}
	return m, nil
}
