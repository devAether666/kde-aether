package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"aether.dev/kde/internal/installer"
	"aether.dev/kde/internal/renderer"
	"aether.dev/kde/internal/tokens"
)

const (
	tokensDir    = "tokens"
	configDir    = "config"
	templatesDir = "templates"
	distDir      = "dist"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	var err error
	switch os.Args[1] {
	case "build":
		err = cmdBuild(os.Args[2:])
	case "tokens":
		err = cmdTokens(os.Args[2:])
	case "config":
		err = cmdConfig(os.Args[2:])
	case "install":
		err = cmdInstall(os.Args[2:])
	case "uninstall":
		err = cmdUninstall(os.Args[2:])
	case "plugins":
		err = cmdPlugins(os.Args[2:])
	case "doctor":
		if installer.RunDoctor() > 0 {
			os.Exit(2)
		}
	case "help", "-h", "--help":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func cmdBuild(args []string) error {
	fs := flag.NewFlagSet("build", flag.ExitOnError)
	variant := fs.String("variant", "dark", "theme variant: dark|light")
	accent := fs.String("accent", "blue", "accent color: blue|green|purple")
	preset := fs.String("preset", "", "config preset: minimal|standard|vivid")
	set := fs.String("set", "", "override tokens: key=value[,key=value...]")
	fs.Parse(args)

	// Load base tokens
	raw, err := tokens.Load(tokensDir, *variant, *accent)
	if err != nil {
		return fmt.Errorf("load tokens: %w", err)
	}

	// Load config overrides (preset → user.json → --set)
	setMap, err := tokens.ParseSetFlag(*set)
	if err != nil {
		return fmt.Errorf("--set: %w", err)
	}
	cfg, err := tokens.LoadConfig(configDir, *preset, setMap)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	// Merge: base tokens + config overrides
	merged := tokens.MergeOverrides(raw, cfg)

	resolved, err := tokens.Resolve(merged)
	if err != nil {
		return fmt.Errorf("resolve tokens: %w", err)
	}

	name := "Aether-" + capitalize(*variant)
	resolved["theme.name"] = name // synthetic meta token for self-referential templates

	r := renderer.New(resolved)

	// Color Scheme
	if err := r.RenderFile(
		filepath.Join(templatesDir, "color-scheme.colors.tmpl"),
		filepath.Join(distDir, "color-scheme", name+".colors"),
	); err != nil {
		return fmt.Errorf("color scheme: %w", err)
	}
	fmt.Printf("✓ dist/color-scheme/%s.colors\n", name)

	// Plasma Theme
	if err := buildPlasmaTheme(r, name); err != nil {
		return fmt.Errorf("plasma theme: %w", err)
	}
	fmt.Printf("✓ dist/plasma-theme/%s/\n", name)

	// Kvantum
	if err := buildKvantum(r, name); err != nil {
		return fmt.Errorf("kvantum: %w", err)
	}
	fmt.Printf("✓ dist/kvantum/%s/\n", name)

	// Look & Feel
	if err := buildLookAndFeel(r, name); err != nil {
		return fmt.Errorf("look-and-feel: %w", err)
	}
	fmt.Printf("✓ dist/look-and-feel/com.aether.kde/\n")

	// SDDM
	if err := buildSDDM(r, name); err != nil {
		return fmt.Errorf("sddm: %w", err)
	}
	fmt.Printf("✓ dist/sddm/%s/\n", name)

	// GTK
	if err := buildGTK(r, name); err != nil {
		return fmt.Errorf("gtk: %w", err)
	}
	fmt.Printf("✓ dist/gtk/%s/\n", name)

	// Klassy decoration preset
	if err := buildKlassy(r, name); err != nil {
		return fmt.Errorf("klassy: %w", err)
	}
	fmt.Printf("✓ dist/klassy/%s.kcsrc\n", name)

	// Aurorae window decoration (macOS traffic-lights)
	if err := buildAurorae(r, name); err != nil {
		return fmt.Errorf("aurorae: %w", err)
	}
	fmt.Println("✓ dist/aurorae/Aether-Dark/")

	// Konsole color scheme + profile
	if err := buildKonsole(r, name); err != nil {
		return fmt.Errorf("konsole: %w", err)
	}
	fmt.Println("✓ dist/konsole/")

	// Kate / KSyntaxHighlighting color theme
	if err := buildKate(r, name); err != nil {
		return fmt.Errorf("kate: %w", err)
	}
	fmt.Println("✓ dist/kate/")

	if *preset != "" {
		fmt.Printf("\nBuild complete: %s (accent: %s, preset: %s)\n", name, *accent, *preset)
	} else {
		fmt.Printf("\nBuild complete: %s (accent: %s)\n", name, *accent)
	}
	return nil
}

// buildPlasmaTheme renders Plasma desktop theme SVG widgets.
func buildPlasmaTheme(r *renderer.Renderer, name string) error {
	srcDir := filepath.Join("src", "plasma-theme")
	outDir := filepath.Join(distDir, "plasma-theme", name)
	return renderDir(r, srcDir, outDir)
}

// buildKvantum renders the Kvantum Qt widget theme (kvconfig + SVG atlas).
func buildKvantum(r *renderer.Renderer, name string) error {
	srcDir := filepath.Join("src", "kvantum", "Aether-Dark")
	tmp := filepath.Join(distDir, "kvantum-tmp")
	if err := renderDir(r, srcDir, tmp); err != nil {
		return err
	}
	outDir := filepath.Join(distDir, "kvantum", name)
	if err := os.MkdirAll(outDir, 0755); err != nil {
		return err
	}
	// Rename neutral Aether.* → variant-specific Aether-Dark.* / Aether-Light.*
	entries, err := os.ReadDir(tmp)
	if err != nil {
		return err
	}
	for _, e := range entries {
		oldName := e.Name()
		newName := strings.Replace(oldName, "Aether.", name+".", 1)
		if err := os.Rename(filepath.Join(tmp, oldName), filepath.Join(outDir, newName)); err != nil {
			return err
		}
	}
	return os.RemoveAll(tmp)
}

// buildLookAndFeel renders the Plasma Look & Feel package (splash, defaults, layout).
func buildLookAndFeel(r *renderer.Renderer, name string) error {
	srcDir := filepath.Join("src", "look-and-feel")
	outDir := filepath.Join(distDir, "look-and-feel", "com.aether.kde")
	return renderDir(r, srcDir, outDir)
}

func buildSDDM(r *renderer.Renderer, name string) error {
	return renderDir(r, filepath.Join("src", "sddm"),
		filepath.Join(distDir, "sddm", name))
}

func buildGTK(r *renderer.Renderer, name string) error {
	return renderDir(r, filepath.Join("src", "gtk"),
		filepath.Join(distDir, "gtk", name))
}

func buildKlassy(r *renderer.Renderer, name string) error {
	srcDir := filepath.Join("src", "klassy")
	tmp := filepath.Join(distDir, "klassy-tmp")
	if err := renderDir(r, srcDir, tmp); err != nil {
		return err
	}
	outDir := filepath.Join(distDir, "klassy")
	if err := os.MkdirAll(outDir, 0755); err != nil {
		return err
	}
	src := filepath.Join(tmp, "Aether-Dark.kcsrc")
	dst := filepath.Join(outDir, name+".kcsrc")
	if err := os.Rename(src, dst); err != nil {
		// src might already be named correctly or not exist
		_ = os.RemoveAll(tmp)
		return err
	}
	return os.RemoveAll(tmp)
}

// buildAurorae copies the Aether Aurorae window decoration (SVG traffic-light
// buttons + recolored frame). Files are static SVG/INI; renderDir copies them
// verbatim. Dark-only, so the theme name is fixed.
func buildAurorae(r *renderer.Renderer, name string) error {
	return renderDir(r,
		filepath.Join("src", "aurorae", "Aether-Dark"),
		filepath.Join(distDir, "aurorae", "Aether-Dark"))
}

func buildKonsole(r *renderer.Renderer, name string) error {
	tmp := filepath.Join(distDir, "konsole-tmp")
	if err := renderDir(r, filepath.Join("src", "konsole"), tmp); err != nil {
		return err
	}
	// Rename neutral filenames (Aether.*) to variant-specific (Aether-Dark.*, etc.)
	renames := map[string]string{
		filepath.Join(tmp, "Aether.colorscheme"): filepath.Join(distDir, "konsole", name+".colorscheme"),
		filepath.Join(tmp, "Aether.profile"):      filepath.Join(distDir, "konsole", name+".profile"),
	}
	for src, dst := range renames {
		if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
			return err
		}
		if err := os.Rename(src, dst); err != nil {
			return err
		}
	}
	return os.RemoveAll(tmp)
}

func buildKate(r *renderer.Renderer, name string) error {
	tmp := filepath.Join(distDir, "kate-tmp")
	if err := renderDir(r, filepath.Join("src", "kate"), tmp); err != nil {
		return err
	}
	src := filepath.Join(tmp, "Aether.theme")
	dst := filepath.Join(distDir, "kate", name+".theme")
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}
	if err := os.Rename(src, dst); err != nil {
		return err
	}
	return os.RemoveAll(tmp)
}

