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
	"time"

	"gopto/internal/crypto"

	"charm.land/lipgloss/v2"
)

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
	default:
		cols = 2
		rows = (n + 1) / 2
		if rows < 1 {
			rows = 1
		}
		return cols, rows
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
	row := titleStyle.Render(sym) + "  " + metaStyle.Render(getKlineInterval()+" OHLC")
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

func keybindLine() string {
	line := getMenuKey() + " Menu · q Quit"
	return keybindStyle.Render(line)
}

func (m model) statusLine(contentW int) string {
	disconnected := m.LastError != "" || time.Since(m.LastSuccessAt) > getStaleThreshold()
	if disconnected {
		return lipgloss.Place(contentW, 1, lipgloss.Right, lipgloss.Top, statusErrorStyle.Render("⚠ Disconnected"))
	}
	return lipgloss.Place(contentW, 1, lipgloss.Right, lipgloss.Top, statusOKStyle.Render("● OK"))
}
