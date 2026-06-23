package audio

import (
	"errors"
	"math"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/mp3"
	"github.com/gopxl/beep/v2/speaker"
)

type volumeStreamer struct {
	src    beep.Streamer
	volume atomic.Int64
}

func (v *volumeStreamer) Stream(samples [][2]float64) (n int, ok bool) {
	n, ok = v.src.Stream(samples)
	if !ok {
		return n, false
	}
	gain := math.Pow(2, math.Float64frombits(uint64(v.volume.Load()))/6)
	for i := range samples[:n] {
		samples[i][0] *= gain
		samples[i][1] *= gain
	}
	return n, true
}

func (v *volumeStreamer) Err() error {
	return v.src.Err()
}

type Player struct {
	mu        sync.Mutex
	sr        beep.SampleRate
	ctrl      *beep.Ctrl
	vol       *volumeStreamer
	streamer  beep.StreamSeekCloser
	format    beep.Format
	tap       *Tap
	file      *os.File
	eqBands   [10]float64
	trackDone atomic.Bool
	volume    float64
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

	p.tap = NewTap(s, 2048)
	p.vol = &volumeStreamer{src: p.tap}
	p.vol.volume.Store(int64(math.Float64bits(p.volume)))
	p.ctrl = &beep.Ctrl{Streamer: p.vol}
	p.playing = true
	p.paused = false

	// Chain 10 biquad peaking EQ filters; each reads its gain from p.eqBands[i]
	for i := range 10 {
		s = newBiquad(s, EQFreqs[i], 1.4, &p.eqBands[i], float64(p.sr))
	}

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

func (p *Player) Volume() float64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.volume
}

func (p *Player) SetVolume(gain float64) {
	p.volume = max(min(gain, 6), -30)
	speaker.Lock()
	if p.vol != nil {
		p.vol.volume.Store(int64(math.Float64bits(p.volume)))
	}
	speaker.Unlock()
}

func (p *Player) Samples() ([]float64, error) {
	p.mu.Lock()
	tap := p.tap
	p.mu.Unlock()
	if tap == nil {
		return nil, errors.New("Tap needs to be initialized")
	}
	return tap.Samples(2048), nil
}

// SetEQBand sets a single EQ band's gain in dB, clamped to [-12, +12].
func (p *Player) SetEQBand(band int, dB float64) {
	if band < 0 || band >= 10 {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.eqBands[band] = max(min(dB, 12), -12)
}

// EQBands returns a copy of all 10 EQ band gains.
func (p *Player) EQBands() [10]float64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.eqBands
}
