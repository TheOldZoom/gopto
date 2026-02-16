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
	"strconv"
	"strings"
	"time"

	"gopto/config"

	"github.com/spf13/viper"
)

type settingRow struct {
	key     string
	label   string
	kind    string
	example string
}

var validKlineIntervals = map[string]bool{
	"1s": true,
	"1m": true, "3m": true, "5m": true, "15m": true, "30m": true,
	"1h": true, "2h": true, "4h": true, "6h": true, "8h": true, "12h": true,
	"1d": true, "3d": true, "1w": true, "1M": true,
}

var settingRows = []settingRow{
	{"kline_interval", "Kline interval", "string", "1s, 1m, 3m, 5m, 15m, 30m, 1h, 2h, 4h, 6h, 8h, 12h, 1d, 3d, 1w, 1M"},
	{"kline_limit", "Kline limit", "int", "60"},
	{"x_axis_steps", "X axis steps", "int", "5"},
	{"y_axis_steps", "Y axis steps", "int", "4"},
	{"kline_refresh_interval_sec", "Kline refresh (sec)", "int", "60"},
	{"redraw_interval_sec", "Redraw interval (sec)", "int", "1"},
	{"stale_threshold_sec", "Stale threshold (sec)", "int", "30"},
	{"reconnect_delay_sec", "Reconnect delay (sec)", "int", "5"},
	{"max_symbols", "Max symbols", "int", "4"},
	{"menu_key", "Menu key", "string", "m"},
}

func getSettingValueString(i int) string {
	if i < 0 || i >= len(settingRows) {
		return ""
	}
	r := settingRows[i]
	switch r.kind {
	case "string":
		return viper.GetString("settings." + r.key)
	case "int":
		return strconv.Itoa(viper.GetInt("settings." + r.key))
	default:
		return ""
	}
}

func buildSettingsMap() map[string]interface{} {
	m := make(map[string]interface{})
	for _, r := range settingRows {
		switch r.kind {
		case "string":
			s := viper.GetString("settings." + r.key)
			if s == "" {
				s = settingDefaultString(r.key)
			}
			m[r.key] = s
		case "int":
			n := viper.GetInt("settings." + r.key)
			if n <= 0 {
				n = settingDefaultInt(r.key)
			}
			m[r.key] = n
		}
	}
	return m
}

func buildDefaultSettingsMap() map[string]interface{} {
	m := make(map[string]interface{})
	for _, r := range settingRows {
		switch r.kind {
		case "string":
			m[r.key] = settingDefaultString(r.key)
		case "int":
			m[r.key] = settingDefaultInt(r.key)
		}
	}
	return m
}

func resetSettingsToDefaults() error {
	path, err := config.DefaultUserConfigPath()
	if err != nil {
		return err
	}
	cfg, _ := config.ReadConfig(path)
	if cfg == nil {
		cfg = make(map[string]interface{})
	}
	cfg["settings"] = buildDefaultSettingsMap()
	cfg["symbol_intervals"] = make(map[string]interface{})
	if err := config.WriteConfig(path, cfg); err != nil {
		return err
	}
	viper.SetConfigFile(path)
	_ = viper.ReadInConfig()
	return nil
}

func settingDefaultString(key string) string {
	switch key {
	case "kline_interval":
		return "1m"
	case "menu_key":
		return "m"
	}
	return ""
}

func settingDefaultInt(key string) int {
	switch key {
	case "kline_limit":
		return 60
	case "x_axis_steps":
		return 6
	case "y_axis_steps":
		return 2
	case "kline_refresh_interval_sec":
		return 60
	case "redraw_interval_sec":
		return 1
	case "stale_threshold_sec":
		return 15
	case "reconnect_delay_sec":
		return 5
	case "max_symbols":
		return 4
	}
	return 0
}

func applySettingValue(i int, valueStr string) error {
	if i < 0 || i >= len(settingRows) {
		return nil
	}
	r := settingRows[i]
	valueStr = strings.TrimSpace(valueStr)
	if valueStr == "" {
		return nil
	}
	switch r.kind {
	case "string":
		if r.key == "menu_key" {
			valueStr = strings.ToLower(valueStr)
			if valueStr != "" {
				valueStr = valueStr[:1]
			}
		}
		if r.key == "kline_interval" {
			lower := strings.ToLower(valueStr)
			if !validKlineIntervals[lower] && valueStr != "1M" {
				return nil
			}
		}
		viper.Set("settings."+r.key, valueStr)
	case "int":
		n, err := strconv.Atoi(valueStr)
		if err != nil || n <= 0 {
			return nil
		}
		switch r.key {
		case "kline_limit":
			if n > 1000 {
				n = 1000
			}
		case "x_axis_steps", "y_axis_steps":
			if n < 1 {
				n = 1
			}
			if n > 20 {
				n = 20
			}
		case "kline_refresh_interval_sec":
			if n < 5 {
				n = 5
			}
			if n > 3600 {
				n = 3600
			}
		case "redraw_interval_sec":
			if n < 1 {
				n = 1
			}
			if n > 60 {
				n = 60
			}
		case "stale_threshold_sec":
			if n < 5 {
				n = 5
			}
			if n > 600 {
				n = 600
			}
		case "reconnect_delay_sec":
			if n < 1 {
				n = 1
			}
			if n > 120 {
				n = 120
			}
		case "max_symbols":
			if n > 4 {
				n = 4
			}
			if n < 1 {
				n = 1
			}
		}
		viper.Set("settings."+r.key, n)
	}
	path, err := config.DefaultUserConfigPath()
	if err != nil {
		return err
	}
	cfg, _ := config.ReadConfig(path)
	if cfg == nil {
		cfg = make(map[string]interface{})
	}
	cfg["settings"] = buildSettingsMap()
	return config.WriteConfig(path, cfg)
}

