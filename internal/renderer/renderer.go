package renderer

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"text/template"

	"aether.dev/kde/internal/tokens"
)

// Renderer renders Go text/templates using a resolved TokenMap.
type Renderer struct {
	tokens tokens.TokenMap
	funcs  template.FuncMap
}

// New creates a Renderer from a resolved TokenMap.
func New(t tokens.TokenMap) *Renderer {
	return &Renderer{
		tokens: t,
		funcs:  MakeFuncs(t),
	}
}

// RenderFile reads the template at tmplPath, renders it with the token map,
// and writes the result to outPath (creating parent directories as needed).
func (r *Renderer) RenderFile(tmplPath, outPath string) error {
	tmplData, err := os.ReadFile(tmplPath)
	if err != nil {
		return fmt.Errorf("read template %q: %w", tmplPath, err)
	}

	tmpl, err := template.New(filepath.Base(tmplPath)).
		Funcs(r.funcs).
		Parse(string(tmplData))
	if err != nil {
		return fmt.Errorf("parse template %q: %w", tmplPath, err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, r.tokens); err != nil {
		return fmt.Errorf("execute template %q: %w", tmplPath, err)
	}

	if err := os.MkdirAll(filepath.Dir(outPath), 0755); err != nil {
		return fmt.Errorf("mkdir %q: %w", filepath.Dir(outPath), err)
	}

	return os.WriteFile(outPath, buf.Bytes(), 0644)
}

// RenderString renders a template string directly, returning the result.
func (r *Renderer) RenderString(tmplStr string) (string, error) {
	tmpl, err := template.New("inline").
		Funcs(r.funcs).
		Parse(tmplStr)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, r.tokens); err != nil {
		return "", err
	}
	return buf.String(), nil
}
