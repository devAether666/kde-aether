package renderer_test

import (
	"testing"

	"aether.dev/kde/internal/renderer"
	"aether.dev/kde/internal/tokens"
)

func TestHexToRGB(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{"#1C1C1E", "28,28,30"},
		{"#0A84FF", "10,132,255"},
		{"#F5F5F7", "245,245,247"},
		{"#FF5F57", "255,95,87"},
		{"#98989D", "152,152,157"},
	}
	funcs := renderer.MakeFuncs(tokens.TokenMap{})
	hexToRGB := funcs["hexToRGB"].(func(string) string)
	for _, c := range cases {
		if got := hexToRGB(c.input); got != c.want {
			t.Errorf("hexToRGB(%q) = %q, want %q", c.input, got, c.want)
		}
	}
}

func TestHexToRGBInvalidFallback(t *testing.T) {
	funcs := renderer.MakeFuncs(tokens.TokenMap{})
	hexToRGB := funcs["hexToRGB"].(func(string) string)
	if got := hexToRGB("rgba(10,132,255,0.20)"); got != "0,0,0" {
		t.Errorf("hexToRGB(rgba...) = %q, want 0,0,0 fallback", got)
	}
}

func TestTokenFunc(t *testing.T) {
	m := tokens.TokenMap{"background.base": "#1C1C1E"}
	funcs := renderer.MakeFuncs(m)
	token := funcs["token"].(func(string) string)
	if got := token("background.base"); got != "#1C1C1E" {
		t.Errorf("token(background.base) = %q, want #1C1C1E", got)
	}
	if got := token("missing"); got != "" {
		t.Errorf("token(missing) = %q, want empty string", got)
	}
}

func TestStripHash(t *testing.T) {
	funcs := renderer.MakeFuncs(tokens.TokenMap{})
	stripHash := funcs["stripHash"].(func(string) string)
	if got := stripHash("#0A84FF"); got != "0A84FF" {
		t.Errorf("stripHash(#0A84FF) = %q, want 0A84FF", got)
	}
	if got := stripHash("0A84FF"); got != "0A84FF" {
		t.Errorf("stripHash(no hash) = %q, want 0A84FF", got)
	}
}

func TestIntPct(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{"0.88", "88"},
		{"0.72", "72"},
		{"0.75", "75"},
		{"1.0", "100"},
		{"0.0", "0"},
		{"0.999", "100"},
	}
	funcs := renderer.MakeFuncs(tokens.TokenMap{})
	intPct := funcs["intPct"].(func(string) (string, error))
	for _, c := range cases {
		got, err := intPct(c.input)
		if err != nil {
			t.Errorf("intPct(%q) error: %v", c.input, err)
			continue
		}
		if got != c.want {
			t.Errorf("intPct(%q) = %q, want %q", c.input, got, c.want)
		}
	}
}

func TestIntPctInvalid(t *testing.T) {
	funcs := renderer.MakeFuncs(tokens.TokenMap{})
	intPct := funcs["intPct"].(func(string) (string, error))
	if _, err := intPct("not-a-number"); err == nil {
		t.Error("intPct(not-a-number) expected error, got nil")
	}
}

func TestReduceOpacity(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{"0.75", "25"},
		{"0.88", "12"},
		{"1.0", "0"},
		{"0.0", "100"},
	}
	funcs := renderer.MakeFuncs(tokens.TokenMap{})
	reduceOpacity := funcs["reduceOpacity"].(func(string) (string, error))
	for _, c := range cases {
		got, err := reduceOpacity(c.input)
		if err != nil {
			t.Errorf("reduceOpacity(%q) error: %v", c.input, err)
			continue
		}
		if got != c.want {
			t.Errorf("reduceOpacity(%q) = %q, want %q", c.input, got, c.want)
		}
	}
}
