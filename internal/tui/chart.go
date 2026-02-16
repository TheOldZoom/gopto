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
	"fmt"
	"strconv"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/NimbleMarkets/ntcharts/v2/linechart"
	tslc "github.com/NimbleMarkets/ntcharts/v2/linechart/timeserieslinechart"
	"github.com/adshao/go-binance/v2"
)

var candleBullStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("10"))
var candleBearStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("9"))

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

func (m model) ensureCharts() {
	if m.charts == nil {
		return
	}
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
	if n == 0 {
		return
	}
	const borderPaddingW = 4
	const borderPaddingH = 5
	var panelW, panelH int
	if m.FocusedSymbol != "" {
		panelW = contentW
		panelH = gridH
	} else {
		cols, numRows := gridLayout(n)
		panelW, panelH = panelDimensions(contentW, gridH, cols, numRows)
	}
	chartH := panelH - borderPaddingH
	if chartH < 4 {
		chartH = 4
	}
	for i, sym := range symbolsToShow {
		panelWidth := panelW
		if m.FocusedSymbol == "" {
			if n%2 == 1 && i == n-1 {
				panelWidth = panelW * 2
			}
		}
		if m.FocusedSymbol != "" && sym != m.FocusedSymbol {
			continue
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
			tslc.WithXYSteps(getXAxisSteps(), getYAxisSteps()))
		m.charts[sym] = &ch
		m.fillCandleChart(sym)
	}
}

func (m model) ensureCurrentCandle(sym string, lastPriceStr string) {
	klines := m.klines[sym]
	if len(klines) == 0 {
		return
	}
	intervalMs := getKlineIntervalMsForSymbol(sym)
	nowMs := time.Now().UnixMilli()
	last := klines[len(klines)-1]
	nextCandleStart := last.OpenTime + intervalMs
	if nowMs < nextCandleStart {
		return
	}
	newK := &binance.Kline{
		OpenTime:  nextCandleStart,
		Open:      last.Close,
		High:      lastPriceStr,
		Low:       lastPriceStr,
		Close:     lastPriceStr,
		CloseTime: nextCandleStart + intervalMs - 1,
	}
	m.klines[sym] = append(m.klines[sym], newK)
	if len(m.klines[sym]) > getKlineLimit() {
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
