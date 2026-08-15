package collector

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/load"
	"github.com/shirou/gopsutil/v4/process"
)

// SystemData holds system-wide metrics for the footer bar.
type SystemData struct {
	Uptime       string
	ProcessCount int
	ThreadCount  int
	LoadAvg1     float64
	LoadAvg5     float64
	LoadAvg15    float64
	Battery      string
}

// CollectSystem gathers system-wide metrics.
func CollectSystem() (SystemData, error) {
	data := SystemData{}

	// Uptime
	uptime, err := host.Uptime()
	if err == nil {
		days := uptime / 86400
		hours := (uptime % 86400) / 3600
		minutes := (uptime % 3600) / 60
		data.Uptime = fmt.Sprintf("%dd %dh %dm", days, hours, minutes)
	}

	// Process count
	pids, err := process.Pids()
	if err == nil {
		data.ProcessCount = len(pids)
	}

	// Thread count — approximate from runtime + /proc
	data.ThreadCount = countThreads()

	// Load averages
	loadAvg, err := load.Avg()
	if err == nil {
		data.LoadAvg1 = loadAvg.Load1
		data.LoadAvg5 = loadAvg.Load5
		data.LoadAvg15 = loadAvg.Load15
	}

	// Battery
	data.Battery = readBattery()

	return data, nil
}

// countThreads attempts to count system threads.
func countThreads() int {
	if runtime.GOOS == "linux" {
		// Read /proc/stat for total processes/threads
		data, err := os.ReadFile("/proc/loadavg")
		if err == nil {
			parts := strings.Fields(string(data))
			if len(parts) >= 4 {
				// parts[3] is "running/total" e.g., "1/1234"
				slashParts := strings.Split(parts[3], "/")
				if len(slashParts) == 2 {
					var total int
					fmt.Sscanf(slashParts[1], "%d", &total)
					return total
				}
			}
		}
	}
	return runtime.NumGoroutine() // fallback
}

// readBattery reads battery status from sysfs.
func readBattery() string {
	batPath := "/sys/class/power_supply/BAT0"
	if _, err := os.Stat(batPath); os.IsNotExist(err) {
		batPath = "/sys/class/power_supply/BAT1"
		if _, err := os.Stat(batPath); os.IsNotExist(err) {
			return "N/A (AC)"
		}
	}

	capacityData, err := os.ReadFile(batPath + "/capacity")
	if err != nil {
		return "N/A"
	}
	capacity := strings.TrimSpace(string(capacityData))

	statusData, err := os.ReadFile(batPath + "/status")
	status := "Unknown"
	if err == nil {
		status = strings.TrimSpace(string(statusData))
	}

	switch status {
	case "Charging":
		return capacity + "% ⚡"
	case "Discharging":
		return capacity + "% 🔋"
	case "Full":
		return "Full (AC)"
	default:
		return capacity + "%"
	}
}

// FormatUptime formats seconds into a human-readable uptime string.
func FormatUptime(seconds uint64) string {
	d := time.Duration(seconds) * time.Second
	days := int(d.Hours()) / 24
	hours := int(d.Hours()) % 24
	minutes := int(d.Minutes()) % 60
	return fmt.Sprintf("%dd %dh %dm", days, hours, minutes)
}
