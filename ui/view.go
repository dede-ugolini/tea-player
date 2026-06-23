package ui

import (
	"fmt"
	"strings"
	"time"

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

	header := m.renderHeader()
	sections := m.renderSections()

	var app string

	if m.showList {
		app = lipgloss.JoinVertical(lipgloss.Top, header, lipgloss.JoinHorizontal(lipgloss.Center, list, sections))
	} else {
		app = lipgloss.JoinVertical(lipgloss.Top, header, lipgloss.Place(m.window.width, m.window.height, lipgloss.Center, lipgloss.Center, sections))
	}

	view := tea.NewView(app)
	view.AltScreen = true

	return view
}

func (m Model) renderHeader() string {
	header := lipgloss.PlaceHorizontal(m.window.width, lipgloss.Center, renderTitle())
	return lipgloss.NewStyle().MarginTop(1).Render(header)
}

func renderTitle() string {
	/* 	colors := []string{
	   		"#89B4FA", // Blue
	   		"#74C7EC", // Sapphire
	   		"#89DCEB", // Sky
	   		"#94E2D5", // Teal
	   		"#A6E3A1", // Green
	   		"#F9E2AF", // Yellow
	   	}
	*/
	/*
		title := []string{
			"██████╗ ███╗   ███╗██╗   ██╗███████╗██╗ ██████╗",
			"██╔══██╗████╗ ████║██║   ██║██╔════╝██║██╔════╝",
			"██║  ██║██╔████╔██║██║   ██║███████╗██║██║     ",
			"██║  ██║██║╚██╔╝██║██║   ██║╚════██║██║██║     ",
			"██████╔╝██║ ╚═╝ ██║╚██████╔╝███████║██║╚██████╗",
			"╚═════╝ ╚═╝     ╚═╝ ╚═════╝ ╚══════╝╚═╝ ╚═════╝",
		}
	*/
	title := []string{
		"████████╗███████╗ █████╗     ██████╗ ██╗      █████╗ ██╗   ██╗███████╗██████╗ ",
		"╚══██╔══╝██╔════╝██╔══██╗    ██╔══██╗██║     ██╔══██╗╚██╗ ██╔╝██╔════╝██╔══██╗",
		"   ██║   █████╗  ███████║    ██████╔╝██║     ███████║ ╚████╔╝ █████╗  ██████╔╝",
		"   ██║   ██╔══╝  ██╔══██║    ██╔═══╝ ██║     ██╔══██║  ╚██╔╝  ██╔══╝  ██╔══██╗",
		"   ██║   ███████╗██║  ██║    ██║     ███████╗██║  ██║   ██║   ███████╗██║  ██║",
		"   ╚═╝   ╚══════╝╚═╝  ╚═╝    ╚═╝     ╚══════╝╚═╝  ╚═╝   ╚═╝   ╚══════╝╚═╝  ╚═╝",
	}

	for i, e := range title {
		title[i] = Theme.Header.Colors[i].Render(e)
	}

	return strings.Join(title, "\n")
}

func (m Model) renderSections() string {
	mainWidth := m.window.width / 2
	sections := []string{
		// lipgloss.PlaceHorizontal(mainWidth, lipgloss.Center, m.playlist.renderSelectedTrack()),
		lipgloss.PlaceHorizontal(mainWidth, lipgloss.Center, m.renderSpectrum()),
		lipgloss.PlaceHorizontal(mainWidth, lipgloss.Center, m.renderSeekBar()),
		lipgloss.PlaceHorizontal(mainWidth, lipgloss.Center, m.renderControls()),
		lipgloss.PlaceHorizontal(mainWidth, lipgloss.Center, m.renderVolume()),
		lipgloss.PlaceHorizontal(mainWidth, lipgloss.Center, m.renderEQ()),
	}
	if m.err != nil {
		sections = append(sections, lipgloss.PlaceHorizontal(mainWidth, lipgloss.Center, Theme.Message.Error.Render(fmt.Sprintf("ERR: %s", m.err))))
	}
	return strings.Join(sections, "\n")
}

func (p *Playlist) renderSelectedTrack() string {
	return p.CurrentTrack().Name()
}

func (m Model) renderEQ() string {
	labels := [10]string{"70", "180", "320", "600", "1k", "3k", "6k", "12k", "14k", "16k"}
	bands := m.player.EQBands()
	parts := make([]string, len(labels))

	for i, label := range labels {
		style := Theme.Equalizer.Inactive
		if m.focus == focusEqualizer {
			style = Theme.Equalizer.Active
			label = fmt.Sprintf("%+.0f", bands[i])
		}
		parts[i] = style.Render(label)
	}

	return "EQ  " + strings.Join(parts, " ")
}

func (m *Model) renderSpectrum() string {
	samples, err := m.player.Samples()
	if err != nil {
		m.err = err
	}
	bands := m.vis.Analyze(samples)
	spectrum := m.vis.Render(bands)
	return spectrum
}

func (m *Model) renderVolume() string {
	v := m.player.Volume()
	vol := ((v + 30) / 36) * 100
	bars := int(vol / 10)

	filled := strings.Repeat(Theme.Player.Volume.Filled.Render("█"), bars)
	empty := strings.Repeat(Theme.Player.Volume.Empty.Render("░"), 10-bars)

	return "VOL " + filled + empty
}

const (
	focusShuffle = iota
	focusBackward
	focusPlayPause
	focusForward
	focusRepeat
	focusSeekBar
)

func (m *Model) renderControls() string {
	sections := []string{
		m.renderShuffle(),
		m.renderBackward(),
		m.renderPlay(),
		m.renderForward(),
		m.renderRepeat(),
	}
	return strings.Join(sections, "  ")
}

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

	if time.Now().Before(m.playlist.backwardFlashUntil) {
		backward = Theme.Player.Controls.Focused.Render(b)
	}
	return backward
}

func (m *Model) renderPlay() string {
	var p string
	if m.player.IsPaused() {
		p = ""
	} else {
		p = "󰏤"
	}
	play := p

	if m.focus == focusProgressBar && m.playlist.focus == focusPlayPause {
		play = Theme.Player.Controls.Focused.Render(p)
		return play
	}

	if m.player.IsPaused() {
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

	if time.Now().Before(m.playlist.forwardFlashUntil) {
		return Theme.Player.Controls.Focused.Render(f)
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
	if !m.ready {
		return ""
	}

	e := m.player.Position()
	r := m.player.Duration()

	var progress float64
	if r > 0 {
		progress = float64(e) / float64(r)
	}
	progress = max(0, min(1, progress))

	width := m.window.width / 2
	filled := int(progress * float64(width-1))

	elapsed := strings.Repeat(Theme.Player.ProgressBar.Elapsed.Render("━"), filled)
	remaing := strings.Repeat(Theme.Player.ProgressBar.Remaining.Render("━"), width-1-filled)

	p := "●"
	var point string
	if m.focus == focusProgressBar && m.playlist.focus == focusSeekBar {
		point = Theme.Player.ProgressBar.Active.Foreground(lipgloss.Red).Render(p)
	} else {
		point = Theme.Player.ProgressBar.Elapsed.Render(p)
	}

	return elapsed + point + remaing
}
