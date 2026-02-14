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

//go:embed defaults.yaml
var DefaultsYAML []byte

func GetConfigPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".config", "gopto", "config.yaml")
}

func ReadConfig(configPath string) (map[string]interface{}, error) {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return make(map[string]interface{}), nil
	}
	var config map[string]interface{}
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, err
	}
	if config == nil {
		config = make(map[string]interface{})
	}
	return config, nil
}

func MergeDefaultsIntoUserConfig(defaultsPath, userPath string) error {
	defaultsData, err := os.ReadFile(defaultsPath)
	if err != nil {
		return err
	}
	return MergeDefaultsIntoUserConfigFromBytes(defaultsData, userPath)
}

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

func getAtPath(m map[string]interface{}, path []string) interface{} {
	if len(path) == 0 {
		return nil
	}
	seg := path[0]
	v, ok := m[seg]
	if !ok {
		return nil
	}
	if len(path) == 1 {
		return v
	}
	next, ok := v.(map[string]interface{})
	if !ok {
		return nil
	}
	return getAtPath(next, path[1:])
}

func setAtPath(m map[string]interface{}, path []string, value interface{}) {
	if len(path) == 0 {
		return
	}
	if len(path) == 1 {
		m[path[0]] = value
		return
	}
	seg := path[0]
	next, ok := m[seg].(map[string]interface{})
	if !ok || next == nil {
		next = make(map[string]interface{})
		m[seg] = next
	}
	setAtPath(next, path[1:], value)
}

func EditValueInConfig(configPath, key string, value interface{}) error {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return err
	}
	var config map[string]interface{}
	if err := yaml.Unmarshal(data, &config); err != nil {
		return err
	}
	setAtPath(config, strings.Split(key, "."), value)
	out, err := yaml.Marshal(config)
	if err != nil {
		return err
	}
	return os.WriteFile(configPath, out, 0o600)
}

func CheckKeyInConfig(configPath, key string) bool {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return false
	}
	var config map[string]interface{}
	if err := yaml.Unmarshal(data, &config); err != nil {
		return false
	}
	return getAtPath(config, strings.Split(key, ".")) != nil
}

func GetConfigValue(configPath, key string) interface{} {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil
	}
	var config map[string]interface{}
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil
	}
	return getAtPath(config, strings.Split(key, "."))
}
