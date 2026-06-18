package installer

import (
	"fmt"
	"os"
	"path/filepath"
)

// auroraeTheme is the directory/name of the Aether Aurorae window decoration.
// The decoration is dark-only (macOS traffic-lights on a dark titlebar).
const auroraeTheme = "Aether-Dark"

// auroraeKWinTheme is the value KWin stores for an Aurorae SVG theme.
const auroraeKWinTheme = "__aurorae__svg__" + auroraeTheme

// InstallAurorae copies the Aether Aurorae decoration to the user's themes dir.
func InstallAurorae(distDir string) error {
	home, _ := os.UserHomeDir()
	dst := filepath.Join(home, ".local", "share", "aurorae", "themes", auroraeTheme)
	if err := copyDir(filepath.Join(distDir, "aurorae", auroraeTheme), dst); err != nil {
		return fmt.Errorf("copy aurorae: %w", err)
	}
	fmt.Printf("  aurorae decoration → %s\n", dst)
	return nil
}

// ActivateAurorae sets the Aether Aurorae theme as the active KWin window
// decoration, with the macOS button layout (close/min/max on the left). The
// colored traffic-lights are SVG images, so they render reliably regardless of
// decoration-engine version (unlike Klassy's procedural button coloring).
func ActivateAurorae() error {
	const group = "org.kde.kdecoration2"
	if err := runCmd("kwriteconfig6", "--file", "kwinrc",
		"--group", group, "--key", "library", "org.kde.kwin.aurorae"); err != nil {
		return fmt.Errorf("set decoration library: %w", err)
	}
	if err := runCmd("kwriteconfig6", "--file", "kwinrc",
		"--group", group, "--key", "theme", auroraeKWinTheme); err != nil {
		return fmt.Errorf("set decoration theme: %w", err)
	}
	// macOS button layout: traffic-lights on the left, nothing on the right.
	_ = runCmd("kwriteconfig6", "--file", "kwinrc",
		"--group", group, "--key", "ButtonsOnLeft", "XIA")
	_ = runCmd("kwriteconfig6", "--file", "kwinrc",
		"--group", group, "--key", "ButtonsOnRight", "")
	fmt.Printf("  window decoration → %s (Aurorae, macOS traffic-lights)\n", auroraeTheme)
	return nil
}
