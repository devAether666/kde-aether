package tokens

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// LoadConfig loads user.json overrides and optional preset, merging them on top of base.
// Priority (highest to lowest): setOverrides > user.json > preset > base
func LoadConfig(configDir, preset string, setOverrides map[string]string) (TokenMap, error) {
	merged := make(TokenMap)

	// 0. Load defaults.json as base (lowest priority — provides all configurable token defaults)
	defaultsPath := filepath.Join(configDir, "defaults.json")
	if _, err := os.Stat(defaultsPath); err == nil {
		if err := loadFile(defaultsPath, merged); err != nil {
			return nil, fmt.Errorf("defaults.json: %w", err)
		}
	}

	// 1. Load preset on top of defaults
	if preset != "" {
		presetPath := filepath.Join(configDir, "presets", preset+".json")
		if err := loadFile(presetPath, merged); err != nil {
			return nil, fmt.Errorf("preset %q: %w", preset, err)
		}
	}

	// 2. Merge user.json on top of preset (user always wins over preset)
	userPath := filepath.Join(configDir, "user.json")
	if _, err := os.Stat(userPath); err == nil {
		if err := loadFile(userPath, merged); err != nil {
			return nil, fmt.Errorf("user.json: %w", err)
		}
	}

	// 3. Apply --set overrides (highest priority)
	for k, v := range setOverrides {
		merged[k] = v
	}

	return merged, nil
}

// MergeOverrides applies override maps on top of base, last map wins.
// The base map is not modified; a new map is returned.
func MergeOverrides(base TokenMap, overrides ...TokenMap) TokenMap {
	result := make(TokenMap, len(base))
	for k, v := range base {
		result[k] = v
	}
	for _, ov := range overrides {
		for k, v := range ov {
			if len(k) > 0 && k[0] == '_' {
				continue
			}
			result[k] = v
		}
	}
	return result
}

// ParseSetFlag parses "key=value,key2=value2" into a map.
func ParseSetFlag(s string) (map[string]string, error) {
	m := make(map[string]string)
	if s == "" {
		return m, nil
	}
	for _, pair := range strings.Split(s, ",") {
		pair = strings.TrimSpace(pair)
		idx := strings.IndexByte(pair, '=')
		if idx < 1 {
			return nil, fmt.Errorf("invalid --set value %q: expected key=value", pair)
		}
		k := strings.TrimSpace(pair[:idx])
		v := strings.TrimSpace(pair[idx+1:])
		m[k] = v
	}
	return m, nil
}

// ListConfigurableTokens reads defaults.json and returns all configurable keys.
func ListConfigurableTokens(configDir string) (TokenMap, error) {
	defaults := make(TokenMap)
	if err := loadFile(filepath.Join(configDir, "defaults.json"), defaults); err != nil {
		return nil, err
	}
	return defaults, nil
}

// WriteUserJSON writes the current overrides to user.json as pretty JSON.
func WriteUserJSON(configDir string, overrides map[string]string) error {
	data, err := json.MarshalIndent(overrides, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(configDir, "user.json"), data, 0644)
}
