# go-top

A minimal btop-like terminal system monitor built in Go.

![Design Reference](design-one.png)

## Features

- **CPU Panel** — Overall usage donut, per-core bars, model info, temperature, load averages
- **Memory Panel** — RAM breakdown (Total/Used/Buffered/Free/Cached), Swap usage
- **GPU Panel** — NVIDIA GPU utilization graph, temperature, fan speed, VRAM (auto-detects via `nvidia-smi`)
- **Network Panel** — Download/Upload sparklines, speeds, totals, interface info
- **Footer** — Uptime, process/thread count, load averages, battery status

## Requirements

- Go 1.22+
- Linux (primary target)
- Optional: NVIDIA GPU with `nvidia-smi` for GPU monitoring

## Build & Run

```bash
go build -o go-top .
./go-top
```

Or run directly:

```bash
go run .
```

## Controls

- `q` or `Esc` — Quit

## Tech Stack

- [termdash](https://github.com/mum4k/termdash) — Terminal dashboard framework
- [gopsutil](https://github.com/shirou/gopsutil) — System metrics collection
