package tokens_test

import (
	"testing"

	"aether.dev/kde/internal/tokens"
)

func TestResolveSimple(t *testing.T) {
	m := tokens.TokenMap{
		"gray.900":        "#1C1C1E",
		"background.base": "{gray.900}",
	}
	resolved, err := tokens.Resolve(m)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if got := resolved["background.base"]; got != "#1C1C1E" {
		t.Errorf("background.base = %q, want #1C1C1E", got)
	}
	if got := resolved["gray.900"]; got != "#1C1C1E" {
		t.Errorf("gray.900 = %q, want #1C1C1E", got)
	}
}

func TestResolveChained(t *testing.T) {
	m := tokens.TokenMap{
		"gray.900":  "#1C1C1E",
		"bg.base":   "{gray.900}",
		"bg.window": "{bg.base}",
	}
	resolved, err := tokens.Resolve(m)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if got := resolved["bg.window"]; got != "#1C1C1E" {
		t.Errorf("bg.window = %q, want #1C1C1E", got)
	}
}

func TestResolveUnresolved(t *testing.T) {
	m := tokens.TokenMap{
		"bg.base": "{missing.key}",
	}
	_, err := tokens.Resolve(m)
	if err == nil {
		t.Fatal("expected error for unresolved reference")
	}
}

func TestResolvePreservesRGBA(t *testing.T) {
	m := tokens.TokenMap{
		"blue.alpha20": "rgba(10,132,255,0.20)",
		"accent.muted": "{blue.alpha20}",
	}
	resolved, err := tokens.Resolve(m)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if got := resolved["accent.muted"]; got != "rgba(10,132,255,0.20)" {
		t.Errorf("accent.muted = %q, want rgba(10,132,255,0.20)", got)
	}
}

func TestResolveOriginalUnmodified(t *testing.T) {
	m := tokens.TokenMap{
		"gray.900":        "#1C1C1E",
		"background.base": "{gray.900}",
	}
	_, err := tokens.Resolve(m)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	// original map should not be mutated
	if got := m["background.base"]; got != "{gray.900}" {
		t.Errorf("original m mutated: background.base = %q, want {gray.900}", got)
	}
}
