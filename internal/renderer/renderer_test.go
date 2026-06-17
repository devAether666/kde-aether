package renderer_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"aether.dev/kde/internal/renderer"
	"aether.dev/kde/internal/tokens"
)

func TestRenderFile(t *testing.T) {
	dir := t.TempDir()
	tmplPath := filepath.Join(dir, "test.tmpl")
	outPath := filepath.Join(dir, "out", "test.txt")

	os.WriteFile(tmplPath, []byte(`Name={{token "scheme.name"}}
BG={{hexToRGB (token "background.base")}}
`), 0644)

	m := tokens.TokenMap{
		"scheme.name":     "Aether-Dark",
		"background.base": "#1C1C1E",
	}

	r := renderer.New(m)
	if err := r.RenderFile(tmplPath, outPath); err != nil {
		t.Fatalf("RenderFile: %v", err)
	}

	data, _ := os.ReadFile(outPath)
	got := string(data)
	if !strings.Contains(got, "Name=Aether-Dark") {
		t.Errorf("output missing Name=Aether-Dark:\n%s", got)
	}
	if !strings.Contains(got, "BG=28,28,30") {
		t.Errorf("output missing BG=28,28,30:\n%s", got)
	}
}

func TestRenderString(t *testing.T) {
	m := tokens.TokenMap{"accent.default": "#0A84FF"}
	r := renderer.New(m)
	got, err := r.RenderString(`accent={{token "accent.default"}}`)
	if err != nil {
		t.Fatalf("RenderString: %v", err)
	}
	if got != "accent=#0A84FF" {
		t.Errorf("RenderString = %q, want accent=#0A84FF", got)
	}
}

func TestRenderCreatesParentDirs(t *testing.T) {
	dir := t.TempDir()
	tmplPath := filepath.Join(dir, "t.tmpl")
	outPath := filepath.Join(dir, "a", "b", "c", "out.txt")
	os.WriteFile(tmplPath, []byte("hello"), 0644)

	r := renderer.New(tokens.TokenMap{})
	if err := r.RenderFile(tmplPath, outPath); err != nil {
		t.Fatalf("RenderFile: %v", err)
	}
	if _, err := os.Stat(outPath); err != nil {
		t.Errorf("output file not created: %v", err)
	}
}