// renderDir walks srcDir and renders all .tmpl files, copying others as-is.
func renderDir(r *renderer.Renderer, srcDir, outDir string) error {
	return filepath.WalkDir(srcDir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(srcDir, path)
		outPath := filepath.Join(outDir, rel)

		if strings.HasSuffix(path, ".tmpl") {
			outPath = strings.TrimSuffix(outPath, ".tmpl")
			return r.RenderFile(path, outPath)
		}
		// Copy non-template files as-is
		return copyFile(path, outPath)
	})
}

// copyFile copies src to dst, creating parent directories.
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

func cmdTokens(args []string) error {
	fs := flag.NewFlagSet("tokens", flag.ExitOnError)
	show := fs.Bool("show", false, "print resolved token table")
	variant := fs.String("variant", "dark", "theme variant")
	accent := fs.String("accent", "blue", "accent color")
	preset := fs.String("preset", "", "apply preset before showing")
	set := fs.String("set", "", "apply --set overrides before showing")
	fs.Parse(args)

	if !*show {
		fs.Usage()
		return nil
	}

	raw, err := tokens.Load(tokensDir, *variant, *accent)
	if err != nil {
		return err
	}
	setMap, _ := tokens.ParseSetFlag(*set)
	cfg, err := tokens.LoadConfig(configDir, *preset, setMap)
	if err != nil {
		return err
	}
	merged := tokens.MergeOverrides(raw, cfg)
	resolved, err := tokens.Resolve(merged)
	if err != nil {
		return err
	}

	keys := make([]string, 0, len(resolved))
	for k := range resolved {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Printf("%-50s %s\n", k, resolved[k])
	}
	return nil
}

