package ui

import (
	"strings"

	"playlist/ui/styles"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var Theme = styles.NewDefaultTheme()

func (m Model) View() tea.View {
	var list string
	if m.showList {
		list = lipgloss.NewStyle().Margin(1, 2).Render(m.playlist.List.View())
	}

	selected := lipgloss.NewStyle().
		AlignHorizontal(lipgloss.Center).
		AlignVertical(lipgloss.Bottom).
		Width(m.window.width/2 - 1).
		Height((m.window.height / 2) / 2).
		Border(lipgloss.NormalBorder()).
		Render(m.playlist.renderSelectedTrack() + "\n" + m.renderProgressBar())

	view := tea.NewView(lipgloss.JoinVertical(lipgloss.Left, list, selected))
	view.AltScreen = true
	return view
}

func (p *Playlist) renderSelectedTrack() string {
	return p.Tracks[p.CurrentTrackPosition].title
}

func (m *Model) renderProgressBar() string {
	seek := m.renderSeekBar()

	var sb strings.Builder

	shuffle := m.renderShuffle()
	backward := m.renderBackward()
	play := m.renderPlay()
	forward := m.renderForward()
	repeat := m.renderRepeat()

	sb.WriteString(seek)
	sb.WriteString("\n")
	sb.WriteString(shuffle + "  " + backward + "  " + play + "  " + forward + "  " + repeat)

	return sb.String()
}

const (
	focusShuffle = iota
	focusBackward
	focusPlayPause
	focusForward
	focusRepeat
	focusSeekBar
)

func (m *Model) renderShuffle() string {
	s := "󰒟"
	shuffle := s

	if m.focus == focusProgressBar && m.playlist.focus == focusShuffle {
		shuffle = Theme.Player.Controls.Focused.Render(s)
		return shuffle
	}

	if m.playlist.shuffle {
		shuffle = Theme.Player.Controls.Active.Render(s)
	}
	return shuffle
}

func (m *Model) renderBackward() string {
	b := ""
	backward := b

	if m.focus == focusProgressBar && m.playlist.focus == focusBackward {
		backward = Theme.Player.Controls.Focused.Render(b)
		return backward
	}

	if m.playlist.paused {
		backward = Theme.Player.Controls.Active.Render(b)
	}
	return backward
}

func (m *Model) renderPlay() string {
	p := "󰏤"
	play := p

	if m.focus == focusProgressBar && m.playlist.focus == focusPlayPause {
		play = Theme.Player.Controls.Focused.Render(p)
		return play
	}

	if m.playlist.paused {
		play = Theme.Player.Controls.Active.Render(p)
	}
	return play
}

func (m *Model) renderForward() string {
	f := ""
	forward := f

	if m.focus == focusProgressBar && m.playlist.focus == focusForward {
		forward = Theme.Player.Controls.Focused.Render(f)
		return forward
	}

	if m.playlist.paused {
		forward = Theme.Player.Controls.Active.Render(f)
	}
	return forward
}

func (m *Model) renderRepeat() string {
	r := "󰑗"
	repeat := r

	if m.focus == focusProgressBar && m.playlist.focus == focusRepeat {
		repeat = Theme.Player.Controls.Focused.Render(r)
		return repeat
	}
	if m.playlist.repeat {
		repeat = Theme.Player.Controls.Active.Render(r)
	}
	return repeat
}

func (m *Model) renderSeekBar() string {
	e := m.player.Position()
	r := m.player.Duration()

	var progress float64
	if r > 0 {
		progress = float64(e) / float64(r)
	}
	progress = max(0, min(1, progress))

	width := 30
	filled := int(progress * float64(width-1))

	elapsed := strings.Repeat(Theme.Player.ProgressBar.Elapsed.Render("━"), filled)
	remaing := strings.Repeat(Theme.Player.ProgressBar.Remaining.Render("━"), width-1)

	p := "●"
	var point string
	if m.focus == focusProgressBar && m.playlist.focus == focusSeekBar {
		point = Theme.Player.ProgressBar.Active.Render(p)
	} else {
		point = Theme.Player.ProgressBar.Elapsed.Render(p)
	}

	return elapsed + point + remaing
}
