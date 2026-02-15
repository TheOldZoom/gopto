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
package crypto

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strings"

	"github.com/adshao/go-binance/v2"
	"github.com/spf13/viper"
)

var MarketChannel = make(chan *binance.WsMarketStatEvent, 100)

func GetSymbols() Symbols {
	symbolsStr := viper.GetString("binance.symbols")
	if symbolsStr == "" {
		symbolsStr = viper.GetString("symbols")
	}
	if symbolsStr == "" {
		symbolsStr = "btcusdt,ethusdt"
	}
	symbols := strings.Split(strings.TrimSpace(symbolsStr), ",")
	if len(symbols) == 0 {
		fmt.Println("No symbols found in config")
		return nil
	}
	return Symbols(symbols)
}

func StreamMarket(symbols Symbols) {
	handler := func(event *binance.WsMarketStatEvent) {
		MarketChannel <- event
	}
	errHandler := func(err error) {
		fmt.Printf("ws error %v\n", err)
	}
	doneC, stopC, err := binance.WsCombinedMarketStatServe(symbols, handler, errHandler)
	if err != nil {
		fmt.Printf("failed to start ws: %v\n", err)
		return
	}
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt)
	<-sigChan
	close(stopC)
	<-doneC
}

func SymbolExists(symbol string) (bool, error) {
	symbol = strings.ToUpper(symbol)
	client := binance.NewClient("", "")
	info, err := client.NewExchangeInfoService().Symbol(symbol).Do(context.Background())
	if err != nil {
		return false, err
	}
	return info.Symbols[0].Status == "TRADING", nil
}
