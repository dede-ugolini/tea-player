package styles

import "charm.land/lipgloss/v2"

var (
	ColorSeekBar    = lipgloss.ANSIColor(10)
	ColorDimSeekBar = lipgloss.ANSIColor(8)
)

type ProgressBarTheme struct {
	Elapsed   lipgloss.Style
	Remaining lipgloss.Style
	Active    lipgloss.Style
}

type ControlsTheme struct {
	Active  lipgloss.Style
	Focused lipgloss.Style
	Normal  lipgloss.Style
}

type PlayerTheme struct {
	ProgressBar ProgressBarTheme
	Controls    ControlsTheme
}

type Theme struct {
	Player PlayerTheme
}

func NewDefaultTheme() Theme {
	return Theme{
		Player: PlayerTheme{
			ProgressBar: ProgressBarTheme{
				Elapsed: lipgloss.NewStyle().
					Foreground(lipgloss.Color("10")),

				Remaining: lipgloss.NewStyle().
					Foreground(lipgloss.Color("8")),

				Active: lipgloss.NewStyle().
					Foreground(lipgloss.Color("7")),
			},

			Controls: ControlsTheme{
				Active: lipgloss.NewStyle().
					Foreground(lipgloss.Color("10")).
					Bold(true),

				Focused: lipgloss.NewStyle().
					Foreground(lipgloss.Color("14")).
					Bold(true),

				Normal: lipgloss.NewStyle().
					Foreground(lipgloss.Color("7")),
			},
		},
	}
}
