package ui

import (
	"fmt"
	"math"

	"github.com/mum4k/termdash/cell"
	"github.com/mum4k/termdash/widgets/gauge"
	"github.com/mum4k/termdash/widgets/linechart"
	"github.com/mum4k/termdash/widgets/text"

	"github.com/themaverickhome/go-top/internal/collector"
	"github.com/themaverickhome/go-top/internal/theme"
)

const gpuHistoryLen = 60

// GPUPanel holds the widgets for the GPU panel.
type GPUPanel struct {
	Chart       *linechart.LineChart
	VRAMBar     *gauge.Gauge
	InfoText    *text.Text
	history     []float64
	available   bool
}

// NewGPUPanel creates a new GPU panel.
func NewGPUPanel() (*GPUPanel, error) {
	p := &GPUPanel{
		history: make([]float64, 0, gpuHistoryLen),
	}
	var err error

	p.Chart, err = linechart.New(
		linechart.AxesCellOpts(cell.FgColor(theme.Gray)),
		linechart.YLabelCellOpts(cell.FgColor(theme.Gray)),
		linechart.XLabelCellOpts(cell.FgColor(theme.Gray)),
	)
	if err != nil {
		return nil, err
	}

	p.VRAMBar, err = gauge.New(gauge.Height(1), gauge.Color(theme.Blue), gauge.HideTextProgress())
	if err != nil {
		return nil, err
	}

	p.InfoText, err = text.New(text.WrapAtRunes())
	if err != nil {
		return nil, err
	}

	return p, nil
}

// Update refreshes the GPU panel widgets with new data.
func (p *GPUPanel) Update(data collector.GPUData) error {
	p.available = data.Available

	if !data.Available {
		p.InfoText.Reset()
		p.InfoText.Write(
			"\n\n    No GPU Detected\n\n    nvidia-smi not found",
			text.WriteCellOpts(cell.FgColor(theme.Gray)),
		)
		return nil
	}

	// Update utilization history
	p.history = append(p.history, float64(data.Utilization))
	if len(p.history) > gpuHistoryLen {
		p.history = p.history[len(p.history)-gpuHistoryLen:]
	}

	// Update line chart
	if len(p.history) > 1 {
		if err := p.Chart.Series("gpu_util", p.history,
			linechart.SeriesCellOpts(cell.FgColor(theme.Purple)),
		); err != nil {
			return err
		}
	}

	// VRAM bar
	vramPct := 0
	if data.VRAMTotalMB > 0 {
		vramPct = int(math.Round(data.VRAMUsedMB / data.VRAMTotalMB * 100))
	}
	if err := p.VRAMBar.Percent(clampPct(vramPct)); err != nil {
		return err
	}

	// Info text
	p.InfoText.Reset()
	p.InfoText.Write("  Utilization\n", text.WriteCellOpts(cell.FgColor(theme.Gray)))
	p.InfoText.Write(
		fmt.Sprintf("    %d%%\n", data.Utilization),
		text.WriteCellOpts(cell.FgColor(theme.Green)),
	)
	p.InfoText.Write("  Temp\n", text.WriteCellOpts(cell.FgColor(theme.Gray)))

	// Color temp based on severity
	tempColor := theme.Cyan
	if data.Temperature > 80 {
		tempColor = theme.Red
	} else if data.Temperature > 65 {
		tempColor = theme.Yellow
	}
	p.InfoText.Write(
		fmt.Sprintf("    %d°C\n", data.Temperature),
		text.WriteCellOpts(cell.FgColor(tempColor)),
	)
	p.InfoText.Write("  Fan Speed\n", text.WriteCellOpts(cell.FgColor(theme.Gray)))
	p.InfoText.Write(
		fmt.Sprintf("    %d%%\n", data.FanSpeed),
		text.WriteCellOpts(cell.FgColor(theme.White)),
	)
	p.InfoText.Write(
		fmt.Sprintf("\n  VRAM  %.1f / %.1f GiB",
			data.VRAMUsedMB/1024, data.VRAMTotalMB/1024),
		text.WriteCellOpts(cell.FgColor(theme.Cyan)),
	)

	return nil
}
