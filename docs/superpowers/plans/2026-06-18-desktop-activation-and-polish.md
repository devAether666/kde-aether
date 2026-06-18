# Aether-Dark Live Activation & Visual Polish — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Make the already-built Aether theme actually visible and unified on the live Plasma 6.6.5/Wayland desktop — fully automated by `aether install`, verified by screenshots and an `aether doctor` command.

**Architecture:** Surgical activation + live-verified polish, not a rewrite. Extend `internal/installer` to (a) set the missing activation keys (Qt style → Kvantum, GTK theme), (b) auto-install dependencies, (c) install+configure a Plasma-6 Better-Blur effect for anti-aliased corners + frosted glass, (d) build a macOS floating dock, and (e) add a read-only `doctor` diff. Every visible change is proven with `spectacle` before/after.

**Tech Stack:** Go 1.x (stdlib only), `kwriteconfig6`/`kreadconfig6`, `qdbus6`, `plasma-apply-*`, `kvantummanager`, `paru`/`yay`/`pacman`, `spectacle`. Plasma 6.6.5, KWin, Wayland, CachyOS.

## Global Constraints

- Platform: KDE Plasma **6.6.5**, KWin, **Wayland**, CachyOS. Do NOT use Plasma-5 mechanisms (Latte Dock stays dead).
- Blur effect package for 6.6: **primary `kwin-effects-glass-git`** (Wayland 6.6+), **fallback `kwin-effects-better-blur-dx`**. `kwin-effects-forceblur` (taj-ny) only targets 6.4 — do not use it for 6.6.5.
- Confirmed user design anchors: **radius 12** (window) concentric → card/menu **10**, button/input **7**, tooltip **8**, **dock 16**; **medium frost** blur (panels/menus ~85–90% opaque); **macOS floating centered dock** (~60px thick, ~48px icons); **accent stays blue**.
- Automation: `aether install` does build → deps → deploy → activate → reload → verify. Only manual touchpoints allowed: **sudo password** and **rare logout**. `--no-deps` and `--dry-run` flags must exist.
- Idempotent: every apply step is safe to re-run. No full-config-file overwrites — patch keys only (`kwriteconfig6`).
- Go: stdlib only, follow existing patterns in `internal/installer`. Tests via `go test ./...`.
- Verification of visible changes = **screenshots in `/tmp/aether-verify/`** read back with the Read tool. Reload live session with `qdbus6 org.kde.KWin /KWin reconfigure` (never claim a visual result without a screenshot).
- All commits: present-tense conventional commit messages, one task per commit (may include the test commit folded in).

---

## Phase P0 — Activation & verification harness

*Outcome: the existing correct work (Kvantum polish, GTK, Klassy) becomes visible; a `doctor` command guards against future "built but not applied" regressions.*

### Task 1: Activate Kvantum as the Qt widget style (the #1 fix)

**Files:**
- Modify: `internal/installer/installer.go` (the `settings` slice inside `ApplySystemSettings`, ~line 162)
- Test: `internal/installer/installer_widgetstyle_test.go` (create)

**Interfaces:**
- Consumes: existing `ApplySystemSettings(SystemSettings)`.
- Produces: after `aether install`, `kdeglobals [KDE] widgetStyle=kvantum`.

- [ ] **Step 1: Write the failing test** — assert the activation key list contains the Kvantum widgetStyle entry. Add a small exported helper so the list is testable without running `kwriteconfig6`.

Create `internal/installer/installer_widgetstyle_test.go`:
```go
package installer

import "testing"

func TestBaseActivationKeysSetKvantumWidgetStyle(t *testing.T) {
	got := BaseActivationKeys()
	want := [4]string{"kdeglobals", "KDE", "widgetStyle", "kvantum"}
	for _, e := range got {
		if e == want {
			return
		}
	}
	t.Fatalf("BaseActivationKeys() missing %v", want)
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/installer/ -run TestBaseActivationKeysSetKvantumWidgetStyle -v`
Expected: FAIL — `undefined: BaseActivationKeys`.

- [ ] **Step 3: Refactor the static settings into a testable function + add widgetStyle**

