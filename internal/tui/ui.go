/*
Copyright © 2026 Zoom theoldzoom@proton.me

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in
all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
THE SOFTWARE.
*/
package tui

import (
	"context"
	"time"

	"gopto/internal/crypto"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	tslc "github.com/NimbleMarkets/ntcharts/v2/linechart/timeserieslinechart"
	"github.com/adshao/go-binance/v2"
)

var chartBox = lipgloss.NewStyle().
	Border(lipgloss.RoundedBorder()).
	BorderForeground(lipgloss.Color("62")).
	Padding(0, 1).
	Width(60).
	Height(20)

var titleStyle = lipgloss.NewStyle().
	Bold(true).
	Foreground(lipgloss.Color("62")).
	Padding(0, 0, 0, 1)

var metaStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color("241")).
	Padding(0, 0, 0, 1)

var lastPriceStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color("62")).
	Padding(0, 0, 0, 1)

var statusOKStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color("10")).
	Bold(true)

var statusErrorStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color("9")).
	Bold(true)

var keybindStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color("241")).
	Padding(0, 0, 0, 1)

type KlinesLoadedMsg struct {
	Symbol string
	Klines []*binance.Kline
	Err    error
}

type refreshKlinesTick struct{}
type redrawTick struct{}

type ConnectionErrorMsg struct{ Err error }

// AddSymbolResult is sent after checking with the server whether a symbol exists and is tradeable.
type AddSymbolResult struct {
	Symbol string
	Ok     bool
	Err    error
}

type model struct {
	symbols         crypto.Symbols
	prices          map[string]*binance.WsMarketStatEvent
	charts          map[string]*tslc.Model
	klines          map[string][]*binance.Kline
	Width           int
	Height          int
	LastError       string
	LastSuccessAt   time.Time
	MenuScreen      string
	MenuSel         int
	AddInput        string
	DeleteSel       int
	SettingsSel     int
	SettingsEditing int
	SettingsEditBuf string
	FocusedSymbol          string
	GridSel                int
	GridSelVisible         bool
	FocusedIntervalEditing bool
	FocusedIntervalBuf     string
	AddSymbolError         string // shown on add screen when server rejects the symbol
}

func waitForError() tea.Msg {
	return ConnectionErrorMsg{Err: <-crypto.ErrorChannel}
}

func InitialModel(symbols crypto.Symbols) model {
	return model{
		symbols:       symbols,
		prices:        make(map[string]*binance.WsMarketStatEvent),
		charts:        make(map[string]*tslc.Model),
		klines:        make(map[string][]*binance.Kline),
		LastSuccessAt: time.Now(),
	}
}

func waitForPrice() tea.Msg {
	return <-crypto.MarketChannel
}

func fetchKlinesCmd(symbol string) tea.Cmd {
	return func() tea.Msg {
		klines, err := crypto.FetchKlines(context.Background(), symbol, getKlineIntervalForSymbol(symbol), getKlineLimit())
		return KlinesLoadedMsg{Symbol: symbol, Klines: klines, Err: err}
	}
}

// checkSymbolCmd calls the server to verify the symbol exists and is tradeable; only then should it be added.
func checkSymbolCmd(symbol string) tea.Cmd {
	return func() tea.Msg {
		ok, err := crypto.SymbolExists(symbol)
		return AddSymbolResult{Symbol: symbol, Ok: ok, Err: err}
	}
}

func refreshKlinesTickCmd() tea.Cmd {
	return tea.Tick(getKlineRefreshInterval(), func(t time.Time) tea.Msg { return refreshKlinesTick{} })
}

func redrawTickCmd() tea.Cmd {
	return tea.Tick(getRedrawInterval(), func(time.Time) tea.Msg { return redrawTick{} })
}

func (m model) refreshKlinesCmds() []tea.Cmd {
	symbolsToShow, n := limitSymbols(m.symbols, getMaxSymbols())
	cmds := make([]tea.Cmd, 0, n+1)
	for i := 0; i < n; i++ {
		cmds = append(cmds, fetchKlinesCmd(symbolsToShow[i]))
	}
	cmds = append(cmds, refreshKlinesTickCmd())
	return cmds
}

