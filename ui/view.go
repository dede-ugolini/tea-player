package ui

import (
	"strings"

	"playlist/ui/styles"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func (m Model) View() tea.View {
	var list string
	if m.showList {
		list = lipgloss.NewStyle().Margin(1, 2).Render(m.playlist.List.View())
	}

	selected := lipgloss.NewStyle().
		AlignHorizontal(lipgloss.Right).
		AlignVertical(lipgloss.Bottom).
		Width(m.window.width/2 - 1).
		Height((m.window.height / 2) / 2).
		Render(m.playlist.renderSelectedTrack() + "\n" + m.renderProgressBar())

	view := tea.NewView(lipgloss.JoinVertical(lipgloss.Left, list, selected))
	view.AltScreen = true
	return view
}

func (p *Playlist) renderSelectedTrack() string {
	return p.Tracks[p.CurrentTrackPosition].title
}

func (m *Model) renderProgressBar() string {
	seek := renderSeekBar()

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
)

const (
	overProgressBar   = lipgloss.ANSIColor(10)
	selectProgressBar = lipgloss.ANSIColor(11)
)

func (m *Model) renderShuffle() string {
	s := "󰒟"
	shuffle := s

	if m.focus == focusProgressBar && m.playlist.focus == focusShuffle {
		shuffle = lipgloss.NewStyle().Foreground(lipgloss.ANSIColor(overProgressBar)).Render(s)
		return shuffle
	}

	if m.playlist.shuffle {
		shuffle = lipgloss.NewStyle().Foreground(lipgloss.ANSIColor(selectProgressBar)).Render(s)
	}
	return shuffle
}

func (m *Model) renderBackward() string {
	b := ""
	backward := b

	if m.focus == focusProgressBar && m.playlist.focus == focusBackward {
		backward = lipgloss.NewStyle().Foreground(lipgloss.ANSIColor(overProgressBar)).Bold(true).Render(b)
		return backward
	}

	if m.playlist.paused {
		backward = lipgloss.NewStyle().Foreground(lipgloss.ANSIColor(selectProgressBar)).Bold(true).Render(b)
	}
	return backward
}

func (m *Model) renderPlay() string {
	p := "󰏤"
	play := p

	if m.focus == focusProgressBar && m.playlist.focus == focusPlayPause {
		play = lipgloss.NewStyle().Foreground(lipgloss.ANSIColor(overProgressBar)).Bold(true).Render(p)
		return play
	}

	if m.playlist.paused {
		play = lipgloss.NewStyle().Foreground(lipgloss.ANSIColor(selectProgressBar)).Bold(true).Render(p)
	}
	return play
}

func (m *Model) renderForward() string {
	f := ""
	forward := f

	if m.focus == focusProgressBar && m.playlist.focus == focusForward {
		forward = lipgloss.NewStyle().Foreground(lipgloss.ANSIColor(overProgressBar)).Bold(true).Render(f)
		return forward
	}

	if m.playlist.paused {
		forward = lipgloss.NewStyle().Foreground(lipgloss.ANSIColor(selectProgressBar)).Bold(true).Render(f)
	}
	return forward
}

func (m *Model) renderRepeat() string {
	r := "󰑗"
	repeat := r

	if m.focus == focusProgressBar && m.playlist.focus == focusRepeat {
		repeat = lipgloss.NewStyle().Foreground(lipgloss.ANSIColor(overProgressBar)).Bold(true).Render(r)
		return repeat
	}
	if m.playlist.repeat {
		repeat = lipgloss.NewStyle().Foreground(lipgloss.ANSIColor(selectProgressBar)).Render("󰑗")
	}
	return repeat
}

func renderSeekBar() string {
	seekBarStyle := lipgloss.NewStyle().Foreground(styles.ColorSeekBar)
	seekBarDimStyle := lipgloss.NewStyle().Foreground(styles.ColorDimSeekBar)
	filled := 10
	dim := 15
	seekFilled := strings.Repeat(seekBarStyle.Render("━"), filled)
	seekDim := strings.Repeat(seekBarDimStyle.Render("━"), dim)
	return seekFilled + seekBarStyle.Render("●") + seekDim
}
