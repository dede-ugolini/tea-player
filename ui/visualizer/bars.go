package visualizer

import "strings"

func (v *Visualizer) renderBars(bands [numBands]float64) string {
	height := max(v.height, 1)
	width := max(v.width, 1)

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

			style := specStyle(level)

			sb.WriteString(style.Render(strings.Repeat(block, width)))
			if i < numBands-1 {
				sb.WriteString(" ")
			}
		}
		lines = append(lines, sb.String())
	}
	return strings.Join(lines, "\n")
}
