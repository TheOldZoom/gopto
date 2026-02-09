package config

import (
	"os"

	"go.yaml.in/yaml/v3"
)

func MergeDefaultsIntoUserConfig(defaultsPath, userPath string) error {
	defaultsData, err := os.ReadFile(defaultsPath)
	if err != nil {
		return err
	}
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
