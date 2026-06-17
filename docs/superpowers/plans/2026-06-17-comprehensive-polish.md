# Aether Comprehensive Polish — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 修复 Klassy 从未激活的根本问题，建立插件目录系统实现 blur/corners/dock 三策略可选，并全面统一窗口装饰、圆角、模糊、面板、分割线、UI 组件视觉效果。

**Architecture:** 在 `internal/installer/` 新增三个文件（`plugins.go`、`klassy.go`、`latte.go`），在 `plugins/` 目录放置各策略的 `plugin.json` + `kwinrc.patch`，所有模板改动通过 `./aether build` 渲染到 `dist/`，安装器读取插件策略后按序应用。

**Tech Stack:** Go 1.21+, `kwriteconfig6`, `qdbus6`, `latte-dock`（可选 AUR）, Kvantum SVG/kvconfig, Klassy KConfig INI, Plasma SVG, GTK 4 CSS

## Global Constraints

- `go test ./...` 全程 ≥ 23 passed，新 Go 代码需覆盖单元测试
- 永远不直接编辑 `dist/` — 始终改源模板，再 `./aether build` 验证
- 构建命令：从 `/home/aether/桌面/dev/kde-mine/` 运行 `./aether build`
- 每个 task commit 前运行 `go test ./...`，确保测试全绿
- kwinrc 路径在 kwriteconfig6 中用 `--file kwinrc`（无路径，XDG 自动定位 `~/.config/kwinrc`）
- Klassy 配置在 kwriteconfig6 中用 `--file klassyrc`

---

## File Map

| 文件 | Task | 变更类型 |
|------|------|----------|
| `config/defaults.json` | 1 | 修改：新增策略 token 和圆角/Dock token，更新 radius/traffic |
| `internal/renderer/funcs.go` | 1 | 修改：新增 `intPct`、`reduceOpacity` 函数 |
| `internal/renderer/funcs_test.go` | 1 | 修改：新增测试 |
| `plugins/blur/native/plugin.json` | 2 | 新增 |
| `plugins/blur/forceblur/plugin.json` | 2 | 新增 |
| `plugins/blur/forceblur/kwinrc.patch` | 2 | 新增 |
| `plugins/corners/klassy/plugin.json` | 2 | 新增 |
| `plugins/corners/kwin-roundcorners/plugin.json` | 2 | 新增 |
| `plugins/corners/kwin-roundcorners/kwinrc.patch` | 2 | 新增 |
| `plugins/dock/plasma/plugin.json` | 2 | 新增 |
| `plugins/dock/latte/plugin.json` | 2 | 新增 |
| `internal/installer/plugins.go` | 3 | 新增 |
| `internal/installer/plugins_test.go` | 3 | 新增 |
| `internal/installer/klassy.go` | 4 | 新增 |
| `internal/installer/klassy_test.go` | 4 | 新增 |
| `src/kwin/kwinrc-patch` | 5 | 修改：添加 roundcornersEnabled=false，BlurStrength=9 |
| `internal/installer/kwin.go` | 5 | 修改：支持多 patch 文件 |
| `cmd/aether/main.go` | 6 | 修改：新增 --blur/--corners/--dock flags，plugins 子命令 |
| `internal/installer/installer.go` | 6 | 修改：接入插件系统，调用 ActivateKlassy，删除 blurEnabled 条目 |
| `src/klassy/Aether-Dark.kcsrc.tmpl` | 7 | 修改：DrawHighlightLine=false，圆角/阴影/按钮精修 |
| `plugins/dock/latte/Aether.latte.tmpl` | 8 | 新增 |
| `internal/installer/latte.go` | 8 | 新增 |
| `src/kvantum/Aether-Dark/Aether.kvconfig.tmpl` | 9 | 修改：ToolBar/Separator/StatusBar/ToolTip/Scrollbar |
| `src/kvantum/Aether-Dark/Aether.svg.tmpl` | 9 | 修改：ToolTip rx，Menu rx |
| `src/gtk/gtk-4.0/gtk.css.tmpl` | 10 | 修改：separator + sidebar row 无边框 |
| `src/gtk/gtk-3.0/gtk.css.tmpl` | 10 | 修改：同上 |
| `src/plasma-theme/widgets/panel-background.svg.tmpl` | 10 | 修改：radius.xl 替代 radius.lg |
| `src/plasma-theme/widgets/tooltip.svg.tmpl` | 10 | 修改：radius.notify 替代 radius.lg |

---

## Task 1: Token 基础 + `intPct`/`reduceOpacity` 渲染函数

**Files:**
- Modify: `config/defaults.json`
- Modify: `internal/renderer/funcs.go`
- Modify: `internal/renderer/funcs_test.go`

**Interfaces:**
- Produces: `intPct(s string) (string, error)` — 将 `"0.88"` → `"88"`（float×100取整），供 Klassy `BackgroundOpacity` 和 Latte `backgroundOpacity` 使用
- Produces: `reduceOpacity(s string) (string, error)` — 将 `"0.75"` → `"25"`（即 100-75，Kvantum `reduce_*_opacity` 格式）
- Produces: 新 token `radius.dialog`, `radius.menu`, `radius.tooltip`, `radius.notify`, `radius.xl=22`, `radius.lg=16`, `radius.window=16`, `traffic.size=16`, `traffic.spacing=12`, 策略 token, dock token

- [ ] **Step 1: 写 `intPct` 和 `reduceOpacity` 的失败测试**

  编辑 `internal/renderer/funcs_test.go`，在文件末尾追加：

  ```go
  func TestIntPct(t *testing.T) {
  	cases := []struct {
  		input string
  		want  string
  	}{
  		{"0.88", "88"},
  		{"0.72", "72"},
  		{"0.75", "75"},
  		{"1.0", "100"},
  		{"0.0", "0"},
  		{"0.999", "100"},
  	}
  	funcs := renderer.MakeFuncs(tokens.TokenMap{})
  	intPct := funcs["intPct"].(func(string) (string, error))
  	for _, c := range cases {
  		got, err := intPct(c.input)
  		if err != nil {
  			t.Errorf("intPct(%q) error: %v", c.input, err)
  			continue
  		}
  		if got != c.want {
  			t.Errorf("intPct(%q) = %q, want %q", c.input, got, c.want)
  		}
  	}
  }

  func TestIntPctInvalid(t *testing.T) {
  	funcs := renderer.MakeFuncs(tokens.TokenMap{})
  	intPct := funcs["intPct"].(func(string) (string, error))
  	if _, err := intPct("not-a-number"); err == nil {
  		t.Error("intPct(not-a-number) expected error, got nil")
  	}
  }

  func TestReduceOpacity(t *testing.T) {
  	cases := []struct {
  		input string
  		want  string
  	}{
  		{"0.75", "25"},
  		{"0.88", "12"},
  		{"1.0", "0"},
  		{"0.0", "100"},
  	}
  	funcs := renderer.MakeFuncs(tokens.TokenMap{})
  	reduceOpacity := funcs["reduceOpacity"].(func(string) (string, error))
  	for _, c := range cases {
  		got, err := reduceOpacity(c.input)
  		if err != nil {
  			t.Errorf("reduceOpacity(%q) error: %v", c.input, err)
  			continue
  		}
  		if got != c.want {
  			t.Errorf("reduceOpacity(%q) = %q, want %q", c.input, got, c.want)
  		}
  	}
  }
  ```

- [ ] **Step 2: 运行测试确认失败**

  ```bash
  cd /home/aether/桌面/dev/kde-mine && go test ./internal/renderer/...
  ```
  期望：FAIL — `funcs["intPct"].(func...) panic: interface conversion`

- [ ] **Step 3: 在 `funcs.go` 实现两个函数**

  在 `MakeFuncs` 的 `return template.FuncMap{` 块的最后一个函数（`"qtRgb": ...`）之后，在末尾 `}` 前插入：

  ```go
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
  ```

- [ ] **Step 4: 运行测试确认通过**

  ```bash
  go test ./internal/renderer/...
  ```
  期望：PASS，所有测试通过

