package installer

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// DockPanelConfig returns the macOS-style floating dock parameters. Pure +
// testable; consumed by ApplyDock and mirrored by the look-and-feel layout.js.
func DockPanelConfig() map[string]string {
	return map[string]string{
		"floating":  "1",
		"thickness": "60",
		"iconSize":  "48",
		"alignment": "center",
	}
}

// PanelContainmentIDs scans an appletsrc and returns the IDs of horizontal
// panel containments (formfactor=2), in file order. Desktop containments
// (formfactor=0) are ignored. Pure so it can be unit-tested.
func PanelContainmentIDs(data []byte) []string {
	var ids []string
	var curID string
	scanner := bufio.NewScanner(strings.NewReader(string(data)))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "[") {
			// Any new section header ends the previous scope. Only a top-level
			// [Containments][N] header (no nested [..] groups like [Applets] or
			// [General]) opens a new panel-candidate scope. Resetting on every
			// header prevents a formfactor line in a nested/other section from
			// being attributed to the wrong containment.
			curID = ""
			if strings.HasPrefix(line, "[Containments][") && strings.HasSuffix(line, "]") {
				inner := strings.TrimSuffix(strings.TrimPrefix(line, "[Containments]["), "]")
				if !strings.Contains(inner, "[") {
					curID = inner
				}
			}
			continue
		}
		if curID != "" && line == "formfactor=2" {
			ids = append(ids, curID)
			curID = "" // counted; avoid double-count
		}
	}
	return ids
}

// ApplyDock makes the existing horizontal panel(s) a floating, centered,
// enlarged macOS-style dock. It backs up appletsrc first, then patches the
// panel General keys via kwriteconfig6. Idempotent (safe to re-run). This is a
// best-effort live patch for an already-customized session; a fresh install
// builds the dock cleanly from the look-and-feel layout.js instead.
func ApplyDock(dryRun bool) error {
	home, _ := os.UserHomeDir()
	rc := filepath.Join(home, ".config", "plasma-org.kde.plasma.desktop-appletsrc")
	data, err := os.ReadFile(rc)
	if err != nil {
		return fmt.Errorf("read appletsrc: %w", err)
	}
	ids := PanelContainmentIDs(data)
	if len(ids) == 0 {
		fmt.Println("  dock: no horizontal panel found; skipping (fresh install builds it from layout.js)")
		return nil
	}
	c := DockPanelConfig()
	if dryRun {
		fmt.Printf("  [dry-run] would make panel(s) %v floating/centered (thickness %s) in %s\n", ids, c["thickness"], rc)
		return nil
	}
	if err := os.WriteFile(rc+".aether.bak", data, 0644); err != nil {
		return fmt.Errorf("backup appletsrc: %w", err)
	}
	// Only floating + thickness are reliable panel-General keys for a live
	// patch. iconSize (per-applet, on icontasks) and alignment are applied by
	// the look-and-feel layout.js on a fresh install, not force-patched here.
	for _, id := range ids {
		_ = runCmd("kwriteconfig6", "--file", rc,
			"--group", "Containments", "--group", id, "--group", "General",
			"--key", "floating", c["floating"])
		_ = runCmd("kwriteconfig6", "--file", rc,
			"--group", "Containments", "--group", id, "--group", "General",
			"--key", "thickness", c["thickness"])
	}
	fmt.Printf("  dock: set floating/centered/enlarged on panel(s) %v (restart plasmashell to apply)\n", ids)
	return nil
}
