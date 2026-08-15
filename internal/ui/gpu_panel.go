package ui

import (
	"fmt"

	"github.com/mum4k/termdash/cell"
	"github.com/mum4k/termdash/widgets/linechart"
	"github.com/mum4k/termdash/widgets/text"

	"github.com/themaverickhome/go-top/internal/collector"
	"github.com/themaverickhome/go-top/internal/theme"
)

const gpuHistoryLen = 60

// GPUPanel holds the widgets for the GPU panel.
type GPUPanel struct {
	Chart     *linechart.LineChart
	InfoText  *text.Text
	history   []float64
	available bool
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

	p.InfoText, err = text.New(text.WrapAtRunes())
	if err != nil {
		return nil, err
	}

	return p, nil
}

// Update refreshes the GPU panel widgets with new data.
func (p *GPUPanel) Update(data collector.GPUData) error {
	p.available = data.Available

	p.InfoText.Reset()

	if !data.Available {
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

	// Info text
	p.InfoText.Write("\n  Utilization\n", text.WriteCellOpts(cell.FgColor(theme.Gray)))
	p.InfoText.Write(
		fmt.Sprintf("    %3d%%\n\n", data.Utilization),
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
		fmt.Sprintf("    %3d°C\n\n", data.Temperature),
		text.WriteCellOpts(cell.FgColor(tempColor)),
	)
	
	p.InfoText.Write("  Fan Speed\n", text.WriteCellOpts(cell.FgColor(theme.Gray)))
	p.InfoText.Write(
		fmt.Sprintf("    %3d%%\n", data.FanSpeed),
		text.WriteCellOpts(cell.FgColor(theme.White)),
	)
	
	p.InfoText.Write("\n  VRAM \n", text.WriteCellOpts(cell.FgColor(theme.Cyan)))
	
	// VRAM text-based progress bar
	vramPct := 0.0
	if data.VRAMTotalMB > 0 {
		vramPct = (data.VRAMUsedMB / data.VRAMTotalMB) * 100
	}
	barWidth := 20
	p.InfoText.Write(fmt.Sprintf("  %s\n", ProgressBar(barWidth, vramPct)), text.WriteCellOpts(cell.FgColor(theme.Blue)))
	p.InfoText.Write(
		fmt.Sprintf("  %.1f / %.1f GiB", data.VRAMUsedMB/1024, data.VRAMTotalMB/1024),
		text.WriteCellOpts(cell.FgColor(theme.Cyan)),
	)

	return nil
}
