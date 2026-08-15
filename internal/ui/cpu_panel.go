package ui

import (
	"fmt"
	"math"

	"github.com/mum4k/termdash/cell"
	"github.com/mum4k/termdash/widgets/donut"
	"github.com/mum4k/termdash/widgets/text"

	"github.com/themaverickhome/go-top/internal/collector"
	"github.com/themaverickhome/go-top/internal/theme"
)

// CPUPanel holds the widgets for the CPU panel.
type CPUPanel struct {
	Donut    *donut.Donut
	InfoText *text.Text
	maxCores int
}

// NewCPUPanel creates a new CPU panel with pre-initialized widgets.
func NewCPUPanel(maxCores int) (*CPUPanel, error) {
	p := &CPUPanel{maxCores: maxCores}

	// Donut for overall CPU usage
	d, err := donut.New(
		donut.CellOpts(cell.FgColor(theme.HotPink)),
		donut.Label("CPU Usage", cell.FgColor(theme.White)),
		donut.HolePercent(60),
	)
	if err != nil {
		return nil, fmt.Errorf("creating donut: %w", err)
	}
	p.Donut = d

	// Info text widget for everything else
	t, err := text.New(text.WrapAtRunes())
	if err != nil {
		return nil, fmt.Errorf("creating info text: %w", err)
	}
	p.InfoText = t

	return p, nil
}

// Update refreshes all CPU panel widgets with new data.
func (p *CPUPanel) Update(data collector.CPUData) error {
	// Update donut
	pct := int(math.Round(data.OverallPercent))
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	if err := p.Donut.Percent(pct); err != nil {
		return err
	}

	// Update info text
	p.InfoText.Reset()

	// Core/thread info and frequency
	freq := data.FrequencyMHz / 1000.0
	if freq < 0.01 {
		freq = data.FrequencyMHz
	}

	header := fmt.Sprintf("  %-16s %7.2f GHz\n\n",
		fmt.Sprintf("%d-Core %d-Thread", data.Cores, data.Threads), freq)
	p.InfoText.Write(header, text.WriteCellOpts(cell.FgColor(theme.Cyan)))

	coreColors := []cell.Color{
		theme.Blue, theme.Blue, theme.Purple, theme.Purple,
		theme.Magenta, theme.Magenta, theme.HotPink, theme.HotPink,
		theme.Cyan, theme.Cyan, theme.CyanDark, theme.CyanDark,
		theme.Green, theme.Green, theme.Yellow, theme.Yellow,
	}

	// Per-core labels and smooth progress bars
	barWidth := 20
	for i := 0; i < p.maxCores; i++ {
		corePct := 0.0
		if i < len(data.PerCorePercent) {
			corePct = data.PerCorePercent[i]
		}
		
		color := coreColors[i%len(coreColors)]
		
		// Write "C0 "
		p.InfoText.Write(fmt.Sprintf("  C%-2d ", i), text.WriteCellOpts(cell.FgColor(theme.White)))
		// Write the bar
		barStr := ProgressBar(barWidth, corePct)
		p.InfoText.Write(barStr, text.WriteCellOpts(cell.FgColor(color)))
		// Write percentage
		p.InfoText.Write(fmt.Sprintf(" %4.0f%%\n", corePct), text.WriteCellOpts(cell.FgColor(theme.Cyan)))
	}

	// Load average
	p.InfoText.Write(
		fmt.Sprintf("\n  Load Average: %.2f  %.2f  %.2f",
			data.LoadAvg1, data.LoadAvg5, data.LoadAvg15),
		text.WriteCellOpts(cell.FgColor(theme.Gray)),
	)

	return nil
}
