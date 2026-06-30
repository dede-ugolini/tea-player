package visualizer

import (
	"strings"
)

// renderBricks draws solid block columns with visible gaps between rows and bands.
// Uses half-height blocks (▄) so each brick is half a terminal row, with blank
// gaps between them, keeping total height equal to the bars visualizer.
func (v *Visualizer) renderBricks(bands [numBands]float64) string {
	lines := make([]string, v.height)
	pad := strings.Repeat(" ", v.gap)
	blank := strings.Repeat(" ", v.width)

	for row := range v.height {
		var sb strings.Builder
		rowThreshold := float64(v.height-1-row) / float64(v.height)

		for b, level := range bands {
			style := specStyle(rowThreshold)
			if level > rowThreshold {
				sb.WriteString(style.Render(strings.Repeat("▄", v.width)))
			} else {
				sb.WriteString(blank)
			}
			if b < numBands-1 {
				sb.WriteString(pad)
			}
		}
		lines[row] = sb.String()
	}

	return strings.Join(lines, "\n")
}
