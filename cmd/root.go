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
package cmd

import (
	"fmt"
	"gopto/config"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"strings"

	"github.com/adshao/go-binance/v2"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var cfgFile string

var rootCmd = &cobra.Command{
	Use:   "gopto",
	Short: "A CLI for tracking crypto prices",
	Long:  `Gopto is a CLI for tracking crypto prices`,
	Run: func(cmd *cobra.Command, args []string) {
		handler := func(event *binance.WsMarketStatEvent) {
			fmt.Printf("Symbol: %s  LastPrice: %s  PriceChange: %s  PriceChange%%: %s\n",
				event.Symbol, event.LastPrice, event.PriceChange, event.PriceChangePercent)
		}

		errHandler := func(err error) {
			log.Printf("ws error: %v", err)
		}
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
			return
		}
		doneC, stopC, err := binance.WsCombinedMarketStatServe(symbols, handler, errHandler)
		if err != nil {
			fmt.Println(err)
			return
		}

		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, os.Interrupt)
		<-sigChan
		defer func() { close(stopC); <-doneC }()
	},
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.config/gopto/config.yaml)")
}

func initConfig() {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
		if err := viper.ReadInConfig(); err != nil {
			cobra.CheckErr(err)
		}
	} else {
		viper.SetConfigFile("config/defaults.yaml")
		_ = viper.ReadInConfig()
		home, err := os.UserHomeDir()
		cobra.CheckErr(err)
		configDir := filepath.Join(home, ".config", "gopto")
		_ = os.MkdirAll(configDir, 0o755)
		viper.AddConfigPath(configDir)
		viper.SetConfigType("yaml")
		viper.SetConfigName("config")
		_ = viper.MergeInConfig()
		userConfigPath := filepath.Join(configDir, "config.yaml")
		if err := config.MergeDefaultsIntoUserConfig("config/defaults.yaml", userConfigPath); err != nil {
			log.Printf("config sync: %v", err)
		}
		_ = viper.MergeInConfig()
	}

	viper.AutomaticEnv()
}
