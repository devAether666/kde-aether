package tokens_test

import (
	"os"
	"path/filepath"
	"testing"

	"aether.dev/kde/internal/tokens"
)

func TestMergeOverrides(t *testing.T) {
	base := tokens.TokenMap{
		"radius.window": "12",
		"blur.panel":    "32",
		"accent.default": "#0A84FF",
	}
	ov := tokens.TokenMap{
		"radius.window": "8",
		"blur.panel":    "0",
	}
	result := tokens.MergeOverrides(base, ov)

	if got := result["radius.window"]; got != "8" {
		t.Errorf("radius.window = %q, want 8", got)
	}
	if got := result["blur.panel"]; got != "0" {
		t.Errorf("blur.panel = %q, want 0", got)
	}
	if got := result["accent.default"]; got != "#0A84FF" {
		t.Errorf("accent.default = %q, want #0A84FF (base value preserved)", got)
	}
}

func TestMergeOverridesDoesNotMutateBase(t *testing.T) {
	base := tokens.TokenMap{"radius.window": "12"}
	_ = tokens.MergeOverrides(base, tokens.TokenMap{"radius.window": "8"})
	if base["radius.window"] != "12" {
		t.Error("MergeOverrides must not mutate the base map")
	}
}

func TestMergeOverridesSkipsComments(t *testing.T) {
	base := tokens.TokenMap{"radius.window": "12"}
	ov := tokens.TokenMap{"_comment": "should be skipped", "radius.window": "8"}
	result := tokens.MergeOverrides(base, ov)
	if _, ok := result["_comment"]; ok {
		t.Error("_comment key should be skipped in overrides")
	}
}

func TestLoadConfigPreset(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "presets"), 0755)
	writeJSON(t, filepath.Join(dir, "presets", "minimal.json"), map[string]any{
		"radius.window": "8",
		"blur.panel":    "0",
	})

	m, err := tokens.LoadConfig(dir, "minimal", nil)
	if err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
	if got := m["radius.window"]; got != "8" {
		t.Errorf("radius.window = %q, want 8", got)
	}
}

func TestLoadConfigUserOverridesPreset(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "presets"), 0755)
	writeJSON(t, filepath.Join(dir, "presets", "standard.json"), map[string]any{
		"radius.window": "12",
	})
	writeJSON(t, filepath.Join(dir, "user.json"), map[string]any{
		"radius.window": "16",
	})

	m, err := tokens.LoadConfig(dir, "standard", nil)
	if err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
	if got := m["radius.window"]; got != "16" {
		t.Errorf("user.json should override preset: radius.window = %q, want 16", got)
	}
}

func TestParseSetFlag(t *testing.T) {
	m, err := tokens.ParseSetFlag("radius.window=8,blur.panel=0")
	if err != nil {
		t.Fatalf("ParseSetFlag: %v", err)
	}
	if m["radius.window"] != "8" || m["blur.panel"] != "0" {
		t.Errorf("ParseSetFlag result = %v", m)
	}
}

func TestParseSetFlagEmpty(t *testing.T) {
	m, err := tokens.ParseSetFlag("")
	if err != nil {
		t.Fatalf("ParseSetFlag empty: %v", err)
	}
	if len(m) != 0 {
		t.Errorf("expected empty map, got %v", m)
	}
}

func TestParseSetFlagInvalid(t *testing.T) {
	_, err := tokens.ParseSetFlag("noequals")
	if err == nil {
		t.Error("expected error for invalid --set value")
	}
}
