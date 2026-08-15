package ui

import (
	"fmt"

	"github.com/mum4k/termdash/cell"
	"github.com/mum4k/termdash/widgets/text"

	"github.com/themaverickhome/go-top/internal/collector"
	"github.com/themaverickhome/go-top/internal/theme"
)

// Footer holds the footer text widget.
type Footer struct {
	Text *text.Text
}

// NewFooter creates a new footer widget.
func NewFooter() (*Footer, error) {
	t, err := text.New()
	if err != nil {
		return nil, err
	}
	return &Footer{Text: t}, nil
}

// Update refreshes the footer with new system data.
func (f *Footer) Update(data collector.SystemData) error {
	f.Text.Reset()

	status := fmt.Sprintf(
		"  Uptime: %s    Processes: %d    Threads: %d    Load: %.2f %.2f %.2f    Battery: %s",
		data.Uptime,
		data.ProcessCount,
		data.ThreadCount,
		data.LoadAvg1, data.LoadAvg5, data.LoadAvg15,
		data.Battery,
	)

	f.Text.Write(status, text.WriteCellOpts(cell.FgColor(theme.Cyan)))
	return nil
}