func cmdConfig(args []string) error {
	fs := flag.NewFlagSet("config", flag.ExitOnError)
	list := fs.Bool("list", false, "list all configurable tokens with defaults")
	fs.Parse(args)

	if *list {
		defaults, err := tokens.ListConfigurableTokens(configDir)
		if err != nil {
			return err
		}
		keys := make([]string, 0, len(defaults))
		for k := range defaults {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		fmt.Println("Configurable tokens (override in config/user.json):")
		fmt.Println()
		for _, k := range keys {
			fmt.Printf("  %-35s = %s\n", k, defaults[k])
		}
		return nil
	}

	fs.Usage()
	return nil
}

func cmdInstall(args []string) error {
	fs := flag.NewFlagSet("install", flag.ExitOnError)
	apply := fs.Bool("apply", true, "apply theme to KDE after installing")
	variant := fs.String("variant", "dark", "theme variant: dark|light")
	accent := fs.String("accent", "blue", "accent color: blue|green|purple")
	blurFlag := fs.String("blur", "", "blur strategy: native|forceblur (default: auto-detect)")
	cornersFlag := fs.String("corners", "", "corners strategy: klassy|kwin-roundcorners (default: auto-detect)")
	dockFlag := fs.String("dock", "", "dock strategy: plasma|latte (default: auto-detect)")
	nonInteractive := fs.Bool("non-interactive", false, "skip interactive prompts, use defaults")
	noDeps := fs.Bool("no-deps", false, "skip automatic dependency installation")
	dryRun := fs.Bool("dry-run", false, "print actions without changing anything")
	noDock := fs.Bool("no-dock", false, "skip the macOS floating-dock panel patch")
	fs.Parse(args)

	// Load and select plugins
	pluginList, err := installer.LoadPlugins("plugins")
	if err != nil {
		fmt.Fprintf(os.Stderr, "  warning: load plugins: %v\n", err)
		pluginList = nil
	}
	blurPlugin := installer.SelectPlugin(pluginList, "blur", *blurFlag, *nonInteractive)
	cornersPlugin := installer.SelectPlugin(pluginList, "corners", *cornersFlag, *nonInteractive)
	dockPlugin := installer.SelectPlugin(pluginList, "dock", *dockFlag, *nonInteractive)
	fmt.Printf("  blur=%s  corners=%s  dock=%s\n", blurPlugin.Name, cornersPlugin.Name, dockPlugin.Name)

	fmt.Println("Checking dependencies...")
	required := []string{"kvantum"}
	if blurPlugin.Name == "forceblur" || *blurFlag == "" {
		required = append(required, "kwin-effects-glass-git")
	}
	if err := installer.EnsurePackages(required, *noDeps, *dryRun); err != nil {
		fmt.Fprintf(os.Stderr, "  warning: deps: %v\n", err)
	}

	fmt.Println("Building...")
	if err := cmdBuild([]string{"-variant", *variant, "-accent", *accent}); err != nil {
		return fmt.Errorf("build: %w", err)
	}

	// Resolve tokens for installer settings
	raw, _ := tokens.Load(tokensDir, *variant, *accent)
	cfg, _ := tokens.LoadConfig(configDir, "", nil)
	resolved, _ := tokens.Resolve(tokens.MergeOverrides(raw, cfg))

	themeName := "Aether-" + capitalize(*variant)

	fmt.Println("\nInstalling theme files...")
	if err := installer.Install(distDir); err != nil {
		return err
	}
	installer.InstallSDDM(distDir, themeName)
	if err := installer.InstallGTK(distDir, themeName); err != nil {
		fmt.Fprintf(os.Stderr, "  warning: gtk install: %v\n", err)
	}
	if err := installer.ActivateGTK(themeName); err != nil {
		fmt.Fprintf(os.Stderr, "  warning: activate gtk: %v\n", err)
	}
	if err := installer.InstallAurorae(distDir); err != nil {
		fmt.Fprintf(os.Stderr, "  warning: install aurorae: %v\n", err)
	}
	fmt.Println("\nActivating Aether window decoration (Aurorae)...")
	if err := installer.ActivateAurorae(); err != nil {
		fmt.Fprintf(os.Stderr, "  warning: activate aurorae: %v\n", err)
	}
	installer.InstallKonsole(distDir, themeName)
	installer.InstallKate(distDir, themeName)

	if *apply {
		fmt.Println("\nApplying KDE theme...")
		if err := installer.ApplyKDE(); err != nil {
			fmt.Fprintf(os.Stderr, "  warning: apply kde: %v\n", err)
		}
		if err := installer.ApplyKWinPatch(filepath.Join("src", "kwin", "kwinrc-patch")); err != nil {
			fmt.Fprintf(os.Stderr, "  warning: kwin patch: %v\n", err)
		}

		// Apply strategy-specific kwinrc patches (must run AFTER ApplySystemSettings)
		fmt.Println("\nApplying plugin patches...")
		if err := installer.ApplyPluginPatch("plugins", "blur", blurPlugin.Name); err != nil {
			fmt.Fprintf(os.Stderr, "  warning: blur patch: %v\n", err)
		}
		if err := installer.ApplyPluginPatch("plugins", "corners", cornersPlugin.Name); err != nil {
			fmt.Fprintf(os.Stderr, "  warning: corners patch: %v\n", err)
		}

		// Latte dock install
		if dockPlugin.Name == "latte" {
			fmt.Println("\nInstalling Latte Dock layout...")
			if err := installer.InstallLatte(distDir); err != nil {
				fmt.Fprintf(os.Stderr, "  warning: latte: %v\n", err)
			}
		}

		// macOS floating dock: patch the existing Plasma panel(s) unless skipped.
		if dockPlugin.Name == "plasma" && !*noDock {
			if err := installer.ApplyDock(*dryRun); err != nil {
				fmt.Fprintf(os.Stderr, "  warning: dock: %v\n", err)
			}
		}

		if err := installer.ApplyKvantumTheme(themeName); err != nil {
			fmt.Fprintf(os.Stderr, "  warning: kvantum: %v\n", err)
		}

		fmt.Println("\nApplying system settings (fonts, effects, cursor, apps)...")
		installer.ApplySystemSettings(installer.SystemSettings{
			UIFont:      resolved["font.ui"],
			UIFontSize:  resolved["font.ui.size"],
			UISmSize:    resolved["font.sm.size"],
			MonoFont:    resolved["font.mono"],
			MonoSize:    resolved["font.mono.size"],
			AnimSpeed:   resolved["animation.speed"],
			CursorTheme: resolved["cursor.theme"],
			CursorSize:  resolved["cursor.size"],
			IconTheme:   resolved["icon.theme"],
		})
	}

	fmt.Printf("\n✓ Aether %s installed and applied.\n", themeName)
	fmt.Println("  Run 'aether doctor' to verify activation.")
	fmt.Println("  A few changes (global theme) may need a logout to fully settle.")
	return nil
}

func cmdUninstall(_ []string) error {
	fmt.Println("Uninstalling Aether Dark...")
	return installer.Uninstall()
}

func cmdPlugins(_ []string) error {
	pluginList, err := installer.LoadPlugins("plugins")
	if err != nil {
		return fmt.Errorf("load plugins: %w", err)
	}
	installer.PrintPluginsTable(pluginList)
	return nil
}

func capitalize(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func printUsage() {
	fmt.Print(`Usage: aether <command> [flags]

Commands:
  build       Build all theme artifacts from design tokens
  tokens      Inspect resolved token values
  config      Manage user token overrides
  install     Build + install theme to KDE + apply system settings
  uninstall   Remove all installed Aether theme files
  plugins     List available enhancement plugins and their install status
  doctor      Verify Aether is activated on the live session

Build flags:
  -variant    dark|light          (default: dark)
  -accent     blue|green|purple   (default: blue)
  -preset     minimal|standard|vivid
  -set        key=value[,key=value...]  inline token overrides

Install flags:
  -variant    dark|light          (default: dark)
  -accent     blue|green|purple   (default: blue)
  -apply      true|false          apply to live KDE session (default: true)
  -blur        native|forceblur         blur strategy (default: auto-detect)
  -corners     klassy|kwin-roundcorners  corners strategy (default: auto-detect)
  -dock        plasma|latte             dock strategy (default: auto-detect)
  -non-interactive                      skip interactive prompts

Config flags:
  -list       Show all configurable tokens with defaults

Output (dist/):
  color-scheme/    KDE color scheme (.colors)
  plasma-theme/    Plasma desktop theme SVGs
  kvantum/         Kvantum Qt widget theme
  look-and-feel/   Global theme package (splash, layout, defaults)
  sddm/            SDDM login screen QML
  gtk/             GTK 3 + GTK 4 CSS
  klassy/          Klassy window decoration preset
  konsole/         Konsole color scheme + profile
  kate/            Kate/KSyntaxHighlighting color theme

Examples:
  aether build
  aether build -variant light -accent purple
  aether build -preset vivid
  aether build -set "radius.md=10,panel.opacity=0.85"
  aether tokens -show -variant light
  aether config -list
  aether install
  aether install -variant light -accent green
  aether install -blur native -corners klassy -dock plasma
  aether install -non-interactive
  aether plugins
`)
}
