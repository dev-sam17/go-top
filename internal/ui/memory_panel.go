package ui

import (
	"fmt"
	"math"

	"github.com/mum4k/termdash/cell"
	"github.com/mum4k/termdash/widgets/gauge"
	"github.com/mum4k/termdash/widgets/text"

	"github.com/themaverickhome/go-top/internal/collector"
	"github.com/themaverickhome/go-top/internal/theme"
)

// MemoryPanel holds the widgets for the Memory panel.
type MemoryPanel struct {
	TotalBar    *gauge.Gauge
	UsedBar     *gauge.Gauge
	BufferedBar *gauge.Gauge
	FreeBar     *gauge.Gauge
	CachedBar   *gauge.Gauge
	SwapBar     *gauge.Gauge
	InfoText    *text.Text
}

// NewMemoryPanel creates a new Memory panel with all gauge widgets.
func NewMemoryPanel() (*MemoryPanel, error) {
	p := &MemoryPanel{}
	var err error

	p.TotalBar, err = gauge.New(gauge.Height(1), gauge.Color(theme.HotPink), gauge.HideTextProgress())
	if err != nil {
		return nil, err
	}
	p.UsedBar, err = gauge.New(gauge.Height(1), gauge.Color(theme.Blue), gauge.HideTextProgress())
	if err != nil {
		return nil, err
	}
	p.BufferedBar, err = gauge.New(gauge.Height(1), gauge.Color(theme.Purple), gauge.HideTextProgress())
	if err != nil {
		return nil, err
	}
	p.FreeBar, err = gauge.New(gauge.Height(1), gauge.Color(theme.Cyan), gauge.HideTextProgress())
	if err != nil {
		return nil, err
	}
	p.CachedBar, err = gauge.New(gauge.Height(1), gauge.Color(theme.CyanDark), gauge.HideTextProgress())
	if err != nil {
		return nil, err
	}
	p.SwapBar, err = gauge.New(gauge.Height(1), gauge.Color(theme.HotPink), gauge.HideTextProgress())
	if err != nil {
		return nil, err
	}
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

	// Total bar — always 100%
	if err := p.TotalBar.Percent(100); err != nil {
		return err
	}

	// Used bar
	usedPct := int(math.Round(data.UsedGB / totalGB * 100))
	if err := p.UsedBar.Percent(clampPct(usedPct)); err != nil {
		return err
	}

	// Buffered bar
	bufPct := int(math.Round(data.BufferedGB / totalGB * 100))
	if err := p.BufferedBar.Percent(clampPct(bufPct)); err != nil {
		return err
	}

	// Free bar
	freePct := int(math.Round(data.FreeGB / totalGB * 100))
	if err := p.FreeBar.Percent(clampPct(freePct)); err != nil {
		return err
	}

	// Cached bar
	cachePct := int(math.Round(data.CachedGB / totalGB * 100))
	if err := p.CachedBar.Percent(clampPct(cachePct)); err != nil {
		return err
	}

	// Swap bar
	swapPct := int(math.Round(data.SwapPercent))
	if err := p.SwapBar.Percent(clampPct(swapPct)); err != nil {
		return err
	}

	// Info text
	p.InfoText.Reset()
	p.InfoText.Write(
		fmt.Sprintf("  Total       %.1f GiB\n", data.TotalGB),
		text.WriteCellOpts(cell.FgColor(theme.White)),
	)
	p.InfoText.Write(
		fmt.Sprintf("  Used        %.1f GiB\n", data.UsedGB),
		text.WriteCellOpts(cell.FgColor(theme.White)),
	)
	p.InfoText.Write(
		fmt.Sprintf("  Buffered    %.1f GiB\n", data.BufferedGB),
		text.WriteCellOpts(cell.FgColor(theme.White)),
	)
	p.InfoText.Write(
		fmt.Sprintf("  Free        %.1f GiB\n", data.FreeGB),
		text.WriteCellOpts(cell.FgColor(theme.White)),
	)
	p.InfoText.Write(
		fmt.Sprintf("  Cached      %.1f GiB\n", data.CachedGB),
		text.WriteCellOpts(cell.FgColor(theme.White)),
	)

	p.InfoText.Write(
		fmt.Sprintf("\n  RAM Usage                %d%%\n", int(math.Round(data.UsedPercent))),
		text.WriteCellOpts(cell.FgColor(theme.Green)),
	)
	p.InfoText.Write(
		fmt.Sprintf("  Swap     %.1f / %.1f GiB  %d%%",
			data.SwapUsedGB, data.SwapTotalGB, int(math.Round(data.SwapPercent))),
		text.WriteCellOpts(cell.FgColor(theme.Magenta)),
	)

	return nil
}

func clampPct(v int) int {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}
