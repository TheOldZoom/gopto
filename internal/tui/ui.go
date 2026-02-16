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
	"fmt"
	"strconv"
	"time"

	"gopto/internal/crypto"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/NimbleMarkets/ntcharts/v2/linechart"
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

func klineTimeFormatter() linechart.LabelFormatter {
	return func(_ int, v float64) string {
		t := time.Unix(int64(v), 0)
		return t.Format("15:04")
	}
}

func priceLabelFormatter() linechart.LabelFormatter {
	return func(_ int, v float64) string {
		if v >= 1000 || v <= -1000 {
			return fmt.Sprintf("%.0f", v)
		}
		if v >= 100 || v <= -100 {
			return fmt.Sprintf("%.1f", v)
		}
		if v >= 1 || v <= -1 {
			return fmt.Sprintf("%.2f", v)
		}
		return fmt.Sprintf("%.3f", v)
	}
}

var candleBullStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("10"))
var candleBearStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("9"))

const klineInterval = "1m"
const klineLimit = 60
const klineRefreshInterval = 60 * time.Second
const redrawInterval = time.Second

type KlinesLoadedMsg struct {
	Symbol string
	Klines []*binance.Kline
	Err    error
}

type refreshKlinesTick struct{}
type redrawTick struct{}

type ConnectionErrorMsg struct{ Err error }

const connectionStaleThreshold = 15 * time.Second

type model struct {
	symbols       crypto.Symbols
	prices        map[string]*binance.WsMarketStatEvent
	charts        map[string]*tslc.Model
	klines        map[string][]*binance.Kline
	Width         int
	Height        int
	LastError     string
	LastSuccessAt time.Time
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
		klines, err := crypto.FetchKlines(context.Background(), symbol, klineInterval, klineLimit)
		return KlinesLoadedMsg{Symbol: symbol, Klines: klines, Err: err}
	}
}

func refreshKlinesTickCmd() tea.Cmd {
	return tea.Tick(klineRefreshInterval, func(t time.Time) tea.Msg { return refreshKlinesTick{} })
}

func redrawTickCmd() tea.Cmd {
	return tea.Tick(redrawInterval, func(time.Time) tea.Msg { return redrawTick{} })
}

func (m model) refreshKlinesCmds() []tea.Cmd {
	symbolsToShow, n := limitSymbols(m.symbols, 4)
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
		m.LastError = ""
		m.LastSuccessAt = time.Now()
		if m.prices == nil {
			m.prices = make(map[string]*binance.WsMarketStatEvent)
		}
		m.prices[msg.Symbol] = msg
		m.updateLastCandleFromPrice(msg.Symbol, msg.LastPrice)
		return m, tea.Batch(waitForPrice, waitForError)
	case ConnectionErrorMsg:
		if msg.Err != nil {
			m.LastError = "disconnected"
		}
		return m, tea.Batch(waitForPrice, waitForError)
	case refreshKlinesTick:
		return m, tea.Batch(append(m.refreshKlinesCmds(), waitForPrice, waitForError)...)
	case redrawTick:
		symbolsToShow, n := limitSymbols(m.symbols, 4)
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
			m.LastError = "disconnected"
			return m, tea.Batch(waitForPrice, waitForError)
		}
		m.LastError = ""
		m.LastSuccessAt = time.Now()
		if m.klines == nil {
			m.klines = make(map[string][]*binance.Kline)
		}
		m.klines[msg.Symbol] = msg.Klines
		m.fillCandleChart(msg.Symbol)
		return m, tea.Batch(waitForPrice, waitForError)
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		m.ensureCharts()
		return m, tea.Batch(waitForPrice, waitForError)
	}
	return m, tea.Batch(waitForPrice, waitForError)
}

