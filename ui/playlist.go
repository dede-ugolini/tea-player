package ui

import (
	"os"
	"path/filepath"
	"strings"

	"charm.land/bubbles/v2/list"
	"github.com/dhowden/tag"
)

type track struct {
	title  string
	artist string
	album  string
	genre  string
}

func (t track) FilterValue() string {
	return t.artist + " - " + t.title
}

func (t track) Title() string {
	if t.artist != "" {
		return t.artist + " - " + t.title
	}
	return t.title
}

func (t track) Description() string {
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
	List list.Model
}

var supportedExt = map[string]bool{
	".mp3": true,
}

func NewPlaylist(path string) (*Playlist, error) {
	tracks, err := loadPlaylist(path)
	if err != nil {
		return nil, err
	}

	items := make([]list.Item, len(tracks))

	for i, t := range tracks {
		items[i] = t
	}

	l := list.New(items, list.NewDefaultDelegate(), 0, 0)

	return &Playlist{
		List: l,
	}, nil
}

func loadPlaylist(path string) ([]track, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}
	var tracks []track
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

		t := track{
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
