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

	"gopto/config"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	tslc "github.com/NimbleMarkets/ntcharts/v2/linechart/timeserieslinechart"
	"github.com/adshao/go-binance/v2"
)

var menuTitleStyle = lipgloss.NewStyle().
	Bold(true).
	Foreground(lipgloss.Color("62")).
	MarginBottom(1)

var menuItemStyle = lipgloss.NewStyle().PaddingLeft(2)
var menuItemSelectedStyle = lipgloss.NewStyle().
	PaddingLeft(2).
	Foreground(lipgloss.Color("62")).
	Bold(true)

func (m model) handleMenuKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	cmd := tea.Batch(waitForPrice, waitForError)
	switch m.MenuScreen {
	case "menu":
		menuOpts := 5
		switch key {
		case "up", "k":
			m.MenuSel = (m.MenuSel - 1 + menuOpts) % menuOpts
			return m, cmd
		case "down", "j":
			m.MenuSel = (m.MenuSel + 1) % menuOpts
			return m, cmd
		case "enter", " ":
			if m.MenuSel == 0 {
				m.MenuScreen = "add"
				m.AddInput = ""
				return m, cmd
			}
			if m.MenuSel == 1 {
				m.MenuScreen = "delete"
				m.DeleteSel = 0
				if len(m.symbols) > 0 && m.DeleteSel >= len(m.symbols) {
					m.DeleteSel = len(m.symbols) - 1
				}
				return m, cmd
			}
			if m.MenuSel == 2 {
				m.MenuScreen = "settings"
				m.SettingsSel = 0
				m.SettingsEditing = -1
				return m, cmd
			}
			if m.MenuSel == 3 {
				m.MenuScreen = "configpath"
				return m, cmd
			}
			_ = resetSettingsToDefaults()
			m.MenuScreen = ""
			if m.charts != nil {
				m.charts = make(map[string]*tslc.Model)
			}
			return m, tea.Batch(append([]tea.Cmd{waitForPrice, waitForError}, m.refreshKlinesCmds()...)...)
		case "esc":
			m.MenuScreen = ""
			return m, cmd
		}
	case "add":
		switch key {
		case "enter":
			sym := strings.ToLower(strings.TrimSpace(m.AddInput))
			if sym != "" && len(m.symbols) < getMaxSymbols() {
				m.symbols = append(m.symbols, sym)
				m.MenuScreen = ""
				if m.charts == nil {
					m.charts = make(map[string]*tslc.Model)
				}
				if m.klines == nil {
					m.klines = make(map[string][]*binance.Kline)
				}
				m.ensureCharts()
				_ = m.saveSymbolsConfig()
				return m, tea.Batch(fetchKlinesCmd(sym), waitForPrice, waitForError)
			}
			return m, cmd
		case "esc":
			m.MenuScreen = "menu"
			return m, cmd
		case "backspace":
			if len(m.AddInput) > 0 {
				m.AddInput = m.AddInput[:len(m.AddInput)-1]
			}
			return m, cmd
		default:
			if len(key) == 1 && (key >= "a" && key <= "z" || key >= "A" && key <= "Z" || key >= "0" && key <= "9") {
				m.AddInput += strings.ToLower(key)
			}
			return m, cmd
		}
	case "settings":
		numSettings := len(settingRows)
		if m.SettingsEditing >= 0 {
			switch key {
			case "enter":
				_ = applySettingValue(m.SettingsEditing, m.SettingsEditBuf)
				chartRelated := m.SettingsEditing >= 0 && m.SettingsEditing <= 3
				m.SettingsEditing = -1
				m.SettingsEditBuf = ""
				if chartRelated && m.charts != nil {
					m.charts = make(map[string]*tslc.Model)
				}
				return m, tea.Batch(append([]tea.Cmd{waitForPrice, waitForError}, m.refreshKlinesCmds()...)...)
			case "esc":
				m.SettingsEditing = -1
				m.SettingsEditBuf = ""
				return m, cmd
			case "backspace":
				if len(m.SettingsEditBuf) > 0 {
					m.SettingsEditBuf = m.SettingsEditBuf[:len(m.SettingsEditBuf)-1]
				}
				return m, cmd
			default:
				if len(key) == 1 {
					m.SettingsEditBuf += key
				}
				return m, cmd
			}
		}
		switch key {
		case "up", "k":
			m.SettingsSel = (m.SettingsSel - 1 + numSettings) % numSettings
			return m, cmd
		case "down", "j":
			m.SettingsSel = (m.SettingsSel + 1) % numSettings
			return m, cmd
		case "enter", " ":
			m.SettingsEditing = m.SettingsSel
			m.SettingsEditBuf = getSettingValueString(m.SettingsSel)
			return m, cmd
		case "esc":
			m.MenuScreen = "menu"
			return m, cmd
		}
	case "configpath":
		if key == "esc" {
			m.MenuScreen = "menu"
		}
		return m, cmd
	case "delete":
		n := len(m.symbols)
		if n == 0 {
			m.MenuScreen = "menu"
			return m, cmd
		}
		switch key {
		case "up", "k":
			m.DeleteSel = (m.DeleteSel - 1 + n) % n
			return m, cmd
		case "down", "j":
			m.DeleteSel = (m.DeleteSel + 1) % n
			return m, cmd
		case "enter", " ":
			sym := m.symbols[m.DeleteSel]
			m.symbols = append(m.symbols[:m.DeleteSel], m.symbols[m.DeleteSel+1:]...)
			if m.charts != nil {
				delete(m.charts, sym)
			}
			if m.klines != nil {
				delete(m.klines, sym)
			}
			if m.prices != nil {
				delete(m.prices, sym)
			}
			m.MenuScreen = ""
			m.ensureCharts()
			_ = m.saveSymbolsConfig()
			return m, cmd
		case "esc":
			m.MenuScreen = "menu"
			return m, cmd
		}
	}
	return m, cmd
}

