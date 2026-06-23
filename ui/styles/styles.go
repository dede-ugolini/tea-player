package styles

import "charm.land/lipgloss/v2"

// Catppuccin Mocha palette
var (
	ctpRosewater = lipgloss.Color("#f5e0dc")
	ctpFlamingo  = lipgloss.Color("#f2cdcd")
	ctpPink      = lipgloss.Color("#f5c2e7")
	ctpMauve     = lipgloss.Color("#cba6f7")
	ctpRed       = lipgloss.Color("#f38ba8")
	ctpMaroon    = lipgloss.Color("#eba0ac")
	ctpPeach     = lipgloss.Color("#fab387")
	ctpYellow    = lipgloss.Color("#f9e2af")
	ctpGreen     = lipgloss.Color("#a6e3a1")
	ctpTeal      = lipgloss.Color("#94e2d5")
	ctpSky       = lipgloss.Color("#89dceb")
	ctpSapphire  = lipgloss.Color("#74c7ec")
	ctpBlue      = lipgloss.Color("#89b4fa")
	ctpLavender  = lipgloss.Color("#b4befe")
	ctpText      = lipgloss.Color("#cdd6f4")
	ctpSubtext1  = lipgloss.Color("#bac2de")
	ctpSubtext0  = lipgloss.Color("#a6adc8")
	ctpOverlay2  = lipgloss.Color("#9399b2")
	ctpOverlay1  = lipgloss.Color("#7f849c")
	ctpOverlay0  = lipgloss.Color("#6c7086")
	ctpSurface2  = lipgloss.Color("#585b70")
	ctpSurface1  = lipgloss.Color("#45475a")
	ctpSurface0  = lipgloss.Color("#313244")
	ctpBase      = lipgloss.Color("#1e1e2e")
	ctpMantle    = lipgloss.Color("#181825")
	ctpCrust     = lipgloss.Color("#11111b")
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

type SpectrumTheme struct {
	High lipgloss.Style
	Mid  lipgloss.Style
	Low  lipgloss.Style
}

type HeaderTheme struct {
	Colors []lipgloss.Style
}

type EqualizerTheme struct {
	Active   lipgloss.Style
	Inactive lipgloss.Style
}

type Theme struct {
	Player    PlayerTheme
	Message   MessageTheme
	Spectrum  SpectrumTheme
	Header    HeaderTheme
	Equalizer EqualizerTheme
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
				Foreground(lipgloss.Color("9")),
		},
		Spectrum: SpectrumTheme{
			High: lipgloss.NewStyle().
				Foreground(lipgloss.Red),

			Mid: lipgloss.NewStyle().
				Foreground(lipgloss.Yellow),

			Low: lipgloss.NewStyle().
				Foreground(lipgloss.Green),
		},
		Header: HeaderTheme{
			Colors: []lipgloss.Style{
				lipgloss.NewStyle().
					Foreground(lipgloss.ANSIColor(1)),
				lipgloss.NewStyle().
					Foreground(lipgloss.ANSIColor(1)),
				lipgloss.NewStyle().
					Foreground(lipgloss.ANSIColor(4)),
				lipgloss.NewStyle().
					Foreground(lipgloss.ANSIColor(4)),
				lipgloss.NewStyle().
					Foreground(lipgloss.ANSIColor(5)),
				lipgloss.NewStyle().
					Foreground(lipgloss.ANSIColor(5)),
				lipgloss.NewStyle().
					Foreground(lipgloss.ANSIColor(5)),
			},
		},
		Equalizer: EqualizerTheme{
			Active: lipgloss.NewStyle().
				Foreground(lipgloss.ANSIColor(11)),

			Inactive: lipgloss.NewStyle().
				Foreground(lipgloss.ANSIColor(8)),
		},
	}
}

func NewCatppuccinTheme() Theme {
	return Theme{
		Player: PlayerTheme{
			ProgressBar: ProgressBarTheme{
				Elapsed: lipgloss.NewStyle().
					Foreground(ctpGreen),

				Remaining: lipgloss.NewStyle().
					Foreground(ctpSurface1),

				Active: lipgloss.NewStyle().
					Foreground(ctpText),
			},

			Volume: VolumeTheme{
				Filled: lipgloss.NewStyle().
					Foreground(ctpGreen),

				Empty: lipgloss.NewStyle().
					Foreground(ctpSurface1),
			},

			Controls: ControlsTheme{
				Active: lipgloss.NewStyle().
					Foreground(ctpGreen).
					Bold(true),

				Focused: lipgloss.NewStyle().
					Foreground(ctpSky).
					Bold(true),

				Normal: lipgloss.NewStyle().
					Foreground(ctpSubtext0),
			},
		},
		Message: MessageTheme{
			Error: lipgloss.NewStyle().
				Foreground(ctpRed),
		},
		Spectrum: SpectrumTheme{
			High: lipgloss.NewStyle().
				Foreground(ctpRed),

			Mid: lipgloss.NewStyle().
				Foreground(ctpYellow),

			Low: lipgloss.NewStyle().
				Foreground(ctpGreen),
		},
		Header: HeaderTheme{
			Colors: []lipgloss.Style{
				lipgloss.NewStyle().
					Foreground(ctpRed),
				lipgloss.NewStyle().
					Foreground(ctpPeach),
				lipgloss.NewStyle().
					Foreground(ctpYellow),
				lipgloss.NewStyle().
					Foreground(ctpGreen),
				lipgloss.NewStyle().
					Foreground(ctpTeal),
				lipgloss.NewStyle().
					Foreground(ctpBlue),
			},
		},
	}
}
