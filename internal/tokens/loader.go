package tokens

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// TokenMap is a flat map of dot-notation keys to string values.
type TokenMap map[string]string

// Load merges primitive (color, scale, blur) + semantic variant + accent into a flat TokenMap.
// References like {gray.900} are NOT resolved here; call Resolve() after Load().
func Load(tokensDir, variant, accent string) (TokenMap, error) {
	m := make(TokenMap)

	primitiveDir := filepath.Join(tokensDir, "primitive")
	for _, name := range []string{"color", "scale", "blur"} {
		if err := loadFile(filepath.Join(primitiveDir, name+".json"), m); err != nil {
			return nil, fmt.Errorf("primitive/%s.json: %w", name, err)
		}
	}

	semanticPath := filepath.Join(tokensDir, "semantic", variant+".json")
	if err := loadFile(semanticPath, m); err != nil {
		return nil, fmt.Errorf("semantic/%s.json: %w", variant, err)
	}

	accentPath := filepath.Join(tokensDir, "accent", accent+".json")
	if err := loadFile(accentPath, m); err != nil {
		return nil, fmt.Errorf("accent/%s.json: %w", accent, err)
	}

	return m, nil
}

func loadFile(path string, m TokenMap) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("parse %s: %w", path, err)
	}
	flatten("", raw, m)
	return nil
}

// flatten recursively flattens a nested map into dot-notation keys.
// Keys starting with "_" are skipped (used for JSON comments).
func flatten(prefix string, v any, m TokenMap) {
	switch val := v.(type) {
	case map[string]any:
		for k, child := range val {
			if len(k) > 0 && k[0] == '_' {
				continue
			}
			key := k
			if prefix != "" {
				key = prefix + "." + k
			}
			flatten(key, child, m)
		}
	case string:
		m[prefix] = val
	}
}

// Get returns the value for key, or empty string if not found.
func (m TokenMap) Get(key string) string {
	return m[key]
}
