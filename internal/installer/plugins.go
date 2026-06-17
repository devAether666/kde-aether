package installer

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// PluginDetect holds the detection criteria for a plugin.
type PluginDetect struct {
	KwinEffectDir string `json:"kwin_effect_dir"`
	KwinEffectSo  string `json:"kwin_effect_so"`
	Binary        string `json:"binary"`
}

// PluginDef describes one optional enhancement plugin.
type PluginDef struct {
	Name           string       `json:"name"`
	Description    string       `json:"description"`
	Category       string       `json:"category"`
	Default        bool         `json:"default"`
	AURPackage     string       `json:"aur_package"`
	InstallHint    string       `json:"install_hint"`
	Plasma6Compat  *bool        `json:"plasma6_compat"` // nil = unknown, false = incompatible
	Plasma6Note    string       `json:"plasma6_note"`
	Detect         PluginDetect `json:"detect"`
	Conflicts      []string     `json:"conflicts"`
	KwinEnable     []string     `json:"kwin_enable"`
	KwinDisable    []string     `json:"kwin_disable"`
}

// LoadPlugins scans pluginsDir recursively for plugin.json files.
func LoadPlugins(pluginsDir string) ([]PluginDef, error) {
	var plugins []PluginDef
	err := filepath.WalkDir(pluginsDir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || d.Name() != "plugin.json" {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var p PluginDef
		if err := json.Unmarshal(data, &p); err != nil {
			return fmt.Errorf("parse %s: %w", path, err)
		}
		plugins = append(plugins, p)
		return nil
	})
	return plugins, err
}

// IsInstalled returns true if the plugin's detected binary or KWin effect .so file is present.
// Default plugins always return false here (they are always available without detection).
func IsInstalled(p PluginDef) bool {
	if p.Detect.Binary != "" {
		if _, err := exec.LookPath(p.Detect.Binary); err == nil {
			return true
		}
	}
	if p.Detect.KwinEffectDir != "" && p.Detect.KwinEffectSo != "" {
		pattern := filepath.Join(p.Detect.KwinEffectDir, "*"+p.Detect.KwinEffectSo+"*")
		matches, _ := filepath.Glob(pattern)
		return len(matches) > 0
	}
	return false
}

// ApplyPluginPatch applies the kwinrc.patch file inside a plugin directory.
// If the patch file does not exist, it is a no-op.
func ApplyPluginPatch(pluginsDir, category, name string) error {
	patchPath := filepath.Join(pluginsDir, category, name, "kwinrc.patch")
	if _, err := os.Stat(patchPath); os.IsNotExist(err) {
		return nil
	}
	return ApplyKWinPatch(patchPath)
}

// SelectPlugin picks the active plugin for a category.
// Priority: flagVal > installed non-default (interactive prompt) > default.
func SelectPlugin(plugins []PluginDef, category, flagVal string, nonInteractive bool) PluginDef {
	byName := map[string]PluginDef{}
	var defaultPlugin PluginDef
	var available []PluginDef

	for _, p := range plugins {
		if p.Category != category {
			continue
		}
		byName[p.Name] = p
		if p.Default {
			defaultPlugin = p
		}
		if !p.Default && IsInstalled(p) {
			available = append(available, p)
		}
	}

	// CLI flag takes priority
	if flagVal != "" {
		if p, ok := byName[flagVal]; ok {
			if p.Plasma6Compat != nil && !*p.Plasma6Compat {
				fmt.Fprintf(os.Stderr, "  warning: --%s=%s 在 Plasma 6 下不兼容，回退到默认策略。\n", category, flagVal)
				if p.Plasma6Note != "" {
					fmt.Fprintf(os.Stderr, "  %s\n", p.Plasma6Note)
				}
			} else {
				return p
			}
		}
	}

	// Interactive prompt for installed non-default plugins
	if !nonInteractive {
		for _, p := range available {
			fmt.Printf("  检测到 %s，是否启用 %s？[y/N] ", p.AURPackage, p.Description)
			scanner := bufio.NewScanner(os.Stdin)
			if scanner.Scan() && strings.ToLower(strings.TrimSpace(scanner.Text())) == "y" {
				return p
			}
		}
	}

	return defaultPlugin
}

// PrintPluginsTable prints a status table for all plugins.
func PrintPluginsTable(plugins []PluginDef) {
	fmt.Printf("%-10s  %-24s  %-22s  %s\n", "category", "plugin", "status", "install_hint")
	fmt.Println(strings.Repeat("─", 80))
	for _, p := range plugins {
		status := "○ not installed"
		hint := p.InstallHint
		if p.Plasma6Compat != nil && !*p.Plasma6Compat {
			status = "✗ Plasma 6 incompatible"
			hint = ""
		} else if p.Default {
			status = "● active (default)"
			hint = ""
		} else if IsInstalled(p) {
			status = "✓ installed"
		}
		fmt.Printf("%-10s  %-24s  %-22s  %s\n", p.Category, p.Name, status, hint)
		if p.Plasma6Compat != nil && !*p.Plasma6Compat && p.Plasma6Note != "" {
			fmt.Printf("%-10s  %-24s  %s\n", "", "", "  ↳ "+p.Plasma6Note)
		}
	}
}