func (m model) Init() tea.Cmd {
	cmds := []tea.Cmd{waitForPrice, waitForError, func() tea.Msg { return tea.RequestWindowSize() }, redrawTickCmd()}
	cmds = append(cmds, m.refreshKlinesCmds()...)
	return tea.Batch(cmds...)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case *binance.WsMarketStatEvent:
		reconnecting := m.LastError != ""
		m.LastError = ""
		m.LastSuccessAt = time.Now()
		if m.prices == nil {
			m.prices = make(map[string]*binance.WsMarketStatEvent)
		}
		m.prices[msg.Symbol] = msg
		m.updateLastCandleFromPrice(msg.Symbol, msg.LastPrice)
		if reconnecting {
			return m, tea.Batch(append([]tea.Cmd{waitForPrice, waitForError}, m.refreshKlinesCmds()...)...)
		}
		return m, tea.Batch(waitForPrice, waitForError)
	case ConnectionErrorMsg:
		if msg.Err != nil {
			m.LastError = msg.Err.Error()
		}
		return m, tea.Batch(waitForPrice, waitForError)
	case refreshKlinesTick:
		return m, tea.Batch(append(m.refreshKlinesCmds(), waitForPrice, waitForError)...)
	case redrawTick:
		symbolsToShow, n := limitSymbols(m.symbols, getMaxSymbols())
		for i := 0; i < n; i++ {
			sym := symbolsToShow[i]
			if klines := m.klines[sym]; len(klines) > 0 {
				m.ensureCurrentCandle(sym, klines[len(klines)-1].Close)
			}
			m.fillCandleChart(sym)
		}
		return m, tea.Batch(redrawTickCmd(), waitForPrice, waitForError)
	case KlinesLoadedMsg:
		if msg.Err != nil {
			m.LastError = msg.Err.Error()
			return m, tea.Batch(waitForPrice, waitForError)
		}
		reconnecting := m.LastError != ""
		m.LastError = ""
		m.LastSuccessAt = time.Now()
		if m.klines == nil {
			m.klines = make(map[string][]*binance.Kline)
		}
		m.klines[msg.Symbol] = msg.Klines
		m.ensureCharts()
		m.fillCandleChart(msg.Symbol)
		if reconnecting {
			return m, tea.Batch(append([]tea.Cmd{waitForPrice, waitForError}, m.refreshKlinesCmds()...)...)
		}
		return m, tea.Batch(waitForPrice, waitForError)
	case AddSymbolResult:
		if msg.Ok {
			m.AddSymbolError = ""
			m.symbols = append(m.symbols, msg.Symbol)
			m.MenuScreen = ""
			if m.charts == nil {
				m.charts = make(map[string]*tslc.Model)
			}
			if m.klines == nil {
				m.klines = make(map[string][]*binance.Kline)
			}
			m.ensureCharts()
			_ = m.saveSymbolsConfig()
			return m, tea.Batch(fetchKlinesCmd(msg.Symbol), waitForPrice, waitForError)
		}
		if msg.Err != nil {
			m.AddSymbolError = msg.Err.Error()
		} else {
			m.AddSymbolError = "symbol not found or not tradeable"
		}
		return m, tea.Batch(waitForPrice, waitForError)
	case tea.KeyMsg:
		if m.MenuScreen != "" {
			return m.handleMenuKey(msg)
		}
		symbolsToShow, n := limitSymbols(m.symbols, getMaxSymbols())
		if m.FocusedSymbol != "" && m.FocusedIntervalEditing {
			switch msg.String() {
			case "enter":
				_ = applySymbolInterval(m.FocusedSymbol, m.FocusedIntervalBuf)
				m.FocusedIntervalEditing = false
				m.FocusedIntervalBuf = ""
				if m.charts != nil && m.charts[m.FocusedSymbol] != nil {
					delete(m.charts, m.FocusedSymbol)
				}
				return m, tea.Batch(fetchKlinesCmd(m.FocusedSymbol), waitForPrice, waitForError)
			case "esc":
				m.FocusedIntervalEditing = false
				m.FocusedIntervalBuf = ""
				return m, tea.Batch(waitForPrice, waitForError)
			case "backspace":
				if len(m.FocusedIntervalBuf) > 0 {
					m.FocusedIntervalBuf = m.FocusedIntervalBuf[:len(m.FocusedIntervalBuf)-1]
				}
				return m, tea.Batch(waitForPrice, waitForError)
			default:
				if len(msg.String()) == 1 {
					m.FocusedIntervalBuf += msg.String()
				}
				return m, tea.Batch(waitForPrice, waitForError)
			}
		}
		switch msg.String() {
		case getMenuKey():
			m.MenuScreen = "menu"
			m.MenuSel = 0
			return m, tea.Batch(waitForPrice, waitForError)
		case "q", "ctrl+c":
			return m, tea.Quit
		case "f", "enter":
			if m.FocusedSymbol != "" {
				m.FocusedSymbol = ""
				m.FocusedIntervalEditing = false
				m.FocusedIntervalBuf = ""
				m.GridSelVisible = false
				m.ensureCharts()
				return m, tea.Batch(waitForPrice, waitForError)
			}
			if n > 0 {
				if m.GridSel >= n {
					m.GridSel = n - 1
				}
				m.GridSelVisible = true
				m.FocusedSymbol = symbolsToShow[m.GridSel]
				m.ensureCharts()
				return m, tea.Batch(waitForPrice, waitForError)
			}
			return m, tea.Batch(waitForPrice, waitForError)
		case "i":
			if m.FocusedSymbol != "" && !m.FocusedIntervalEditing {
				m.FocusedIntervalEditing = true
				m.FocusedIntervalBuf = getKlineIntervalForSymbol(m.FocusedSymbol)
			}
			return m, tea.Batch(waitForPrice, waitForError)
		case "esc":
			if m.FocusedSymbol != "" {
				m.FocusedSymbol = ""
				m.FocusedIntervalEditing = false
				m.FocusedIntervalBuf = ""
				m.GridSelVisible = false
				m.ensureCharts()
				return m, tea.Batch(waitForPrice, waitForError)
			}
			if n > 0 {
				m.GridSelVisible = false
			}
			return m, tea.Batch(waitForPrice, waitForError)
		case "up", "k":
			if m.FocusedSymbol == "" && n > 0 {
				m.GridSel = (m.GridSel - 1 + n) % n
				m.GridSelVisible = true
			}
			return m, tea.Batch(waitForPrice, waitForError)
		case "down", "j":
			if m.FocusedSymbol == "" && n > 0 {
				m.GridSel = (m.GridSel + 1) % n
				m.GridSelVisible = true
			}
			return m, tea.Batch(waitForPrice, waitForError)
		case "left", "h":
			if m.FocusedSymbol == "" && n > 0 {
				m.GridSel = (m.GridSel - 1 + n) % n
				m.GridSelVisible = true
			}
			return m, tea.Batch(waitForPrice, waitForError)
		case "right", "l":
			if m.FocusedSymbol == "" && n > 0 {
				m.GridSel = (m.GridSel + 1) % n
				m.GridSelVisible = true
			}
			return m, tea.Batch(waitForPrice, waitForError)
		}
	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		m.ensureCharts()
		return m, tea.Batch(waitForPrice, waitForError)
	}
	return m, tea.Batch(waitForPrice, waitForError)
}