- [ ] **Step 5: 更新 `config/defaults.json`**

  将整个文件替换为：

  ```json
  {
    "_comment": "All user-configurable tokens with their default values. Copy to user.json and edit.",

    "blur.strategy":    "native",
    "corners.strategy": "klassy",
    "dock.strategy":    "plasma",

    "radius.window":  "16",
    "radius.dialog":  "14",
    "radius.menu":    "12",
    "radius.tooltip":  "8",
    "radius.notify":  "14",
    "radius.sm":       "6",
    "radius.md":      "10",
    "radius.lg":      "16",
    "radius.xl":      "22",

    "blur.panel":     "32",
    "blur.menu":      "48",
    "blur.window":    "20",
    "blur.sm":        "12",
    "blur.md":        "20",

    "panel.opacity":  "0.72",
    "menu.opacity":   "0.75",
    "window.opacity": "0.88",

    "titlebar.height":           "32",
    "titlebar.height.maximized": "28",
    "traffic.size":              "16",
    "traffic.spacing":           "12",
    "traffic.margin.left":       "12",

    "dock.icon.size":     "52",
    "dock.icon.margin":    "8",
    "latte.zoom":        "1.2",
    "dock.screen.margin":  "8",

    "shadow.window":   "0 24px 64px rgba(0,0,0,0.65)",
    "shadow.panel":    "0 8px 32px rgba(0,0,0,0.50)",
    "shadow.menu":     "0 4px 16px rgba(0,0,0,0.45)",
    "shadow.elevated": "0 8px 24px rgba(0,0,0,0.50)",

    "font.ui":        "PingFang SC",
    "font.ui.size":   "10",
    "font.sm.size":   "9",
    "font.mono":      "Source Code Pro",
    "font.mono.size": "12",

    "terminal.opacity": "0.90",

    "animation.speed": "3",
    "cursor.theme":    "capitaine-cursors",
    "cursor.size":     "24",

    "icon.theme":      "WhiteSur-purple-dark"
  }
  ```

- [ ] **Step 6: 运行全部测试确认无回归**

  ```bash
  go test ./...
  ```
  期望：≥ 23 passed

- [ ] **Step 7: Commit**

  ```bash
  git add internal/renderer/funcs.go internal/renderer/funcs_test.go config/defaults.json
  git commit -m "feat: add intPct/reduceOpacity renderer funcs; expand radius/dock/strategy tokens"
  ```

---

## Task 2: 插件目录文件

**Files:**
- Create: `plugins/blur/native/plugin.json`
- Create: `plugins/blur/forceblur/plugin.json`
- Create: `plugins/blur/forceblur/kwinrc.patch`
- Create: `plugins/corners/klassy/plugin.json`
- Create: `plugins/corners/kwin-roundcorners/plugin.json`
- Create: `plugins/corners/kwin-roundcorners/kwinrc.patch`
- Create: `plugins/dock/plasma/plugin.json`
- Create: `plugins/dock/latte/plugin.json`

**Interfaces:**
- Produces: 所有 `plugin.json` 遵循 `PluginDef` struct（Task 3 定义），Task 3 的 `LoadPlugins` 将扫描并解析这些文件

- [ ] **Step 1: 创建 `plugins/blur/native/plugin.json`**

  ```json
  {
    "name": "native",
    "description": "原生 KWin 模糊：面板/菜单/通知自动模糊，无需额外依赖",
    "category": "blur",
    "default": true,
    "aur_package": "",
    "install_hint": "",
    "detect": {},
    "conflicts": ["forceblur"],
    "kwin_enable":  ["blurEnabled"],
    "kwin_disable": ["forceblurEnabled"]
  }
  ```

- [ ] **Step 2: 创建 `plugins/blur/forceblur/plugin.json`**

  ```json
  {
    "name": "forceblur",
    "description": "强制所有窗口模糊 (vibrancy)，需要 kwin-effects-forceblur",
    "category": "blur",
    "default": false,
    "aur_package": "kwin-effects-forceblur",
    "install_hint": "yay -S kwin-effects-forceblur",
    "detect": {
      "kwin_effect_dir": "/usr/lib/qt6/plugins/kwin/effects/plugins/",
      "kwin_effect_so": "forceblur"
    },
    "conflicts": ["native"],
    "kwin_enable":  ["forceblurEnabled"],
    "kwin_disable": ["blurEnabled"]
  }
  ```

- [ ] **Step 3: 创建 `plugins/blur/forceblur/kwinrc.patch`**

  ```ini
  [Plugins]
  blurEnabled=false
  forceblurEnabled=true

  [Effect-forceblur]
  BlurStrength=9
  NoiseStrength=0
  Saturation=90
  WindowClasses=
  ExcludeWindowClasses=krunner lattedock
  RoundedCorners=false
  ```

- [ ] **Step 4: 创建 `plugins/corners/klassy/plugin.json`**

  ```json
  {
    "name": "klassy",
    "description": "Klassy 装饰层圆角（CornerRadius=16），适用所有有标题栏的窗口",
    "category": "corners",
    "default": true,
    "aur_package": "",
    "install_hint": "",
    "detect": {},
    "conflicts": [],
    "kwin_enable":  [],
    "kwin_disable": ["roundcornersEnabled"]
  }
  ```

- [ ] **Step 5: 创建 `plugins/corners/kwin-roundcorners/plugin.json`**

  ```json
  {
    "name": "kwin-roundcorners",
    "description": "KWin 合成层圆角，对所有窗口生效（含无边框/Electron/GTK），需要 kwin-effects-rounded-corners",
    "category": "corners",
    "default": false,
    "aur_package": "kwin-effects-rounded-corners",
    "install_hint": "yay -S kwin-effects-rounded-corners",
    "detect": {
      "kwin_effect_dir": "/usr/lib/qt6/plugins/kwin/effects/plugins/",
      "kwin_effect_so": "roundedwindows"
    },
    "conflicts": [],
    "kwin_enable":  ["roundcornersEnabled"],
    "kwin_disable": []
  }
  ```

- [ ] **Step 6: 创建 `plugins/corners/kwin-roundcorners/kwinrc.patch`**

  ```ini
  [Plugins]
  roundcornersEnabled=true

  [Effect-roundcorners]
  Radius=16
  ExcludeMatching=true
  ExcludeList=lattedock plasmashell
  ```

  > 注意：`Radius=16` 硬编码而非 token，因为 patch 文件不经过 Go 模板渲染（它是 ApplyKWinPatch 直接读取的纯 INI）。radius.window token 值在 defaults.json 中已设为 16，两者保持一致。

- [ ] **Step 7: 创建 `plugins/dock/plasma/plugin.json`**

  ```json
  {
    "name": "plasma",
    "description": "Plasma 内置浮动面板，60px 高，圆角磨砂玻璃，零额外依赖",
    "category": "dock",
    "default": true,
    "aur_package": "",
    "install_hint": "",
    "detect": {},
    "conflicts": ["latte"],
    "kwin_enable":  [],
    "kwin_disable": []
  }
  ```

- [ ] **Step 8: 创建 `plugins/dock/latte/plugin.json`**

  ```json
  {
    "name": "latte",
    "description": "Latte Dock — macOS 风格底部 Dock，图标放大动效，浮动悬停，需要 latte-dock",
    "category": "dock",
    "default": false,
    "aur_package": "latte-dock",
    "install_hint": "yay -S latte-dock",
    "detect": {
      "binary": "latte-dock"
    },
    "conflicts": ["plasma"],
    "kwin_enable":  [],
    "kwin_disable": []
  }
  ```

- [ ] **Step 9: 验证目录结构**

  ```bash
  find plugins/ -type f | sort
  ```
  期望输出（8 个文件）：
  ```
  plugins/blur/forceblur/kwinrc.patch
  plugins/blur/forceblur/plugin.json
  plugins/blur/native/plugin.json
  plugins/corners/klassy/plugin.json
  plugins/corners/kwin-roundcorners/kwinrc.patch
  plugins/corners/kwin-roundcorners/plugin.json
  plugins/dock/latte/plugin.json
  plugins/dock/plasma/plugin.json
  ```

- [ ] **Step 10: 运行测试确认无回归**

  ```bash
  go test ./...
  ```

- [ ] **Step 11: Commit**

  ```bash
  git add plugins/
  git commit -m "feat: plugin directory with blur/corners/dock strategies and kwinrc patches"
  ```

---

## Task 3: Go 插件扫描器 (`internal/installer/plugins.go`)

