# ToDo list for Gopto

## 1. Data layer – price type and streaming

[ ] Define a simple price struct in `internal/crypto` (e.g. Symbol, LastPrice, PriceChange, PriceChangePercent) that matches what Binance sends.
[ ] Add a function that starts the Binance WebSocket and sends price events to a `chan` instead of (or in addition to) printing (so TUI can consume it).
[ ] Ensure `GetSymbols()` is called before starting the stream and that the TUI can receive the same symbol list (e.g. pass symbols into the TUI model at startup).

## 2. TUI model – hold state for prices

[ ] Add a field to the TUI model to store the current symbol list (e.g. `symbols []string`), set from config at startup.
[ ] Add a field to store the latest price per symbol (e.g. `prices map[string]YourPriceStruct` or a slice of price structs).
[ ] Remove or repurpose the placeholder `posX` (moving dot) once you’re ready to show only price data.
[ ] Define a custom Bubble Tea message type for “price update” (e.g. `PriceUpdateMsg` holding one price event).
[ ] In `Update()`, handle that message type by updating the model’s price map/slice and returning the updated model.

## 3. TUI view – show the data

[ ] In `View()`, build a string that lists each symbol and its last price, price change, and change % (from the model’s price data).
[ ] If there’s no data yet, show a “Connecting…” or “Waiting for data…” message.
[ ] Optionally format numbers (e.g. align columns, color positive/negative change) for readability.

## 4. Wiring – connect stream to TUI

[ ] In `internal/crypto`, expose a way to start the WebSocket and push events into a channel (e.g. `StartStream(symbols, chan<- PriceEvent) (stop func(), err error)`).
[ ] In the TUI’s `Init()`, start the stream in a goroutine and have it send `PriceUpdateMsg` into the program (e.g. via a channel that you listen to with `tea.Cmd`).
[ ] Use Bubble Tea’s “async command” pattern: a command that listens on the price channel and returns a `tea.Msg` when data arrives, so `Update()` gets the message and redraws.
[ ] In `cmd/root.go`, pass symbols into the TUI (e.g. `tui.InitialModel(crypto.GetSymbols())`) so the model knows which symbols to display and request.
[ ] On quit, stop the WebSocket cleanly (close the stop channel / call the stop function) so the process exits without hanging.

## 5. Config and docs

[ ] Review `config.DefaultsYAML`: ensure `binance.symbols` (or `symbols`) is documented and has a sensible default.
[ ] Add a “Configuration” section to the README: where the config file lives, how to set `symbols`, and any other options.
[ ] Add “Build” and “Run” to the README (e.g. `go build -o gopto .`, `./gopto`).

## 6. Error handling

[ ] If the WebSocket fails to connect, send an error message type to the TUI (e.g. `ErrMsg`) and handle it in `Update()`.
[ ] In `View()`, show a clear error state (e.g. “Connection failed: …”) when the model has an error set.
[ ] Optionally add a key (e.g. `r` for retry) to clear the error and try reconnecting.

## 7. Tests

[ ] Add a test for `GetSymbols()`: with no config (defaults), with Viper set to a custom comma-separated list, and with empty string.
[ ] Add tests for config loading if you have pure helpers (e.g. default YAML merge); mock or skip Viper if needed.
[ ] Optionally add an integration test that starts the stream with test symbols and checks that at least one event is received (can be skipped in short mode).

## 8. Shortcuts and polish

[ ] Document in the TUI (e.g. in `View()`) or README: `q` / Ctrl+C to quit, and any other shortcuts you add.
[ ] add a shortcut to refresh or reconnect the stream.
[ ] add a shortcut to add/remove symbols (would require updating config or in-memory list and restarting the stream).