func (m model) View() tea.View {
	w, h := effectiveSize(m.Width, m.Height)
	contentW, contentH := contentSize(w, h)
	gridH := contentH - 2
	if gridH < 4 {
		gridH = contentH - 1
	}
	if gridH < 4 {
		gridH = contentH
	}

	symbolsToShow, n := limitSymbols(m.symbols, getMaxSymbols())
	var gridBody string
	if n == 0 {
		gridBody = "(no symbols)"
	} else if m.FocusedSymbol != "" {
		style := newPanelStyle(contentW, gridH, false)
		var footer string
		if m.FocusedIntervalEditing {
			footer = "Interval: " + m.FocusedIntervalBuf + "_ (Enter save · Esc cancel)"
		} else {
			footer = "Interval: " + getKlineIntervalForSymbol(m.FocusedSymbol) + " · i to change"
		}
		gridBody = m.renderPanel(style, m.FocusedSymbol, footer)
	} else {
		cols, numRows := gridLayout(n)
		panelW, panelH := panelDimensions(contentW, gridH, cols, numRows)
		panels := make([]string, n)
		for i := 0; i < n; i++ {
			sym := symbolsToShow[i]
			width := panelW
			if n%2 == 1 && i == n-1 {
				width = panelW * 2
			}
			style := newPanelStyle(width, panelH, m.GridSelVisible && i == m.GridSel)
			panels[i] = m.renderPanel(style, sym, "")
		}
		gridBody = buildGrid(panels, cols, numRows)
	}

	var body string
	if m.MenuScreen != "" {
		body = lipgloss.JoinVertical(lipgloss.Left, keybindLine(m), m.menuView(contentW, contentH-1))
	} else {
		body = lipgloss.JoinVertical(lipgloss.Left, keybindLine(m), gridBody, m.statusLine(contentW))
	}

	v := tea.NewView(body)
	v.AltScreen = true
	return v
}