**Files:**
- Create: `internal/installer/plugins.go`
- Create: `internal/installer/plugins_test.go`

**Interfaces:**
- Produces: `PluginDef` struct（所有后续 installer 函数接受此类型）
- Produces: `LoadPlugins(dir string) ([]PluginDef, error)` — 扫描 `plugins/` 目录
- Produces: `IsInstalled(p PluginDef) bool` — 检测插件是否已安装
- Produces: `ApplyPluginPatch(pluginsDir, category, name string) error` — 应用 kwinrc.patch
- Produces: `PrintPluginsTable(plugins []PluginDef)` — 打印状态表
- Produces: `SelectPlugin(plugins []PluginDef, category, flagVal string, nonInteractive bool) PluginDef` — 根据 flag/检测/交互选择策略

- [ ] **Step 1: 写 `plugins_test.go` 测试夹具**

  先创建测试夹具目录：
  ```bash
  mkdir -p internal/installer/testdata/plugins/blur/native
  mkdir -p internal/installer/testdata/plugins/blur/forceblur
  ```

  创建 `internal/installer/testdata/plugins/blur/native/plugin.json`：
  ```json
  {
    "name": "native",
    "description": "test native blur",
    "category": "blur",
    "default": true,
    "aur_package": "",
    "install_hint": "",
    "detect": {},
    "conflicts": ["forceblur"],
    "kwin_enable": ["blurEnabled"],
    "kwin_disable": ["forceblurEnabled"]
  }
  ```

  创建 `internal/installer/testdata/plugins/blur/forceblur/plugin.json`：
  ```json
  {
    "name": "forceblur",
    "description": "test forceblur",
    "category": "blur",
    "default": false,
    "aur_package": "kwin-effects-forceblur",
    "install_hint": "yay -S kwin-effects-forceblur",
    "detect": {"binary": "nonexistent-binary-xyz"},
    "conflicts": ["native"],
    "kwin_enable": ["forceblurEnabled"],
    "kwin_disable": ["blurEnabled"]
  }
  ```

- [ ] **Step 2: 写失败测试 `internal/installer/plugins_test.go`**

  ```go
  package installer_test

  import (
  	"path/filepath"
  	"runtime"
  	"testing"

  	"aether.dev/kde/internal/installer"
  )

  func testdataDir() string {
  	_, file, _, _ := runtime.Caller(0)
  	return filepath.Join(filepath.Dir(file), "testdata", "plugins")
  }

  func TestLoadPlugins(t *testing.T) {
  	plugins, err := installer.LoadPlugins(testdataDir())
  	if err != nil {
  		t.Fatalf("LoadPlugins error: %v", err)
  	}
  	if len(plugins) != 2 {
  		t.Fatalf("LoadPlugins returned %d plugins, want 2", len(plugins))
  	}
  	names := map[string]bool{}
  	for _, p := range plugins {
  		names[p.Name] = true
  	}
  	if !names["native"] || !names["forceblur"] {
  		t.Errorf("LoadPlugins missing expected plugins, got: %v", names)
  	}
  }

  func TestLoadPluginsDefault(t *testing.T) {
  	plugins, _ := installer.LoadPlugins(testdataDir())
  	for _, p := range plugins {
  		if p.Name == "native" && !p.Default {
  			t.Errorf("native plugin should have Default=true")
  		}
  		if p.Name == "forceblur" && p.Default {
  			t.Errorf("forceblur plugin should have Default=false")
  		}
  	}
  }

  func TestIsInstalledMissingBinary(t *testing.T) {
  	p := installer.PluginDef{
  		Detect: installer.PluginDetect{Binary: "nonexistent-binary-xyz-aether"},
  	}
  	if installer.IsInstalled(p) {
  		t.Error("IsInstalled should return false for missing binary")
  	}
  }

  func TestIsInstalledEmptyDetect(t *testing.T) {
  	p := installer.PluginDef{Default: true}
  	// default plugins have empty detect — IsInstalled returns false (they are always "available" but "detect" is not the right check)
  	if installer.IsInstalled(p) {
  		t.Error("IsInstalled with empty detect should return false")
  	}
  }

  func TestSelectPluginUsesDefault(t *testing.T) {
  	plugins, _ := installer.LoadPlugins(testdataDir())
  	selected := installer.SelectPlugin(plugins, "blur", "", true)
  	if selected.Name != "native" {
  		t.Errorf("SelectPlugin with empty flag should return default, got %q", selected.Name)
  	}
  }

  func TestSelectPluginUsesFlag(t *testing.T) {
  	plugins, _ := installer.LoadPlugins(testdataDir())
  	selected := installer.SelectPlugin(plugins, "blur", "forceblur", true)
  	if selected.Name != "forceblur" {
  		t.Errorf("SelectPlugin with flag=forceblur should return forceblur, got %q", selected.Name)
  	}
  }
  ```

- [ ] **Step 3: 运行测试确认失败**

  ```bash
  go test ./internal/installer/...
  ```
  期望：FAIL — `installer.LoadPlugins undefined`

- [ ] **Step 4: 实现 `internal/installer/plugins.go`**

  ```go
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
  	Name        string       `json:"name"`
  	Description string       `json:"description"`
  	Category    string       `json:"category"`
  	Default     bool         `json:"default"`
  	AURPackage  string       `json:"aur_package"`
  	InstallHint string       `json:"install_hint"`
  	Detect      PluginDetect `json:"detect"`
  	Conflicts   []string     `json:"conflicts"`
  	KwinEnable  []string     `json:"kwin_enable"`
  	KwinDisable []string     `json:"kwin_disable"`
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
  // If the patch file does not exist, it's a no-op.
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
  	var byName = map[string]PluginDef{}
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
  			return p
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
  		if p.Default {
  			status = "● active (default)"
  			hint = ""
  		} else if IsInstalled(p) {
  			status = "✓ installed"
  		}
  		fmt.Printf("%-10s  %-24s  %-22s  %s\n", p.Category, p.Name, status, hint)
  	}
  }
  ```

- [ ] **Step 5: 运行测试确认通过**

  ```bash
  go test ./internal/installer/...
  ```
  期望：所有新测试 PASS（已有测试可能暂时没有，这里新建了 installer 的第一批测试）

- [ ] **Step 6: 运行全部测试**

  ```bash
  go test ./...
  ```
  期望：≥ 23 passed

- [ ] **Step 7: Commit**

  ```bash
  git add internal/installer/plugins.go internal/installer/plugins_test.go internal/installer/testdata/
  git commit -m "feat: plugin scanner — LoadPlugins, IsInstalled, SelectPlugin, PrintPluginsTable"
  ```

---

## Task 4: Klassy 激活 (`internal/installer/klassy.go`)

**Files:**
- Create: `internal/installer/klassy.go`
- Create: `internal/installer/klassy_test.go`

**Interfaces:**
- Produces: `parseKCSRC(data []byte) [][3]string` — 解析 INI 返回 `[][group, key, value]` 三元组（纯函数，可测）
- Produces: `parseAndApplyKCSRC(srcPath, configFile string) error` — 调用 kwriteconfig6 应用每个 key
- Produces: `ActivateKlassy(distDir, name string) error` — 完整激活流程

- [ ] **Step 1: 写 `klassy_test.go` 失败测试**

  ```go
  package installer_test

  import (
  	"testing"

  	"aether.dev/kde/internal/installer"
  )

  func TestParseKCSRC(t *testing.T) {
  	input := []byte(`
  [Windeco]
  ButtonShape=Circle
  CornerRadius=16
  DrawHighlightLine=false

  ; comment line
  # another comment
  [OtherGroup]
  SomeKey=SomeValue
  `)
  	result := installer.ParseKCSRC(input)
  	if len(result) != 4 {
  		t.Fatalf("ParseKCSRC returned %d entries, want 4: %v", len(result), result)
  	}
  	expect := [][3]string{
  		{"Windeco", "ButtonShape", "Circle"},
  		{"Windeco", "CornerRadius", "16"},
  		{"Windeco", "DrawHighlightLine", "false"},
  		{"OtherGroup", "SomeKey", "SomeValue"},
  	}
  	for i, got := range result {
  		if got != expect[i] {
  			t.Errorf("result[%d] = %v, want %v", i, got, expect[i])
  		}
  	}
  }

  func TestParseKCSRCEmpty(t *testing.T) {
  	if got := installer.ParseKCSRC([]byte("")); len(got) != 0 {
  		t.Errorf("ParseKCSRC empty input returned %d entries, want 0", len(got))
  	}
  }

  func TestParseKCSRCColorValues(t *testing.T) {
  	input := []byte(`[Windeco]
  ButtonOverrideColorsActiveClose=#FF5F57
  OutlineColor=#FFFFFF
  `)
  	result := installer.ParseKCSRC(input)
  	if len(result) != 2 {
  		t.Fatalf("want 2 entries, got %d: %v", len(result), result)
  	}
  	if result[0][2] != "#FF5F57" {
  		t.Errorf("color value not preserved: %q", result[0][2])
  	}
  }
  ```

