package ui

import (
	"time"

	"tea-player/audio"

	"tea-player/ui/visualizer"

	tea "charm.land/bubbletea/v2"
	"github.com/gopxl/beep/v2"
)

type window struct {
	height int
	width  int
}

type Focus int

const (
	FOCUS_LEFT Focus = iota
	FOCUS_PROGRESS_BAR
	FOCUS_EQUALIZER
	COUNT_FOCUS_MODEL
)

type Model struct {
	player   *audio.Player
	playlist *Playlist
	vis      *visualizer.Visualizer
	window   window
	focus    Focus
	eqBand   int
	showList bool
	err      error
	ready    bool
}

type tickMsg time.Time

func (m Model) Init() tea.Cmd {
	return tick()
}

func tick() tea.Cmd {
	return tea.Tick(time.Millisecond*50, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func NewModel() (Model, error) {
	p, err := NewPlaylist("musics/")
	if err != nil {
		return Model{}, err
	}

	sr := beep.SampleRate(44100)
	pl, err := audio.NewPlayer(sr)
	if err != nil {
		return Model{}, err
	}

	return Model{
		player:   pl,
		playlist: p,
		vis:      visualizer.NewVisualizer(44100),
		window:   window{},
		focus:    FOCUS_LEFT,
		showList: true,
	}, nil
}

func (m *Model) nextFocus() {
	m.focus = (m.focus + 1) % COUNT_FOCUS_MODEL
}

func (m *Model) prevFocus() {
	m.focus = (m.focus - 1 + COUNT_FOCUS_MODEL) % COUNT_FOCUS_MODEL
}
