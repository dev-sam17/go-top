package collector

import (
	"os/exec"
	"strconv"
	"strings"
)

// GPUData holds NVIDIA GPU metrics.
type GPUData struct {
	Available   bool
	Name        string
	Utilization int     // percent
	Temperature int     // celsius
	FanSpeed    int     // percent or RPM
	VRAMUsedMB  float64
	VRAMTotalMB float64
}

// CollectGPU gathers GPU metrics by parsing nvidia-smi output.
// Returns Available=false if nvidia-smi is not found or fails.
func CollectGPU() (GPUData, error) {
	data := GPUData{}

	// Check if nvidia-smi exists
	path, err := exec.LookPath("nvidia-smi")
	if err != nil || path == "" {
		data.Available = false
		return data, nil
	}

	// Query GPU metrics in CSV format
	cmd := exec.Command("nvidia-smi",
		"--query-gpu=name,utilization.gpu,temperature.gpu,fan.speed,memory.used,memory.total",
		"--format=csv,noheader,nounits",
	)
	out, err := cmd.Output()
	if err != nil {
		data.Available = false
		return data, nil
	}

	line := strings.TrimSpace(string(out))
	if line == "" {
		data.Available = false
		return data, nil
	}

	// Parse CSV: "NVIDIA GeForce RTX 3070, 37, 56, 45, 2867, 8192"
	parts := strings.Split(line, ",")
	if len(parts) < 6 {
		data.Available = false
		return data, nil
	}

	data.Available = true
	data.Name = strings.TrimSpace(parts[0])

	if v, err := strconv.Atoi(strings.TrimSpace(parts[1])); err == nil {
		data.Utilization = v
	}
	if v, err := strconv.Atoi(strings.TrimSpace(parts[2])); err == nil {
		data.Temperature = v
	}
	if v, err := strconv.Atoi(strings.TrimSpace(parts[3])); err == nil {
		data.FanSpeed = v
	}
	if v, err := strconv.ParseFloat(strings.TrimSpace(parts[4]), 64); err == nil {
		data.VRAMUsedMB = v
	}
	if v, err := strconv.ParseFloat(strings.TrimSpace(parts[5]), 64); err == nil {
		data.VRAMTotalMB = v
	}

	return data, nil
}
