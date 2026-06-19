package ui

import (
	"strings"

	"playlist/ui/styles"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func (m Model) View() tea.View {
	list := lipgloss.NewStyle().Margin(1, 2).Render(m.playlist.List.View())
	view := tea.NewView(lipgloss.JoinHorizontal(lipgloss.Left, list))
	view.AltScreen = true
	return view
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
