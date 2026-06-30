package ui

import (
	"time"

	tea "charm.land/bubbletea/v2"
)

func (m *Model) handleKeyEnter() {
	if m.focus == FOCUS_PROGRESS_BAR {
		switch m.playlist.focus {

		case FOCUS_SHUFFLE:
			m.playlist.ToggleShuffle()

		case FOCUS_BACKWARD:
			m.playlist.PrevTrack()
			if err := m.player.Play(m.playlist.CurrentTrack().Path()); err != nil {
				m.err = err
			}

		case FOCUS_PLAY_PAUSE:
			m.player.TogglePause()

		case FOCUS_FOWARD:
			m.playlist.NextTrack()
			if err := m.player.Play(m.playlist.CurrentTrack().Path()); err != nil {
				m.err = err
			}

		case FOCUS_REPEAT:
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
			if m.focus != FOCUS_LEFT {
				m.player.Close()
				return m, tea.Quit
			}

		case "shift+tab":
			m.prevFocus()
			return m, nil

		case "tab":
			m.nextFocus()
			return m, nil

		case "n":
			if m.focus != FOCUS_LEFT {
				m.playlist.NextTrack()
				m.playlist.forwardFlashUntil = time.Now().Add(300 * time.Millisecond)
				if err := m.player.Play(m.playlist.CurrentTrack().Path()); err != nil {
					m.err = err
				}
			}

		case "p":
			if m.focus != FOCUS_LEFT {
				m.playlist.PrevTrack()
				m.playlist.backwardFlashUntil = time.Now().Add(300 * time.Millisecond)
				if err := m.player.Play(m.playlist.CurrentTrack().Path()); err != nil {
					m.err = err
				}
			}

		case "z":
			if m.focus != FOCUS_LEFT {
				m.playlist.ToggleShuffle()
			}

		case "space":
			if m.focus != FOCUS_LEFT {
				m.player.TogglePause()
			}

		case "s":
			if m.focus != FOCUS_LEFT {
				m.player.Stop()
			}

		case "r":
			if m.focus != FOCUS_LEFT {
				m.playlist.repeat = !m.playlist.repeat
			}

		case "+", "=":
			m.player.SetVolume(m.player.Volume() + 5)

		case "-":
			m.player.SetVolume(m.player.Volume() - 5)

		case "right":
			switch m.focus {
			case FOCUS_PROGRESS_BAR:
				switch m.playlist.focus {
				case focusSeekBar:
					if err := m.player.Seek(5 * time.Second); err != nil {
						m.err = err
					}
				default:
					m.playlist.nextFocus()
				}
			case FOCUS_EQUALIZER:
				m.eqBand = m.eqBand + 1
			}

		case "left":
			switch m.focus {
			case FOCUS_PROGRESS_BAR:
				switch m.playlist.focus {
				case focusSeekBar:
					if err := m.player.Seek(-5 * time.Second); err != nil {
						m.err = err
					}
				default:
					m.playlist.prevFocus()
				}
			case FOCUS_EQUALIZER:
				m.eqBand = max(m.eqBand-1, 0)
			}

		case "pgdown":
			if m.focus == FOCUS_PROGRESS_BAR && m.playlist.focus == focusSeekBar {
				if err := m.player.Seek(30 * time.Second); err != nil {
					m.err = err
				}
			}

		case "pgup":
			if m.focus == FOCUS_PROGRESS_BAR && m.playlist.focus == focusSeekBar {
				if err := m.player.Seek(-30 * time.Second); err != nil {
					m.err = err
				}
			}

		case "up":
			switch m.focus {
			case FOCUS_PROGRESS_BAR:
				if m.playlist.focus != focusSeekBar {
					m.playlist.focus = focusSeekBar
				}
			case FOCUS_EQUALIZER:
				m.player.SetEQBand(m.eqBand, m.player.EQBands()[m.eqBand]+1)
			}

		case "down":
			switch m.focus {
			case FOCUS_PROGRESS_BAR:
				if m.playlist.focus == focusSeekBar {
					m.playlist.focus = FOCUS_SHUFFLE
				}
			case FOCUS_EQUALIZER:
				m.player.SetEQBand(m.eqBand, m.player.EQBands()[m.eqBand]-1)
			}

		case "shift+up":
			m.vis.IncreaseHeight()

		case "shift+down":
			m.vis.DecreaseHeight()

		case "shift+left":
			m.vis.DecreaseWidth()

		case "shift+right":
			m.vis.IncreaseWidth()

		case "ctrl+left":
			m.vis.DecreaseGap()

		case "ctrl+right":
			m.vis.IncreaseGap()

		case "v":
			m.vis.NextMode()

		case "V":
			m.vis.PrevMode()

		case "1":
			m.showList = !m.showList
		}
	case tea.WindowSizeMsg:
		m.window.height = msg.Height
		m.window.width = msg.Width
		m.playlist.List.SetSize(msg.Width/2, msg.Height/2)
		m.ready = true
	}

	if m.focus == FOCUS_LEFT {
		var cmd tea.Cmd
		m.playlist.List, cmd = m.playlist.List.Update(msg)
		return m, cmd
	}
	return m, nil
}
