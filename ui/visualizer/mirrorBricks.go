package visualizer

import "strings"

func (v *Visualizer) renderMirrorBricks(bands [numBands]float64) string {
	half := v.height / 2

	lines := make([]string, v.height)
	pad := strings.Repeat(" ", v.gap)
	blank := strings.Repeat(" ", v.width)

	for row := range half {
		var sb strings.Builder

		// 0.0 at the center, 1.0 at the top
		rowThreshold := float64(half-1-row) / float64(half)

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

		// Top part
		lines[row] = sb.String()

		// Botton part
		lines[v.height-1-row] = sb.String()
	}

	return strings.Join(lines, "\n") + "\n"
}