func (m model) ensureCharts() {
	if m.charts == nil {
		return
	}
	w, h := effectiveSize(m.Width, m.Height)
	contentW, contentH := contentSize(w, h)
	gridH := contentH - 1
	if gridH < 4 {
		gridH = contentH
	}
	symbolsToShow, n := limitSymbols(m.symbols, 4)
	if n == 0 {
		return
	}
	cols, numRows := gridLayout(n)
	panelW, panelH := panelDimensions(contentW, gridH, cols, numRows)
	const borderPaddingW = 4
	const borderPaddingH = 5
	chartH := panelH - borderPaddingH
	if chartH < 4 {
		chartH = 4
	}
	for i, sym := range symbolsToShow {
		panelWidth := panelW
		if n == 3 && i == 2 {
			panelWidth = panelW * 2
		}
		chartW := panelWidth - borderPaddingW
		if chartW < 8 {
			chartW = 8
		}
		if existing := m.charts[sym]; existing != nil {
			existing.Resize(chartW, chartH)
			m.fillCandleChart(sym)
			continue
		}
		ch := tslc.New(chartW, chartH,
			tslc.WithXLabelFormatter(klineTimeFormatter()),
			tslc.WithYLabelFormatter(priceLabelFormatter()),
			tslc.WithXYSteps(6, 2))
		m.charts[sym] = &ch
		m.fillCandleChart(sym)
	}
}

const klineIntervalMs = 60 * 1000

func (m model) ensureCurrentCandle(sym string, lastPriceStr string) {
	klines := m.klines[sym]
	if len(klines) == 0 {
		return
	}
	nowMs := time.Now().UnixMilli()
	last := klines[len(klines)-1]
	nextCandleStart := last.OpenTime + klineIntervalMs
	if nowMs < nextCandleStart {
		return
	}
	newK := &binance.Kline{
		OpenTime:  nextCandleStart,
		Open:      last.Close,
		High:      lastPriceStr,
		Low:       lastPriceStr,
		Close:     lastPriceStr,
		CloseTime: nextCandleStart + klineIntervalMs - 1,
	}
	m.klines[sym] = append(m.klines[sym], newK)
	if len(m.klines[sym]) > klineLimit {
		m.klines[sym] = m.klines[sym][1:]
	}
}

func (m model) updateLastCandleFromPrice(sym string, lastPriceStr string) {
	klines := m.klines[sym]
	if len(klines) == 0 {
		return
	}
	m.ensureCurrentCandle(sym, lastPriceStr)
	klines = m.klines[sym]
	price, err := strconv.ParseFloat(lastPriceStr, 64)
	if err != nil {
		return
	}
	last := klines[len(klines)-1]
	last.Close = lastPriceStr
	if high, _ := strconv.ParseFloat(last.High, 64); price > high {
		last.High = lastPriceStr
	}
	if low, _ := strconv.ParseFloat(last.Low, 64); price < low {
		last.Low = lastPriceStr
	}
	m.fillCandleChart(sym)
}

func (m model) fillCandleChart(sym string) {
	ch := m.charts[sym]
	klines := m.klines[sym]
	if ch == nil || len(klines) == 0 {
		return
	}
	ch.ClearAllData()

	var minT, maxT time.Time
	minY, maxY := 0.0, 0.0
	for i, k := range klines {
		t := time.UnixMilli(k.OpenTime)
		high, _ := strconv.ParseFloat(k.High, 64)
		low, _ := strconv.ParseFloat(k.Low, 64)
		if i == 0 {
			minT, maxT = t, t
			minY = low
			maxY = high
		} else {
			if t.Before(minT) {
				minT = t
			}
			if t.After(maxT) {
				maxT = t
			}
			if low < minY {
				minY = low
			}
			if high > maxY {
				maxY = high
			}
		}
	}
	if maxY <= minY {
		maxY = minY + 1
	}
	rangeY := maxY - minY
	if rangeY < 1e-8 {
		rangeY = 1
	}
	pad := rangeY * 0.08
	viewMinY := minY - pad
	viewMaxY := maxY + pad
	ch.SetTimeRange(minT, maxT)
	ch.SetYRange(viewMinY, viewMaxY)
	ch.SetViewTimeRange(minT, maxT)
	ch.SetViewYRange(viewMinY, viewMaxY)
	ch.UpdateGraphSizes()

	for _, k := range klines {
		t := time.UnixMilli(k.OpenTime)
		open, _ := strconv.ParseFloat(k.Open, 64)
		high, _ := strconv.ParseFloat(k.High, 64)
		low, _ := strconv.ParseFloat(k.Low, 64)
		closeVal, _ := strconv.ParseFloat(k.Close, 64)
		ch.PushDataSet("open", tslc.TimePoint{Time: t, Value: open})
		ch.PushDataSet("high", tslc.TimePoint{Time: t, Value: high})
		ch.PushDataSet("low", tslc.TimePoint{Time: t, Value: low})
		ch.PushDataSet("close", tslc.TimePoint{Time: t, Value: closeVal})
	}
	ch.DrawCandle("open", "high", "low", "close", candleBullStyle, candleBearStyle)
}

