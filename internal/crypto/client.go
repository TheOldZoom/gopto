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
	"time"

	"github.com/adshao/go-binance/v2"
	"github.com/spf13/viper"
)

var MarketChannel = make(chan *binance.WsMarketStatEvent, 100)
var ErrorChannel = make(chan error, 10)

func reconnectDelayFromConfig() time.Duration {
	sec := viper.GetInt("settings.reconnect_delay_sec")
	if sec <= 0 {
		sec = 5
	}
	return time.Duration(sec) * time.Second
}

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
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt)
	for {
		handler := func(event *binance.WsMarketStatEvent) {
			MarketChannel <- event
		}
		errHandler := func(err error) {
			select {
			case ErrorChannel <- err:
			default:
			}
		}
		doneC, stopC, err := binance.WsCombinedMarketStatServe(symbols, handler, errHandler)
		reconnectDelay := reconnectDelayFromConfig()
		if err != nil {
			select {
			case <-sigChan:
				return
			case <-time.After(reconnectDelay):
			}
			continue
		}
		select {
		case <-sigChan:
			close(stopC)
			<-doneC
			return
		case <-doneC:
			select {
			case <-sigChan:
				return
			case <-time.After(reconnectDelay):
			}
		}
	}
}

func SymbolExists(symbol string) (bool, error) {
	symbol = strings.ToUpper(symbol)
	client := binance.NewClient("", "")
	info, err := client.NewExchangeInfoService().Symbol(symbol).Do(context.Background())
	if err != nil {
		fmt.Printf("failed to check if symbol exists: %v\n", err)
		return false, err
	}
	return info.Symbols[0].Status == "TRADING", nil
}

func FetchKlines(ctx context.Context, symbol string, interval string, limit int) ([]*binance.Kline, error) {
	symbol = strings.ToUpper(symbol)
	client := binance.NewClient("", "")
	klines, err := client.NewKlinesService().Symbol(symbol).Interval(interval).Limit(limit).Do(ctx)
	if err != nil {
		fmt.Printf("failed to fetch klines: %v\n", err)
		return nil, err
	}
	if len(klines) == 0 {
		fmt.Printf("no klines found for symbol: %s\n", symbol)
		return nil, fmt.Errorf("no klines found for symbol: %s", symbol)
	}
	return klines, nil
}
