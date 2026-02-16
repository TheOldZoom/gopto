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
package config

import (
	_ "embed"
	"os"
	"path/filepath"
	"strings"

	"go.yaml.in/yaml/v3"
)

func DefaultUserConfigPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "gopto", "config.yaml"), nil
}

func ReadConfig(path string) (map[string]interface{}, error) {
	cfg := make(map[string]interface{})
	data, err := os.ReadFile(path)
	if err != nil {
		return cfg, err
	}
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

func WriteConfig(path string, cfg map[string]interface{}) error {
	out, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}
	_ = os.MkdirAll(filepath.Dir(path), 0o755)
	return os.WriteFile(path, out, 0o600)
}

func WriteSymbolInterval(path string, symbol string, interval string) error {
	cfg := make(map[string]interface{})
	if data, err := os.ReadFile(path); err == nil {
		if err := yaml.Unmarshal(data, &cfg); err != nil {
			return err
		}
	}
	var si map[string]interface{}
	if v := cfg["symbol_intervals"]; v != nil {
		si, _ = v.(map[string]interface{})
	}
	if si == nil {
		si = make(map[string]interface{})
	}
	si[strings.ToLower(symbol)] = interval
	cfg["symbol_intervals"] = si
	return WriteConfig(path, cfg)
}

func WriteSymbols(path string, symbols []string, maxSymbols int) error {
	if maxSymbols <= 0 {
		maxSymbols = 4
	}
	if len(symbols) > maxSymbols {
		symbols = symbols[:maxSymbols]
	}
	cfg := make(map[string]interface{})
	if data, err := os.ReadFile(path); err == nil {
		if err := yaml.Unmarshal(data, &cfg); err != nil {
			return err
		}
	}
	binance, _ := cfg["binance"].(map[string]interface{})
	if binance == nil {
		binance = make(map[string]interface{})
		cfg["binance"] = binance
	}
	upper := make([]string, len(symbols))
	for i, s := range symbols {
		upper[i] = strings.ToUpper(s)
	}
	binance["symbols"] = strings.Join(upper, ",")
	out, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}
	_ = os.MkdirAll(filepath.Dir(path), 0o755)
	return os.WriteFile(path, out, 0o600)
}

//go:embed defaults.yaml
var DefaultsYAML []byte

func MergeDefaultsIntoUserConfigFromBytes(defaultsData []byte, userPath string) error {
	var defaultsMap map[string]interface{}
	if err := yaml.Unmarshal(defaultsData, &defaultsMap); err != nil {
		return err
	}
	userMap := make(map[string]interface{})
	if data, err := os.ReadFile(userPath); err == nil {
		if err := yaml.Unmarshal(data, &userMap); err != nil {
			return err
		}
	}
	DeepMergeDefaultsInto(userMap, defaultsMap)
	out, err := yaml.Marshal(userMap)
	if err != nil {
		return err
	}
	return os.WriteFile(userPath, out, 0o600)
}

func DeepMergeDefaultsInto(dst, src map[string]interface{}) {
	for k, v := range src {
		if existing, ok := dst[k]; !ok {
			dst[k] = DeepCopyValue(v)
		} else if dstMap, ok := existing.(map[string]interface{}); ok {
			if srcMap, ok := v.(map[string]interface{}); ok {
				DeepMergeDefaultsInto(dstMap, srcMap)
			}
		}
	}
}

func DeepCopyValue(v interface{}) interface{} {
	if m, ok := v.(map[string]interface{}); ok {
		copy := make(map[string]interface{}, len(m))
		for k, val := range m {
			copy[k] = DeepCopyValue(val)
		}
		return copy
	}
	if s, ok := v.([]interface{}); ok {
		copy := make([]interface{}, len(s))
		for i, val := range s {
			copy[i] = DeepCopyValue(val)
		}
		return copy
	}
	return v
}
