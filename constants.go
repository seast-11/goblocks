package main

// Common named colors used across blocks.
const (
	ColorRed    = "#cc5454"
	ColorYellow = "#d4b06a"
	ColorGreen  = "#6bb86b"
)

// BlockSeparator is the delimiter between blocks in the output.
// With Nerd Fonts, try: ┋ (crisp thin vertical), ▐ (right block edge), or keep the classic │
const BlockSeparator = "┋"

// thresholdColor returns green/yellow/red based on a low/moderate/high threshold.
//   - green when value <= lowThreshold
//   - yellow when value <= highThreshold
//   - red when value > highThreshold
func thresholdColor(value int, lowThreshold, highThreshold int) string {
	switch {
	case value > highThreshold:
		return ColorRed
	case value > lowThreshold:
		return ColorYellow
	default:
		return ColorGreen
	}
}
