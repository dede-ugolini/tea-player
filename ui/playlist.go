package ui

import (
	"os"
	"path/filepath"
	"strings"

	"charm.land/bubbles/v2/list"
	"github.com/dhowden/tag"
)

type Track struct {
	title  string
	artist string
	album  string
	genre  string
}

func (t Track) FilterValue() string {
	return t.artist + " - " + t.title
}

func (t Track) Title() string {
	if t.artist != "" {
		return t.artist + " - " + t.title
	}
	return t.title
}

func (t Track) Description() string {
	var d strings.Builder
	if t.album != "" {
		d.WriteString("Álbum: " + t.album + " | ")
	} else {
		d.WriteString("Álbum: Unknow | ")
	}
	if t.genre != "" {
		d.WriteString("Genre: " + t.genre)
	} else {
		d.WriteString("Genre: Unknow")
	}
	return d.String()
}

type Playlist struct {
	List         list.Model
	CurrentTrack Track
	Tracks       []Track
}

var supportedExt = map[string]bool{
	".mp3": true,
}

func NewPlaylist(path string) (Playlist, error) {
	tracks, err := loadPlaylist(path)
	if err != nil {
		return Playlist{}, err
	}

	items := make([]list.Item, len(tracks))

	for i, t := range tracks {
		items[i] = t
	}

	l := list.New(items, list.NewDefaultDelegate(), 0, 0)
	l.SetShowHelp(false)

	return Playlist{
		List:         l,
		CurrentTrack: Track{},
		Tracks:       tracks,
	}, nil
}

func (p *Playlist) SetCurrentTrack(track Track) {
	p.CurrentTrack = track
}

func (p *Playlist) SelectedTrack() Track {
	if p.List.SelectedItem() == nil {
		return Track{}
	}
	track, ok := p.List.SelectedItem().(Track)
	if !ok {
		return Track{}
	}
	return track
}

func loadPlaylist(path string) ([]Track, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}
	var tracks []Track
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if !supportedExt[filepath.Ext(e.Name())] {
			continue
		}

		f, err := os.Open(filepath.Join(path, e.Name()))
		if err != nil {
			continue
		}

		t := Track{
			// Title without extension
			title:  strings.TrimSuffix(e.Name(), filepath.Ext(e.Name())),
			artist: "",
			album:  "",
			genre:  "",
		}
		m, err := tag.ReadFrom(f)
		if err == nil {
			if title := m.Title(); title != "" {
				t.title = title
			}
			if artist := m.Artist(); artist != "" {
				t.artist = artist
			}
			if album := m.Album(); album != "" {
				t.album = album
			}
			if genre := m.Genre(); genre != "" {
				t.genre = genre
			}
		}

		_ = f.Close()

		tracks = append(tracks, t)
	}
	return tracks, nil
}
