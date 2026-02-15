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
	"bytes"
	"fmt"
	"log"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"gopto/config"
	"gopto/internal"
	"gopto/internal/crypto"
	tui "gopto/internal/tui"
)

var cfgFile string

var rootCmd = &cobra.Command{
	Use:     "gopto",
	Short:   "A CLI for tracking crypto prices",
	Long:    `Gopto is a CLI for tracking crypto prices`,
	Version: internal.Version,
	Run: func(cmd *cobra.Command, args []string) {
		symbols := crypto.GetSymbols()
		go crypto.StreamMarket(symbols)
		p := tea.NewProgram(tui.InitialModel(symbols), tea.WithAltScreen())
		if _, err := p.Run(); err != nil {
			fmt.Printf("tui error: %v\n", err)
			os.Exit(1)
		}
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
		_ = viper.ReadConfig(bytes.NewReader(config.DefaultsYAML))
		home, err := os.UserHomeDir()
		cobra.CheckErr(err)
		configDir := filepath.Join(home, ".config", "gopto")
		_ = os.MkdirAll(configDir, 0o755)
		viper.AddConfigPath(configDir)
		viper.SetConfigType("yaml")
		viper.SetConfigName("config")
		_ = viper.MergeInConfig()
		userConfigPath := filepath.Join(configDir, "config.yaml")
		if err := config.MergeDefaultsIntoUserConfigFromBytes(config.DefaultsYAML, userConfigPath); err != nil {
			log.Printf("config sync: %v", err)
		}
		_ = viper.MergeInConfig()
	}

	viper.AutomaticEnv()
}
