package ui

import (
	"math"
	"math/cmplx"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/madelynnblue/go-dsp/fft"
)

const (
	numBands = 10
	fftSize  = 2048
)

// Frequency edges for 10 spectrum bands (Hz)
var bandEdges = [11]float64{20, 100, 200, 400, 800, 1600, 3200, 6400, 12800, 16000, 20000}

// Visualizer performs FFT analysis and renders spectrum bars.
type Visualizer struct {
	prev [numBands]float64 // previous frame for temporal smoothing
	sr   float64
	buf  []float64 // reusable FFT buffer to avoid per-frame allocation
}

// NewVisualizer creates e return a Visualizer for the given sample rate.
func NewVisualizer(sr float64) *Visualizer {
	return &Visualizer{
		sr:  sr,
		buf: make([]float64, fftSize),
	}
}

func (v *Visualizer) Render(bands [numBands]float64) string {
	// Unicode block elements for bar height (9 levels including space)
	barBlocks := []string{" ", "▁", "▂", "▃", "▄", "▅", "▆", "▇", "█"}

	var sb strings.Builder

	for i, level := range bands {
		idx := int(level * float64(len(barBlocks)-1))
		idx = max(0, min(idx, len(barBlocks)-1))

		block := barBlocks[idx]

		var style lipgloss.Style

		switch {
		case level > 0.75:
			style = lipgloss.NewStyle().Foreground(lipgloss.Green)
		case level > 0.45:
			style = lipgloss.NewStyle().Foreground(lipgloss.Yellow)
		default:
			style = lipgloss.NewStyle().Foreground(lipgloss.Red)
		}

		sb.WriteString(style.Render(strings.Repeat(block, 5)))
		if i < numBands-1 {
			sb.WriteString(" ")
		}
	}

	return sb.String()
}

// Analyze runs FFT on raw audio samples and returns 10 normalized band levels (0-1)
func (v *Visualizer) Analyze(samples []float64) [numBands]float64 {
	var bands [numBands]float64
	if len(samples) == 0 {
		for b := range numBands {
			bands[b] = v.prev[b] * 0.8
			v.prev[b] = bands[b]
		}
		return bands
	}

	clear(v.buf)
	copy(v.buf, samples)
	v.applyHannWindow()

	spectrum := fft.FFTReal(v.buf)
	binHz := v.sr / float64(fftSize)

	for b := range numBands {
		avg := v.averageBandMagnitude(spectrum, binHz, b)
		bands[b] = v.normalizeAndSmooth(avg, v.prev[b])
		v.prev[b] = bands[b]
	}

	return bands
}

func (v *Visualizer) applyHannWindow() {
	for i := range fftSize {
		w := 0.5 * (1 - math.Cos(2*math.Pi*float64(i)/float64(fftSize-1)))
		v.buf[i] *= w
	}
}

func (v *Visualizer) averageBandMagnitude(spectrum []complex128, binHz float64, b int) float64 {
	loIdx := int(bandEdges[b] / binHz)
	hiIdx := int(bandEdges[b+1] / binHz)
	if loIdx < 1 {
		loIdx = 1
	}
	halfLen := len(spectrum) / 2
	if hiIdx >= halfLen {
		hiIdx = halfLen - 1
	}

	var sum float64
	count := 0
	for i := loIdx; i <= hiIdx; i++ {
		sum += cmplx.Abs(spectrum[i])
		count++
	}
	if count > 0 {
		sum /= float64(count)
	}
	return sum
}

func (v *Visualizer) normalizeAndSmooth(raw, prev float64) float64 {
	val := 0.0
	if raw > 0 {
		val = (20*math.Log10(raw) + 10) / 50
	}
	val = max(0, min(1, val))

	if val > prev {
		val = val*0.6 + prev*0.4
	} else {
		val = val*0.25 + prev*0.75
	}
	return val
}
