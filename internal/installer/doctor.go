package installer

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type Check struct {
	Name, Want, Got string
	Pass, Critical  bool
}

// Diagnose compares live config values against expected Aether activation state.
func Diagnose(live map[string]string) []Check {
	eq := func(name, key, want string, critical bool) Check {
		got := live[key]
		return Check{name, want, got, got == want, critical}
	}
	return []Check{
		eq("Qt widget style (Kvantum)", "widgetStyle", "kvantum", true),
		eq("Color scheme", "colorScheme", "Aether-Dark", true),
		eq("Plasma desktop theme", "plasmaTheme", "Aether-Dark", true),
		eq("Window decoration", "decoration", "__aurorae__svg__Aether-Dark", true),
		eq("Kvantum theme", "kvantumTheme", "Aether-Dark", true),
		eq("GTK theme", "gtkTheme", "Aether-Dark", false),
		{Name: "Blur effect installed", Want: "present",
			Got: boolStr(live["blurEffect"] != ""), Pass: live["blurEffect"] != "", Critical: true},
	}
}

func boolStr(b bool) string {
	if b {
		return "present"
	}
	return "missing"
}

func kread(file, group, key string) string {
	out, err := exec.Command("kreadconfig6", "--file", file, "--group", group, "--key", key).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// ReadLiveState reads the activation-relevant live config into a flat map.
func ReadLiveState() map[string]string {
	home, _ := os.UserHomeDir()
	m := map[string]string{
		"widgetStyle": kread("kdeglobals", "KDE", "widgetStyle"),
		"colorScheme": kread("kdeglobals", "General", "ColorScheme"),
		"plasmaTheme": kread("plasmarc", "Theme", "name"),
		"decoration":  kread("kwinrc", "org.kde.kdecoration2", "theme"),
	}
	// Kvantum active theme
	if data, err := os.ReadFile(filepath.Join(home, ".config", "Kvantum", "kvantum.kvconfig")); err == nil {
		for _, ln := range strings.Split(string(data), "\n") {
			if strings.HasPrefix(strings.TrimSpace(ln), "theme=") {
				m["kvantumTheme"] = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(ln), "theme="))
			}
		}
	}
	// GTK theme
	if data, err := os.ReadFile(filepath.Join(home, ".config", "gtk-3.0", "settings.ini")); err == nil {
		for _, ln := range strings.Split(string(data), "\n") {
			if strings.HasPrefix(strings.TrimSpace(ln), "gtk-theme-name=") {
				m["gtkTheme"] = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(ln), "gtk-theme-name="))
			}
		}
	}
	// Blur effect plugin (any forceblur/glass/better-blur .so under kwin effects dirs)
	m["blurEffect"] = findBlurEffect()
	return m
}

func findBlurEffect() string {
	roots := []string{"/usr/lib/qt6/plugins/kwin/effects/plugins", "/usr/lib/kwin/effects/plugins"}
	home, _ := os.UserHomeDir()
	roots = append(roots, filepath.Join(home, ".local/share/kwin/effects"))
	for _, r := range roots {
		entries, err := os.ReadDir(r)
		if err != nil {
			continue
		}
		for _, e := range entries {
			n := strings.ToLower(e.Name())
			if strings.Contains(n, "forceblur") || strings.Contains(n, "glass") || strings.Contains(n, "betterblur") {
				return filepath.Join(r, e.Name())
			}
		}
	}
	return ""
}

// RunDoctor prints the activation table and returns the number of critical failures.
func RunDoctor() int {
	checks := Diagnose(ReadLiveState())
	fails := 0
	fmt.Println("Aether activation report:")
	fmt.Println()
	for _, c := range checks {
		mark := "✓"
		if !c.Pass {
			mark = "✗"
			if c.Critical {
				fails++
			}
		}
		fmt.Printf("  %s %-28s want=%-14s got=%s\n", mark, c.Name, c.Want, c.Got)
	}
	fmt.Println()
	if fails == 0 {
		fmt.Println("All critical checks passed.")
	} else {
		fmt.Printf("%d critical check(s) failed. Run 'aether install' to fix.\n", fails)
	}
	return fails
}
