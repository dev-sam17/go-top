package collector

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// GPUVendor identifies the GPU manufacturer.
type GPUVendor string

const (
	VendorNvidia  GPUVendor = "nvidia"
	VendorIntel   GPUVendor = "intel"
	VendorUnknown GPUVendor = "unknown"
)

// GPUData holds metrics for a single GPU.
type GPUData struct {
	Available    bool
	Name         string
	Vendor       GPUVendor
	IsIntegrated bool
	Utilization  int     // percent 0–100
	Temperature  int     // celsius
	FanSpeed     int     // percent (NVIDIA only; -1 = N/A)
	VRAMUsedMB   float64 // 0 for integrated GPUs
	VRAMTotalMB  float64 // 0 for integrated GPUs
	FreqMHz      int     // actual/current frequency (Intel)
	MaxFreqMHz   int     // max frequency (Intel)
	MinFreqMHz   int     // min (base) frequency (Intel)
}

// CollectGPUs gathers metrics for all detected GPUs.
// Intel integrated GPUs are listed first, followed by NVIDIA dedicated GPUs.
func CollectGPUs() ([]GPUData, error) {
	var gpus []GPUData

	// --- Intel integrated GPUs via DRM sysfs ---
	intelGPUs := collectIntelGPUs()
	gpus = append(gpus, intelGPUs...)

	// --- NVIDIA dedicated GPUs via nvidia-smi ---
	nvidiaGPUs := collectNvidiaGPUs()
	gpus = append(gpus, nvidiaGPUs...)

	return gpus, nil
}

// collectIntelGPUs discovers Intel GPU cards under /sys/class/drm and reads
// frequency and utilization (via RC6 residency delta) from sysfs.
func collectIntelGPUs() []GPUData {
	const intelVendorID = "0x8086"

	entries, err := filepath.Glob("/sys/class/drm/card*/device/vendor")
	if err != nil || len(entries) == 0 {
		return nil
	}

	var gpus []GPUData
	for _, vendorPath := range entries {
		data, err := os.ReadFile(vendorPath)
		if err != nil {
			continue
		}
		vendorID := strings.TrimSpace(string(data))
		if !strings.EqualFold(vendorID, intelVendorID) {
			continue
		}

		// cardDir is e.g. /sys/class/drm/card0/
		cardDir := filepath.Dir(filepath.Dir(vendorPath)) // strip /device/vendor → card0/
		gt0Dir := filepath.Join(cardDir, "gt", "gt0")

		gpu := GPUData{
			Available:    true,
			Vendor:       VendorIntel,
			IsIntegrated: true,
			FanSpeed:     -1, // no fan on iGPU
		}

		// Resolve GPU name from lspci PCI address
		pciAddr := resolvePCIAddress(cardDir)
		gpu.Name = resolveIntelGPUName(pciAddr)

		// Actual, current, and max frequency
		gpu.FreqMHz = readIntSysfs(filepath.Join(gt0Dir, "rps_act_freq_mhz"))
		if gpu.FreqMHz == 0 {
			// GPU is in deep idle — fall back to current (which may also be 0)
			gpu.FreqMHz = readIntSysfs(filepath.Join(gt0Dir, "rps_cur_freq_mhz"))
		}
		gpu.MaxFreqMHz = readIntSysfs(filepath.Join(gt0Dir, "rps_max_freq_mhz"))
		gpu.MinFreqMHz = readIntSysfs(filepath.Join(gt0Dir, "rps_min_freq_mhz"))

		// Utilization via RC6 residency delta
		gpu.Utilization = sampleIntelUtilization(gt0Dir)

		// Temperature: try i915 hwmon first, fall back to coretemp package
		gpu.Temperature = readIntelGPUTemperature()

		gpus = append(gpus, gpu)
	}
	return gpus
}

// sampleIntelUtilization estimates GPU utilization by measuring RC6 residency
// (idle sleep state) over a 400ms window. util = 100 - idle%.
// This is the same approach used by intel_gpu_top.
func sampleIntelUtilization(gt0Dir string) int {
	rc6Path := filepath.Join(gt0Dir, "rc6_residency_ms")

	rc6Before := readInt64Sysfs(rc6Path)
	if rc6Before < 0 {
		return 0
	}

	t0 := time.Now()
	time.Sleep(400 * time.Millisecond)
	rc6After := readInt64Sysfs(rc6Path)
	elapsed := time.Since(t0).Milliseconds()

	if elapsed <= 0 || rc6After < rc6Before {
		return 0
	}

	deltaRC6 := rc6After - rc6Before
	// rc6_residency_ms grows while GPU is idle (in RC6 power state)
	idlePct := float64(deltaRC6) / float64(elapsed) * 100.0
	if idlePct > 100 {
		idlePct = 100
	}
	util := 100 - int(idlePct)
	if util < 0 {
		util = 0
	}
	return util
}

// readIntelGPUTemperature reads the CPU package temperature from coretemp hwmon,
// which on Intel systems also reflects integrated GPU thermal state.
func readIntelGPUTemperature() int {
	hwmonBase := "/sys/class/hwmon"
	entries, err := filepath.Glob(filepath.Join(hwmonBase, "hwmon*", "name"))
	if err != nil {
		return 0
	}

	// First try to find i915-specific hwmon
	for _, namePath := range entries {
		data, err := os.ReadFile(namePath)
		if err != nil {
			continue
		}
		name := strings.TrimSpace(string(data))
		hwmonDir := filepath.Dir(namePath)

		if strings.Contains(name, "i915") {
			// Direct i915 temperature
			if t := readTempMilliC(filepath.Join(hwmonDir, "temp1_input")); t > 0 {
				return t
			}
		}
	}

	// Fall back to coretemp package temperature
	for _, namePath := range entries {
		data, err := os.ReadFile(namePath)
		if err != nil {
			continue
		}
		if strings.TrimSpace(string(data)) != "coretemp" {
			continue
		}
		hwmonDir := filepath.Dir(namePath)

		// Find the Package id 0 label
		labels, _ := filepath.Glob(filepath.Join(hwmonDir, "temp*_label"))
		for _, lp := range labels {
			lb, err := os.ReadFile(lp)
			if err != nil {
				continue
			}
			if strings.HasPrefix(strings.TrimSpace(string(lb)), "Package id") {
				// Read corresponding _input
				inputPath := strings.TrimSuffix(lp, "_label") + "_input"
				if t := readTempMilliC(inputPath); t > 0 {
					return t
				}
			}
		}
	}
	return 0
}

