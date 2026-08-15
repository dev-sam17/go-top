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

## Installation (Global)

You can instantly install the pre-compiled `gotop` binary to your system using our install script:

```bash
curl -sL https://raw.githubusercontent.com/themaverickhome/go-top/master/install.sh | bash
```
*Note: This will download the latest release and install it to `/usr/local/bin/gotop`. It will prompt for your `sudo` password to place it in the system directory.*

### Updating

To update `gotop` to the newest version, simply run the installation command above again!

## Build From Source

If you prefer to compile it yourself:

```bash
git clone https://github.com/themaverickhome/go-top.git
cd go-top
go build -o gotop .
./gotop
```

## Controls

- `q`, `Esc`, or `Ctrl+C` — Quit
- `gotop --version` — Print the current installed version

## Tech Stack

- [termdash](https://github.com/mum4k/termdash) — Terminal dashboard framework
- [gopsutil](https://github.com/shirou/gopsutil) — System metrics collection
