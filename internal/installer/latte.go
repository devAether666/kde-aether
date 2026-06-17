package installer

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"aether.dev/kde/internal/renderer"
	"aether.dev/kde/internal/tokens"
)

// BuildLatteLayout renders the Latte layout template into dist/latte/Aether.latte.
func BuildLatteLayout(r *renderer.Renderer, distDir string) error {
	tmplPath := filepath.Join("plugins", "dock", "latte", "Aether.latte.tmpl")
	if _, err := os.Stat(tmplPath); os.IsNotExist(err) {
		return fmt.Errorf("latte template not found: %s", tmplPath)
	}
	outDir := filepath.Join(distDir, "latte")
	if err := os.MkdirAll(outDir, 0755); err != nil {
		return err
	}
	return r.RenderFile(tmplPath, filepath.Join(outDir, "Aether.latte"))
}

// InstallLatte copies the rendered layout and imports it into Latte Dock.
func InstallLatte(distDir string) error {
	home, _ := os.UserHomeDir()
	src := filepath.Join(distDir, "latte", "Aether.latte")

	// Render the template first (needs resolved tokens)
	raw, err := tokens.Load("tokens", "dark", "blue")
	if err != nil {
		return fmt.Errorf("load tokens: %w", err)
	}
	cfg, _ := tokens.LoadConfig("config", "", nil)
	resolved, _ := tokens.Resolve(tokens.MergeOverrides(raw, cfg))
	r := renderer.New(resolved)
	if err := BuildLatteLayout(r, distDir); err != nil {
		return fmt.Errorf("render latte layout: %w", err)
	}

	// Copy to ~/.config/latte/
	latteCfgDir := filepath.Join(home, ".config", "latte")
	if err := os.MkdirAll(latteCfgDir, 0755); err != nil {
		return err
	}
	dst := filepath.Join(latteCfgDir, "Aether.latte")
	if err := copyFile(src, dst); err != nil {
		return fmt.Errorf("copy latte layout: %w", err)
	}
	fmt.Printf("  latte layout → %s\n", dst)

	// Import layout (latte-dock stays running, don't Wait)
	cmd := exec.Command("latte-dock", "--import-layout", dst, "--replace")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		printLatteFallback(dst)
		return nil
	}
	// Give Latte a moment to start before printing the next message
	time.Sleep(800 * time.Millisecond)
	fmt.Println("  latte-dock launched with Aether layout")
	fmt.Println("  → If a Plasma bottom panel remains: right-click it → Remove Panel")
	return nil
}

func printLatteFallback(layoutPath string) {
	fmt.Fprintln(os.Stderr, "  warning: latte-dock --import-layout failed.")
	fmt.Println("  Fallback — configure Latte manually:")
	fmt.Printf("    1. Run: latte-dock\n")
	fmt.Printf("    2. Right-click dock → Layouts → Import from file: %s\n", layoutPath)
	fmt.Printf("    3. Set icon size to %s, zoom 1.2x in dock settings\n", "52")
	fmt.Println("    4. Right-click any old Plasma bottom panel → Remove Panel")
}

// latteTokenImport ensures tokens and renderer packages are imported.
var _ = strings.ToLower
