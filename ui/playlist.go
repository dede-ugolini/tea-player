package ui

import (
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"time"

	"charm.land/bubbles/v2/list"
	"charm.land/lipgloss/v2"
	"github.com/dhowden/tag"
)

const (
	FOCUS_SHUFFLE = iota
	FOCUS_BACKWARD
	FOCUS_PLAY_PAUSE
	FOCUS_FOWARD
	FOCUS_REPEAT
	countFocusControl
	focusSeekBar
)

type focus int

// Playlist manages a list of audio tracks and the currently selected one.
type Playlist struct {
	List                 list.Model
	Tracks               []Track
	history              []int
	OrderPosition        []int
	focus                focus
	CurrentTrackPosition int
	backwardFlashUntil   time.Time
	forwardFlashUntil    time.Time
	shuffle              bool
	repeat               bool
	paused               bool
}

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

func (t Track) Path() string {
	return t.path
}

func (t Track) Name() string {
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

	if d.isCurrentTrack(track) {
		defer d.applyHighlight(index == m.Index())()
	}

	d.DefaultDelegate.Render(w, m, index, item)
}

func (d *trackDelegate) isCurrentTrack(track Track) bool {
	return track.path != "" && track.path == d.playlist.CurrentTrack().Path()
}

func (d *trackDelegate) applyHighlight(isSelected bool) func() {
	title := d.Styles.SelectedTitle
	desc := d.Styles.SelectedDesc
	normTitle := d.Styles.NormalTitle
	normDesc := d.Styles.NormalDesc

	if isSelected {
		d.Styles.SelectedTitle = title.Foreground(lipgloss.ANSIColor(11))
		d.Styles.SelectedDesc = desc.Foreground(lipgloss.ANSIColor(11))
	} else {
		d.Styles.NormalTitle = normTitle.Foreground(lipgloss.ANSIColor(2))
		d.Styles.NormalDesc = normDesc.Foreground(lipgloss.ANSIColor(2))
	}

	return func() {
		d.Styles.SelectedTitle = title
		d.Styles.SelectedDesc = desc
		d.Styles.NormalTitle = normTitle
		d.Styles.NormalDesc = normDesc
	}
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

	var orderPosition []int
	for i := range tracks {
		orderPosition = append(orderPosition, i)
	}

	p := &Playlist{
		Tracks:               tracks,
		history:              []int{},
		OrderPosition:        orderPosition,
		CurrentTrackPosition: 0,
		shuffle:              false,
		repeat:               false,
		paused:               false,
	}

	items := make([]list.Item, len(tracks))

	for i, t := range tracks {
		items[i] = t
	}

	l := list.New(items, &trackDelegate{DefaultDelegate: list.NewDefaultDelegate(), playlist: p}, 0, 0)
	l.Title = "CD Tropa do Acerola"
	p.List = l
	p.List.SetShowHelp(false)

	return p, nil
}

func (p *Playlist) nextFocus() {
	p.focus = (p.focus + 1) % countFocusControl
}

func (p *Playlist) prevFocus() {
	p.focus = (p.focus - 1 + countFocusControl) % countFocusControl
}

func (p *Playlist) CurrentTrack() Track {
	return p.Tracks[p.CurrentTrackPosition]
}

func (p *Playlist) PrevTrack() {
	if len(p.history) > 0 {
		last := len(p.history) - 1
		p.CurrentTrackPosition = p.history[last]
		p.history = p.history[:last]
		return
	}
	if p.CurrentTrackPosition > 0 {
		p.CurrentTrackPosition--
	}
}

func (p *Playlist) NextTrack() {
	if p.shuffle {
		p.history = append(p.history, p.CurrentTrackPosition)
		i := rand.Intn(len(p.OrderPosition))
		p.CurrentTrackPosition = i
		return
	}
	if p.CurrentTrackPosition < len(p.Tracks)-1 {
		p.CurrentTrackPosition++
	}
}

func (p *Playlist) ToggleRepeat() {
	p.repeat = !p.repeat
}

func (p *Playlist) ToggleShuffle() {
	p.shuffle = !p.shuffle
	if p.shuffle {
		p.doShuffle()
	} else {
		for i := range p.OrderPosition {
			p.OrderPosition[i] = i
		}
	}
}

func (p *Playlist) doShuffle() {
	for i := range p.OrderPosition {
		j := rand.Intn(i + 1)
		p.OrderPosition[i], p.OrderPosition[j] = p.OrderPosition[j], p.OrderPosition[i]
	}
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