func (m model) statusLine(contentW int) string {
	disconnected := m.LastError != "" || time.Since(m.LastSuccessAt) > connectionStaleThreshold
	if disconnected {
		return lipgloss.Place(contentW, 1, lipgloss.Right, lipgloss.Top, statusErrorStyle.Render("⚠ Disconnected"))
	}
	return lipgloss.Place(contentW, 1, lipgloss.Right, lipgloss.Top, statusOKStyle.Render("● OK"))
}

func (m model) View() tea.View {
	w, h := effectiveSize(m.Width, m.Height)
	contentW, contentH := contentSize(w, h)
	gridH := contentH - 1
	if gridH < 4 {
		gridH = contentH
	}

	symbolsToShow, n := limitSymbols(m.symbols, 4)
	var gridBody string
	if n == 0 {
		gridBody = "(no symbols)"
	} else {
		cols, numRows := gridLayout(n)
		panelW, panelH := panelDimensions(contentW, gridH, cols, numRows)

		panels := make([]string, n)
		for i := 0; i < n; i++ {
			sym := symbolsToShow[i]
			width := panelW
			if n == 3 && i == 2 {
				width = panelW * 2
			}
			style := newPanelStyle(width, panelH)
			panels[i] = m.renderPanel(style, sym)
		}
		gridBody = buildGrid(panels, cols, numRows)
	}

	var body string
	if gridH < contentH {
		body = lipgloss.JoinVertical(lipgloss.Left, gridBody, m.statusLine(contentW))
	} else {
		body = gridBody
	}

	v := tea.NewView(body)
	v.AltScreen = true
	return v
}

func effectiveSize(w, h int) (int, int) {
	if w <= 0 {
		w = 80
	}
	if h <= 0 {
		h = 24
	}
	return w, h
}

func contentSize(w, h int) (contentW, contentH int) {
	return w, h
}

func limitSymbols(symbols crypto.Symbols, max int) (crypto.Symbols, int) {
	n := len(symbols)
	if n > max {
		return symbols[:max], max
	}
	return symbols, n
}

func gridLayout(n int) (cols, rows int) {
	switch n {
	case 1:
		return 1, 1
	case 2:
		return 2, 1
	case 3, 4:
		return 2, 2
	default:
		return 1, 1
	}
}

func panelDimensions(contentW, contentH, cols, rows int) (panelW, panelH int) {
	panelW = contentW / cols
	panelH = contentH / rows
	if panelW < 10 {
		panelW = 10
	}
	if panelH < 4 {
		panelH = 4
	}
	return panelW, panelH
}

func newPanelStyle(width, height int) lipgloss.Style {
	return lipgloss.NewStyle().
		Border(lipgloss.DoubleBorder()).
		BorderForeground(lipgloss.Color("62")).
		Padding(0, 1).
		Width(width).
		Height(height)
}

func (m model) panelHeader(sym string) string {
	row := titleStyle.Render(sym) + "  " + metaStyle.Render("1m OHLC")
	if m.prices != nil && m.prices[sym] != nil {
		row = row + "  " + lastPriceStyle.Render("Last: "+m.prices[sym].LastPrice)
	}
	return row
}

func (m model) renderPanel(style lipgloss.Style, sym string) string {
	axisHint := metaStyle.Render("Price (left) · Time (bottom)")
	var inner string
	if m.charts != nil && m.charts[sym] != nil {
		header := m.panelHeader(sym)
		inner = lipgloss.JoinVertical(lipgloss.Left, header, m.charts[sym].View(), axisHint)
	} else {
		inner = lipgloss.JoinVertical(lipgloss.Left, m.panelHeader(sym), "—", axisHint)
	}
	return style.Render(inner)
}

func buildGrid(panels []string, cols, numRows int) string {
	var rowStrings []string
	for r := 0; r < numRows; r++ {
		start := r * cols
		end := start + cols
		if end > len(panels) {
			end = len(panels)
		}
		row := lipgloss.JoinHorizontal(lipgloss.Top, panels[start:end]...)
		rowStrings = append(rowStrings, row)
	}
	return lipgloss.JoinVertical(lipgloss.Left, rowStrings...)
}
