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

	"github.com/adshao/go-binance/v2"
	tea "github.com/charmbracelet/bubbletea"

	"gopto/internal/crypto"
)

type model struct {
	symbols crypto.Symbols
	prices  map[string]*binance.WsMarketStatEvent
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
	return waitForPrice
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
	}
	return m, nil
}

func (m model) View() string {
	s := "Press 'q' to quit.\n\n"
	for _, sym := range m.symbols {
		e := m.prices[sym]
		if e != nil {
			s += fmt.Sprintf("%s: LastPrice %s  PriceChange %s  Change%% %s\n",
				sym, e.LastPrice, e.PriceChange, e.PriceChangePercent)
		} else {
			s += fmt.Sprintf("%s: —\n", sym)
		}
	}
	return s
}
