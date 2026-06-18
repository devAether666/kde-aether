package installer

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const themeName = "Aether-Dark"
const lookAndFeelID = "com.aether.kde"

// Paths returns all XDG install destinations.
func Paths() map[string]string {
	home, _ := os.UserHomeDir()
	local := filepath.Join(home, ".local", "share")
	cfg := filepath.Join(home, ".config")
	return map[string]string{
		"color-scheme":  filepath.Join(local, "color-schemes"),
		"plasma-theme":  filepath.Join(local, "plasma", "desktoptheme", themeName),
		"kvantum":       filepath.Join(cfg, "Kvantum", themeName),
		"look-and-feel": filepath.Join(local, "plasma", "look-and-feel", lookAndFeelID),
	}
}

// Install copies dist/ artifacts to XDG paths.
func Install(distDir string) error {
	paths := Paths()

	if err := copyFile(
		filepath.Join(distDir, "color-scheme", themeName+".colors"),
		filepath.Join(paths["color-scheme"], themeName+".colors"),
	); err != nil {
		return fmt.Errorf("color scheme: %w", err)
	}
	fmt.Printf("  color scheme → %s\n", paths["color-scheme"])

	if err := copyDir(
		filepath.Join(distDir, "plasma-theme", themeName),
		paths["plasma-theme"],
	); err != nil {
		return fmt.Errorf("plasma theme: %w", err)
	}
	fmt.Printf("  plasma theme → %s\n", paths["plasma-theme"])

	if err := copyDir(
		filepath.Join(distDir, "kvantum", themeName),
		paths["kvantum"],
	); err != nil {
		return fmt.Errorf("kvantum: %w", err)
	}
	fmt.Printf("  kvantum → %s\n", paths["kvantum"])

	if err := copyDir(
		filepath.Join(distDir, "look-and-feel", lookAndFeelID),
		paths["look-and-feel"],
	); err != nil {
		return fmt.Errorf("look-and-feel: %w", err)
	}
	fmt.Printf("  look-and-feel → %s\n", paths["look-and-feel"])

	return nil
}

// InstallGTK copies GTK theme to ~/.local/share/themes/<name>/
func InstallGTK(distDir, name string) error {
	home, _ := os.UserHomeDir()
	dest := filepath.Join(home, ".local", "share", "themes", name)
	if err := copyDir(filepath.Join(distDir, "gtk", name), dest); err != nil {
		return err
	}
	fmt.Printf("  gtk → %s\n", dest)
	return nil
}

// InstallSDDM attempts user-level SDDM install; prints sudo hint on failure.
func InstallSDDM(distDir, name string) {
	src := filepath.Join(distDir, "sddm", name)
	home, _ := os.UserHomeDir()
	dest := filepath.Join(home, ".local", "share", "sddm", "themes", name)
	if err := copyDir(src, dest); err == nil {
		fmt.Printf("  sddm → %s\n", dest)
		return
	}
	fmt.Println("  sddm: user-level install unavailable.")
	fmt.Printf("  To install system-wide: sudo cp -r %s /usr/share/sddm/themes/%s\n", src, name)
	fmt.Println("  Then set SDDM theme in System Settings > Startup and Shutdown > Login Screen.")
}

// InstallKlassy copies the Klassy preset to ~/.config/ and prints import instructions.
func InstallKlassy(distDir, name string) {
	home, _ := os.UserHomeDir()
	src := filepath.Join(distDir, "klassy", name+".kcsrc")
	dst := filepath.Join(home, ".config", "klassy-"+strings.ToLower(name)+".kcsrc")
	if err := copyFile(src, dst); err != nil {
		fmt.Fprintf(os.Stderr, "  warning: klassy: %v\n", err)
		return
	}
	fmt.Printf("  klassy preset → %s\n", dst)
	fmt.Println("  → Open System Settings > Window Decorations > Klassy > Import Preset")
}

// InstallKate copies Kate/KSyntaxHighlighting color theme to ~/.local/share/org.kde.syntax-highlighting/themes/.
func InstallKate(distDir, name string) {
	home, _ := os.UserHomeDir()
	dest := filepath.Join(home, ".local", "share", "org.kde.syntax-highlighting", "themes")
	if err := os.MkdirAll(dest, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "  warning: kate: mkdir: %v\n", err)
		return
	}
	f := name + ".theme"
	src := filepath.Join(distDir, "kate", f)
	dst := filepath.Join(dest, f)
	if err := copyFile(src, dst); err != nil {
		fmt.Fprintf(os.Stderr, "  warning: kate: %v\n", err)
		return
	}
	fmt.Printf("  kate → %s\n", dest)
	fmt.Printf("  → In Kate: Settings > Configure Kate > Colors > %s\n", name)
}