In `internal/installer/installer.go`, extract the static (non-font, non-dynamic) rows of the `settings` slice into a new exported function and add the widgetStyle row. Add near the top of the file:
```go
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
```
Then in `ApplySystemSettings`, replace the corresponding inline rows: keep the dynamic rows (`AnimSpeed`, `Effect-blur`, `Icons.Theme`, cursor, dolphin, fonts) inline, but seed the loop from `BaseActivationKeys()`. Change the `settings` initialization to:
```go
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
```
(Remove the now-duplicated `Effect-blur` BlurStrength/NoiseStrength rows here — blur is owned by Phase P1's effect, Task 8.)

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/installer/ -run TestBaseActivationKeysSetKvantumWidgetStyle -v`
Expected: PASS. Then `go test ./...` → all PASS.

- [ ] **Step 5: Commit**
```bash
git add internal/installer/installer.go internal/installer/installer_widgetstyle_test.go
git commit -m "fix: activate Kvantum as Qt widget style (root cause of inert Qt polish)"
```

---

### Task 2: Activate the GTK theme (settings.ini + gtk-4.0 css + gsettings)

**Files:**
- Modify: `internal/installer/installer.go` (add `ActivateGTK`)
- Modify: `cmd/aether/main.go` (call `ActivateGTK` in `cmdInstall`, after `InstallGTK`)
- Test: `internal/installer/gtk_test.go` (create)

**Interfaces:**
- Consumes: `InstallGTK(distDir, name)` (already copies to `~/.local/share/themes/<name>/`).
- Produces: `ActivateGTK(name string) error` — writes `~/.config/gtk-3.0/settings.ini` and `~/.config/gtk-4.0/settings.ini` with `gtk-theme-name=<name>`, copies the theme's `gtk-4.0/gtk.css` to `~/.config/gtk-4.0/gtk.css` (libadwaita override), and runs `gsettings set org.gnome.desktop.interface gtk-theme <name>`.
- Produces helper: `gtkSettingsINI(themeName string) string` (pure, testable).

- [ ] **Step 1: Write the failing test**

Create `internal/installer/gtk_test.go`:
```go
package installer

import (
	"strings"
	"testing"
)

func TestGtkSettingsINIContainsThemeName(t *testing.T) {
	out := gtkSettingsINI("Aether-Dark")
	if !strings.Contains(out, "[Settings]") {
		t.Fatalf("missing [Settings] header:\n%s", out)
	}
	if !strings.Contains(out, "gtk-theme-name=Aether-Dark") {
		t.Fatalf("missing gtk-theme-name:\n%s", out)
	}
	if !strings.Contains(out, "gtk-application-prefer-dark-theme=true") {
		t.Fatalf("missing dark-theme pref:\n%s", out)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/installer/ -run TestGtkSettingsINI -v`
Expected: FAIL — `undefined: gtkSettingsINI`.

- [ ] **Step 3: Implement `gtkSettingsINI` + `ActivateGTK`**

Add to `internal/installer/installer.go`:
```go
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
```

- [ ] **Step 4: Wire into install** — in `cmd/aether/main.go` `cmdInstall`, immediately after the `InstallGTK` block (~line 404), add:
```go
		if err := installer.ActivateGTK(themeName); err != nil {
			fmt.Fprintf(os.Stderr, "  warning: activate gtk: %v\n", err)
		}
```

- [ ] **Step 5: Run tests + build**

Run: `go test ./... && go build ./cmd/aether`
Expected: all PASS, builds clean.

- [ ] **Step 6: Commit**
```bash
git add internal/installer/installer.go internal/installer/gtk_test.go cmd/aether/main.go
git commit -m "feat: ActivateGTK — select Aether GTK theme for GTK3/4 + libadwaita override"
```

---

### Task 3: Remove obsolete manual instructions (automation honesty)

**Files:**
- Modify: `internal/installer/installer.go` (`InstallKlassy`, `InstallKonsole`, `InstallKate` print lines)
- Modify: `cmd/aether/main.go` (`cmdInstall` trailing "Tips" block ~lines 458-462)

**Interfaces:** no signature changes; only removes misleading manual-step prints, since `ActivateKlassy` already writes `klassyrc` directly and Konsole/Kate are copied automatically.

- [ ] **Step 1: Edit `InstallKlassy`** — remove the line `fmt.Println("  → Open System Settings > Window Decorations > Klassy > Import Preset")` (the preset is applied automatically by `ActivateKlassy`).

- [ ] **Step 2: Edit the `cmdInstall` tips block** — replace lines 458-463 with an accurate post-install summary:
```go
	fmt.Printf("\n✓ Aether %s installed and applied.\n", themeName)
	fmt.Println("  Run 'aether doctor' to verify activation.")
	fmt.Println("  A few changes (global theme) may need a logout to fully settle.")
```

- [ ] **Step 3: Build**

Run: `go build ./cmd/aether`
Expected: clean.

- [ ] **Step 4: Commit**
```bash
git add internal/installer/installer.go cmd/aether/main.go
git commit -m "chore: drop obsolete manual-import instructions (activation is automatic)"
```

---

### Task 4: `aether doctor` — live activation diff (regression guard)

**Files:**
- Create: `internal/installer/doctor.go`
- Create: `internal/installer/doctor_test.go`
- Modify: `cmd/aether/main.go` (add `doctor` subcommand + usage)

**Interfaces:**
- Produces: `type Check struct { Name, Want, Got string; Pass bool }`
- Produces: `func Diagnose(live map[string]string) []Check` — pure function comparing a map of live values against expected Aether values. Keys: `widgetStyle`, `colorScheme`, `plasmaTheme`, `decoration`, `kvantumTheme`, `gtkTheme`, `iconTheme` (informational), `blurEffect` (installed? path string or "").
- Produces: `func ReadLiveState() map[string]string` — uses `kreadconfig6`/file checks to populate the map.
- Produces: `func RunDoctor() int` — prints the table, returns count of failures.

- [ ] **Step 1: Write the failing test**

Create `internal/installer/doctor_test.go`:
```go
package installer

import "testing"

func TestDiagnoseFlagsWidgetStyleMismatch(t *testing.T) {
	live := map[string]string{
		"widgetStyle":  "Klassy", // wrong
		"colorScheme":  "Aether-Dark",
		"plasmaTheme":  "Aether-Dark",
		"decoration":   "org.kde.klassy",
		"kvantumTheme": "Aether-Dark",
		"gtkTheme":     "Aether-Dark",
		"blurEffect":   "/usr/lib/qt6/plugins/kwin/effects/plugins/forceblur.so",
	}
	checks := Diagnose(live)
	var ws *Check
	for i := range checks {
		if checks[i].Name == "Qt widget style (Kvantum)" {
			ws = &checks[i]
		}
	}
	if ws == nil {
		t.Fatal("no widgetStyle check produced")
	}
	if ws.Pass {
		t.Fatalf("expected FAIL for widgetStyle=Klassy, got pass")
	}
}

func TestDiagnoseAllGreen(t *testing.T) {
	live := map[string]string{
		"widgetStyle": "kvantum", "colorScheme": "Aether-Dark",
		"plasmaTheme": "Aether-Dark", "decoration": "org.kde.klassy",
		"kvantumTheme": "Aether-Dark", "gtkTheme": "Aether-Dark",
		"blurEffect": "/path/forceblur.so",
	}
	for _, c := range Diagnose(live) {
		if c.Critical && !c.Pass {
			t.Fatalf("expected all critical green, %s failed (got %q)", c.Name, c.Got)
		}
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/installer/ -run TestDiagnose -v`
Expected: FAIL — `undefined: Diagnose`.

- [ ] **Step 3: Implement `doctor.go`**

Create `internal/installer/doctor.go`:
```go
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
		eq("Window decoration", "decoration", "org.kde.klassy", true),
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
		"decoration":  kread("kwinrc", "org.kde.kdecoration2", "library"),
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
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/installer/ -run TestDiagnose -v`
Expected: PASS.

- [ ] **Step 5: Wire `doctor` subcommand** — in `cmd/aether/main.go`:
add case in the switch (after `"plugins"`):
```go
	case "doctor":
		if installer.RunDoctor() > 0 {
			os.Exit(2)
		}
```
and add `doctor      Verify Aether is activated on the live session` to the Commands list in `printUsage()`.

- [ ] **Step 6: Build + run live**

Run: `go build -o aether ./cmd/aether && ./aether doctor`
Expected: prints the table. (Before later tasks, `widgetStyle` may show `Klassy` until Task 5 runs install, and `blurEffect` shows missing until Phase P1 — that's correct.)

- [ ] **Step 7: Commit**
```bash
git add internal/installer/doctor.go internal/installer/doctor_test.go cmd/aether/main.go
git commit -m "feat: aether doctor — live activation diff (regression guard)"
```

---

### Task 5: Run full install + verify P0 on the live desktop (empirical)

**Files:** none (verification task).

**Interfaces:** consumes everything from Tasks 1–4.

- [ ] **Step 1: Baseline screenshot of System Settings (separators visible)**
```bash
systemsettings &>/dev/null & sleep 4
spectacle -a -b -n -o /tmp/aether-verify/p0-systemsettings-before.png 2>/dev/null
```
Read `/tmp/aether-verify/p0-systemsettings-before.png` and note current separators/style.

- [ ] **Step 2: Build + install**
```bash
go build -o aether ./cmd/aether && ./aether install
```
Expected: completes; prints "Run 'aether doctor'".

- [ ] **Step 3: Reload Qt apps** — close & reopen System Settings (Kvantum is read at app start):
```bash
killall systemsettings 2>/dev/null; sleep 1; systemsettings &>/dev/null & sleep 4
spectacle -a -b -n -o /tmp/aether-verify/p0-systemsettings-after.png 2>/dev/null
```

- [ ] **Step 4: Verify** — Read `p0-systemsettings-after.png`. Acceptance: the window now uses the Kvantum (Aether) style (rounded, dark, fewer/no hard separators) vs the before shot. Run `./aether doctor` — `widgetStyle`, `colorScheme`, `plasmaTheme`, `decoration`, `kvantumTheme`, `gtkTheme` all `✓` (blurEffect may still be missing — fixed in P1).

- [ ] **Step 5: Commit verification artifacts note** (screenshots live in /tmp, not committed; record result in the task log only). No code commit.

---

## Phase P1 — Anti-aliased corners + frosted-glass blur

*Outcome: smooth (non-jagged) rounded corners + visible frosted glass on windows/panels/menus.*

### Task 6: Dependency auto-install (`EnsurePackages`, `--no-deps`, `--dry-run`)

**Files:**
- Create: `internal/installer/deps.go`
- Create: `internal/installer/deps_test.go`
- Modify: `cmd/aether/main.go` (`cmdInstall` flags + call)

**Interfaces:**
- Produces: `func MissingPackages(installed map[string]bool, required []string) []string` (pure, testable).
- Produces: `func PackageInstalled(pkg string) bool` (runs `pacman -Q pkg`).
- Produces: `func InstallPackages(pkgs []string, dryRun bool) error` (detects `paru`/`yay`, falls back to `pacman -S --needed`; prints the command; runs it so the user can enter sudo/AUR prompts).
- Produces: `func EnsurePackages(required []string, noDeps, dryRun bool) error`.

- [ ] **Step 1: Write the failing test**

Create `internal/installer/deps_test.go`:
```go
package installer

import (
	"reflect"
	"testing"
)

func TestMissingPackagesReturnsOnlyAbsent(t *testing.T) {
	installed := map[string]bool{"kvantum": true, "klassy": true}
	required := []string{"kvantum", "kwin-effects-glass-git", "klassy"}
	got := MissingPackages(installed, required)
	want := []string{"kwin-effects-glass-git"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestMissingPackagesEmptyWhenAllPresent(t *testing.T) {
	installed := map[string]bool{"a": true, "b": true}
	if got := MissingPackages(installed, []string{"a", "b"}); len(got) != 0 {
		t.Fatalf("expected none, got %v", got)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/installer/ -run TestMissingPackages -v`
Expected: FAIL — `undefined: MissingPackages`.

- [ ] **Step 3: Implement `deps.go`**

Create `internal/installer/deps.go`:
```go
package installer

import (
	"fmt"
	"os"
	"os/exec"
)

// MissingPackages returns required packages not present in installed.
func MissingPackages(installed map[string]bool, required []string) []string {
	var out []string
	for _, p := range required {
		if !installed[p] {
			out = append(out, p)
		}
	}
	return out
}

// PackageInstalled reports whether pacman knows pkg as installed.
func PackageInstalled(pkg string) bool {
	return exec.Command("pacman", "-Q", pkg).Run() == nil
}

func aurHelper() string {
	for _, h := range []string{"paru", "yay"} {
		if _, err := exec.LookPath(h); err == nil {
			return h
		}
	}
	return ""
}

// InstallPackages installs pkgs via the detected AUR helper (or pacman fallback).
func InstallPackages(pkgs []string, dryRun bool) error {
	if len(pkgs) == 0 {
		return nil
	}
	helper := aurHelper()
	var name string
	var args []string
	if helper != "" {
		name, args = helper, append([]string{"-S", "--needed"}, pkgs...)
	} else {
		name, args = "sudo", append([]string{"pacman", "-S", "--needed"}, pkgs...)
	}
	fmt.Printf("  installing: %s %v\n", name, args)
	if dryRun {
		return nil
	}
	cmd := exec.Command(name, args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}

// EnsurePackages installs any missing required packages unless noDeps.
func EnsurePackages(required []string, noDeps, dryRun bool) error {
	installed := map[string]bool{}
	for _, p := range required {
		installed[p] = PackageInstalled(p)
	}
	missing := MissingPackages(installed, required)
	if len(missing) == 0 {
		fmt.Println("  all dependencies present")
		return nil
	}
	if noDeps {
		fmt.Printf("  --no-deps: missing %v (install manually)\n", missing)
		return nil
	}
	return InstallPackages(missing, dryRun)
}
```

- [ ] **Step 4: Wire flags + call into `cmdInstall`** — add to the flag set:
```go
	noDeps := fs.Bool("no-deps", false, "skip automatic dependency installation")
	dryRun := fs.Bool("dry-run", false, "print actions without changing anything")
```
After plugin selection / before "Building...", add:
```go
	fmt.Println("Checking dependencies...")
	required := []string{"kvantum"}
	if blurPlugin.Name == "forceblur" || *blurFlag == "" {
		required = append(required, "kwin-effects-glass-git")
	}
	if err := installer.EnsurePackages(required, *noDeps, *dryRun); err != nil {
		fmt.Fprintf(os.Stderr, "  warning: deps: %v\n", err)
	}
```

- [ ] **Step 5: Run tests + build**

Run: `go test ./... && go build -o aether ./cmd/aether`
Expected: PASS, clean.

- [ ] **Step 6: Commit**
```bash
git add internal/installer/deps.go internal/installer/deps_test.go cmd/aether/main.go
git commit -m "feat: EnsurePackages — auto-install deps via paru/yay/pacman (--no-deps/--dry-run)"
```

---

### Task 7: Install the Better-Blur effect for Plasma 6.6 (empirical)

**Files:** none (system install; the package name is codified in Task 6's `required`).

**Interfaces:** consumes `EnsurePackages`.

- [ ] **Step 1: Install primary candidate**
```bash
paru -S --needed kwin-effects-glass-git
```
If it fails to build against 6.6.5, try the fallback:
```bash
paru -S --needed kwin-effects-better-blur-dx
```

- [ ] **Step 2: Verify the effect binary is present**
```bash
find /usr/lib -iname '*glass*' -o -iname '*forceblur*' -o -iname '*betterblur*' 2>/dev/null | grep -i kwin
./aether doctor   # "Blur effect installed" should now be ✓
```
Expected: a `.so` is found and doctor shows blurEffect present.

- [ ] **Step 3: Record** which package built successfully (note in task log; it must match `required` in `deps.go` — if the fallback was needed, update `deps.go` Task 6 `required` to the working package and amend that area, then `go test ./...`).

- [ ] **Step 4: Commit (only if deps.go package name changed)**
```bash
git add internal/installer/deps.go
git commit -m "fix: pin working Better-Blur package for Plasma 6.6.5"
```

---

### Task 8: Configure the effect (AA corners r=12, disable built-in blur, purge orphan) — discover keys then codify

**Files:**
- Modify: `src/kwin/kwinrc-patch`
- (verification only otherwise)

**Interfaces:** consumes `ApplyKWinPatch(path)` (already applies `kwinrc-patch` via kwriteconfig6).

- [ ] **Step 1: Enable Better-Blur, disable built-in blur via the KCM once** — open System Settings → Desktop Effects, disable "Blur", enable "Better Blur"; open its settings and set: rounded corners ON, **anti-aliasing ON**, window radius **12**, dock radius **16**, blur strength medium, and add force-blur window classes for `systemsettings`, `org.kde.dolphin`, `konsole`. Apply.

- [ ] **Step 2: Capture the exact keys the KCM wrote**
```bash
awk '/^\[Effect-blur\]|^\[Effect-forceblur\]|^\[Effect-glass\]/{p=1} /^\[/{if($0 !~ /Effect-(blur|forceblur|glass)/) p=0} p' ~/.config/kwinrc
grep -niE 'blur|roundcorner' ~/.config/kwinrc
```
Note the exact group name (the fork reuses `[Effect-blur]`) and key names for radius/AA/strength/window-classes.

- [ ] **Step 3: Codify into `src/kwin/kwinrc-patch`** — rewrite the blur/plugins section using the captured keys. Set the built-in blur off, the fork on, radius 12, AA on, and remove the orphan group. The `[Plugins]` + `[Effect-*]` section becomes (adjust key names to what Step 2 revealed; example shape):
```
[Plugins]
blurEnabled=false
forceblurEnabled=true
roundcornersEnabled=false
overviewEnabled=true
slideEnabled=true
wobblywindowsEnabled=false

[Effect-blur]
BlurStrength=12
NoiseStrength=0
RoundCorners=true
RoundCornersAntialiasing=true
RoundCornersRadius=12
MenuCornerRadius=10
DockCornerRadius=16
WindowClasses=systemsettings,org.kde.dolphin,konsole
```

- [ ] **Step 4: Remove the orphan effect group from live kwinrc**
```bash
kwriteconfig6 --file kwinrc --group Effect-roundcorners --key Enabled --delete 2>/dev/null
kwriteconfig6 --file kwinrc --group Effect-roundcorners --key Radius --delete 2>/dev/null
```

- [ ] **Step 5: Apply + reload + screenshot**
```bash
./aether install
qdbus6 org.kde.KWin /KWin reconfigure
sleep 1; spectacle -b -n -f -o /tmp/aether-verify/p1-corners-blur.png 2>/dev/null
```
Read `/tmp/aether-verify/p1-corners-blur.png`. Acceptance: window corners are **smooth (no jaggies)** and there is visible blur where a window overlaps the wallpaper/another window. If corners still alias under fractional scaling, note the scale (`kscreen-doctor -o`) and document the caveat.

- [ ] **Step 6: Commit**
```bash
git add src/kwin/kwinrc-patch
git commit -m "feat: configure Better-Blur — AA corners r=12, frosted glass, purge orphan roundcorners"
```

---

### Task 9: Make surfaces translucent so blur is visible

**Files:**
- Modify: `tokens/semantic/dark.json` and/or `config/` (panel/window opacity ~0.88)
- Modify: `src/klassy/Aether-Dark.kcsrc.tmpl` (`BackgroundOpacity` already token-driven — confirm ~88)
- Verify: `src/plasma-theme/translucent/widgets/panel-background.svg.tmpl`, Kvantum translucency in `src/kvantum/Aether-Dark/Aether.kvconfig.tmpl`

**Interfaces:** consumes the token pipeline; produces translucent panel/menu/window backgrounds at ~85–90% opacity.

- [ ] **Step 1: Confirm/Set opacity tokens** — ensure `window.opacity`/panel/menu opacity resolve to ~`0.88` (medium frost). Inspect: `./aether tokens -show | grep -iE 'opacity'`. If a panel/menu opacity token is missing or 1.0, set it in `config/user.json` to `0.88`.

- [ ] **Step 2: Ensure Kvantum requests translucency + blur** — in `src/kvantum/Aether-Dark/Aether.kvconfig.tmpl` `[General]`, confirm `translucent_windows=true`, `blurring=true`, `composite=true`, and `reduce_menu_opacity`/`menu_opacity` ~88. If absent, add them.

- [ ] **Step 3: Rebuild + reinstall + reload + screenshot**
```bash
./aether install && qdbus6 org.kde.KWin /KWin reconfigure
killall systemsettings 2>/dev/null; sleep 1; systemsettings &>/dev/null & sleep 4
spectacle -a -b -n -o /tmp/aether-verify/p1-translucent.png 2>/dev/null
```
Read it. Acceptance: System Settings / menus show a frosted-glass background (wallpaper softly blurred behind), still readable.

- [ ] **Step 4: Commit**
```bash
git add tokens/ config/ src/kvantum/ src/klassy/
git commit -m "feat: medium-frost translucency for Kvantum/Plasma/Klassy so blur is visible"
```

---

## Phase P2 — Visual unification

### Task 10: Reconcile radius tokens to one concentric scale

**Files:**
- Modify: `tokens/primitive/scale.json` (radius block)
- Modify: `config/user.json` (radius.window override → 12)
- Test: `internal/tokens/resolver_test.go` (add a radius-consistency test) or a new `internal/tokens/radius_test.go`

**Interfaces:** produces resolved `radius.window=12`, `radius.md=10`, `radius.sm=7`, `radius.notify=8`, dock radius `16` consumed by Klassy/Kvantum/Plasma/effect.

- [ ] **Step 1: Write the failing test**

Create `internal/tokens/radius_test.go`:
```go
package tokens

import "testing"

func TestConcentricRadiusScale(t *testing.T) {
	raw, err := Load("../../tokens", "dark", "blue")
	if err != nil { t.Fatal(err) }
	cfg, _ := LoadConfig("../../config", "", nil)
	res, err := Resolve(MergeOverrides(raw, cfg))
	if err != nil { t.Fatal(err) }
	want := map[string]string{
		"radius.window": "12", "radius.md": "10", "radius.sm": "7",
	}
	for k, v := range want {
		if res[k] != v {
			t.Errorf("%s = %q, want %q", k, res[k], v)
		}
	}
	// concentric: window >= md >= sm
	if !(res["radius.window"] >= res["radius.md"]) {
		t.Errorf("non-concentric: window %s < md %s", res["radius.window"], res["radius.md"])
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/tokens/ -run TestConcentricRadius -v`
Expected: FAIL (current `radius.sm=6`, and `user.json` likely forces window=16).

- [ ] **Step 3: Edit tokens** — in `tokens/primitive/scale.json` set radius `sm:7`, `md:10`, `lg:14`, `xl:18`, `window:12`; keep `full:9999`. In `config/user.json` set `radius.window` to `12` (was 16). Confirm `radius.notify` (tooltip) resolves to `8` — if defined elsewhere, set 8.

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/tokens/ -run TestConcentricRadius -v` → PASS. Then `go test ./...`.

- [ ] **Step 5: Rebuild + reinstall + reload + screenshot** — verify Klassy corner (12) matches effect corner (12), no double-arc:
```bash
./aether install && qdbus6 org.kde.KWin /KWin reconfigure
sleep 1; spectacle -b -n -f -o /tmp/aether-verify/p2-radius.png 2>/dev/null
```
Read it; acceptance: one consistent corner radius across decoration + content.

- [ ] **Step 6: Commit**
```bash
git add tokens/primitive/scale.json config/user.json internal/tokens/radius_test.go
git commit -m "feat: unify radius to concentric scale (window12/card10/input7/tooltip8/dock16)"
```

---

### Task 11: Eliminate Qt separators (System Settings, Dolphin, Kate)

**Files:**
- Modify: `templates/color-scheme.colors.tmpl` (Header/ViewSeparator groups)
- Modify: `src/kvantum/Aether-Dark/Aether.kvconfig.tmpl` (toolbar/statusbar/menubar no frame — verify from commit 6c635c7)

**Interfaces:** produces a color scheme where header/separator colors equal the background so Kirigami/Breeze draw no visible divider; Kvantum draws no toolbar/header frames.

- [ ] **Step 1: Baseline** — `spectacle -a -b -n -o /tmp/aether-verify/p2-sep-before.png` of System Settings sidebar; Read it; note divider lines.

- [ ] **Step 2: Edit color scheme** — in `templates/color-scheme.colors.tmpl` ensure `[Colors:Header][Inactive]` background = window background, and any `ViewSeparator`/`decoration` separator color = background (or set `[Colors:Window] Separator` to match). Use existing token refs (`background.base`/`surface.sidebar`) so it stays themed.

- [ ] **Step 3: Confirm Kvantum no-frame** — verify `Aether.kvconfig.tmpl` has `[Toolbar] frame=false`, `[MenuBar]`/`[StatusBar]` no frame, `group_toolbar_buttons` as designed; if a hard `[GenericFrame]`/`[Separator]` still draws, set its frame off.

- [ ] **Step 4: Rebuild + reinstall + reopen + screenshot**
```bash
./aether install
killall systemsettings 2>/dev/null; sleep 1; systemsettings &>/dev/null & sleep 4
spectacle -a -b -n -o /tmp/aether-verify/p2-sep-after.png 2>/dev/null
```
Read before/after. Acceptance: sidebar/header divider lines gone (unified panel look) while content remains legible.

- [ ] **Step 5: Commit**
```bash
git add templates/color-scheme.colors.tmpl src/kvantum/
git commit -m "feat: eliminate Qt header/sidebar separators for unified macOS/GNOME panels"
```

---

### Task 12: Titlebar polish — no underline, balanced icon margin, circular buttons (verify)

**Files:**
- Modify: `src/klassy/Aether-Dark.kcsrc.tmpl` (`InternalSpacingLeft/Right`, icon padding)

**Interfaces:** produces a titlebar with no separator underline, balanced app-icon margin, confirmed circular traffic-light buttons.

- [ ] **Step 1: Screenshot a single app titlebar up close**
```bash
konsole &>/dev/null & sleep 3
spectacle -a -b -n -o /tmp/aether-verify/p2-titlebar-before.png 2>/dev/null
```
Read it; confirm whether underline/non-circular buttons persist after the P0/P1 reconfigures.

- [ ] **Step 2: Tune spacing** — in `Aether-Dark.kcsrc.tmpl`, set `InternalSpacingLeft`/`InternalSpacingRight` from a spacing token (e.g. 10–12) so the app icon isn't cramped; keep `DrawTitleBarSeparator=false`, `ButtonShape=Circle`, `ButtonSize` from token.

- [ ] **Step 3: Rebuild + reinstall + reload decoration**
```bash
./aether install && qdbus6 org.kde.KWin /KWin reconfigure
killall konsole 2>/dev/null; sleep 1; konsole &>/dev/null & sleep 3
spectacle -a -b -n -o /tmp/aether-verify/p2-titlebar-after.png 2>/dev/null
```
Read it. Acceptance: no underline, circular buttons, comfortable icon margin.

- [ ] **Step 4: Commit**
```bash
git add src/klassy/Aether-Dark.kcsrc.tmpl tokens/ config/
git commit -m "feat: titlebar polish — balanced icon margin, confirmed no-underline + circular buttons"
```

---

### Task 13: macOS floating, centered, enlarged dock

**Files:**
- Modify: `src/look-and-feel/contents/layouts/org.kde.plasma.desktop-layout.js` (dock panel definition)
- Create: `internal/installer/dock.go` (idempotent appletsrc patch for the running session)
- Create: `internal/installer/dock_test.go`
- Modify: `cmd/aether/main.go` (call dock setup when dock strategy = plasma; add `--no-dock`)

**Interfaces:**
- Produces: `func DockPanelConfig() map[string]string` (pure: thickness/iconsize/floating/alignment values, testable).
- Produces: `func ApplyDock(dryRun bool) error` (writes panel General keys for the existing horizontal panel via kwriteconfig6 to `plasma-org.kde.plasma.desktop-appletsrc`; backs up first).

- [ ] **Step 1: Write the failing test**

Create `internal/installer/dock_test.go`:
```go
package installer

import "testing"

func TestDockPanelConfigFloatingEnlarged(t *testing.T) {
	c := DockPanelConfig()
	if c["floating"] != "1" {
		t.Errorf("floating=%q want 1", c["floating"])
	}
	if c["thickness"] != "60" {
		t.Errorf("thickness=%q want 60", c["thickness"])
	}
	if c["iconSize"] != "48" {
		t.Errorf("iconSize=%q want 48", c["iconSize"])
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/installer/ -run TestDockPanelConfig -v`
Expected: FAIL — `undefined: DockPanelConfig`.

- [ ] **Step 3: Implement `dock.go`**

Create `internal/installer/dock.go`:
```go
package installer

import (
	"fmt"
	"os"
	"path/filepath"
)

// DockPanelConfig returns the macOS-style floating dock parameters.
func DockPanelConfig() map[string]string {
	return map[string]string{
		"floating":  "1",
		"thickness": "60",
		"iconSize":  "48",
		"alignment": "center",
	}
}

// ApplyDock makes the primary horizontal panel a floating, centered, enlarged dock.
// It backs up appletsrc, then patches panel General keys. Idempotent.
func ApplyDock(dryRun bool) error {
	home, _ := os.UserHomeDir()
	rc := filepath.Join(home, ".config", "plasma-org.kde.plasma.desktop-appletsrc")
	if dryRun {
		fmt.Printf("  [dry-run] would patch dock in %s with %v\n", rc, DockPanelConfig())
		return nil
	}
	if data, err := os.ReadFile(rc); err == nil {
		_ = os.WriteFile(rc+".aether.bak", data, 0644)
	}
	c := DockPanelConfig()
	// The panel containment is formfactor=2; set its floating + thickness.
	// Containment id is discovered by the caller comment below; we set the
	// well-known General keys that Plasma reads for panel thickness/floating.
	_ = runCmd("kwriteconfig6", "--file", rc, "--group", "Containments", "--group", "PANELID", "--group", "General", "--key", "floating", c["floating"])
	fmt.Println("  dock: set floating/centered/enlarged (restart plasmashell to apply)")
	return nil
}
```
NOTE for implementer: the panel containment id is dynamic (live session showed `[Containments][46] formfactor=2`). The robust approach is to express the dock in the look-and-feel `layout.js` (Step 4) so a fresh apply via `plasma-apply-lookandfeel` builds it correctly; `ApplyDock` is the best-effort live patch. Resolve `PANELID` by reading the appletsrc for the `formfactor=2` containment, or prefer the layout.js path.

- [ ] **Step 4: Express the dock in `layout.js`** — edit `src/look-and-feel/contents/layouts/org.kde.plasma.desktop-layout.js` so the bottom panel is created with: `panel.location = "bottom"`, `panel.height = 60`, floating enabled, an `org.kde.plasma.icontasks` (Icons-Only Task Manager) widget with `iconSize` tuned, centered. (Follow Plasma's JS layout API already used in the file.)

- [ ] **Step 5: Wire `--no-dock` + call** — in `cmdInstall`, add `noDock := fs.Bool("no-dock", false, "skip dock layout")`; when `dockPlugin.Name == "plasma" && !*noDock`, call `installer.ApplyDock(*dryRun)`; then `runCmd("plasmashell", "--replace")` in the background or instruct restart.

- [ ] **Step 6: Run tests + build**

Run: `go test ./... && go build -o aether ./cmd/aether`
Expected: PASS, clean.

- [ ] **Step 7: Apply + restart shell + screenshot**
```bash
./aether install
kquitapp6 plasmashell 2>/dev/null; sleep 1; kstart plasmashell &>/dev/null & sleep 5
spectacle -b -n -f -o /tmp/aether-verify/p2-dock.png 2>/dev/null
```
Read it. Acceptance: a floating, centered, enlarged dock with blur + rounded corners. (If the live patch can't relocate the panel cleanly, the layout.js path applies on next `plasma-apply-lookandfeel`; document which path worked.)

- [ ] **Step 8: Commit**
```bash
git add internal/installer/dock.go internal/installer/dock_test.go src/look-and-feel/ cmd/aether/main.go
git commit -m "feat: macOS floating centered enlarged dock (layout.js + idempotent live patch)"
```

---

## Phase P3 — Docs, doctor surfacing, session record

### Task 14: Reconcile README with reality

**Files:**
- Modify: `README.md`

**Interfaces:** none.

- [ ] **Step 1: Rewrite the install/activation section** — document the one-command flow (`aether install`), the auto-installed dependency (`kwin-effects-glass-git`), `aether doctor`, `--no-deps`/`--dry-run`/`--no-dock`. Remove obsolete manual steps (Klassy "Import Preset", manual `cp` for SDDM where automated, the wrong `~/.config/klassy-aether-dark.kcsrc` import claim). State the only manual touchpoints: sudo password + occasional logout.

- [ ] **Step 2: Document the verified design language** — radius scale, medium-frost blur, dock, Plasma 6.6/Wayland requirement, and the Better-Blur effect dependency + fractional-scaling caveat (if found in Task 8).

- [ ] **Step 3: Commit**
```bash
git add README.md
git commit -m "docs: reconcile README with automated install + Better-Blur + doctor"
```

---

### Task 15: Update memory + session handoff

**Files:**
- Modify: `memory/project_aether.md` (via the memory dir at `~/.claude/projects/.../memory/`)
- Modify: `.remember/remember.md`

**Interfaces:** none.

- [ ] **Step 1: Update project memory** — record the root cause (build≠apply≠activate), the activation fixes (widgetStyle=kvantum, GTK, dependency install, Better-Blur for 6.6, dock), the new `aether doctor` command, and the verified design anchors. Remove/repair any stale claims (e.g., "forceblur P6-incompatible" — correct to "use kwin-effects-glass on 6.6").

- [ ] **Step 2: Write `.remember/remember.md` handoff** — summary of phases completed, screenshots dir, and remaining follow-ups (light-variant re-verify, SDDM live test).

- [ ] **Step 3: Commit**
```bash
git add .remember/
git commit -m "chore: session record — live activation & polish handoff"
```

---

## Self-Review

**Spec coverage:** Goals → tasks: full automation (T2,T3,T6,T13), activation visible (T1,T2,T5), AA corners (T8,T10), frosted glass (T7,T8,T9), eliminate separators (T11), floating dock (T13), titlebar/icon/buttons (T12), doctor (T4), docs (T14), session record (T15). Lifecycle §4a steps map: build (existing), deps (T6), deploy (existing Install + T2 GTK), activate (T1,T2,T8,T13), reload (existing + per-task reconfigure), verify (T4,T5 + every empirical step). All spec sections covered.

**Placeholder scan:** No "TBD"/"handle edge cases". Two intentional discovery steps (T7 working package, T8 exact effect keys) give the **exact commands** to obtain the values rather than guessing — this is required because the package's keys live on an external wiki and 6.6 compatibility must be confirmed empirically. The `PANELID` in T13 is explicitly flagged with the resolution method and the preferred layout.js fallback.

**Type consistency:** `BaseActivationKeys() [][4]string` (T1) consumed only in `ApplySystemSettings`. `Check`/`Diagnose`/`ReadLiveState`/`RunDoctor` (T4) consistent. `MissingPackages`/`InstallPackages`/`EnsurePackages` (T6) consistent and used in main. `DockPanelConfig`/`ApplyDock` (T13) consistent. `ActivateGTK`/`gtkSettingsINI` (T2) consistent. No signature drift.
