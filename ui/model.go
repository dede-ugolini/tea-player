package ui

import (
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

func (m Model) Init() tea.Cmd {
	return nil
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
