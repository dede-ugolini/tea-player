package ui

import (
	tea "charm.land/bubbletea/v2"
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
	return Model{
		playlist: p,
		window:   window{},
		focus:    focusLeft,
		showList: true,
	}, nil
}
