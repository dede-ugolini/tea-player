package ui

import (
	"io"
	"os"
	"path/filepath"
	"strings"

	"charm.land/bubbles/v2/list"
	"charm.land/lipgloss/v2"
	"github.com/dhowden/tag"
)

// Track represent a single audio file
type Track struct {
	title  string
	artist string
	album  string
	genre  string
	path   string
}

// FilterValue returns the text used by the list component for filtering.
func (t Track) FilterValue() string {
	return t.artist + " - " + t.title
}

// Title returns "Artist - Title" if artist is known, otherwise just the title.
func (t Track) Title() string {
	if t.artist != "" {
		return t.artist + " - " + t.title
	}
	return t.title
}

// Description returns formatted album and genre info for display.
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

// trackDelegate is a custom list delegate that highlights the current track.
type trackDelegate struct {
	list.DefaultDelegate
	playlist *Playlist
}

func (d *trackDelegate) Render(w io.Writer, m list.Model, index int, item list.Item) {
	track, ok := item.(Track)
	if !ok {
		d.DefaultDelegate.Render(w, m, index, item)
		return
	}

	isSelected := index == m.Index()
	isCurrent := track.path != "" && track.path == d.playlist.CurrentTrack.path

	if isCurrent {
		saveTitle := d.DefaultDelegate.Styles.SelectedTitle
		saveDesc := d.DefaultDelegate.Styles.SelectedDesc
		saveNormTitle := d.DefaultDelegate.Styles.NormalTitle
		saveNormDesc := d.DefaultDelegate.Styles.NormalDesc

		if isSelected {
			d.DefaultDelegate.Styles.SelectedTitle = saveTitle.Foreground(lipgloss.ANSIColor(11))
			d.DefaultDelegate.Styles.SelectedDesc = saveDesc.Foreground(lipgloss.ANSIColor(11))
		} else {
			d.DefaultDelegate.Styles.NormalTitle = saveNormTitle.Foreground(lipgloss.ANSIColor(2))
			d.DefaultDelegate.Styles.NormalDesc = saveNormDesc.Foreground(lipgloss.ANSIColor(2))
		}

		defer func() {
			d.DefaultDelegate.Styles.SelectedTitle = saveTitle
			d.DefaultDelegate.Styles.SelectedDesc = saveDesc
			d.DefaultDelegate.Styles.NormalTitle = saveNormTitle
			d.DefaultDelegate.Styles.NormalDesc = saveNormDesc
		}()
	}

	d.DefaultDelegate.Render(w, m, index, item)
}

// Playlist manages a list of audio tracks and the currently selected one.
type Playlist struct {
	List         list.Model
	CurrentTrack Track
	Tracks       []Track
}

var supportedExt = map[string]bool{
	".mp3": true,
}

// NewPlaylist scans the given directory for supported audio files and returns a Playlist.
func NewPlaylist(path string) (*Playlist, error) {
	tracks, err := loadPlaylist(path)
	if err != nil {
		return nil, err
	}

	p := &Playlist{
		CurrentTrack: Track{},
		Tracks:       tracks,
	}

	items := make([]list.Item, len(tracks))

	for i, t := range tracks {
		items[i] = t
	}

	l := list.New(items, &trackDelegate{DefaultDelegate: list.NewDefaultDelegate(), playlist: p}, 0, 0)
	l.SetShowHelp(false)
	l.Title = "CD Tropa do Acerola"
	p.List = l

	return p, nil
}

// SetCurrentTrack stores the given track as the one currently being played.
func (p *Playlist) SetCurrentTrack(track Track) {
	p.CurrentTrack = track
}

// SelectedTrack returns the track currently highlighted in the list.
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

func (p *Playlist) PrevTrack() {
	p.List.CursorUp()
	// TODO: set currentTrack = prevCurrentTrack
}

func (p *Playlist) NextTrack() {
	p.List.CursorDown()
	// TODO: set currentTrack = nextCurrentTrack
}

// loadPlaylist reads all supported audio files from the given directory,
// extracts ID3 tags, and returns the parsed tracks.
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
			path:   filepath.Join(path, e.Name()),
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
