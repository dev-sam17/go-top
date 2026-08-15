// Package collector gathers system metrics for display.
package collector

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/load"
)

// CPUData holds all CPU-related metrics.
type CPUData struct {
	ModelName   string
	Cores       int
	Threads     int
	FrequencyMHz float64
	Temperature float64
	PerCorePercent []float64
	OverallPercent float64
	LoadAvg1       float64
	LoadAvg5       float64
	LoadAvg15      float64
}

// CollectCPU gathers CPU metrics including per-core usage, model info, and temperature.
func CollectCPU() (CPUData, error) {
	data := CPUData{}

	// CPU info (model, cores, frequency)
	infos, err := cpu.Info()
	if err == nil && len(infos) > 0 {
		data.ModelName = infos[0].ModelName
		data.FrequencyMHz = infos[0].Mhz
	}

	// Physical core count
	cores, err := cpu.Counts(false)
	if err == nil {
		data.Cores = cores
	}

	// Logical thread count
	threads, err := cpu.Counts(true)
	if err == nil {
		data.Threads = threads
	}

	// Per-core usage (sampled over 500ms for responsiveness)
	perCore, err := cpu.Percent(500*time.Millisecond, true)
	if err == nil {
		data.PerCorePercent = perCore
	}

	// Overall usage
	overall, err := cpu.Percent(0, false)
	if err == nil && len(overall) > 0 {
		data.OverallPercent = overall[0]
	}

	// Load averages
	loadAvg, err := load.Avg()
	if err == nil {
		data.LoadAvg1 = loadAvg.Load1
		data.LoadAvg5 = loadAvg.Load5
		data.LoadAvg15 = loadAvg.Load15
	}

	// CPU temperature from thermal zones
	data.Temperature = readCPUTemp()

	return data, nil
}

// readCPUTemp reads CPU temperature from Linux thermal zone sysfs.
func readCPUTemp() float64 {
	// Try common thermal zone paths
	for i := 0; i < 10; i++ {
		typePath := fmt.Sprintf("/sys/class/thermal/thermal_zone%d/type", i)
		typeData, err := os.ReadFile(typePath)
		if err != nil {
			continue
		}
		zoneType := strings.TrimSpace(string(typeData))
		// Look for CPU-related thermal zones
		if strings.Contains(strings.ToLower(zoneType), "cpu") ||
			strings.Contains(strings.ToLower(zoneType), "x86_pkg") ||
			strings.Contains(strings.ToLower(zoneType), "coretemp") ||
			strings.Contains(strings.ToLower(zoneType), "k10temp") ||
			strings.Contains(strings.ToLower(zoneType), "zenpower") {
			tempPath := fmt.Sprintf("/sys/class/thermal/thermal_zone%d/temp", i)
			tempData, err := os.ReadFile(tempPath)
			if err != nil {
				continue
			}
			tempMilliC, err := strconv.ParseInt(strings.TrimSpace(string(tempData)), 10, 64)
			if err != nil {
				continue
			}
			return float64(tempMilliC) / 1000.0
		}
	}
	// Fallback: try zone 0 regardless of type
	tempData, err := os.ReadFile("/sys/class/thermal/thermal_zone0/temp")
	if err != nil {
		return 0
	}
	tempMilliC, err := strconv.ParseInt(strings.TrimSpace(string(tempData)), 10, 64)
	if err != nil {
		return 0
	}
	return float64(tempMilliC) / 1000.0
}
