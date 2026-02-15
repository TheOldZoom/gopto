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
	"gopto/internal/crypto"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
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

type model struct {
	symbols crypto.Symbols
	prices  map[string]*binance.WsMarketStatEvent
	Width   int
	Height  int
}

func InitialModel(symbols crypto.Symbols) model {
	return model{
		symbols: symbols,
		prices:  make(map[string]*binance.WsMarketStatEvent),
	}
}

func waitForPrice() tea.Msg {
	return <-crypto.MarketChannel
}

func (m model) Init() tea.Cmd {
	return tea.Batch(waitForPrice, func() tea.Msg { return tea.RequestWindowSize() })
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case *binance.WsMarketStatEvent:
		if m.prices == nil {
			m.prices = make(map[string]*binance.WsMarketStatEvent)
		}
		m.prices[msg.Symbol] = msg
		return m, waitForPrice
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		return m, nil
	}
	return m, nil
}

func (m model) View() tea.View {
	w, h := effectiveSize(m.Width, m.Height)
	contentW, contentH := contentSize(w, h)

	symbolsToShow, n := limitSymbols(m.symbols, 4)
	var body string
	if n == 0 {
		body = "Press 'q' to quit.\n\n(no symbols)"
	} else {
		cols, numRows := gridLayout(n)
		panelW, panelH := panelDimensions(contentW, contentH, cols, numRows)
		panelStyle := newPanelStyle(panelW, panelH)

		panels := make([]string, n)
		for i := 0; i < n; i++ {
			style := panelStyle
			if n == 3 && i == 2 {
				style = newPanelStyle(panelW*2, panelH)
			}
			panels[i] = m.renderPanel(style, symbolsToShow[i])
		}
		body = "Press 'q' to quit.\n\n" + buildGrid(panels, cols, numRows)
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
	const headerLines = 2
	return w - 2, h - headerLines - 2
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
	panelW = (contentW - (cols+1)*2) / cols
	panelH = (contentH - (rows+1)*2) / rows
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
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("62")).
		Padding(0, 1).
		Width(width).
		Height(height)
}

func (m model) renderPanel(style lipgloss.Style, sym string) string {
	title := titleStyle.Render(sym)
	e := m.prices[sym]
	var body string
	if e != nil {
		body = style.Render(fmt.Sprintf("LastPrice %s\nPriceChange %s\nChange%% %s",
			e.LastPrice, e.PriceChange, e.PriceChangePercent))
	} else {
		body = style.Render("—")
	}
	return lipgloss.JoinVertical(lipgloss.Left, title, body)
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
