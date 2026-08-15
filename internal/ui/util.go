package ui

import "strings"

// blocks are the unicode partial blocks from 0 to 8/8.
var blocks = []rune{' ', '▏', '▎', '▍', '▌', '▋', '▊', '▉', '█'}

// ProgressBar generates a string of unicode blocks representing a progress bar.
// It provides sub-character horizontal resolution (8 steps per character).
func ProgressBar(width int, percentage float64) string {
	if width <= 0 {
		return ""
	}
	if percentage > 100 {
	}
	if percentage < 0 {
		percentage = 0
	}
	if percentage > 100 {
		percentage = 100
	}

	fillAmount := (percentage / 100.0) * float64(width)
	fullBlocks := int(fillAmount)
	fraction := fillAmount - float64(fullBlocks)
	fractionIndex := int(fraction * float64(len(blocks)-1)) // 0 to 7

	var sb strings.Builder
	for i := 0; i < fullBlocks; i++ {
		sb.WriteRune(blocks[8]) // full block
	}

	if fullBlocks < width {
		// Draw the partial block
		sb.WriteRune(blocks[fractionIndex])

		// Fill the rest with spaces
		for i := fullBlocks + 1; i < width; i++ {
			sb.WriteRune(' ')
		}
	}

	return sb.String()
}