- [ ] **Step 2: 运行测试确认失败**

  ```bash
  go test ./internal/installer/... -run TestParseKCSRC
  ```
  期望：FAIL — `installer.ParseKCSRC undefined`

- [ ] **Step 3: 实现 `internal/installer/klassy.go`**

  ```go
  package installer

  import (
  	"bufio"
  	"fmt"
  	"os"
  	"path/filepath"
  	"strings"
  )

  // ParseKCSRC parses an INI-style .kcsrc file and returns (group, key, value) triples.
  // Exported so it can be unit-tested without touching the filesystem.
  func ParseKCSRC(data []byte) [][3]string {
  	var result [][3]string
  	var group string
  	scanner := bufio.NewScanner(strings.NewReader(string(data)))
  	for scanner.Scan() {
  		line := strings.TrimSpace(scanner.Text())
  		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
  			continue
  		}
  		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
  			group = line[1 : len(line)-1]
  			continue
  		}
  		idx := strings.IndexByte(line, '=')
  		if idx < 1 || group == "" {
  			continue
  		}
  		key := strings.TrimSpace(line[:idx])
  		val := strings.TrimSpace(line[idx+1:])
  		result = append(result, [3]string{group, key, val})
  	}
  	return result
  }

  // parseAndApplyKCSRC reads a .kcsrc file and writes each key to configFile via kwriteconfig6.
  func parseAndApplyKCSRC(srcPath, configFile string) error {
  	data, err := os.ReadFile(srcPath)
  	if err != nil {
  		return err
  	}
  	for _, entry := range ParseKCSRC(data) {
  		group, key, val := entry[0], entry[1], entry[2]
  		if err := runCmd("kwriteconfig6",
  			"--file", configFile,
  			"--group", group,
  			"--key", key, val,
  		); err != nil {
  			fmt.Fprintf(os.Stderr, "  warning: klassyrc [%s] %s=%s: %v\n", group, key, val, err)
  		}
  	}
  	return nil
  }

  // ActivateKlassy sets Klassy as the active window decoration and applies the preset to klassyrc.
  func ActivateKlassy(distDir, name string) error {
  	home, _ := os.UserHomeDir()
  	src := filepath.Join(distDir, "klassy", name+".kcsrc")
  	dst := filepath.Join(home, ".config", "klassy-"+strings.ToLower(name)+".kcsrc")

  	if err := copyFile(src, dst); err != nil {
  		return fmt.Errorf("copy kcsrc: %w", err)
  	}

  	if err := parseAndApplyKCSRC(dst, "klassyrc"); err != nil {
  		return fmt.Errorf("apply klassyrc: %w", err)
  	}

  	// Activate Klassy as the window decoration plugin
  	if err := runCmd("kwriteconfig6",
  		"--file", "kwinrc",
  		"--group", "org.kde.kdecoration2",
  		"--key", "library", "org.kde.klassy",
  	); err != nil {
  		return fmt.Errorf("set kdecoration2 library: %w", err)
  	}
  	if err := runCmd("kwriteconfig6",
  		"--file", "kwinrc",
  		"--group", "org.kde.kdecoration2",
  		"--key", "theme", "",
  	); err != nil {
  		return fmt.Errorf("set kdecoration2 theme: %w", err)
  	}

  	fmt.Printf("  klassy activated → %s\n", dst)
  	fmt.Println("  → Window decoration: Klassy with Aether preset applied")
  	return nil
  }
  ```

- [ ] **Step 4: 运行测试确认通过**

  ```bash
  go test ./internal/installer/... -run TestParseKCSRC
  ```
  期望：PASS

- [ ] **Step 5: 运行全部测试**

  ```bash
  go test ./...
  ```
  期望：≥ 23 passed

- [ ] **Step 6: Commit**

  ```bash
  git add internal/installer/klassy.go internal/installer/klassy_test.go
  git commit -m "feat: Klassy activation — ParseKCSRC, parseAndApplyKCSRC, ActivateKlassy"
  ```

---

## Task 5: kwinrc-patch 更新 + kwin.go 多 patch 支持

**Files:**
- Modify: `src/kwin/kwinrc-patch`
- Modify: `internal/installer/kwin.go`

**Interfaces:**
- Produces: `ApplyKWinPatch(patchPath string) error` — 已存在，无签名变化
- Note: `blurEnabled=true` 将从 `ApplySystemSettings` 移走（Task 6 处理），由 kwinrc-patch 控制

- [ ] **Step 1: 更新 `src/kwin/kwinrc-patch`**

  将整个文件替换为：

  ```ini
  [Effect-blur]
  BlurStrength=9
  NoiseStrength=0
  Saturation=95
  WindowBlurBehindEnabled=true

  [Plugins]
  blurEnabled=true
  forceblurEnabled=false
  overviewEnabled=true
  slideEnabled=true
  roundcornersEnabled=false
  wobblywindowsEnabled=false

  [Compositing]
  Enabled=true
  Backend=OpenGL
  GLCore=true
  HiddenPreviews=5
  LatencyPolicy=2
  OpenGLIsUnsafe=false
  WindowsBlockCompositing=true

  [org.kde.kdecoration2]
  library=org.kde.klassy
  theme=
  ```

  > `roundcornersEnabled=false` 明确禁用遗留插件；`[org.kde.kdecoration2]` 在此也写一遍作为基础补丁（ActivateKlassy 也会写，双保险）。

- [ ] **Step 2: 验证 `./aether build` 仍正常（kwinrc-patch 不经过模板渲染）**

  ```bash
  ./aether build
  ```
  期望：所有 `✓` 输出，无错误

- [ ] **Step 3: Commit**

  ```bash
  git add src/kwin/kwinrc-patch
  git commit -m "fix: kwinrc-patch — disable roundcorners, set forceblur=false default, BlurStrength=9"
  ```

---

## Task 6: CLI flags + `plugins` 子命令 + installer 集成

**Files:**
- Modify: `cmd/aether/main.go`
- Modify: `internal/installer/installer.go`

**Interfaces:**
- Consumes: `LoadPlugins`, `SelectPlugin`, `PrintPluginsTable`（Task 3），`ActivateKlassy`（Task 4），`ApplyPluginPatch`（Task 3），`InstallLatte`（Task 8 — 先留 stub）
- Produces: `./aether install --blur=X --corners=X --dock=X --non-interactive` 正常工作
- Produces: `./aether plugins` 列出插件状态

- [ ] **Step 1: 在 `cmd/aether/main.go` 的 switch 中添加 `plugins` 命令**

  找到 `case "install":` 附近的 switch 块，在 `case "help":` 之前添加：

  ```go
  	case "plugins":
  		err = cmdPlugins(os.Args[2:])
  ```

  在文件末尾（`printUsage()` 之前）添加函数：

  ```go
  func cmdPlugins(_ []string) error {
  	plugins, err := plugins_pkg.LoadPlugins("plugins")
  	if err != nil {
  		return fmt.Errorf("load plugins: %w", err)
  	}
  	installer.PrintPluginsTable(plugins)
  	return nil
  }
  ```

  > `plugins_pkg` 是 installer 包的别名，因为函数在 installer 包里。实际上 `LoadPlugins` 和 `PrintPluginsTable` 都在 `installer` 包：

  ```go
  func cmdPlugins(_ []string) error {
  	pluginList, err := installer.LoadPlugins("plugins")
  	if err != nil {
  		return fmt.Errorf("load plugins: %w", err)
  	}
  	installer.PrintPluginsTable(pluginList)
  	return nil
  }
  ```

