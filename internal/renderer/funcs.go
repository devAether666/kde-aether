package renderer

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"text/template"

	"aether.dev/kde/internal/tokens"
)

// MakeFuncs returns the template.FuncMap used in all Aether templates.
// Exported so tests can access individual functions by name.
func MakeFuncs(t tokens.TokenMap) template.FuncMap {
	return template.FuncMap{
		// token returns the resolved value for a token key, or "" if not found.
		"token": func(key string) string {
			return t[key]
		},
		// hexToRGB converts "#RRGGBB" → "R,G,B" (KDE .colors format).
		// Returns "0,0,0" for non-hex inputs (e.g. rgba() values).
		"hexToRGB": hexToRGB,
		// stripHash removes the leading "#" from a hex color string.
		"stripHash": func(s string) string {
			return strings.TrimPrefix(s, "#")
		},
		// atoi converts a string to int (used in SVG math expressions).
		"atoi": func(s string) int {
			n, _ := strconv.Atoi(s)
			return n
		},
		// sub subtracts b from a (used in SVG coordinate calculations).
		"sub": func(a, b int) int { return a - b },
		// mul multiplies a and b (used in SVG coordinate calculations).
		"mul": func(a, b int) int { return a * b },
		// hexToRGBA combines a hex color and alpha string into "rgba(R,G,B,alpha)".
		// Enables token-driven rgba in SVG/CSS: {{ hexToRGBA (token "background.base") (token "panel.opacity") }}
		"hexToRGBA": func(hex, alpha string) string {
			return "rgba(" + hexToRGB(hex) + "," + alpha + ")"
		},
		// hexToQtARGB converts "#RRGGBB" and alpha (0-1) to "#AARRGGBB" for QML color properties.
		// QML uses ARGB hex order: {{ hexToQtARGB (token "background.base") "0.82" }} → "#D11C1C1E"
		"hexToQtARGB": func(hex, alpha string) string {
			hex = strings.TrimPrefix(hex, "#")
			if len(hex) != 6 {
				return "#00000000"
			}
			a, err := strconv.ParseFloat(alpha, 64)
			if err != nil {
				return "#00000000"
			}
			aa := int(math.Round(a * 255))
			return fmt.Sprintf("#%02X%s", aa, strings.ToUpper(hex))
		},
		// qtRgb returns a Qt.rgba(r,g,b,a) expression from a hex color and alpha string.
		// Channels are expressed as 0-1 float fractions for QML: {{ qtRgb (token "background.base") "0.55" }}
		"qtRgb": func(hex, alpha string) string {
			hex = strings.TrimPrefix(hex, "#")
			if len(hex) != 6 {
				return "Qt.rgba(0,0,0,0)"
			}
			r, _ := strconv.ParseInt(hex[0:2], 16, 64)
			g, _ := strconv.ParseInt(hex[2:4], 16, 64)
			b, _ := strconv.ParseInt(hex[4:6], 16, 64)
			return fmt.Sprintf("Qt.rgba(%.3f,%.3f,%.3f,%s)",
				float64(r)/255, float64(g)/255, float64(b)/255, alpha)
		},
		// intPct converts an opacity float string ("0.88") to an integer percent string ("88").
		// Used where config fields expect 0–100 integers (Klassy BackgroundOpacity, Latte backgroundOpacity).
		"intPct": func(s string) (string, error) {
			f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
			if err != nil {
				return "", fmt.Errorf("intPct: %w", err)
			}
			return strconv.Itoa(int(math.Round(f * 100))), nil
		},
		// reduceOpacity converts an opacity float ("0.75") to a Kvantum reduce_*_opacity value ("25").
		// Kvantum stores opacity reduction as percent removed: 100 - (opacity*100).
		"reduceOpacity": func(s string) (string, error) {
			f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
			if err != nil {
				return "", fmt.Errorf("reduceOpacity: %w", err)
			}
			return strconv.Itoa(int(math.Round((1 - f) * 100))), nil
		},
	}
}

// hexToRGB converts "#RRGGBB" to "R,G,B".
func hexToRGB(hex string) string {
	hex = strings.TrimPrefix(hex, "#")
	if len(hex) != 6 {
		return "0,0,0"
	}
	r, err1 := strconv.ParseInt(hex[0:2], 16, 64)
	g, err2 := strconv.ParseInt(hex[2:4], 16, 64)
	b, err3 := strconv.ParseInt(hex[4:6], 16, 64)
	if err1 != nil || err2 != nil || err3 != nil {
		return "0,0,0"
	}
	return fmt.Sprintf("%d,%d,%d", r, g, b)
}
