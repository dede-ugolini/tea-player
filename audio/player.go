package audio

import (
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/mp3"
	"github.com/gopxl/beep/v2/speaker"
)

type Player struct {
	mu        sync.Mutex
	sr        beep.SampleRate
	ctrl      *beep.Ctrl
	streamer  beep.StreamSeekCloser
	format    beep.Format
	file      *os.File
	trackDone atomic.Bool
	playing   bool
	paused    bool
}

func NewPlayer(sr beep.SampleRate) (*Player, error) {
	err := speaker.Init(sr, sr.N(time.Second/10))
	if err != nil {
		return nil, err
	}
	return &Player{
		sr: sr,
	}, nil
}

// Stop halts playback and releases resources.
func (p *Player) Stop() {
	speaker.Clear()
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.streamer != nil {
		_ = p.streamer.Close()
		p.streamer = nil
	}
	if p.file != nil {
		_ = p.file.Close()
		p.file = nil
	}
	p.ctrl = nil
	p.playing = false
	p.paused = false
	p.trackDone.Store(false)
}

// Play opens and starts playing an MP3 file, building the full audio pipeline.
func (p *Player) Play(path string) error {
	p.Stop()
	f, err := os.Open(path)
	if err != nil {
		return err
	}

	streamer, format, err := mp3.Decode(f)
	if err != nil {
		_ = f.Close()
		return err
	}

	p.mu.Lock()
	p.file = f
	p.streamer = streamer
	p.format = format
	p.trackDone.Store(false)

	var s beep.Streamer = streamer

	if format.SampleRate != p.sr {
		s = beep.Resample(4, format.SampleRate, p.sr, s)
	}

	p.ctrl = &beep.Ctrl{Streamer: p.streamer}
	p.playing = true
	p.paused = false

	p.mu.Unlock()

	speaker.Play(beep.Seq(p.ctrl, beep.Callback(func() {
		p.trackDone.Store(true)
	})))
	return nil
}

func (p *Player) Close() {
	p.Stop()
}

func (p *Player) Position() time.Duration {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.streamer == nil {
		return 0
	}
	return p.format.SampleRate.D(p.streamer.Position())
}

func (p *Player) Duration() time.Duration {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.streamer == nil {
		return 0
	}
	return p.format.SampleRate.D(p.streamer.Len())
}

// TrackDone returns true if the current track has finished playing.
func (p *Player) TrackDone() bool {
	return p.trackDone.Load()
}

func (p *Player) IsPlaying() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.playing
}

// IsPaused return true if playing is paused.
func (p *Player) IsPaused() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.paused
}

func (p *Player) TogglePause() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.ctrl == nil {
		return
	}
	p.ctrl.Paused = !p.ctrl.Paused
	p.paused = !p.paused
}

func (p *Player) Seek(d time.Duration) error {
	speaker.Lock()
	defer speaker.Unlock()
	if p.streamer == nil {
		return nil
	}

	pos := p.format.SampleRate.D(p.streamer.Position())
	n := max(0, p.format.SampleRate.N(pos+d))

	if n >= p.streamer.Len() {
		n = p.streamer.Len() - 1
	}

	return p.streamer.Seek(n)
}