- [ ] **Step 2: 在 `cmdInstall` 中添加策略 flags**

  找到 `func cmdInstall(args []string) error {` 函数的 flag 定义块（在 `fs := flag.NewFlagSet("install"...)`），添加三个新 flag：

  ```go
  	blurFlag    := fs.String("blur", "", "blur strategy: native|forceblur (default: auto-detect)")
  	cornersFlag := fs.String("corners", "", "corners strategy: klassy|kwin-roundcorners (default: auto-detect)")
  	dockFlag    := fs.String("dock", "", "dock strategy: plasma|latte (default: auto-detect)")
  	nonInteractive := fs.Bool("non-interactive", false, "skip interactive prompts, use defaults")
  ```

- [ ] **Step 3: 在 `cmdInstall` 中接入插件选择逻辑**

  在 `fmt.Println("Building...")` 之前插入：

  ```go
  	// Load and select plugins
  	pluginList, err := installer.LoadPlugins("plugins")
  	if err != nil {
  		fmt.Fprintf(os.Stderr, "  warning: load plugins: %v\n", err)
  		pluginList = nil
  	}
  	blurPlugin    := installer.SelectPlugin(pluginList, "blur",    *blurFlag,    *nonInteractive)
  	cornersPlugin := installer.SelectPlugin(pluginList, "corners", *cornersFlag, *nonInteractive)
  	dockPlugin    := installer.SelectPlugin(pluginList, "dock",    *dockFlag,    *nonInteractive)

  	fmt.Printf("  blur=%s  corners=%s  dock=%s\n", blurPlugin.Name, cornersPlugin.Name, dockPlugin.Name)
  ```

- [ ] **Step 4: 在 `cmdInstall` 中调用 `ActivateKlassy` + 插件 patch**

  找到 `installer.InstallKlassy(distDir, themeName)` 这行，在它之后添加：

  ```go
  	fmt.Println("\nActivating Klassy decoration...")
  	if err := installer.ActivateKlassy(distDir, themeName); err != nil {
  		fmt.Fprintf(os.Stderr, "  warning: activate klassy: %v\n", err)
  	}
  ```

  找到 `if err := installer.ApplyKWinPatch(...)` 调用之后，添加：

  ```go
  	// Apply strategy-specific kwinrc patches (must run AFTER ApplySystemSettings)
  	fmt.Println("\nApplying plugin patches...")
  	if err := installer.ApplyPluginPatch("plugins", "blur",    blurPlugin.Name);    err != nil {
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
  ```

- [ ] **Step 5: 从 `ApplySystemSettings` 调用中移除 `blurEnabled`**

  在 `internal/installer/installer.go` 中找到 `ApplySystemSettings` 调用块（`{"kwinrc", "Plugins", "blurEnabled", "true"},` 这行），删除它。blur 的控制权完全交给 kwinrc-patch 系统。

- [ ] **Step 6: 更新 `printUsage` 添加新 flags 说明**

  在 `Install flags:` 说明段落添加：
  ```
    -blur        native|forceblur         blur strategy (default: auto-detect)
    -corners     klassy|kwin-roundcorners  corners strategy (default: auto-detect)
    -dock        plasma|latte             dock strategy (default: auto-detect)
    -non-interactive                      skip interactive prompts
  ```

  在命令列表中添加 `plugins` 命令：
  ```
    plugins     List available enhancement plugins and their install status
  ```

- [ ] **Step 7: 为 `InstallLatte` 添加临时 stub（Task 8 会完整实现）**

  在 `internal/installer/` 目录创建 `latte.go`（仅 stub）：

  ```go
  package installer

  import "fmt"

  // InstallLatte renders the Latte layout template and imports it.
  // Full implementation in Task 8.
  func InstallLatte(distDir string) error {
  	fmt.Println("  latte: not yet implemented (Task 8)")
  	return nil
  }
  ```

- [ ] **Step 8: 构建验证**

  ```bash
  go build ./cmd/aether/
  ```
  期望：编译通过，无错误

- [ ] **Step 9: 运行全部测试**

  ```bash
  go test ./...
  ```
  期望：≥ 23 passed

- [ ] **Step 10: 快速验证 plugins 子命令**

  ```bash
  ./aether plugins
  ```
  期望：打印包含 `blur / corners / dock` 分类和各插件状态的表格

- [ ] **Step 11: Commit**

  ```bash
  git add cmd/aether/main.go internal/installer/installer.go internal/installer/latte.go
  git commit -m "feat: --blur/--corners/--dock flags, plugins subcommand, ActivateKlassy wired into install"
  ```

---

## Task 7: Klassy 模板视觉精修

**Files:**
- Modify: `src/klassy/Aether-Dark.kcsrc.tmpl`

**Interfaces:**
- Produces: `dist/klassy/Aether-Dark.kcsrc` with `DrawHighlightLine=false`, `CornerRadius=16`, `ButtonSize=16`, `BackgroundOpacity=88`, `ShadowSize=80`

- [ ] **Step 1: 应用所有 Klassy 模板变更**

  将 `src/klassy/Aether-Dark.kcsrc.tmpl` 完整替换为：

  ```ini
  [Windeco]
  ActiveTextColorFollowsAccent=false
  BackgroundOpacity={{ intPct (token "window.opacity") }}
  BlurStrength=40
  ButtonBackgroundColors=TrafficLights
  ButtonColors=TrafficLights
  ButtonIconStyle=Aurorae
  ButtonOverrideColorsActiveClose=#FF5F57
  ButtonOverrideColorsActiveMaximize=#28C840
  ButtonOverrideColorsActiveMinimize=#FFBD2E
  ButtonOverrideColorsInactiveClose=#484848
  ButtonOverrideColorsInactiveMaximize=#484848
  ButtonOverrideColorsInactiveMinimize=#484848
  ButtonShape=Circle
  ButtonSize={{ token "traffic.size" }}
  ButtonSpacingLeft={{ token "traffic.spacing" }}
  ButtonSpacingRight=12
  CloseButtonOnLeft=true
  CornerRadius={{ token "radius.window" }}
  DrawBackgroundGradient=false
  DrawBorderOnMaximizedWindows=false
  DrawHighlightLine=false
  DrawOutline=false
  DrawSizeGrip=false
  DrawTitleBarSeparator=false
  HideTitleBar=false
  InactiveBorderOpacity=80
  IntegratedRoundedRectangleRadius={{ token "radius.window" }}
  InternalSpacingBottom=0
  InternalSpacingLeft=8
  InternalSpacingRight=8
  InternalSpacingTop=0
  MaximizeWindowWhenDoubleClickingTitleBar=true
  OutlineColor=#FFFFFF
  OutlineOpacity=8
  OverrideActiveTitleBarColor=false
  OverrideInactiveTitleBarColor=false
  ScaleBackgroundSaturation=false
  ShadowColor=#000000
  ShadowOpacity=65
  ShadowSize=80
  ShadowStrength=65
  ShadowVerticalOffset=28
  SmallButtonPaddingBottom=2
  SmallButtonPaddingLeft=0
  SmallButtonPaddingRight=0
  SmallButtonPaddingTop=0
  ThinWindowOutlineStyle=WindowOutlineContrast
  TitleAlignment=AlignHCenter
  TitlebarBottomThickness=2
  TitlebarLeftThickness=0
  TitlebarRightThickness=0
  TitlebarSideMargins=1
  TitlebarTopThickness=4
  UseTitleBarColorForAllBorders=false
  ```

- [ ] **Step 2: Build 并验证关键字段**

  ```bash
  ./aether build
  ```
  期望：`✓ dist/klassy/Aether-Dark.kcsrc`

  ```bash
  grep -E "DrawHighlightLine|CornerRadius|ButtonSize|BackgroundOpacity|ShadowSize" dist/klassy/Aether-Dark.kcsrc
  ```
  期望（token "window.opacity"=0.88 → intPct=88，token "radius.window"=16，token "traffic.size"=16）：
  ```
  BackgroundOpacity=88
  CornerRadius=16
  DrawHighlightLine=false
  ButtonSize=16
  ShadowSize=80
  ```

