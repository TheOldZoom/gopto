# Gopto

Terminal UI for tracking crypto prices and candlestick charts. Real-time spot data from Binance with no API keys required.

![Gopto showcase project](.github/images/showcase.png)

> This is my first project using Go.
## Features

- **Live price stream** — Combined WebSocket feed for multiple symbols (e.g. BTC, ETH)
- **OHLC charts** — Time-series candlestick charts per symbol with configurable intervals (1s, 1m, 5m, 1h, 1d, etc.)
- **TUI-first** — Built with [Bubble Tea](https://github.com/charmbracelet/bubbletea) and [Lipgloss](https://github.com/charmbracelet/lipgloss); runs in any terminal
- **Configurable** — Symbols, kline intervals, refresh rates, and UI settings via config file or in-app menu
- **No keys needed** — Uses Binance public market endpoints only

## Quick Start

### Prerequisites

- [Go](https://go.dev/) 1.21+ (project uses Go 1.25 in `go.mod`; adjust if needed for your toolchain)

### Install

**From source:**

```bash
git clone https://github.com/theoldzoom/gopto.git
cd gopto
go build -o gopto .
sudo install -m 755 gopto /usr/local/bin/gopto
```

**Using the Makefile:**

```bash
git clone https://github.com/theoldzoom/gopto.git
cd gopto
make install     # build and install to /usr/local/bin/gopto
```

### Run

```bash
gopto
```

On first run, config is created at `~/.config/gopto/config.yaml` with defaults (e.g. `BTCUSDT`, `ETHUSDT`). The TUI will connect to Binance and show live prices and charts.

### Config file (optional)

Default path: `$HOME/.config/gopto/config.yaml`.

Override with a flag:

```bash
gopto --config /path/to/config.yaml
```

defaults.yaml file

```yaml
binance:
  symbols: "BTCUSDT,ETHUSDT"

settings:
  kline_interval: "1m"
  kline_limit: 60
  x_axis_steps: 6
  y_axis_steps: 2
  kline_refresh_interval_sec: 60
  redraw_interval_sec: 1
  stale_threshold_sec: 15
  reconnect_delay_sec: 5
  max_symbols: 4
  menu_key: "m"
```

## Usage

### Keybindings

| Key | Action |
|-----|--------|
| **m** (or your `menu_key`) | Open menu |
| **q** / **Ctrl+C** | Quit |
| **↑ / ↓** or **j / k** | Move selection (grid) |
| **f** / **Enter** | Focus one symbol (full panel) / Unfocus |
| **i** | When focused: change kline interval for that symbol |
| **Esc** | Unfocus or close interval editor / unhighlight selection |

### Menu

- **Add symbol** — Add a trading pair (e.g. `solusdt`). Only symbols that exist and are tradeable on Binance are accepted.
- **Delete symbol** — Remove a symbol from the list.
- **Settings** — Edit kline interval, limits, axis steps, refresh intervals, reconnect delay, max symbols, menu key. Changes are written to your config.
- **Config path** — Show path to the config file.
- **Reset to defaults** — Reset all settings to built-in defaults.

### Settings (summary)

| Setting | Description | Example |
|---------|-------------|--------|
| `kline_interval` | Default candle interval | `1m`, `5m`, `1h`, `1d` |
| `kline_limit` | Number of candles to fetch | `60` |
| `x_axis_steps` | Chart X-axis (time) tick steps | `6` |
| `y_axis_steps` | Chart Y-axis (price) tick steps | `2` |
| `kline_refresh_interval_sec` | How often to refetch klines | `60` |
| `redraw_interval_sec` | How often to redraw the chart | `1` |
| `stale_threshold_sec` | After this many seconds without data, show “Disconnected” | `15` |
| `reconnect_delay_sec` | Delay before reconnecting WebSocket after disconnect | `5` |
| `max_symbols` | Max symbols shown in grid | `4` |
| `menu_key` | Key to open menu | `m` |

Per-symbol intervals can be set from the TUI (focus symbol → **i** → type interval → Enter). They are stored under `symbol_intervals` in config.

## Project structure

```
.
├── cmd/              # CLI entry (Cobra)
├── config/           # Config load/save, defaults
├── internal/
│   ├── crypto/       # Binance client, WebSocket, klines
│   └── tui/          # Bubble Tea model, charts, menu, layout
├── main.go
├── config/defaults.yaml
└── go.mod
```

## Tech stack

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) — TUI framework
- [Lipgloss](https://github.com/charmbracelet/lipgloss) — Styling
- [ntcharts](https://github.com/NimbleMarkets/ntcharts) — Time-series line/candle charts
- [go-binance](https://github.com/adshao/go-binance) — Binance REST + WebSocket
- [Viper](https://github.com/spf13/viper) + [Cobra](https://github.com/spf13/cobra) — Config and CLI

## Contributing

Contributions are welcome. To get started:

1. **Fork and clone** the repo, then run locally:
   ```bash
   git clone https://github.com/your-username/gopto.git
   cd gopto
   go run main.go
   ```

2. **Open an issue** for bugs or feature ideas so we can align before you invest time in a large change.

3. **Submit a PR** when you’re ready:
   - Branch from `master`, keep changes focused (one feature or fix per PR).
   - Run `go fmt ./...` and ensure the project still builds (`make build`).
   - In the PR description, briefly explain what changed and why.

4. **Code style** — Follow existing style in the repo; use `go fmt` and the same patterns as in `internal/tui` and `internal/crypto`.

## License

MIT. See the [file](/LICENSE) for more information.
