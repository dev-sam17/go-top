// Package ui constructs the termdash widgets and layout for go-top.
package ui

import (
	"fmt"
	"math"

	"github.com/mum4k/termdash/cell"
	"github.com/mum4k/termdash/linestyle"
	"github.com/mum4k/termdash/widgets/donut"
	"github.com/mum4k/termdash/widgets/gauge"
	"github.com/mum4k/termdash/widgets/text"

	"github.com/themaverickhome/go-top/internal/collector"
	"github.com/themaverickhome/go-top/internal/theme"
)

// CPUPanel holds the widgets for the CPU panel.
type CPUPanel struct {
	Donut     *donut.Donut
	CoreBars  []*gauge.Gauge
	InfoText  *text.Text
}

// NewCPUPanel creates a new CPU panel with pre-initialized widgets.
func NewCPUPanel(maxCores int) (*CPUPanel, error) {
	p := &CPUPanel{}

	// Donut for overall CPU usage
	d, err := donut.New(
		donut.CellOpts(cell.FgColor(theme.HotPink)),
		donut.Label("CPU Usage", cell.FgColor(theme.White)),
	)
	if err != nil {
		return nil, fmt.Errorf("creating donut: %w", err)
	}
	p.Donut = d

	// Per-core gauge bars
	coreColors := []cell.Color{
		theme.Blue, theme.Blue, theme.Purple, theme.Purple,
		theme.Magenta, theme.Magenta, theme.HotPink, theme.HotPink,
		theme.Cyan, theme.Cyan, theme.CyanDark, theme.CyanDark,
		theme.Green, theme.Green, theme.Yellow, theme.Yellow,
	}

	for i := 0; i < maxCores; i++ {
		color := coreColors[i%len(coreColors)]
		g, err := gauge.New(
			gauge.Height(1),
			gauge.Color(color),
			gauge.Border(linestyle.None),
			gauge.HideTextProgress(),
		)
		if err != nil {
			return nil, fmt.Errorf("creating core gauge %d: %w", i, err)
		}
		p.CoreBars = append(p.CoreBars, g)
	}

	// Info text widget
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

	// Update per-core bars
	for i, g := range p.CoreBars {
		if i < len(data.PerCorePercent) {
			corePct := int(math.Round(data.PerCorePercent[i]))
			if corePct < 0 {
				corePct = 0
			}
			if corePct > 100 {
				corePct = 100
			}
			if err := g.Percent(corePct); err != nil {
				return err
			}
		}
	}

	// Update info text
	p.InfoText.Reset()

	// Core/thread info and frequency
	freq := data.FrequencyMHz / 1000.0
	if freq < 0.01 {
		freq = data.FrequencyMHz
	}

	info := fmt.Sprintf("  %d-Core %d-Thread    %.2f GHz\n\n",
		data.Cores, data.Threads, freq)
	p.InfoText.Write(info, text.WriteCellOpts(cell.FgColor(theme.Cyan)))

	// Per-core labels
	for i := range p.CoreBars {
		if i < len(data.PerCorePercent) {
			label := fmt.Sprintf("  C%-2d %3.0f%%\n", i, data.PerCorePercent[i])
			p.InfoText.Write(label, text.WriteCellOpts(cell.FgColor(theme.White)))
		}
	}

	// Load average
	p.InfoText.Write(
		fmt.Sprintf("\n  Load Average: %.2f  %.2f  %.2f",
			data.LoadAvg1, data.LoadAvg5, data.LoadAvg15),
		text.WriteCellOpts(cell.FgColor(theme.Gray)),
	)

	return nil
}