// resolvePCIAddress returns the PCI address of the card (e.g., "0000:00:02.0")
// by reading the symlink target of the card's device directory.
func resolvePCIAddress(cardDir string) string {
	deviceLink := filepath.Join(cardDir, "device")
	target, err := os.Readlink(deviceLink)
	if err != nil {
		return ""
	}
	// target is something like ../../../0000:00:02.0
	return filepath.Base(target)
}

// resolveIntelGPUName gets the GPU name from lspci for the given PCI address.
func resolveIntelGPUName(pciAddr string) string {
	if pciAddr == "" {
		return "Intel Integrated GPU"
	}
	// lspci -s <addr> -mm for machine-readable output
	out, err := exec.Command("lspci", "-s", pciAddr, "-mm").Output()
	if err != nil || len(out) == 0 {
		// Try just lspci with grep
		out2, err2 := exec.Command("lspci", "-s", pciAddr).Output()
		if err2 == nil && len(out2) > 0 {
			line := strings.TrimSpace(string(out2))
			// "00:02.0 Display controller: Intel Corporation Raptor Lake-S GT1 [UHD Graphics 770] (rev 04)"
			if idx := strings.Index(line, ": "); idx >= 0 {
				return strings.TrimSpace(line[idx+2:])
			}
		}
		return "Intel Integrated GPU"
	}
	// Parse machine-readable: fields are tab-separated quoted strings
	// e.g.: "0000:00:02.0" "Display controller" "Intel Corporation" "Raptor Lake-S GT1 [UHD Graphics 770]" ...
	fields := parseLspciMM(string(out))
	if len(fields) >= 4 {
		vendor := fields[2]
		device := fields[3]
		if vendor != "" && device != "" {
			return fmt.Sprintf("%s %s", vendor, device)
		}
		if device != "" {
			return device
		}
	}
	return "Intel Integrated GPU"
}

// parseLspciMM parses lspci -mm output (space-separated quoted fields).
func parseLspciMM(line string) []string {
	line = strings.TrimSpace(line)
	var fields []string
	inQuote := false
	cur := strings.Builder{}
	for _, ch := range line {
		switch {
		case ch == '"':
			inQuote = !inQuote
		case ch == ' ' && !inQuote:
			if cur.Len() > 0 {
				fields = append(fields, cur.String())
				cur.Reset()
			}
		default:
			cur.WriteRune(ch)
		}
	}
	if cur.Len() > 0 {
		fields = append(fields, cur.String())
	}
	return fields
}

// collectNvidiaGPUs queries all NVIDIA GPUs via nvidia-smi.
func collectNvidiaGPUs() []GPUData {
	path, err := exec.LookPath("nvidia-smi")
	if err != nil || path == "" {
		return nil
	}

	cmd := exec.Command("nvidia-smi",
		"--query-gpu=name,utilization.gpu,temperature.gpu,fan.speed,memory.used,memory.total",
		"--format=csv,noheader,nounits",
	)
	out, err := cmd.Output()
	if err != nil {
		return nil
	}

	var gpus []GPUData
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Split(line, ",")
		if len(parts) < 6 {
			continue
		}

		gpu := GPUData{
			Available:    true,
			Vendor:       VendorNvidia,
			IsIntegrated: false,
			Name:         strings.TrimSpace(parts[0]),
		}
		if v, err := strconv.Atoi(strings.TrimSpace(parts[1])); err == nil {
			gpu.Utilization = v
		}
		if v, err := strconv.Atoi(strings.TrimSpace(parts[2])); err == nil {
			gpu.Temperature = v
		}
		if v, err := strconv.Atoi(strings.TrimSpace(parts[3])); err == nil {
			gpu.FanSpeed = v
		} else {
			gpu.FanSpeed = -1 // "N/A" when fan speed is not supported
		}
		if v, err := strconv.ParseFloat(strings.TrimSpace(parts[4]), 64); err == nil {
			gpu.VRAMUsedMB = v
		}
		if v, err := strconv.ParseFloat(strings.TrimSpace(parts[5]), 64); err == nil {
			gpu.VRAMTotalMB = v
		}
		gpus = append(gpus, gpu)
	}
	return gpus
}

// --- sysfs helpers ---

func readIntSysfs(path string) int {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	v, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		return 0
	}
	return v
}

func readInt64Sysfs(path string) int64 {
	data, err := os.ReadFile(path)
	if err != nil {
		return -1
	}
	v, err := strconv.ParseInt(strings.TrimSpace(string(data)), 10, 64)
	if err != nil {
		return -1
	}
	return v
}

// readTempMilliC reads a hwmon temp*_input file (value in milli-Celsius)
// and returns degrees Celsius.
func readTempMilliC(path string) int {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	v, err := strconv.ParseInt(strings.TrimSpace(string(data)), 10, 64)
	if err != nil {
		return 0
	}
	return int(v / 1000)
}
