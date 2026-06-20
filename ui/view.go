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
		Render(m.playlist.renderSelectedTrack() + "\n" + m.playlist.renderProgressBar())

	view := tea.NewView(lipgloss.JoinVertical(lipgloss.Left, list, selected))
	view.AltScreen = true
	return view
}

func (p *Playlist) renderSelectedTrack() string {
	return p.Tracks[p.CurrentTrackPosition].title
}

func (p *Playlist) renderProgressBar() string {
	seek := renderSeekBar()

	var sb strings.Builder

	shuffle := "󰒟"
	if p.shuffle {
		shuffle = lipgloss.NewStyle().Foreground(lipgloss.ANSIColor(11)).Render("󰒟")
	}

	play := "󰏤"
	if p.paused {
		play = lipgloss.NewStyle().Foreground(lipgloss.ANSIColor(11)).Render("󰐊")
	}

	repeat := "󰑗"
	if p.repeat {
		repeat = lipgloss.NewStyle().Foreground(lipgloss.ANSIColor(11)).Render("󰑗")
	}

	sb.WriteString(seek)
	sb.WriteString("\n")
	sb.WriteString(shuffle + "    " + play + "    " + repeat)

	return sb.String()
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
