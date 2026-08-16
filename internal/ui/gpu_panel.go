package ui

import (
	"fmt"
	"strings"

	"github.com/mum4k/termdash/cell"
	"github.com/mum4k/termdash/widgets/linechart"
	"github.com/mum4k/termdash/widgets/text"

	"github.com/dev-sam17/gotop/internal/collector"
	"github.com/dev-sam17/gotop/internal/theme"
)

const gpuHistoryLen = 60

// GPUPanel holds the widgets for the GPU panel.
type GPUPanel struct {
	Chart    *linechart.LineChart
	InfoText *text.Text
	history  []float64 // tracks first GPU (typically Intel iGPU)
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

// Update refreshes the GPU panel widgets with data from all detected GPUs.
// Intel GPUs are expected first in the slice, followed by NVIDIA GPUs.
func (p *GPUPanel) Update(gpus []collector.GPUData) error {
	p.InfoText.Reset()

	if len(gpus) == 0 {
		p.InfoText.Write(
			"\n\n    No GPU Detected\n\n    nvidia-smi not found\n    and no DRM device detected",
			text.WriteCellOpts(cell.FgColor(theme.Gray)),
		)
		return nil
	}

	// Update history from first GPU (Intel iGPU if present, else NVIDIA)
	primary := gpus[0]
	p.history = append(p.history, float64(primary.Utilization))
	if len(p.history) > gpuHistoryLen {
		p.history = p.history[len(p.history)-gpuHistoryLen:]
	}

	// Determine chart color based on first GPU vendor
	chartColor := theme.Blue
	if primary.Vendor == collector.VendorNvidia {
		chartColor = theme.Purple
	}

	// Update line chart
	if len(p.history) > 1 {
		if err := p.Chart.Series("gpu_util", p.history,
			linechart.SeriesCellOpts(cell.FgColor(chartColor)),
		); err != nil {
			return err
		}
	}

	// Render each GPU's info
	for i, gpu := range gpus {
		if i > 0 {
			// Divider between GPUs
			p.InfoText.Write(
				"\n  "+strings.Repeat("─", 22)+"\n",
				text.WriteCellOpts(cell.FgColor(theme.DarkGray)),
			)
		}
		if err := p.renderGPU(gpu); err != nil {
			return err
		}
	}

	return nil
}

// renderGPU writes a single GPU's info block into the InfoText widget.
func (p *GPUPanel) renderGPU(gpu collector.GPUData) error {
	// GPU type badge + name
	badge := vendorBadge(gpu.Vendor, gpu.IsIntegrated)
	nameColor := vendorColor(gpu.Vendor)

	p.InfoText.Write("\n "+badge+" ", text.WriteCellOpts(cell.FgColor(nameColor)))
	p.InfoText.Write(truncate(gpu.Name, 22)+"\n", text.WriteCellOpts(cell.FgColor(theme.White)))

	// Utilization
	p.InfoText.Write("  Utilization\n", text.WriteCellOpts(cell.FgColor(theme.Gray)))
	utilColor := utilColor(gpu.Utilization)
	p.InfoText.Write(
		fmt.Sprintf("    %3d%%\n\n", gpu.Utilization),
		text.WriteCellOpts(cell.FgColor(utilColor)),
	)

	// Temperature
	p.InfoText.Write("  Temp\n", text.WriteCellOpts(cell.FgColor(theme.Gray)))
	tempColor := theme.Cyan
	if gpu.Temperature > 80 {
		tempColor = theme.Red
	} else if gpu.Temperature > 65 {
		tempColor = theme.Yellow
	}
	if gpu.Temperature > 0 {
		p.InfoText.Write(
			fmt.Sprintf("    %3d°C\n\n", gpu.Temperature),
			text.WriteCellOpts(cell.FgColor(tempColor)),
		)
	} else {
		p.InfoText.Write("    N/A\n\n", text.WriteCellOpts(cell.FgColor(theme.Gray)))
	}

	// Intel: show frequency instead of fan speed
	if gpu.Vendor == collector.VendorIntel {
		p.InfoText.Write("  Frequency\n", text.WriteCellOpts(cell.FgColor(theme.Gray)))
		if gpu.MaxFreqMHz > 0 {
			freqStr := fmt.Sprintf("%d MHz", gpu.FreqMHz)
			if gpu.FreqMHz == 0 {
				freqStr = "idle"
			}
			p.InfoText.Write(
				fmt.Sprintf("    %s / %d MHz\n", freqStr, gpu.MaxFreqMHz),
				text.WriteCellOpts(cell.FgColor(theme.CyanDark)),
			)
		} else {
			p.InfoText.Write("    N/A\n", text.WriteCellOpts(cell.FgColor(theme.Gray)))
		}
		// iGPU uses system RAM — show note instead of VRAM bar
		p.InfoText.Write("\n  Memory\n", text.WriteCellOpts(cell.FgColor(theme.Cyan)))
		p.InfoText.Write("    Shared (System RAM)\n", text.WriteCellOpts(cell.FgColor(theme.Gray)))
	} else {
		// NVIDIA: fan speed + VRAM
		if gpu.FanSpeed >= 0 {
			p.InfoText.Write("  Fan Speed\n", text.WriteCellOpts(cell.FgColor(theme.Gray)))
			p.InfoText.Write(
				fmt.Sprintf("    %3d%%\n", gpu.FanSpeed),
				text.WriteCellOpts(cell.FgColor(theme.White)),
			)
		}

		p.InfoText.Write("\n  VRAM\n", text.WriteCellOpts(cell.FgColor(theme.Cyan)))
		vramPct := 0.0
		if gpu.VRAMTotalMB > 0 {
			vramPct = (gpu.VRAMUsedMB / gpu.VRAMTotalMB) * 100
		}
		barWidth := 20
		p.InfoText.Write(
			fmt.Sprintf("  %s\n", ProgressBar(barWidth, vramPct)),
			text.WriteCellOpts(cell.FgColor(theme.Blue)),
		)
		p.InfoText.Write(
			fmt.Sprintf("  %.1f / %.1f GiB", gpu.VRAMUsedMB/1024, gpu.VRAMTotalMB/1024),
			text.WriteCellOpts(cell.FgColor(theme.Cyan)),
		)
	}

	return nil
}

// vendorBadge returns a short badge string for the GPU vendor.
func vendorBadge(v collector.GPUVendor, integrated bool) string {
	switch v {
	case collector.VendorIntel:
		if integrated {
			return "[iGPU]"
		}
		return "[Intel]"
	case collector.VendorNvidia:
		return "[NVDA]"
	default:
		return "[GPU]"
	}
}

// vendorColor returns the accent color for a GPU vendor.
func vendorColor(v collector.GPUVendor) cell.Color {
	switch v {
	case collector.VendorIntel:
		return theme.Blue
	case collector.VendorNvidia:
		return theme.Purple
	default:
		return theme.Gray
	}
}

// utilColor picks a color based on GPU utilization level.
func utilColor(pct int) cell.Color {
	if pct >= 80 {
		return theme.Red
	} else if pct >= 50 {
		return theme.Yellow
	}
	return theme.Green
}

// truncate shortens a string to maxLen runes, appending "…" if needed.
func truncate(s string, maxLen int) string {
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	return string(runes[:maxLen-1]) + "…"
}
