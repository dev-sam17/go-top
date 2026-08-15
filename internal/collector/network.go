package collector

import (
	"net"
	"sync"
	"time"

	psnet "github.com/shirou/gopsutil/v4/net"
)

// NetworkData holds network interface metrics.
type NetworkData struct {
	InterfaceName string
	Speed         string // e.g., "1GbE", "10GbE"

	DownloadBytesPerSec uint64
	UploadBytesPerSec   uint64
	DownloadTotalBytes  uint64
	UploadTotalBytes    uint64

	IPv4    string
	Gateway string
	MAC     string
}

// networkState tracks previous sample for rate calculation.
type networkState struct {
	mu            sync.Mutex
	lastTime      time.Time
	lastBytesSent uint64
	lastBytesRecv uint64
	initialized   bool
}

var netState = &networkState{}

// CollectNetwork gathers network metrics for the primary active interface.
func CollectNetwork() (NetworkData, error) {
	data := NetworkData{}

	// Get IO counters
	counters, err := psnet.IOCounters(true)
	if err != nil {
		return data, err
	}

	// Find the best non-loopback interface with traffic
	var bestCounter psnet.IOCountersStat
	var bestTraffic uint64
	for _, c := range counters {
		if c.Name == "lo" {
			continue
		}
		traffic := c.BytesSent + c.BytesRecv
		if traffic > bestTraffic {
			bestTraffic = traffic
			bestCounter = c
		}
	}

	if bestCounter.Name == "" && len(counters) > 0 {
		// Fallback to first non-lo interface
		for _, c := range counters {
			if c.Name != "lo" {
				bestCounter = c
				break
			}
		}
	}

	if bestCounter.Name == "" {
		data.InterfaceName = "none"
		return data, nil
	}

	data.InterfaceName = bestCounter.Name
	data.DownloadTotalBytes = bestCounter.BytesRecv
	data.UploadTotalBytes = bestCounter.BytesSent

	// Calculate rates
	netState.mu.Lock()
	now := time.Now()
	if netState.initialized {
		elapsed := now.Sub(netState.lastTime).Seconds()
		if elapsed > 0 {
			data.DownloadBytesPerSec = uint64(float64(bestCounter.BytesRecv-netState.lastBytesRecv) / elapsed)
			data.UploadBytesPerSec = uint64(float64(bestCounter.BytesSent-netState.lastBytesSent) / elapsed)
		}
	}
	netState.lastTime = now
	netState.lastBytesSent = bestCounter.BytesSent
	netState.lastBytesRecv = bestCounter.BytesRecv
	netState.initialized = true
	netState.mu.Unlock()

	// Get interface details (IP, MAC)
	ifaces, err := net.Interfaces()
	if err == nil {
		for _, iface := range ifaces {
			if iface.Name == bestCounter.Name {
				data.MAC = iface.HardwareAddr.String()
				addrs, err := iface.Addrs()
				if err == nil {
					for _, addr := range addrs {
						// Prefer IPv4
						if ipnet, ok := addr.(*net.IPNet); ok && ipnet.IP.To4() != nil {
							data.IPv4 = ipnet.IP.String()
							break
						}
					}
				}
				break
			}
		}
	}

	// Speed detection — best effort from sysfs
	data.Speed = detectLinkSpeed(bestCounter.Name)

	// Gateway — best effort
	data.Gateway = detectGateway()

	return data, nil
}

// detectLinkSpeed reads link speed from sysfs.
func detectLinkSpeed(ifaceName string) string {
	// /sys/class/net/<iface>/speed gives Mbps
	// This may not exist for all interfaces
	data, err := readFileContent("/sys/class/net/" + ifaceName + "/speed")
	if err != nil {
		return ""
	}
	speed := data
	switch {
	case speed == "10000":
		return "10GbE"
	case speed == "1000":
		return "1GbE"
	case speed == "100":
		return "100Mb"
	case speed == "10":
		return "10Mb"
	default:
		return speed + "Mb"
	}
}

// detectGateway tries to find the default gateway.
func detectGateway() string {
	// Parse /proc/net/route for default gateway
	data, err := readFileContent("/proc/net/route")
	if err != nil {
		return ""
	}
	lines := splitLines(data)
	for _, line := range lines[1:] { // skip header
		fields := splitFields(line)
		if len(fields) >= 3 && fields[1] == "00000000" {
			// Gateway is in hex, little-endian
			gw := fields[2]
			return hexToIP(gw)
		}
	}
	return ""
}

func hexToIP(hex string) string {
	if len(hex) != 8 {
		return ""
	}
	// Linux stores in little-endian hex
	b := make([]byte, 4)
	for i := 0; i < 4; i++ {
		val, err := parseHexByte(hex[i*2 : i*2+2])
		if err != nil {
			return ""
		}
		b[i] = val
	}
	return net.IPv4(b[3], b[2], b[1], b[0]).String()
}

func parseHexByte(s string) (byte, error) {
	var b byte
	for _, c := range s {
		b <<= 4
		switch {
		case c >= '0' && c <= '9':
			b |= byte(c - '0')
		case c >= 'a' && c <= 'f':
			b |= byte(c - 'a' + 10)
		case c >= 'A' && c <= 'F':
			b |= byte(c - 'A' + 10)
		default:
			return 0, net.InvalidAddrError(s)
		}
	}
	return b, nil
}
