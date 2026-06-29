package visualizer

import (
	"math"
	"math/cmplx"
	"strings"

	"playlist/ui/styles"

	"charm.land/lipgloss/v2"
	"github.com/madelynnblue/go-dsp/fft"
)

var Theme = styles.NewDefaultTheme()

const (
	numBands = 10
	fftSize  = 2048
)

const (
	visualizerBars = iota
	visualizerBricks
	visualizerCount
)

// Frequency edges for 10 spectrum bands (Hz)
var bandEdges = [11]float64{20, 100, 200, 400, 800, 1600, 3200, 6400, 12800, 16000, 20000}

// Visualizer performs FFT analysis and renders spectrum bars.
type Visualizer struct {
	prev   [numBands]float64 // previous frame for temporal smoothing
	sr     float64
	buf    []float64 // reusable FFT buffer to avoid per-frame allocation
	height int
	width  int
	mode   int
}

// NewVisualizer creates e return a Visualizer for the given sample rate.
func NewVisualizer(sr float64) *Visualizer {
	return &Visualizer{
		sr:     sr,
		buf:    make([]float64, fftSize),
		height: 5,
		width:  5,
	}
}

func (v *Visualizer) NextMode() {
	v.mode = (v.mode + 1) % visualizerCount
}

func (v *Visualizer) PrevMode() {
	v.mode = (v.mode - 1 + visualizerCount) % visualizerCount
}

func (v *Visualizer) IncreaseHeight() {
	v.height = v.height + 1
}

func (v *Visualizer) DecreaseHeight() {
	v.height = max(v.height-1, 1)
}

func (v *Visualizer) IncreaseWidth() {
	v.width = v.width + 1
}

func (v *Visualizer) DecreaseWidth() {
	v.width = max(v.width-1, 1)
}

func (v *Visualizer) Render(bands [numBands]float64) string {
	height := max(v.height, 1)
	width := max(v.width, 1)
	barBlocks := []string{" ", "▁", "▂", "▃", "▄", "▅", "▆", "▇", "█"}

	var lines []string
	for row := v.height - 1; row >= 0; row-- {
		var sb strings.Builder
		for i, level := range bands {
			fullRows := int(level * float64(height))
			fraction := level*float64(height) - float64(fullRows)

			var idx int
			switch {
			case row < fullRows:
				idx = len(barBlocks) - 1
			case row == fullRows:
				idx = int(fraction * float64(len(barBlocks)-1))
			default:
				idx = 0
			}
			idx = max(0, min(idx, len(barBlocks)-1))

			block := barBlocks[idx]

			var style lipgloss.Style
			switch {
			case level > 0.75:
				style = Theme.Spectrum.High
			case level > 0.45:
				style = Theme.Spectrum.Mid
			default:
				style = Theme.Spectrum.Low
			}

			sb.WriteString(style.Render(strings.Repeat(block, width)))
			if i < numBands-1 {
				sb.WriteString(" ")
			}
		}
		lines = append(lines, sb.String())
	}
	return strings.Join(lines, "\n")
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