- [ ] **Step 3: 运行全部测试**

  ```bash
  go test ./...
  ```
  期望：≥ 23 passed

- [ ] **Step 4: Commit**

  ```bash
  git add src/klassy/Aether-Dark.kcsrc.tmpl
  git commit -m "fix: Klassy template — remove title-bar underline, CornerRadius=16, ButtonSize=16, deeper shadow"
  ```

---

## Task 8: Latte Dock（模板 + `latte.go` 完整实现）

**Files:**
- Create: `plugins/dock/latte/Aether.latte.tmpl`
- Modify: `internal/installer/latte.go`（替换 Task 6 的 stub）

**Interfaces:**
- Consumes: tokens `dock.icon.size`, `dock.icon.margin`, `latte.zoom`, `panel.opacity`, `dock.screen.margin`
- Produces: `dist/latte/Aether.latte` — Latte KConfig 格式布局文件
- Produces: `InstallLatte(distDir string) error` 完整实现

- [ ] **Step 1: 创建 `plugins/dock/latte/Aether.latte.tmpl`**

  Latte Dock 的 `.latte` 文件使用 KConfig INI 格式（与 kwinrc 相同格式，不是 JSON）：

  ```ini
  [Containments][1]
  activityId=
  formfactor=2
  immutability=1
  lastScreen=0
  location=4
  plugin=org.kde.latte.containment
  wallpaper=

  [Containments][1][Applets][2]
  immutability=1
  plugin=org.kde.plasma.icontasks

  [Containments][1][Applets][3]
  immutability=1
  plugin=org.kde.plasma.systemtray

  [Containments][1][Configuration]
  PreloadWeight=0

  [Containments][1][Configuration][General]
  iconSize={{ token "dock.icon.size" }}
  zoomFactor={{ token "latte.zoom" }}
  backgroundOpacity={{ intPct (token "panel.opacity") }}
  blurEnabled=true
  shadowOpacity=50
  shadowColor=#000000
  screenEdgeMargin={{ token "dock.screen.margin" }}
  floatingInMaximize=false
  alignment=10
  lengthMode=0
  maxLength=90
  iconMargin={{ token "dock.icon.margin" }}

  [General]
  version=3
  ```

  > **注意**：Latte Dock 的 `.latte` 格式在不同版本间有差异。上面的 KConfig 格式是 Latte 0.10.x / Plasma 5 时代的标准。若 `latte-dock --import-layout` 报错，Task 8 Step 5 提供了 fallback 手动配置步骤。

- [ ] **Step 2: 在 `buildLatte` 函数中添加 Latte 构建逻辑**

  在 `cmd/aether/main.go` 的 `cmdBuild` 函数末尾（`return nil` 之前）添加对 Latte 模板的构建（当 latte 可用时渲染，不可用时跳过）：

  在 `internal/installer/latte.go` 中实现渲染：

  ```go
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
  ```

  > 注意：`latte.go` 里直接调用 `tokens.Load` / `renderer.New` 是为了让 InstallLatte 独立工作。这复用了已有的 token 加载逻辑。

- [ ] **Step 3: 检查 import 路径是否需要调整**

  ```bash
  go build ./...
  ```
  若有 import 错误，将 `"aether.dev/kde/internal/tokens"` 和 `"aether.dev/kde/internal/renderer"` 对照 `go.mod` 中的 module 名称修正。

  ```bash
  head -3 go.mod
  ```
  期望：`module aether.dev/kde`（若不同则替换上面代码中的 import 路径）

- [ ] **Step 4: 构建验证**

  ```bash
  ./aether build && ls dist/latte/ 2>/dev/null || echo "latte dir not created in build (ok — only created in install)"
  ```

  手动验证模板渲染：
  ```bash
  mkdir -p /tmp/aether-latte-test && ./aether build
  # latte dir is created during InstallLatte, not regular build
  # verify template is valid by checking it exists
  ls plugins/dock/latte/Aether.latte.tmpl
  ```
  期望：文件存在

- [ ] **Step 5: 运行全部测试**

  ```bash
  go test ./...
  ```
  期望：≥ 23 passed

- [ ] **Step 6: Commit**

  ```bash
  git add plugins/dock/latte/Aether.latte.tmpl internal/installer/latte.go
  git commit -m "feat: Latte Dock layout template + InstallLatte with auto-import fallback"
  ```

---

## Task 9: Kvantum 视觉精修（ToolBar/Separator/ToolTip/Scrollbar）

**Files:**
- Modify: `src/kvantum/Aether-Dark/Aether.kvconfig.tmpl`
- Modify: `src/kvantum/Aether-Dark/Aether.svg.tmpl`

**Interfaces:**
- Produces: `dist/kvantum/Aether-Dark/Aether-Dark.kvconfig` 新增 `[ToolBar]`, `[Separator]`, `[StatusBar]` 无边框；`[ToolTip]` 更大 padding；`[ScrollBar]` 透明轨道；`reduce_menu_opacity=25`, `reduce_window_opacity=12`
- Produces: `dist/kvantum/Aether-Dark/Aether-Dark.svg` ToolTip rx=8

- [ ] **Step 1: 在 `Aether.kvconfig.tmpl` `[%General]` 段添加透明度减量**

  在 `[%General]` 段找到 `reduce_window_opacity=0` 和 `reduce_menu_opacity=0` 这两行：

  ```
  reduce_window_opacity=0
  reduce_menu_opacity=0
  ```

  替换为：

  ```
  reduce_window_opacity={{ reduceOpacity (token "window.opacity") }}
  reduce_menu_opacity={{ reduceOpacity (token "menu.opacity") }}
  ```

  同时在 `[%General]` 中将 `menu_blur_radius=2` 改为 `menu_blur_radius=20`：

  找到：
  ```
  menu_blur_radius=2
  ```
  替换为：
  ```
  menu_blur_radius=20
  ```

- [ ] **Step 2: 在 `Aether.kvconfig.tmpl` 末尾（`[GroupBox]` 段之后）追加新段落**

  在文件末尾添加：

  ```ini
  [ToolBar]
  frame=false
  interior=false

  [Separator]
  frame=false
  interior=false

  [StatusBar]
  frame=false
  interior=false
  ```

- [ ] **Step 3: 更新 `[ToolTip]` 段的 text.margin**

  找到：
  ```ini
  [ToolTip]
  frame=true
  frame.element=ToolTip
  frame.top=6
  frame.bottom=6
  frame.left=8
  frame.right=8
  interior=true
  interior.element=ToolTip
  ```

  替换为：
  ```ini
  [ToolTip]
  frame=true
  frame.element=ToolTip
  frame.top=8
  frame.bottom=8
  frame.left=12
  frame.right=12
  interior=true
  interior.element=ToolTip
  text.margin=6
  text.margin.top=4
  text.margin.bottom=4
  text.margin.left=8
  text.margin.right=8
  ```

- [ ] **Step 4: 更新 `[ScrollBar]` 段**

  找到：
  ```ini
  [ScrollBar]
  frame=true
  frame.element=ScrollBarGroove
  interior=true
  interior.element=ScrollBarGroove
  slider.element=ScrollBarSlider
  slider.width=6
  min_slider_height=24
  ```

  替换为：
  ```ini
  [ScrollBar]
  frame=false
  interior=true
  interior.element=ScrollBarGroove
  slider.element=ScrollBarSlider
  slider.width=6
  min_slider_height=40
  groove_color=#00000000
  ```

- [ ] **Step 5: 更新 `Aether.svg.tmpl` 中的 ToolTip rx 值**

  找到：
  ```xml
    <!-- ToolTip -->
    <rect id="ToolTip" fill="{{ hexToRGBA (token "surface.popover") "0.92" }}" rx="10" x="1" y="2300" width="200" height="60"/>
  ```

  替换为（rx 改为引用 `radius.tooltip` token = 8）：
  ```xml
    <!-- ToolTip -->
    <rect id="ToolTip" fill="{{ hexToRGBA (token "surface.popover") "0.92" }}" rx="{{ token "radius.tooltip" }}" x="1" y="2300" width="200" height="60"/>
  ```

