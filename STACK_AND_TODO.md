# Crypto Tracker CLI — Stack Guide & Todo List

A single reference for your chosen stack, what you have, what’s missing, and what to research.

---

## 1. Tech Stack Overview

| Layer        | Choice              | Purpose                                      |
|-------------|---------------------|----------------------------------------------|
| **CLI**     | Cobra               | Commands, subcommands, flags                 |
| **TUI**     | Bubble Tea          | Interactive terminal UI (dashboards, lists)  |
| **Data**    | Binance WebSocket   | Real-time crypto prices (read-only)          |
| **WebSocket** | gorilla/websocket | Low-level WebSocket client (for Binance)     |

You are **not** doing trading; this is tracking/display only.

---

## 2. What You Already Have (from `go.mod`)

- **`github.com/spf13/cobra`** — CLI framework. Use for `track`, `watch`, `list`, etc.
- **`github.com/spf13/pflag`** — Flag parsing (pulled in by Cobra).
- **`github.com/gorilla/websocket`** — WebSocket client. You can use this to talk to Binance WebSocket API.
- **`github.com/inconshreveable/mousetrap`** — Cobra dependency (Windows double-click handling).

So: **Cobra** and a **WebSocket client** are already there.

---

## 3. What You’re Missing

### TUI

- **Bubble Tea** — Not in `go.mod` yet.
  - Add: `github.com/charmbracelet/bubbletea`
  - Use for: interactive “track” or “watch” view (live list of symbols, prices, 24h change, etc.).

### Optional but Recommended

- **Lip Gloss** (styling for Bubble Tea):
  - `github.com/charmbracelet/lipgloss`
  - Often used together with Bubble Tea for colors, borders, layout. Many Bubble Tea examples use it; add it when you build your first TUI screen.
- **Viper** (config with Cobra):
  - `github.com/spf13/viper`
  - Handy for config file (e.g. default symbols, refresh interval, theme). Not required for an MVP.

### Binance: Library vs Raw WebSocket

- You can use **only** `gorilla/websocket` and speak Binance’s WebSocket protocol (stream names, JSON messages) yourself.
- Or use a Binance-focused library that wraps WebSocket (e.g. **`github.com/adshao/go-binance/v2`** or similar). It can simplify stream subscription and parsing.
- For a **read-only tracker**, either approach is fine; raw WebSocket is a good learning path; a library can save time later.

---

## 4. Suggested Commands to Add (Cobra)

- `track` — Already stubbed. Good candidate to **run the Bubble Tea TUI** (live tracker).
- `list` or `symbols` — List symbols you track (from config or defaults).
- `config` — Optional: show/set config path or key options (can wire to Viper later).

Keep non-interactive output (e.g. “current price of X”) as Cobra commands that print to stdout; use Bubble Tea only for the interactive “track” screen.

---

## 5. Binance WebSocket (Read-Only) Basics

- **Base URL (stream):** `wss://stream.binance.com:9443/ws` (single stream) or `wss://stream.binance.com:9443/stream` (combined streams).
- **No API key** needed for public market data (ticker, kline, etc.).
- You subscribe by sending a JSON message with stream names (e.g. `btcusdt@ticker`).
- Docs: [Binance WebSocket Streams](https://binance-docs.github.io/apidocs/spot/en/#websocket-market-streams).

Use **`gorilla/websocket`** to connect, write subscribe message, then read JSON and pass updates into your Bubble Tea model (e.g. via a channel).

---

## 6. Bubble Tea + Cobra Integration

- Cobra command’s `Run` (e.g. for `track`) should:
  - Build your Bubble Tea model (with channels for WebSocket updates).
  - Start the WebSocket goroutine that pushes into that model.
  - Call `tea.NewProgram(model).Run()` so the TUI takes over the terminal.
- Bubble Tea’s `Cmd` and `Msg` types are how you feed WebSocket data into the UI (e.g. “price update” message that updates the model).

---

## 7. Todo List — Implementation & Research

Use this as a checklist; order is a suggestion, not mandatory.

### Setup & dependencies

- [ ] Add Bubble Tea: `go get github.com/charmbracelet/bubbletea`
- [ ] Add Lip Gloss: `go get github.com/charmbracelet/lipgloss`
- [ ] (Optional) Add Viper: `go get github.com/spf13/viper` — only when you introduce a config file.
- [ ] (Optional) Research: “go-binance” or “binance go sdk” — decide whether you use a library or raw `gorilla/websocket` for Binance.

### Binance WebSocket

- [ ] Read Binance WebSocket stream docs (stream names, subscribe message format, message types).
- [ ] Decide which streams you need (e.g. `@ticker` for 24h ticker, `@aggTrade` for trades; for a simple tracker, ticker is enough).
- [ ] Implement a small test: connect with `gorilla/websocket`, subscribe to one stream (e.g. `btcusdt@ticker`), print incoming JSON to stdout. No Cobra/Bubble Tea yet.
- [ ] Parse the JSON into a Go struct and keep only the fields you need (price, symbol, 24h change, etc.).

### Cobra

- [ ] Remove or repurpose the root “toggle” flag if you don’t need it.
- [ ] Flesh out `track`: e.g. `track` (no args) = run TUI with default symbols; or `track btcusdt ethusdt` = run TUI for those pairs.
- [ ] Add a simple non-TUI command that prints one symbol’s price (good for testing WebSocket or a small HTTP fallback later).

### Bubble Tea

- [ ] Run through the Bubble Tea tutorial (simple counter or list) so you understand `Model`, `Update`, `View`, `Cmd`, `Msg`.
- [ ] Build a minimal TUI: static list of 3–5 symbols and placeholder “price” values; no WebSocket yet.
- [ ] Add a channel in your model for “price update” messages; from `Update`, apply changes to the model and re-render.
- [ ] Connect WebSocket: in `track`’s `Run`, start a goroutine that reads from Binance and sends parsed updates into the program (e.g. via `tea.Send()` or a channel that your model subscribes to via `Cmd`).
- [ ] Style the TUI with Lip Gloss (headers, borders, colors for up/down).

### Project structure (suggested)

- [ ] Decide where to put: Binance client (e.g. `internal/binance` or `pkg/stream`), Bubble Tea models (e.g. `internal/tui` or `cmd/track/`), and shared types (e.g. `internal/types` or `pkg/types`).
- [ ] Keep `cmd/` for Cobra wiring; keep `main.go` as a thin entrypoint.

### Polish & later

- [ ] Config file: default symbols, refresh rate, maybe theme (if you use Viper).
- [ ] Graceful shutdown: on Ctrl+C, close WebSocket and exit Bubble Tea cleanly.
- [ ] (Future) If you ever add trading, use a separate module and Binance REST API with API keys; keep this app read-only for now.

---

## 8. Quick Reference — Add These Packages

```bash
# Required for TUI
go get github.com/charmbracelet/bubbletea
go get github.com/charmbracelet/lipgloss

# Optional
go get github.com/spf13/viper
# Binance: search "binance go sdk" or "go-binance" if you want a wrapper
```

---

## 9. One-Paragraph “What to Use”

Use **Cobra** for all CLI commands and **Bubble Tea** for the interactive “track” screen. Get data with **Binance WebSocket** using **gorilla/websocket** (or a Binance Go SDK if you prefer). Style the TUI with **Lip Gloss**. You already have Cobra and gorilla/websocket; add Bubble Tea and Lip Gloss next, then implement a minimal WebSocket → TUI pipeline (one stream, one symbol), and expand from there.

Good luck with the project.
