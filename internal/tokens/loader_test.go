package tokens_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"aether.dev/kde/internal/tokens"
)

func TestFlattenNested(t *testing.T) {
	dir := t.TempDir()
	writeJSON(t, filepath.Join(dir, "primitive", "color.json"), map[string]any{
		"gray": map[string]any{
			"900": "#1C1C1E",
			"800": "#242428",
		},
		"blue": map[string]any{
			"500": "#0A84FF",
		},
	})
	writeJSON(t, filepath.Join(dir, "semantic", "dark.json"), map[string]any{
		"background": map[string]any{
			"base": "{gray.900}",
		},
	})
	writeJSON(t, filepath.Join(dir, "accent", "blue.json"), map[string]any{
		"blue": map[string]any{"500": "#0A84FF"},
	})
	// loader needs all 3 primitive files; create empty scale/blur
	writeJSON(t, filepath.Join(dir, "primitive", "scale.json"), map[string]any{})
	writeJSON(t, filepath.Join(dir, "primitive", "blur.json"), map[string]any{})

	m, err := tokens.Load(dir, "dark", "blue")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	cases := map[string]string{
		"gray.900":        "#1C1C1E",
		"gray.800":        "#242428",
		"blue.500":        "#0A84FF",
		"background.base": "{gray.900}",
	}
	for key, want := range cases {
		if got := m[key]; got != want {
			t.Errorf("m[%q] = %q, want %q", key, got, want)
		}
	}
}

func TestLoadMissingFile(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "primitive"), 0755)
	os.MkdirAll(filepath.Join(dir, "semantic"), 0755)
	os.MkdirAll(filepath.Join(dir, "accent"), 0755)
	_, err := tokens.Load(dir, "dark", "blue")
	if err == nil {
		t.Fatal("expected error for missing files")
	}
}

func TestSkipsCommentKeys(t *testing.T) {
	dir := t.TempDir()
	writeJSON(t, filepath.Join(dir, "primitive", "color.json"), map[string]any{
		"_comment": "should be skipped",
		"gray":     map[string]any{"900": "#1C1C1E"},
	})
	writeJSON(t, filepath.Join(dir, "primitive", "scale.json"), map[string]any{})
	writeJSON(t, filepath.Join(dir, "primitive", "blur.json"), map[string]any{})
	writeJSON(t, filepath.Join(dir, "semantic", "dark.json"), map[string]any{})
	writeJSON(t, filepath.Join(dir, "accent", "blue.json"), map[string]any{})

	m, err := tokens.Load(dir, "dark", "blue")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if _, ok := m["_comment"]; ok {
		t.Error("_comment key should be skipped")
	}
	if got := m["gray.900"]; got != "#1C1C1E" {
		t.Errorf("gray.900 = %q, want #1C1C1E", got)
	}
}

func writeJSON(t *testing.T, path string, v any) {
	t.Helper()
	os.MkdirAll(filepath.Dir(path), 0755)
	data, _ := json.Marshal(v)
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatal(err)
	}
}