- [ ] **Step 6: Build + 验证**

  ```bash
  ./aether build
  ```

  ```bash
  grep -A3 "\[ToolBar\]" dist/kvantum/Aether-Dark/Aether-Dark.kvconfig
  ```
  期望：
  ```
  [ToolBar]
  frame=false
  interior=false
  ```

  ```bash
  grep "reduce_menu_opacity" dist/kvantum/Aether-Dark/Aether-Dark.kvconfig
  ```
  期望：`reduce_menu_opacity=25`（0.75 → 25%）

  ```bash
  grep "ToolTip" dist/kvantum/Aether-Dark/Aether-Dark.svg | head -1
  ```
  期望：`rx="8"`

- [ ] **Step 7: 运行全部测试**

  ```bash
  go test ./...
  ```

- [ ] **Step 8: Commit**

  ```bash
  git add src/kvantum/Aether-Dark/Aether.kvconfig.tmpl src/kvantum/Aether-Dark/Aether.svg.tmpl
  git commit -m "feat: Kvantum polish — ToolBar/Separator/StatusBar no frame, ToolTip padding, ScrollBar transparent groove"
  ```

---

## Task 10: GTK CSS 分割线消除 + Plasma SVG 圆角更新

**Files:**
- Modify: `src/gtk/gtk-4.0/gtk.css.tmpl`
- Modify: `src/gtk/gtk-3.0/gtk.css.tmpl`
- Modify: `src/plasma-theme/widgets/panel-background.svg.tmpl`
- Modify: `src/plasma-theme/widgets/tooltip.svg.tmpl`

**Interfaces:**
- Produces: GTK CSS 中 separator、sidebar row、list row 无边框；Plasma 面板使用 `radius.xl`；Tooltip SVG 使用 `radius.notify`

- [ ] **Step 1: 在 `src/gtk/gtk-4.0/gtk.css.tmpl` 末尾追加分割线消除规则**

  在文件末尾添加：

  ```css
  /* ── Separator & Sidebar divider elimination ── */
  separator {
      opacity: 0;
      min-height: 0;
      min-width: 0;
  }
  .sidebar row:not(:last-child) {
      border-bottom: none;
  }
  list row:not(:last-child) {
      border-bottom: none;
  }
  .navigation-sidebar row:not(:last-child) {
      border-bottom: none;
  }
  ```

- [ ] **Step 2: 在 `src/gtk/gtk-3.0/gtk.css.tmpl` 末尾追加相同规则**

  ```css
  /* ── Separator & Sidebar divider elimination ── */
  separator {
      opacity: 0;
      min-height: 0;
      min-width: 0;
  }
  .sidebar row:not(:last-child) {
      border-bottom: none;
  }
  list row:not(:last-child) {
      border-bottom: none;
  }
  ```

- [ ] **Step 3: 更新 `src/plasma-theme/widgets/panel-background.svg.tmpl` 使用 `radius.xl`**

  当前所有 `radius.lg` 引用改为 `radius.xl`（共 10+ 处）：

  ```bash
  grep -c "radius.lg" src/plasma-theme/widgets/panel-background.svg.tmpl
  ```
  期望：大于 0（确认存在）

  使用 sed 批量替换（然后用 Edit 工具检查结果）：
  实际使用 Edit 工具逐处替换。在 `panel-background.svg.tmpl` 中，将所有 `"radius.lg"` 替换为 `"radius.xl"`（共 10 处）：

  - `hint-left-margin` 的 `width="{{ token "radius.lg" }}"` → `width="{{ token "radius.xl" }}"`
  - `hint-right-margin` 的 `width="{{ token "radius.lg" }}"` → `width="{{ token "radius.xl" }}"`
  - `hint-top-margin` 的 `height="{{ token "radius.lg" }}"` → `height="{{ token "radius.xl" }}"`
  - `hint-bottom-margin` 的 `height="{{ token "radius.lg" }}"` → `height="{{ token "radius.xl" }}"`
  - `style` 中的 `panel.opacity={{ token "radius.lg" }}` 注释（更新注释即可）
  - `center rect` 的 x/y/width/height 计算中的 `radius.lg` → `radius.xl`（4 处）
  - `top/bottom/left/right rect` 中的 `radius.lg` → `radius.xl`（多处）
  - 4 个 corner `path` 的 `radius.lg` → `radius.xl`

  最快的方式：直接重写整个文件（用 `radius.xl` 替代 `radius.lg`）：

  ```xml
  <?xml version="1.0" encoding="UTF-8"?>
  <svg xmlns="http://www.w3.org/2000/svg" width="100" height="100">
    <!--
      Aether Dark — Panel Background
      panel.opacity={{ token "panel.opacity" }} radius.xl={{ token "radius.xl" }}
    -->
    <rect id="hint-stretch-borders" x="0" y="0" width="0" height="0"/>
    <rect id="hint-tile-center"     x="0" y="0" width="0" height="0"/>
    <rect id="hint-left-margin"   x="0" y="0" width="{{ token "radius.xl" }}" height="0"/>
    <rect id="hint-right-margin"  x="0" y="0" width="{{ token "radius.xl" }}" height="0"/>
    <rect id="hint-top-margin"    x="0" y="0" width="0" height="{{ token "radius.xl" }}"/>
    <rect id="hint-bottom-margin" x="0" y="0" width="0" height="{{ token "radius.xl" }}"/>
    <defs>
      <style>.bg { fill: {{ hexToRGBA (token "background.panel") (token "panel.opacity") }}; }</style>
    </defs>
    <rect id="center" class="bg"
          x="{{ token "radius.xl" }}" y="{{ token "radius.xl" }}"
          width="{{ sub 100 (mul 2 (atoi (token "radius.xl"))) }}"
          height="{{ sub 100 (mul 2 (atoi (token "radius.xl"))) }}"/>
    <rect id="top" class="bg" x="{{ token "radius.xl" }}" y="0"
          width="{{ sub 100 (mul 2 (atoi (token "radius.xl"))) }}" height="{{ token "radius.xl" }}"/>
    <rect id="bottom" class="bg" x="{{ token "radius.xl" }}"
          y="{{ sub 100 (atoi (token "radius.xl")) }}"
          width="{{ sub 100 (mul 2 (atoi (token "radius.xl"))) }}" height="{{ token "radius.xl" }}"/>
    <rect id="left" class="bg" x="0" y="{{ token "radius.xl" }}"
          width="{{ token "radius.xl" }}"
          height="{{ sub 100 (mul 2 (atoi (token "radius.xl"))) }}"/>
    <rect id="right" class="bg"
          x="{{ sub 100 (atoi (token "radius.xl")) }}" y="{{ token "radius.xl" }}"
          width="{{ token "radius.xl" }}"
          height="{{ sub 100 (mul 2 (atoi (token "radius.xl"))) }}"/>
    <path id="topleft" class="bg"
          d="M {{ token "radius.xl" }} 0 A {{ token "radius.xl" }} {{ token "radius.xl" }} 0 0 0 0 {{ token "radius.xl" }} L 0 0 Z"/>
    <path id="topright" class="bg"
          d="M {{ sub 100 (atoi (token "radius.xl")) }} 0 L 100 0 L 100 {{ token "radius.xl" }} A {{ token "radius.xl" }} {{ token "radius.xl" }} 0 0 0 {{ sub 100 (atoi (token "radius.xl")) }} 0 Z"/>
    <path id="bottomleft" class="bg"
          d="M 0 {{ sub 100 (atoi (token "radius.xl")) }} A {{ token "radius.xl" }} {{ token "radius.xl" }} 0 0 0 {{ token "radius.xl" }} 100 L 0 100 Z"/>
    <path id="bottomright" class="bg"
          d="M 100 {{ sub 100 (atoi (token "radius.xl")) }} L 100 100 L {{ sub 100 (atoi (token "radius.xl")) }} 100 A {{ token "radius.xl" }} {{ token "radius.xl" }} 0 0 0 100 {{ sub 100 (atoi (token "radius.xl")) }} Z"/>
  </svg>
  ```

