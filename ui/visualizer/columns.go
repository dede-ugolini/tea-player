package visualizer

import "strings"

// renderColumns draws many thin single-character-wide columns, interpolating
// between bands so adjacent columns vary slightly for a dense, organic look.
func (v *Visualizer) renderColumns(bands [numBands]float64) string {
	colsPer := v.width

	// Build per-column levels by interpolating between neighboring bands.
	totalCols := numBands * colsPer
	cols := make([]float64, totalCols)
	for b, level := range bands {
		nextLevel := level
		if b+1 < numBands {
			nextLevel = bands[b+1]
		}
		for c := range colsPer {
			t := float64(c) / float64(colsPer)
			cols[b*colsPer+c] = level*(1-t) + nextLevel*t
		}
	}

	lines := make([]string, v.height)
	pad := strings.Repeat(" ", v.gap)

	for row := range v.height {
		var sb strings.Builder
		rowBottom := float64(v.height-1-row) / float64(v.height)
		rowTop := float64(v.height-row) / float64(v.height)

		for b := range numBands {
			for c := range colsPer {
				level := cols[b*colsPer+c]
				var block string
				if level >= rowTop {
					block = "█"
				} else if level > rowBottom {
					frac := (level - rowBottom) / (rowTop - rowBottom)
					idx := int(frac * float64(len(barBlocks)-1))
					idx = max(0, min(idx, len(barBlocks)-1))
					block = barBlocks[idx]
				} else {
					block = " "
				}
				sb.WriteString(specStyle(rowBottom).Render(block))
			}
			if b < numBands-1 {
				sb.WriteString(pad)
			}
		}
		lines[row] = sb.String()
	}

	return strings.Join(lines, "\n")
}
