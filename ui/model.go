package ui

import (
	"time"

	"playlist/audio"

	tea "charm.land/bubbletea/v2"
	"github.com/gopxl/beep/v2"
)

type window struct {
	height int
	width  int
}

type Focus int

const (
	focusLeft = iota
	focusRight
	focusProgressBar
)

type Model struct {
	player   *audio.Player
	playlist *Playlist
	window   window
	focus    Focus
	showList bool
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
	p, err := NewPlaylist(".")
	if err != nil {
		return Model{}, err
	}

	sr := beep.SampleRate(44100)
	pl, err := audio.NewPlayer(sr)

	return Model{
		player:   pl,
		playlist: p,
		window:   window{},
		focus:    focusLeft,
		showList: true,
	}, nil
}