func getKlineInterval() string {
	s := viper.GetString("settings.kline_interval")
	if s == "" {
		return "1m"
	}
	return s
}

func getKlineIntervalForSymbol(sym string) string {
	s := viper.GetString("symbol_intervals." + strings.ToLower(sym))
	if s != "" {
		return s
	}
	return getKlineInterval()
}

func applySymbolInterval(sym string, interval string) error {
	interval = strings.TrimSpace(interval)
	lower := strings.ToLower(interval)
	if !validKlineIntervals[lower] && interval != "1M" {
		return nil
	}
	viper.Set("symbol_intervals."+strings.ToLower(sym), interval)
	path, err := config.DefaultUserConfigPath()
	if err != nil {
		return err
	}
	return config.WriteSymbolInterval(path, sym, interval)
}

func getKlineLimit() int {
	n := viper.GetInt("settings.kline_limit")
	if n <= 0 {
		return 60
	}
	if n > 1000 {
		return 1000
	}
	return n
}

func getXAxisSteps() int {
	n := viper.GetInt("settings.x_axis_steps")
	if n <= 0 {
		return 6
	}
	if n > 20 {
		return 20
	}
	return n
}

func getYAxisSteps() int {
	n := viper.GetInt("settings.y_axis_steps")
	if n <= 0 {
		return 2
	}
	if n > 20 {
		return 20
	}
	return n
}

func getKlineRefreshInterval() time.Duration {
	sec := viper.GetInt("settings.kline_refresh_interval_sec")
	if sec < 5 {
		sec = 60
	}
	if sec > 3600 {
		sec = 3600
	}
	return time.Duration(sec) * time.Second
}

func getRedrawInterval() time.Duration {
	sec := viper.GetInt("settings.redraw_interval_sec")
	if sec <= 0 {
		sec = 1
	}
	if sec > 60 {
		sec = 60
	}
	return time.Duration(sec) * time.Second
}

func getStaleThreshold() time.Duration {
	sec := viper.GetInt("settings.stale_threshold_sec")
	if sec < 5 {
		sec = 15
	}
	if sec > 600 {
		sec = 600
	}
	return time.Duration(sec) * time.Second
}

func getMaxSymbols() int {
	n := viper.GetInt("settings.max_symbols")
	if n <= 0 {
		return 4
	}
	if n > 4 {
		return 4
	}
	return n
}

func getMenuKey() string {
	s := viper.GetString("settings.menu_key")
	if s == "" {
		return "m"
	}
	return strings.ToLower(s[:1])
}

func getKlineIntervalMsForSymbol(sym string) int64 {
	return intervalToMs(getKlineIntervalForSymbol(sym))
}

func getKlineIntervalMs() int64 {
	return intervalToMs(getKlineInterval())
}

func intervalToMs(raw string) int64 {
	if raw == "1M" {
		return 30 * 24 * 60 * 60 * 1000
	}
	s := strings.ToLower(raw)
	switch s {
	case "1s":
		return 1000
	case "1m":
		return 60 * 1000
	case "3m":
		return 3 * 60 * 1000
	case "5m":
		return 5 * 60 * 1000
	case "15m":
		return 15 * 60 * 1000
	case "30m":
		return 30 * 60 * 1000
	case "1h":
		return 60 * 60 * 1000
	case "2h":
		return 2 * 60 * 60 * 1000
	case "4h":
		return 4 * 60 * 60 * 1000
	case "6h":
		return 6 * 60 * 60 * 1000
	case "8h":
		return 8 * 60 * 60 * 1000
	case "12h":
		return 12 * 60 * 60 * 1000
	case "1d":
		return 24 * 60 * 60 * 1000
	case "3d":
		return 3 * 24 * 60 * 60 * 1000
	case "1w":
		return 7 * 24 * 60 * 60 * 1000
	default:
		return 60 * 1000
	}
}
