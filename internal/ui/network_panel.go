package ui

import (
	"fmt"

	"github.com/mum4k/termdash/cell"
	"github.com/mum4k/termdash/widgets/sparkline"
	"github.com/mum4k/termdash/widgets/text"

	"github.com/themaverickhome/go-top/internal/collector"
	"github.com/themaverickhome/go-top/internal/theme"
)

const netHistoryLen = 60

// NetworkPanel holds the widgets for the Network panel.
type NetworkPanel struct {
	DownSparkline *sparkline.SparkLine
	UpSparkline   *sparkline.SparkLine
	InfoText      *text.Text
	downHistory   []int
	upHistory     []int
}

// NewNetworkPanel creates a new Network panel.
func NewNetworkPanel() (*NetworkPanel, error) {
	p := &NetworkPanel{
		downHistory: make([]int, 0, netHistoryLen),
		upHistory:   make([]int, 0, netHistoryLen),
	}
	var err error

	p.DownSparkline, err = sparkline.New(
		sparkline.Color(theme.Cyan),
		sparkline.Label("Download", cell.FgColor(theme.Cyan)),
	)
	if err != nil {
		return nil, err
	}

	p.UpSparkline, err = sparkline.New(
		sparkline.Color(theme.PinkLight),
		sparkline.Label("Upload", cell.FgColor(theme.PinkLight)),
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

// Update refreshes the network panel with new data.
func (p *NetworkPanel) Update(data collector.NetworkData) error {
	// Add to history (in Kbps for sparkline resolution)
	downKbps := int(data.DownloadBytesPerSec * 8 / 1000)
	upKbps := int(data.UploadBytesPerSec * 8 / 1000)

	p.downHistory = append(p.downHistory, downKbps)
	if len(p.downHistory) > netHistoryLen {
		p.downHistory = p.downHistory[len(p.downHistory)-netHistoryLen:]
	}

	p.upHistory = append(p.upHistory, upKbps)
	if len(p.upHistory) > netHistoryLen {
		p.upHistory = p.upHistory[len(p.upHistory)-netHistoryLen:]
	}

	// Update sparklines
	if err := p.DownSparkline.Add(p.downHistory); err != nil {
		return err
	}
	if err := p.UpSparkline.Add(p.upHistory); err != nil {
		return err
	}

	// Info text
	p.InfoText.Reset()

	// Download speed
	p.InfoText.Write("  Download\n", text.WriteCellOpts(cell.FgColor(theme.Cyan)))
	p.InfoText.Write(
		fmt.Sprintf("    %s\n", formatSpeed(data.DownloadBytesPerSec)),
		text.WriteCellOpts(cell.FgColor(theme.Green)),
	)
	p.InfoText.Write(
		fmt.Sprintf("    Total: %s\n\n", formatBytes(data.DownloadTotalBytes)),
		text.WriteCellOpts(cell.FgColor(theme.Gray)),
	)

	// Upload speed
	p.InfoText.Write("  Upload\n", text.WriteCellOpts(cell.FgColor(theme.PinkLight)))
	p.InfoText.Write(
		fmt.Sprintf("    %s\n", formatSpeed(data.UploadBytesPerSec)),
		text.WriteCellOpts(cell.FgColor(theme.Green)),
	)
	p.InfoText.Write(
		fmt.Sprintf("    Total: %s\n\n", formatBytes(data.UploadTotalBytes)),
		text.WriteCellOpts(cell.FgColor(theme.Gray)),
	)

	// Interface info
	if data.IPv4 != "" {
		p.InfoText.Write(
			fmt.Sprintf("  IPv4: %s\n", data.IPv4),
			text.WriteCellOpts(cell.FgColor(theme.White)),
		)
	}
	if data.Gateway != "" {
		p.InfoText.Write(
			fmt.Sprintf("  Gateway: %s\n", data.Gateway),
			text.WriteCellOpts(cell.FgColor(theme.White)),
		)
	}
	if data.MAC != "" {
		p.InfoText.Write(
			fmt.Sprintf("  MAC: %s", data.MAC),
			text.WriteCellOpts(cell.FgColor(theme.White)),
		)
	}

	return nil
}

// formatSpeed formats bytes/sec into a human-readable speed string.
func formatSpeed(bytesPerSec uint64) string {
	bitsPerSec := bytesPerSec * 8
	switch {
	case bitsPerSec >= 1_000_000_000:
		return fmt.Sprintf("%.1f Gbps", float64(bitsPerSec)/1_000_000_000)
	case bitsPerSec >= 1_000_000:
		return fmt.Sprintf("%.1f Mbps", float64(bitsPerSec)/1_000_000)
	case bitsPerSec >= 1_000:
		return fmt.Sprintf("%d Kbps", bitsPerSec/1_000)
	default:
		return fmt.Sprintf("%d bps", bitsPerSec)
	}
}

// formatBytes formats bytes into a human-readable size string.
func formatBytes(bytes uint64) string {
	const (
		kb = 1024
		mb = 1024 * kb
		gb = 1024 * mb
	)
	switch {
	case bytes >= gb:
		return fmt.Sprintf("%.2f GiB", float64(bytes)/float64(gb))
	case bytes >= mb:
		return fmt.Sprintf("%.1f MiB", float64(bytes)/float64(mb))
	case bytes >= kb:
		return fmt.Sprintf("%.0f KiB", float64(bytes)/float64(kb))
	default:
		return fmt.Sprintf("%d B", bytes)
	}
}
