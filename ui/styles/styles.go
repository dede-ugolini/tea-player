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

type VolumeTheme struct {
	Filled lipgloss.Style
	Empty  lipgloss.Style
}

type PlayerTheme struct {
	ProgressBar ProgressBarTheme
	Controls    ControlsTheme
	Volume      VolumeTheme
}

type MessageTheme struct {
	Error lipgloss.Style
}

type Theme struct {
	Player  PlayerTheme
	Message MessageTheme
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

			Volume: VolumeTheme{
				Filled: lipgloss.NewStyle().
					Foreground(lipgloss.Color("10")),

				Empty: lipgloss.NewStyle().
					Foreground(lipgloss.Color("8")),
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
		Message: MessageTheme{
			Error: lipgloss.NewStyle().
				Foreground(lipgloss.ANSIColor(9)),
		},
	}
}
