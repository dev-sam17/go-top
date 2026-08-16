// gotop: A minimal btop-like terminal system monitor.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/mum4k/termdash"
	"github.com/mum4k/termdash/keyboard"
	"github.com/mum4k/termdash/terminal/tcell"
	"github.com/mum4k/termdash/terminal/terminalapi"

	"github.com/dev-sam17/gotop/internal/collector"
	"github.com/dev-sam17/gotop/internal/ui"
)

var version = "dev" // overridden by ldflags during build
const refreshInterval = 2 * time.Second

func main() {
	// Parse version flag
	v := flag.Bool("v", false, "prints current version")
	vLong := flag.Bool("version", false, "prints current version")
	flag.Parse()

	if *v || *vLong {
		fmt.Printf("gotop version %s\n", version)
		os.Exit(0)
	}

	// Initialize terminal with 256-color support
	t, err := tcell.New(tcell.ColorMode(terminalapi.ColorMode256))
	if err != nil {
		log.Fatalf("Failed to initialize terminal: %v", err)
	}
	defer t.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Get initial CPU info for title
	cpuData, _ := collector.CollectCPU()
	cpuTitle := cpuData.ModelName
	if cpuTitle == "" {
		cpuTitle = "Unknown CPU"
	}

	// Get initial GPU info for title
	gpuDataSlice, _ := collector.CollectGPUs()
	gpuTitle := "No GPU"
	if len(gpuDataSlice) == 1 {
		gpuTitle = gpuDataSlice[0].Name
	} else if len(gpuDataSlice) > 1 {
		gpuTitle = fmt.Sprintf("%d GPUs detected", len(gpuDataSlice))
	}

	// Determine core count for CPU panel
	maxCores := len(cpuData.PerCorePercent)
	if maxCores == 0 {
		maxCores = 4 // fallback
	}

	// Create all panels
	cpuPanel, err := ui.NewCPUPanel(maxCores)
	if err != nil {
		log.Fatalf("Failed to create CPU panel: %v", err)
	}

	memPanel, err := ui.NewMemoryPanel()
	if err != nil {
		log.Fatalf("Failed to create Memory panel: %v", err)
	}

	gpuPanel, err := ui.NewGPUPanel()
	if err != nil {
		log.Fatalf("Failed to create GPU panel: %v", err)
	}

	netPanel, err := ui.NewNetworkPanel()
	if err != nil {
		log.Fatalf("Failed to create Network panel: %v", err)
	}

	footer, err := ui.NewFooter()
	if err != nil {
		log.Fatalf("Failed to create Footer: %v", err)
	}

	// Append temperature to CPU title if available
	cpuTitleFull := cpuTitle
	if cpuData.Temperature > 0 {
		cpuTitleFull = fmt.Sprintf("%s  %.0f°C", cpuTitle, cpuData.Temperature)
	}

	// Append temperature to GPU title if single GPU and temp available
	gpuTitleFull := gpuTitle
	if len(gpuDataSlice) == 1 && gpuDataSlice[0].Temperature > 0 {
		gpuTitleFull = fmt.Sprintf("%s  %d°C", gpuTitle, gpuDataSlice[0].Temperature)
	}

	// Build layout
	c, err := ui.BuildLayout(t, cpuPanel, memPanel, gpuPanel, netPanel, footer,
		cpuTitleFull, gpuTitleFull)
	if err != nil {
		log.Fatalf("Failed to build layout: %v", err)
	}

	// Start data collection goroutine
	go func() {
		ticker := time.NewTicker(refreshInterval)
		defer ticker.Stop()

		// Do first update immediately
		updateAll(cpuPanel, memPanel, gpuPanel, netPanel, footer)

		for {
			select {
			case <-ticker.C:
				updateAll(cpuPanel, memPanel, gpuPanel, netPanel, footer)
			case <-ctx.Done():
				return
			}
		}
	}()

	// Keyboard handler: quit on 'q', Escape, or Ctrl+C
	quitter := func(k *terminalapi.Keyboard) {
		if k.Key == keyboard.KeyEsc || k.Key == keyboard.KeyCtrlC || k.Key == 'q' || k.Key == 'Q' {
			cancel()
		}
	}

	// Run termdash
	if err := termdash.Run(ctx, t, c,
		termdash.KeyboardSubscriber(quitter),
		termdash.RedrawInterval(refreshInterval),
	); err != nil {
		log.Fatalf("termdash.Run failed: %v", err)
	}
}

// updateAll collects all system metrics and updates all panels.
func updateAll(
	cpuPanel *ui.CPUPanel,
	memPanel *ui.MemoryPanel,
	gpuPanel *ui.GPUPanel,
	netPanel *ui.NetworkPanel,
	footer *ui.Footer,
) {
	// CPU
	cpuData, err := collector.CollectCPU()
	if err == nil {
		cpuPanel.Update(cpuData)
	}

	// Memory
	memData, err := collector.CollectMemory()
	if err == nil {
		memPanel.Update(memData)
	}

	// GPU
	gpuDataSlice, err := collector.CollectGPUs()
	if err == nil {
		gpuPanel.Update(gpuDataSlice)
	}

	// Network
	netData, err := collector.CollectNetwork()
	if err == nil {
		netPanel.Update(netData)
	}

	// System (footer)
	sysData, err := collector.CollectSystem()
	if err == nil {
		footer.Update(sysData)
	}
}