// InstallKonsole copies Konsole color scheme and profile to ~/.local/share/konsole/.
func InstallKonsole(distDir, name string) {
	home, _ := os.UserHomeDir()
	dest := filepath.Join(home, ".local", "share", "konsole")
	if err := os.MkdirAll(dest, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "  warning: konsole: mkdir: %v\n", err)
		return
	}
	files := []string{name + ".colorscheme", name + ".profile"}
	for _, f := range files {
		src := filepath.Join(distDir, "konsole", f)
		dst := filepath.Join(dest, f)
		if err := copyFile(src, dst); err != nil {
			fmt.Fprintf(os.Stderr, "  warning: konsole: %s: %v\n", f, err)
			continue
		}
	}
	fmt.Printf("  konsole → %s\n", dest)
	fmt.Println("  → In Konsole: Settings > Edit Current Profile > Change Profile... > Aether-Dark")
}

// SystemSettings holds all configurable system behavior parameters.
type SystemSettings struct {
	UIFont      string
	UIFontSize  string
	UISmSize    string
	MonoFont    string
	MonoSize    string
	AnimSpeed   string
	CursorTheme string
	CursorSize  string
	IconTheme   string
}

// BaseActivationKeys returns the static [file,group,key,val] config rows that
// activate Aether independent of resolved tokens. Exported for testing.
func BaseActivationKeys() [][4]string {
	return [][4]string{
		// ── Qt widget style: ACTIVATE KVANTUM (root cause of inert Qt polish) ──
		{"kdeglobals", "KDE", "widgetStyle", "kvantum"},
		// ── KRunner: Spotlight-style floating center ──
		{"krunnerrc", "General", "FreeFloating", "true"},
		// ── KWin Effects ──
		{"kwinrc", "Plugins", "overviewEnabled", "true"},
		{"kwinrc", "Plugins", "slideEnabled", "true"},
		{"kwinrc", "Plugins", "wobblywindowsEnabled", "false"},
		// ── KDE Behavior ──
		{"kdeglobals", "KDE", "SingleClick", "false"},
		{"kdeglobals", "Toolbar style", "ToolButtonStyle", "ToolButtonIconOnly"},
		{"kdeglobals", "General", "XftAntialias", "1"},
		{"kdeglobals", "General", "XftHintStyle", "hintslight"},
		{"kdeglobals", "General", "XftSubPixel", "rgb"},
	}
}

// ApplySystemSettings applies KDE global settings for a unified macOS+GNOME look.
// It patches individual config keys without overwriting full config files.
func ApplySystemSettings(s SystemSettings) {
	type kv struct{ file, group, key, val string }
	var settings []kv
	for _, r := range BaseActivationKeys() {
		settings = append(settings, kv{r[0], r[1], r[2], r[3]})
	}
	settings = append(settings,
		kv{"kwinrc", "Compositing", "AnimationSpeed", s.AnimSpeed},
		kv{"kdeglobals", "Icons", "Theme", s.IconTheme},
		kv{"kcminputrc", "Mouse", "cursorTheme", s.CursorTheme},
		kv{"kcminputrc", "Mouse", "cursorSize", s.CursorSize},
		kv{"dolphinrc", "General", "RememberOpenedTabs", "false"},
		kv{"dolphinrc", "General", "ShowSpaceInfo", "true"},
		kv{"dolphinrc", "General", "ShowZoomSlider", "false"},
		kv{"dolphinrc", "KFileDialog Settings", "Places Icons Static Size", "22"},
		kv{"dolphinrc", "IconMode", "PreviewSize", "72"},
		kv{"dolphinrc", "IconMode", "ZoomLevel", "4"},
		kv{"dolphinrc", "PlacesPanel", "IconSize", "16"},
	)

	// ── Fonts ──
	if s.UIFont != "" && s.UIFontSize != "" {
		reg := s.UIFont + "," + s.UIFontSize + ",-1,5,400,0,0,0,0,0"
		med := s.UIFont + "," + s.UIFontSize + ",-1,5,500,0,0,0,0,0"
		sm := s.UIFont + "," + s.UISmSize + ",-1,5,400,0,0,0,0,0"
		settings = append(settings,
			kv{"kdeglobals", "General", "font", reg},
			kv{"kdeglobals", "General", "menuFont", reg},
			kv{"kdeglobals", "General", "smallestReadableFont", s.UIFont + ",8,-1,5,400,0,0,0,0,0"},
			kv{"kdeglobals", "General", "toolBarFont", sm},
			kv{"kdeglobals", "WM", "activeFont", med},
		)
	}
	if s.MonoFont != "" && s.MonoSize != "" {
		mono := s.MonoFont + "," + s.MonoSize + ",-1,5,400,0,0,0,0,0"
		settings = append(settings,
			kv{"kdeglobals", "General", "fixed", mono},
		)
	}

	for _, c := range settings {
		if c.val == "" {
			continue
		}
		if err := runCmd("kwriteconfig6",
			"--file", c.file, "--group", c.group, "--key", c.key, c.val,
		); err != nil {
			fmt.Fprintf(os.Stderr, "  warning: kwriteconfig6 [%s] %s=%s: %v\n", c.group, c.key, c.val, err)
		}
	}

	// Reload live sessions
	_ = runCmd("qdbus6", "org.kde.KWin", "/KWin", "reconfigure")
	_ = runCmd("qdbus6", "org.kde.plasmashell", "/PlasmaShell", "refreshCurrentShell")
	fmt.Println("  system settings applied")
}