- [ ] **Step 4: 更新 `src/plasma-theme/widgets/tooltip.svg.tmpl` 使用 `radius.notify`**

  用相同方式将 `tooltip.svg.tmpl` 中所有 `"radius.lg"` 替换为 `"radius.notify"` 并更新注释：

  ```xml
  <?xml version="1.0" encoding="UTF-8"?>
  <svg xmlns="http://www.w3.org/2000/svg" width="100" height="100">
    <!-- Aether Dark — Tooltip/Notification Background menu.opacity={{ token "menu.opacity" }} radius.notify={{ token "radius.notify" }} -->
    <rect id="hint-stretch-borders" x="0" y="0" width="0" height="0"/>
    <rect id="hint-tile-center"     x="0" y="0" width="0" height="0"/>
    <rect id="hint-left-margin"   x="0" y="0" width="{{ token "radius.notify" }}" height="0"/>
    <rect id="hint-right-margin"  x="0" y="0" width="{{ token "radius.notify" }}" height="0"/>
    <rect id="hint-top-margin"    x="0" y="0" width="0" height="{{ token "radius.notify" }}"/>
    <rect id="hint-bottom-margin" x="0" y="0" width="0" height="{{ token "radius.notify" }}"/>
    <defs>
      <style>.bg { fill: {{ hexToRGBA (token "background.overlay") (token "menu.opacity") }}; }</style>
    </defs>
    <rect id="center" class="bg"
          x="{{ token "radius.notify" }}" y="{{ token "radius.notify" }}"
          width="{{ sub 100 (mul 2 (atoi (token "radius.notify"))) }}"
          height="{{ sub 100 (mul 2 (atoi (token "radius.notify"))) }}"/>
    <rect id="top" class="bg" x="{{ token "radius.notify" }}" y="0"
          width="{{ sub 100 (mul 2 (atoi (token "radius.notify"))) }}" height="{{ token "radius.notify" }}"/>
    <rect id="bottom" class="bg" x="{{ token "radius.notify" }}"
          y="{{ sub 100 (atoi (token "radius.notify")) }}"
          width="{{ sub 100 (mul 2 (atoi (token "radius.notify"))) }}" height="{{ token "radius.notify" }}"/>
    <rect id="left" class="bg" x="0" y="{{ token "radius.notify" }}"
          width="{{ token "radius.notify" }}"
          height="{{ sub 100 (mul 2 (atoi (token "radius.notify"))) }}"/>
    <rect id="right" class="bg"
          x="{{ sub 100 (atoi (token "radius.notify")) }}" y="{{ token "radius.notify" }}"
          width="{{ token "radius.notify" }}"
          height="{{ sub 100 (mul 2 (atoi (token "radius.notify"))) }}"/>
    <path id="topleft" class="bg"
          d="M {{ token "radius.notify" }} 0 A {{ token "radius.notify" }} {{ token "radius.notify" }} 0 0 0 0 {{ token "radius.notify" }} L 0 0 Z"/>
    <path id="topright" class="bg"
          d="M {{ sub 100 (atoi (token "radius.notify")) }} 0 L 100 0 L 100 {{ token "radius.notify" }} A {{ token "radius.notify" }} {{ token "radius.notify" }} 0 0 0 {{ sub 100 (atoi (token "radius.notify")) }} 0 Z"/>
    <path id="bottomleft" class="bg"
          d="M 0 {{ sub 100 (atoi (token "radius.notify")) }} A {{ token "radius.notify" }} {{ token "radius.notify" }} 0 0 0 {{ token "radius.notify" }} 100 L 0 100 Z"/>
    <path id="bottomright" class="bg"
          d="M 100 {{ sub 100 (atoi (token "radius.notify")) }} L 100 100 L {{ sub 100 (atoi (token "radius.notify")) }} 100 A {{ token "radius.notify" }} {{ token "radius.notify" }} 0 0 0 100 {{ sub 100 (atoi (token "radius.notify")) }} Z"/>
  </svg>
  ```

- [ ] **Step 5: Build + 验证**

  ```bash
  ./aether build
  ```

  ```bash
  grep "radius.xl\|22" dist/plasma-theme/Aether-Dark/widgets/panel-background.svg | head -3
  ```
  期望：含 `22` 的 hint-margin 行（radius.xl=22）

  ```bash
  grep "14" dist/plasma-theme/Aether-Dark/widgets/tooltip.svg | head -2
  ```
  期望：含 `14` 的 hint-margin 行（radius.notify=14）

  ```bash
  grep "border-bottom: none" dist/gtk/Aether-Dark/gtk-4.0/gtk.css
  ```
  期望：出现至少 2 条匹配

- [ ] **Step 6: 运行全部测试**

  ```bash
  go test ./...
  ```
  期望：≥ 23 passed

- [ ] **Step 7: Commit**

  ```bash
  git add src/gtk/gtk-4.0/gtk.css.tmpl src/gtk/gtk-3.0/gtk.css.tmpl \
          src/plasma-theme/widgets/panel-background.svg.tmpl \
          src/plasma-theme/widgets/tooltip.svg.tmpl
  git commit -m "feat: GTK separator elimination; panel-bg radius.xl=22; tooltip radius.notify=14"
  ```

---

## Task 11: 完整安装 + 视觉验证

**Files:** 无代码变更，仅安装和目测验证

- [ ] **Step 1: 预检测插件状态**

  ```bash
  ./aether plugins
  ```
  确认输出显示哪些插件已安装（latte-dock / kwin-effects-forceblur / kwin-effects-rounded-corners）。

- [ ] **Step 2: 运行全量安装（按已安装插件选择策略）**

  若已安装 latte-dock 和 forceblur：
  ```bash
  ./aether install --dock=latte --blur=forceblur
  ```

  若只有默认依赖：
  ```bash
  ./aether install
  ```

  期望输出包含：
  ```
  klassy activated → ~/.config/klassy-aether-dark.kcsrc
  → Window decoration: Klassy with Aether preset applied
  ```

- [ ] **Step 3: 重载 KWin**

  ```bash
  qdbus6 org.kde.KWin /KWin reconfigure
  ```

- [ ] **Step 4: 验证 kwinrc 关键字段**

  ```bash
  kreadconfig6 --file kwinrc --group org.kde.kdecoration2 --key library
  ```
  期望：`org.kde.klassy`

  ```bash
  kreadconfig6 --file kwinrc --group Plugins --key roundcornersEnabled
  ```
  期望：`false`

  ```bash
  kreadconfig6 --file klassyrc --group Windeco --key DrawHighlightLine
  ```
  期望：`false`

  ```bash
  kreadconfig6 --file klassyrc --group Windeco --key CornerRadius
  ```
  期望：`16`

- [ ] **Step 5: 视觉清单**

  打开一个应用窗口（如 Dolphin），确认：
  - [ ] 窗口按钮为圆形（Circle），左侧红/黄/绿三色
  - [ ] 标题栏无下划线（DrawHighlightLine=false 生效）
  - [ ] 窗口圆角更圆润（16px vs 旧 12px）
  - [ ] 面板/菜单可见模糊效果（原生模糊）
  - [ ] 右键菜单上下内边距更大（MenuItem h32, padding l/r 10）
  - [ ] System Settings 侧边栏分割线减少（Kvantum ToolBar/Separator 生效）
  - [ ] Tooltip 圆角（14px）

- [ ] **Step 6: Latte Dock 验证（如选 latte）**

  ```bash
  pgrep latte-dock && echo "running" || echo "not running"
  ```

  如果 Latte 未启动，手动启动：
  ```bash
  latte-dock --import-layout ~/.config/latte/Aether.latte &
  ```

  若 `--import-layout` 报错（格式不匹配），参考 Task 8 Step 1 注释中的 fallback 步骤手动配置 Dock 图标大小（52px）和缩放（1.2x）。

- [ ] **Step 7: 最终 commit（如果有任何运行期修复）**

  若过程中有 bug 修复，及时 commit：
  ```bash
  git add -A && git commit -m "fix: runtime corrections from visual install verification"
  ```

---

## 附：手动操作提示（安装完成后打印）

| 操作 | 命令/路径 |
|------|----------|
| Konsole 配色 | Settings → Edit Current Profile → Color Scheme → Aether-Dark |
| Kate 颜色主题 | Settings → Configure Kate → Colors → Aether-Dark |
| SDDM 登录主题（需 root）| `sudo cp -r dist/sddm/Aether-Dark /usr/share/sddm/themes/` 然后系统设置选择 |
| Latte layout 格式不兼容 | 手动拖入 `~/.config/latte/Aether.latte`，或右键 Dock → Layouts → Import |
