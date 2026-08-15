package collector

import (
	"github.com/shirou/gopsutil/v4/mem"
)

// MemoryData holds RAM and swap metrics.
type MemoryData struct {
	TotalGB    float64
	UsedGB     float64
	BufferedGB float64
	FreeGB     float64
	CachedGB   float64
	MemType    string // e.g., "DDR4", "DDR5" — best effort

	UsedPercent float64

	SwapTotalGB   float64
	SwapUsedGB    float64
	SwapPercent   float64
}

const gbDiv = 1024 * 1024 * 1024

// CollectMemory gathers RAM and swap usage metrics.
func CollectMemory() (MemoryData, error) {
	data := MemoryData{}

	v, err := mem.VirtualMemory()
	if err != nil {
		return data, err
	}

	data.TotalGB = float64(v.Total) / gbDiv
	data.UsedGB = float64(v.Used) / gbDiv
	data.BufferedGB = float64(v.Buffers) / gbDiv
	data.FreeGB = float64(v.Free) / gbDiv
	data.CachedGB = float64(v.Cached) / gbDiv
	data.UsedPercent = v.UsedPercent

	// Swap
	s, err := mem.SwapMemory()
	if err == nil {
		data.SwapTotalGB = float64(s.Total) / gbDiv
		data.SwapUsedGB = float64(s.Used) / gbDiv
		data.SwapPercent = s.UsedPercent
	}

	return data, nil
}