func (m model) saveSymbolsConfig() error {
	path, err := config.DefaultUserConfigPath()
	if err != nil {
		return err
	}
	return config.WriteSymbols(path, m.symbols, getMaxSymbols())
}

func (m model) menuView(contentW, contentH int) string {
	var inner string
	switch m.MenuScreen {
	case "menu":
		inner = menuTitleStyle.Render("Menu")
		opts := []string{"Add crypto", "Delete crypto", "Settings", "Config path", "Reset to defaults"}
		for i, opt := range opts {
			if i == m.MenuSel {
				inner += "\n" + menuItemSelectedStyle.Render("> "+opt)
			} else {
				inner += "\n" + menuItemStyle.Render("  "+opt)
			}
		}
		inner += "\n\n" + metaStyle.Render("↑/k ↓/j select · Enter confirm · Esc back")
	case "add":
		inner = menuTitleStyle.Render("Add crypto")
		if len(m.symbols) >= getMaxSymbols() {
			inner += "\n" + metaStyle.Render("(max " + strconv.Itoa(getMaxSymbols()) + " symbols)")
		}
		inner += "\n" + menuItemStyle.Render("Symbol (e.g. btcusdt): "+m.AddInput+"_")
		inner += "\n\n" + metaStyle.Render("Enter add · Esc back")
	case "delete":
		inner = menuTitleStyle.Render("Delete crypto")
		if len(m.symbols) == 0 {
			inner += "\n" + menuItemStyle.Render("(no symbols)")
		} else {
			for i, sym := range m.symbols {
				s := strings.ToUpper(sym)
				if i == m.DeleteSel {
					inner += "\n" + menuItemSelectedStyle.Render("> "+s)
				} else {
					inner += "\n" + menuItemStyle.Render("  "+s)
				}
			}
		}
		inner += "\n\n" + metaStyle.Render("↑/k ↓/j select · Enter delete · Esc back")
	case "configpath":
		inner = menuTitleStyle.Render("Config path")
		path, err := config.DefaultUserConfigPath()
		if err != nil {
			inner += "\n" + menuItemStyle.Render(err.Error())
		} else {
			inner += "\n" + menuItemStyle.Render(path)
		}
		inner += "\n\n" + metaStyle.Render("Esc back")
	case "settings":
		inner = menuTitleStyle.Render("Settings")
		for i := range settingRows {
			r := &settingRows[i]
			label := r.label
			if r.example != "" {
				label += " (e.g. " + r.example + ")"
			}
			label += ": "
			var val string
			if m.SettingsEditing == i {
				val = m.SettingsEditBuf + "_"
			} else {
				val = getSettingValueString(i)
			}
			line := label + val
			if i == m.SettingsSel {
				inner += "\n" + menuItemSelectedStyle.Render("> "+line)
			} else {
				inner += "\n" + menuItemStyle.Render("  "+line)
			}
		}
		if m.SettingsEditing >= 0 {
			inner += "\n\n" + metaStyle.Render("Enter save · Esc cancel")
		} else {
			inner += "\n\n" + metaStyle.Render("↑/k ↓/j select · Enter edit · Esc back")
		}
	default:
		return ""
	}
	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("62")).
		Padding(1, 2).
		Width(64).
		Render(inner)
	return lipgloss.Place(contentW, contentH, lipgloss.Center, lipgloss.Center, box)
}
