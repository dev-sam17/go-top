package ui

import (
	"fmt"
	"math"

	"github.com/mum4k/termdash/cell"
	"github.com/mum4k/termdash/widgets/text"

	"github.com/themaverickhome/go-top/internal/collector"
	"github.com/themaverickhome/go-top/internal/theme"
)

// MemoryPanel holds the widgets for the Memory panel.
type MemoryPanel struct {
	InfoText *text.Text
}

// NewMemoryPanel creates a new Memory panel.
func NewMemoryPanel() (*MemoryPanel, error) {
	p := &MemoryPanel{}
	var err error

	p.InfoText, err = text.New(text.WrapAtRunes())
	if err != nil {
		return nil, err
	}

	return p, nil
}

// Update refreshes all memory panel widgets with new data.
func (p *MemoryPanel) Update(data collector.MemoryData) error {
	totalGB := data.TotalGB
	if totalGB < 0.01 {
		totalGB = 1 // prevent div by zero
	}

	p.InfoText.Reset()
	
	barWidth := 25

	writeRow := func(label string, valGB float64, color cell.Color) {
		pct := (valGB / totalGB) * 100
		p.InfoText.Write(fmt.Sprintf("  %-10s ", label), text.WriteCellOpts(cell.FgColor(theme.White)))
		p.InfoText.Write(ProgressBar(barWidth, pct), text.WriteCellOpts(cell.FgColor(color)))
		p.InfoText.Write(fmt.Sprintf(" %5.1f GiB\n", valGB), text.WriteCellOpts(cell.FgColor(theme.White)))
	}

	// Always 100% for total
	p.InfoText.Write(fmt.Sprintf("  %-10s ", "Total"), text.WriteCellOpts(cell.FgColor(theme.White)))
	p.InfoText.Write(ProgressBar(barWidth, 100.0), text.WriteCellOpts(cell.FgColor(theme.HotPink)))
	p.InfoText.Write(fmt.Sprintf(" %5.1f GiB\n", data.TotalGB), text.WriteCellOpts(cell.FgColor(theme.White)))

	writeRow("Used", data.UsedGB, theme.Blue)
	writeRow("Buffered", data.BufferedGB, theme.Purple)
	writeRow("Free", data.FreeGB, theme.Cyan)
	writeRow("Cached", data.CachedGB, theme.CyanDark)

	p.InfoText.Write(
		fmt.Sprintf("\n  RAM Usage %*s %3d%%\n\n", barWidth+5, "", int(math.Round(data.UsedPercent))),
		text.WriteCellOpts(cell.FgColor(theme.Green)),
	)
	
	p.InfoText.Write("  Swap       ", text.WriteCellOpts(cell.FgColor(theme.White)))
	swapBarWidth := 15
	p.InfoText.Write(ProgressBar(swapBarWidth, data.SwapPercent), text.WriteCellOpts(cell.FgColor(theme.Magenta)))
	p.InfoText.Write(
		fmt.Sprintf(" %5.1f / %4.1f GiB %3d%%", data.SwapUsedGB, data.SwapTotalGB, int(math.Round(data.SwapPercent))),
		text.WriteCellOpts(cell.FgColor(theme.Magenta)),
	)

	return nil
}