// Uninstall removes all installed theme files.
func Uninstall() error {
	paths := Paths()
	home, _ := os.UserHomeDir()
	local := filepath.Join(home, ".local", "share")

	toRemove := []string{
		filepath.Join(paths["color-scheme"], themeName+".colors"),
		paths["plasma-theme"],
		paths["kvantum"],
		paths["look-and-feel"],
		filepath.Join(local, "plasma", "desktoptheme", themeName),
		filepath.Join(local, "themes", themeName),
		filepath.Join(local, "sddm", "themes", themeName),
		filepath.Join(local, "konsole", themeName+".colorscheme"),
		filepath.Join(local, "konsole", themeName+".profile"),
		filepath.Join(local, "org.kde.syntax-highlighting", "themes", themeName+".theme"),
		filepath.Join(home, ".config", "klassy-aether-dark.kcsrc"),
	}

	for _, p := range toRemove {
		if err := os.RemoveAll(p); err != nil && !os.IsNotExist(err) {
			fmt.Fprintf(os.Stderr, "  warning: remove %s: %v\n", p, err)
		} else {
			fmt.Printf("  removed %s\n", p)
		}
	}
	return nil
}

// ApplyKDE runs plasma-apply-* commands to activate the theme.
func ApplyKDE() error {
	cmds := [][]string{
		{"plasma-apply-colorscheme", themeName},
		{"plasma-apply-desktoptheme", themeName},
		{"plasma-apply-lookandfeel", "-a", lookAndFeelID},
	}
	for _, args := range cmds {
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "  warning: %s: %v\n", args[0], err)
		}
	}
	return nil
}

// ApplyKvantumTheme sets Kvantum to use the named theme.
func ApplyKvantumTheme(name string) error {
	return runCmd("kvantummanager", "--set", name)
}


func gtkSettingsINI(themeName string) string {
	return "[Settings]\n" +
		"gtk-theme-name=" + themeName + "\n" +
		"gtk-application-prefer-dark-theme=true\n"
}

// ActivateGTK selects the installed GTK theme for GTK3 + GTK4 apps.
func ActivateGTK(name string) error {
	home, _ := os.UserHomeDir()
	ini := gtkSettingsINI(name)
	for _, ver := range []string{"gtk-3.0", "gtk-4.0"} {
		dir := filepath.Join(home, ".config", ver)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, "settings.ini"), []byte(ini), 0644); err != nil {
			return err
		}
	}
	// libadwaita/GTK4 honor ~/.config/gtk-4.0/gtk.css; mirror the theme's css there.
	themeCSS := filepath.Join(home, ".local", "share", "themes", name, "gtk-4.0", "gtk.css")
	if data, err := os.ReadFile(themeCSS); err == nil {
		_ = os.WriteFile(filepath.Join(home, ".config", "gtk-4.0", "gtk.css"), data, 0644)
	}
	_ = runCmd("gsettings", "set", "org.gnome.desktop.interface", "gtk-theme", name)
	_ = runCmd("gsettings", "set", "org.gnome.desktop.interface", "color-scheme", "prefer-dark")
	fmt.Printf("  gtk theme activated → %s\n", name)
	return nil
}

func copyFile(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}
	return os.WriteFile(dst, data, 0644)
}

func copyDir(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0755)
		}
		return copyFile(path, target)
	})
}

func runCmd(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
