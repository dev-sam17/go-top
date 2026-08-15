// Package theme defines the btop-inspired color palette for go-top.
package theme

import "github.com/mum4k/termdash/cell"

// Primary colors matching the btop++ dark theme.
var (
	// Cyan is used for primary text, network download, and highlights.
	Cyan = cell.ColorNumber(51) // #00ffff

	// Magenta is used for CPU arcs, memory bars, and accents.
	Magenta = cell.ColorNumber(201) // #ff00ff

	// HotPink is used for the CPU donut and memory total bar.
	HotPink = cell.ColorNumber(206) // #ff5faf

	// Purple is used for memory buffered bars.
	Purple = cell.ColorNumber(93) // #8700ff

	// Blue is used for memory used and CPU core bars.
	Blue = cell.ColorNumber(33) // #0087ff

	// DarkBlue is used for secondary bars.
	DarkBlue = cell.ColorNumber(24) // #005f87

	// Green is used for percentage highlights and positive values.
	Green = cell.ColorNumber(46) // #00ff00

	// Yellow is used for warning-level temperatures.
	Yellow = cell.ColorNumber(226) // #ffff00

	// White is used for labels and static text.
	White = cell.ColorNumber(15) // #ffffff

	// Gray is used for secondary labels.
	Gray = cell.ColorNumber(245) // #8a8a8a

	// DarkGray is used for empty bar backgrounds.
	DarkGray = cell.ColorNumber(236) // #303030

	// Red is used for critical values.
	Red = cell.ColorNumber(196) // #ff0000

	// CyanDark is used for teal/dark cyan elements.
	CyanDark = cell.ColorNumber(37) // #00afaf

	// PinkLight is used for upload sparklines.
	PinkLight = cell.ColorNumber(213) // #ff87ff
)
