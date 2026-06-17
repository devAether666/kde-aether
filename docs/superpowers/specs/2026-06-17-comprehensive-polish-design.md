# Aether KDE — 全面视觉统一与插件化增强设计规格

**状态**: 已批准，待实现
**日期**: 2026-06-17
**Plasma 版本**: 6.6.5 (CachyOS)
**前序文档**: `2026-06-17-ui-polish-design.md`（UI polish 基础四项已实现）

---

## 一、问题诊断（已确认根因）

| 症状 | 根因 |
|------|------|
| 窗口按钮非圆形、无 Klassy 效果 | `InstallKlassy()` 只拷 `.kcsrc` 存档，未写 `klassyrc`，未设 `kwinrc [org.kde.kdecoration2]` |
| 标题栏下划线 | `DrawHighlightLine=true`（模板尚未改） |
| 圆角不圆润 | `CornerRadius=12`（偏小），kwinrc 仍有 `roundcornersEnabled=true` 遗留 |
| 毛玻璃/模糊不生效 | KWin blur 已启用，但窗口不透明；forceblur 未安装 |
| Dock 太小 | 使用 Plasma 默认面板，未配置 Latte Dock |
| 分割线残留 | Task 3 处理了部分，GTK 层和 Kvantum Toolbar/Separator 仍存在 |
| 图标边距太紧 | Latte Dock / Plasma 面板图标尺寸和间距未配置 |
| 配置文件找不到 | Klassy 未激活，手动步骤太多；需全自动安装流程 |

---

## 二、架构：插件目录 + 策略层

### 2.1 插件目录结构

```
plugins/
├── blur/
│   ├── native/                    ← 默认，零依赖
│   │   └── plugin.json
│   └── forceblur/                 ← kwin-effects-forceblur (AUR)
│       ├── plugin.json
│       └── kwinrc.patch
├── corners/
│   ├── klassy/                    ← 默认，Klassy 自带圆角
│   │   └── plugin.json
│   └── kwin-roundcorners/         ← kwin-effects-rounded-corners (AUR)
│       ├── plugin.json
│       └── kwinrc.patch
└── dock/
    ├── plasma/                    ← 默认，Plasma 浮动面板
    │   ├── plugin.json
    │   └── layout.tmpl
    └── latte/                     ← latte-dock (AUR)
        ├── plugin.json
        └── Aether.latte.tmpl
```

### 2.2 `plugin.json` 规格

```json
{
  "name":        "forceblur",
  "description": "为所有窗口强制启用模糊/毛玻璃 (vibrancy)",
  "category":    "blur",
  "default":     false,
  "aur_package": "kwin-effects-forceblur",
  "install_hint": "yay -S kwin-effects-forceblur",
  "detect": {
    "kwin_effect_dir": "/usr/lib/qt6/plugins/kwin/effects/plugins/",
    "kwin_effect_so":  "forceblur"
  },
  "conflicts":    ["native"],
  "kwin_enable":  ["forceblurEnabled"],
  "kwin_disable": ["blurEnabled"]
}
```

所有 `plugin.json` 字段：

| 字段 | 类型 | 说明 |
|------|------|------|
| `name` | string | 唯一标识符，对应 CLI flag 值 |
| `description` | string | 交互提示时显示 |
| `category` | string | `blur` / `corners` / `dock` |
| `default` | bool | true = 零依赖默认路径 |
| `aur_package` | string | AUR 包名，供 `install_hint` 使用 |
| `install_hint` | string | 未检测到时打印的安装建议 |
| `detect.kwin_effect_dir` | string | KWin 插件 .so 目录 |
| `detect.kwin_effect_so` | string | .so 文件名前缀（不含 lib/后缀） |
| `detect.binary` | string | 可选：检测可执行文件 PATH |
| `conflicts` | []string | 同 category 内互斥插件 |
| `kwin_enable` | []string | 激活时在 `kwinrc [Plugins]` 写 `=true` 的 key |
| `kwin_disable` | []string | 激活时在 `kwinrc [Plugins]` 写 `=false` 的 key |

### 2.3 策略 Token（新增到 `config/defaults.json`）

```json
"blur.strategy":    "native",
"corners.strategy": "klassy",
"dock.strategy":    "plasma"
```

### 2.4 CLI 接口

```bash
# 自动检测 + 交互提示（推荐）
./aether install

# 完整 macOS 体验（需提前安装 AUR 包）
./aether install --blur=forceblur --corners=kwin --dock=latte

# 静默，使用默认策略（CI/脚本）
./aether install --non-interactive

# 查看可用插件及检测状态
./aether plugins
```

`./aether plugins` 输出示例：
```
category  plugin           status     install_hint
─────────────────────────────────────────────────────
blur      native           ● active   (default)
blur      forceblur        ○ not installed  yay -S kwin-effects-forceblur
corners   klassy           ● active   (default)
corners   kwin-roundcorners ○ not installed  yay -S kwin-effects-rounded-corners
dock      plasma           ● active   (default)
dock      latte            ✓ installed (not active)  use --dock=latte
```

---

## 三、Klassy 激活修复（根因 Fix）

### 3.1 新安装逻辑（`internal/installer/klassy.go` 新文件）

```go
func ActivateKlassy(distDir, name string) error {
    // Step 1: 复制 kcsrc 到 ~/.config/
    src = distDir/klassy/<name>.kcsrc → ~/.config/klassy-<lower(name)>.kcsrc

    // Step 2: 解析 kcsrc INI 内容，逐 key 写入 klassyrc
    parseAndApplyKCSRC(src, "klassyrc")

    // Step 3: 激活 Klassy 为窗口装饰
    kwriteconfig6 --file kwinrc --group org.kde.kdecoration2 --key library org.kde.klassy
    kwriteconfig6 --file kwinrc --group org.kde.kdecoration2 --key theme ""

    // Step 4: 重载窗口装饰
    qdbus6 org.kde.KWin /KWin reconfigure
}
```

`parseAndApplyKCSRC(src, configFile string)` 逻辑：
1. 读取 `.kcsrc`，按 `[Group]` 分段
2. 对每个 `key=value` 调用 `kwriteconfig6 --file <configFile> --group <Group> --key <key> <value>`

### 3.2 Klassy 模板精修

文件：`src/klassy/Aether-Dark.kcsrc.tmpl`

| 字段 | 旧值 | 新值 | 说明 |
|------|------|------|------|
| `DrawHighlightLine` | `true` | `false` | 消除标题栏下划线 |
| `DrawTitleBarSeparator` | `false` | `false` | 维持 |
| `CornerRadius` | `12` | `{{ token "radius.window" }}` | token 驱动，→16 |
| `IntegratedRoundedRectangleRadius` | `12` | `{{ token "radius.window" }}` | 与 kwin 策略联动 |
| `ButtonSize` | `14` | `{{ token "traffic.size" }}` | →16 |
| `ButtonSpacingLeft` | `8` | `{{ token "traffic.spacing" }}` | →12 |
| `TitlebarTopThickness` | `0` | `4` | 上方留白 |
| `TitlebarBottomThickness` | `0` | `2` | 底部留白 |
| `ShadowSize` | `64` | `80` | 更深邃阴影 |
| `ShadowVerticalOffset` | `24` | `28` | 阴影更自然 |
| `BackgroundOpacity` | `90` | `{{ intPct (token "window.opacity") }}` | 配合 blur 策略 |

`intPct` 为 renderer 新增模板函数，将 `"0.88"` → `"88"`（float × 100 取整）。与现有 `hexToRGB` 等同级注册到 `renderer/funcs.go`。

### 3.3 kwinrc-patch 补充

`src/kwin/kwinrc-patch` 新增：
```ini
[Plugins]
roundcornersEnabled=false
```
（明确禁用遗留 roundcorners 插件，插件策略 `corners=kwin` 时由 `plugins/corners/kwin-roundcorners/kwinrc.patch` 覆盖为 `true`）

---

## 四、模糊策略详细规格

### 4.1 `blur=native`（默认）

无需额外安装。KWin `kwinrc-patch`（当前值维持，微调）：
```ini
[Effect-blur]
BlurStrength=9
NoiseStrength=0
Saturation=95
WindowBlurBehindEnabled=true
```

Kvantum 端：`menu_blur_radius=20`（上调，菜单更通透）、`popup_blurring=true`。

Klassy `BackgroundOpacity=88`。

效果范围：面板、菜单、右键菜单、KRunner、通知气泡自然模糊；普通应用窗口半透明（88%）无模糊。

### 4.2 `blur=forceblur`（AUR）

**安装前提**：`yay -S kwin-effects-forceblur`

`plugins/blur/forceblur/kwinrc.patch`：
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

- `WindowClasses=`（空）= 对所有窗口强制模糊
- `ExcludeWindowClasses=krunner lattedock` = 这两者自管模糊
- `RoundedCorners=false` = 圆角由 Klassy / kwin-roundcorners 处理，不重复

配合透明度 token（`blur=forceblur` 时自动调整）：
```json
"window.opacity":     "0.86",
"menu.opacity":       "0.72",
"panel.opacity":      "0.68"
```

---

## 五、圆角策略详细规格

### 5.1 `corners=klassy`（默认）

Klassy `CornerRadius={{ token "radius.window" }}` = 16px。

适用范围：所有有 Klassy 装饰的窗口。无边框窗口（Electron、部分 GTK）不受控——已知限制。

`kwinrc [Plugins] roundcornersEnabled=false`（kwinrc-patch 明确写入）。

### 5.2 `corners=kwin`（AUR）

**安装前提**：`yay -S kwin-effects-rounded-corners`

`plugins/corners/kwin-roundcorners/kwinrc.patch`：
```ini
[Plugins]
roundcornersEnabled=true

[Effect-roundcorners]
Radius={{ token "radius.window" }}
ExcludeMatching=true
ExcludeList=lattedock plasmashell
```

Klassy 模板联动（`corners=kwin` 时 token 覆盖）：
```ini
CornerRadius=0
IntegratedRoundedRectangleRadius={{ token "radius.window" }}
```

效果：KWin 像素级剪裁所有窗口（含无边框 Electron/GTK），Klassy 只负责装饰绘制。

### 5.3 圆角 Token 体系（全局统一）

新增/更新 `config/defaults.json`：

```json
"radius.window":  "16",
"radius.dialog":  "14",
"radius.menu":    "12",
"radius.tooltip":  "8",
"radius.notify":  "14",
"radius.sm":       "6",
"radius.md":      "10",
"radius.lg":      "16",
"radius.xl":      "22"
```

所有 Kvantum SVG `rx` 值、Plasma SVG `rx` 值、GTK CSS `border-radius` 均引用对应 token，保证全局一致。

---

## 六、Dock 策略详细规格

### 6.1 `dock=plasma`（默认）

配置 Plasma 面板为浮动模式：
```bash
kwriteconfig6 --file plasmashellrc --group PlasmaViews --group Panel\ 1 \
  --key floating 1
kwriteconfig6 --file plasmashellrc --group PlasmaViews --group Panel\ 1 \
  --key thickness 60
```

`panel-background.svg.tmpl` 更新：
- 主矩形 `rx="{{ token "radius.xl" }}"` = 22px（面板整体圆角）
- `fill-opacity="{{ token "panel.opacity" }}"` = 0.72
- 顶部高光描边 `stroke-opacity="0.10"` 保留层次感

图标大小通过 `kwriteconfig6` 写 plasma-org.kde.plasma.desktop-appletsrc：
```ini
[Containments][1][Applets][taskmanager][Configuration][General]
iconSize=48
```

### 6.2 `dock=latte`（AUR）

**安装前提**：`yay -S latte-dock`

新增 token：
```json
"dock.icon.size":     "52",
"dock.icon.margin":    "8",
"latte.zoom":        "1.2",
"dock.screen.margin":  "8"
```

`plugins/dock/latte/Aether.latte.tmpl` 生成 `~/.config/latte/Aether.latte`（Latte JSON 布局）。

关键布局字段：
```json
{
  "version": 2,
  "docks": [{
    "name": "Aether Dock",
    "location": 4,           // 4 = Bottom
    "alignment": 10,         // 10 = Center
    "visibility": 0,         // 0 = NormalWindow (always visible)
    "iconSize": {{ token "dock.icon.size" }},
    "iconMargin": {{ token "dock.icon.margin" }},
    "zoomFactor": {{ token "latte.zoom" }},
    "backgroundOpacity": {{ intPct (token "panel.opacity") }},
    "blur": true,
    "shadow": true,
    "shadowColor": "#000000",
    "shadowOpacity": 50,
    "screenEdgeMargin": {{ token "dock.screen.margin" }},
    "floatingGap": 8,
    "maxLength": 90,
    "lengthMode": 0,         // 0 = FillMaximize（占满宽度）
    "applets": ["org.kde.plasma.icontasks", "org.kde.plasma.systemtray"]
  }]
}
```

安装器激活步骤：
```go
// 1. 渲染模板 → dist/latte/Aether.latte
// 2. 复制到 ~/.config/latte/Aether.latte
// 3. latte-dock --import-layout ~/.config/latte/Aether.latte --replace &
// 4. 打印提示（不自动删除，避免误操作）：
//    "→ 如果底部还有旧 Plasma 面板，请右键面板 → 移除面板"
```

> Plasma 面板容器（containments）由 plasmashell 管理，无可靠的无交互命令行删除接口；步骤 4 改为打印操作提示，由用户手动移除。

桌面布局：纯底部 Latte Dock，无顶部面板（macOS 风格）。

---

## 七、全局视觉统一

### 7.1 分割线彻底消除（三层）

**层 1 — Color Scheme**（已完成 Task 3）：`BackgroundAlternate = BackgroundNormal`。

**层 2 — Kvantum 补充**（`Aether.kvconfig.tmpl` 新增）：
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

**层 3 — GTK CSS**（`src/gtk/gtk-4.0/gtk.css.tmpl` 新增）：
```css
separator { opacity: 0; min-height: 0; min-width: 0; }
.sidebar row:not(:last-child) { border-bottom: none; }
list row:not(:last-child) { border-bottom: none; }
```

### 7.2 弹窗 / 对话框

Plasma `widgets/background.svg.tmpl`：
- `rx="{{ token "radius.dialog" }}"` = 14px
- `fill-opacity="0.96"`（深度感，几乎不透明）
- 颜色 `background.overlay`

Kvantum 新增 `[Dialog]`：
```ini
[Dialog]
frame=true
frame.element=Dialog
frame.top=1
frame.bottom=1
frame.left=1
frame.right=1
interior=true
interior.element=Dialog
```

### 7.3 通知气泡

`widgets/tooltip.svg.tmpl`（Plasma 通知共用）：
- `rx="{{ token "radius.notify" }}"` = 14px
- 背景 `background.raised`，`fill-opacity="0.92"`
- 描边 `border.subtleAlpha`

### 7.4 Tooltip

Kvantum `[ToolTip]` 补充：
```ini
text.margin=6
text.margin.top=4
text.margin.bottom=4
text.margin.left=8
text.margin.right=8
```
SVG `rx="{{ token "radius.tooltip" }}"` = 8px。

### 7.5 滚动条精化

Kvantum `[Scrollbar]` 补充：
```ini
min_extent=40
groove_color=#00000000
```
SVG 中轨道完全透明（`fill="none"`），拇指为圆头胶囊（`rx="3"`）。

### 7.6 输入框 / 搜索框

Kvantum `LineEdit` 统一：`frame.element=LineEdit`，边框 token `border.input`（`white.alpha10`），focus ring `accent.focusRing`，`rx="{{ token "radius.md" }}"` = 10px。

---

## 八、新安装流程

### 8.1 完整流程

```
./aether install [--blur=X] [--corners=X] [--dock=X] [--non-interactive]

1. 检测已安装插件（扫描 plugins/*/plugin.json → detect 字段）
   非默认且已安装 → 交互提示 [y/N]（--non-interactive 跳过）
   CLI flags 优先于交互

2. Build（根据策略 token）
   ./aether build -variant dark -accent blue

3. 安装主题文件
   color-scheme / plasma-theme / kvantum / look-and-feel
   gtk / konsole / kate / sddm / klassy（存档用）

4. 激活 Klassy（新）
   写 kwinrc [org.kde.kdecoration2] → library=org.kde.klassy
   parseAndApplyKCSRC → klassyrc

5. 应用 kwinrc 基础补丁
   ApplyKWinPatch("src/kwin/kwinrc-patch")

6. 应用插件补丁（各策略）
   ApplyKWinPatch("plugins/blur/<strategy>/kwinrc.patch")
   ApplyKWinPatch("plugins/corners/<strategy>/kwinrc.patch")

7. Dock 安装（策略分支）
   plasma → 配置 Plasma panel 浮动/高度
   latte  → 渲染模板 → import-layout → 停用底部 Plasma panel

8. 系统设置
   ApplySystemSettings（字体/光标/图标/动效）

9. 重载
   qdbus6 org.kde.KWin /KWin reconfigure
   qdbus6 org.kde.plasmashell /PlasmaShell refreshCurrentShell
   [ latte-dock --replace & ]（仅 dock=latte）

10. 打印摘要
    已激活策略 / 仍需手动的项
    未安装的可选插件 + install_hint
```

### 8.2 `./aether plugins` 新子命令

扫描 `plugins/` 目录，检测每个插件安装状态，打印表格（见第二节示例输出）。无需 build，纯诊断工具。

### 8.3 仍需手动操作的项（明确记录）

| 操作 | 原因 | 命令/路径 |
|------|------|----------|
| Konsole 配置文件 | Konsole API 无命令行切换 | Settings → Edit Profile → Aether-Dark |
| Kate 颜色主题 | KSyntaxHighlighting 无 CLI | Settings → Configure Kate → Colors → Aether-Dark |
| SDDM（需 root） | 系统级安装 | `sudo cp -r dist/sddm/Aether-Dark /usr/share/sddm/themes/` |

---

## 九、文件变更清单

### 新增文件

| 路径 | 说明 |
|------|------|
| `plugins/blur/native/plugin.json` | 原生模糊插件描述 |
| `plugins/blur/forceblur/plugin.json` | forceblur 插件描述 |
| `plugins/blur/forceblur/kwinrc.patch` | forceblur kwinrc 补丁 |
| `plugins/corners/klassy/plugin.json` | Klassy 圆角插件描述 |
| `plugins/corners/kwin-roundcorners/plugin.json` | kwin 圆角插件描述 |
| `plugins/corners/kwin-roundcorners/kwinrc.patch` | kwin 圆角 kwinrc 补丁 |
| `plugins/dock/plasma/plugin.json` | Plasma 面板插件描述 |
| `plugins/dock/plasma/layout.tmpl` | Plasma 面板布局配置 |
| `plugins/dock/latte/plugin.json` | Latte Dock 插件描述 |
| `plugins/dock/latte/Aether.latte.tmpl` | Latte 布局文件模板 |
| `internal/installer/klassy.go` | Klassy 激活逻辑 |
| `internal/installer/latte.go` | Latte 安装逻辑 |
| `internal/installer/plugins.go` | 插件扫描/检测/应用 |

### 修改文件

| 路径 | 变更 |
|------|------|
| `config/defaults.json` | 新增策略 token + 圆角/Dock token，radius.window → 16 |
| `src/klassy/Aether-Dark.kcsrc.tmpl` | DrawHighlightLine=false，CornerRadius/ButtonSize/Shadow 精修 |
| `src/kwin/kwinrc-patch` | 新增 roundcornersEnabled=false，BlurStrength=9 |
| `src/kvantum/Aether-Dark/Aether.kvconfig.tmpl` | ToolBar/Separator/StatusBar/Dialog/ToolTip/Scrollbar 精修 |
| `src/kvantum/Aether-Dark/Aether.svg.tmpl` | 统一 rx 引用 token，通知/弹窗/tooltip 圆角 |
| `src/gtk/gtk-4.0/gtk.css.tmpl` | separator + sidebar row 无边框 |
| `src/gtk/gtk-3.0/gtk.css.tmpl` | 同上 |
| `src/plasma-theme/widgets/panel-background.svg.tmpl` | rx=radius.xl，fill-opacity=panel.opacity |
| `src/plasma-theme/widgets/background.svg.tmpl` | rx=radius.dialog，dialog 深度感 |
| `src/plasma-theme/widgets/tooltip.svg.tmpl` | rx=radius.notify，通知气泡样式 |
| `templates/color-scheme.colors.tmpl` | 维持 Task 3 改动 |
| `internal/installer/installer.go` | 接入插件系统，新增 ActivateKlassy 调用，策略分支 |
| `internal/installer/kwin.go` | 增强：支持 key 删除 / 多 patch 文件应用 |
| `cmd/aether/main.go` | 新增 `--blur/--corners/--dock` flags，新增 `plugins` 子命令 |

---

## 十、测试要求

- `go test ./...` 全程 ≥ 23 passed（现有），新增 Go 代码需覆盖单元测试
- `./aether build` 成功，所有 `dist/` 文件生成无误
- `./aether plugins` 输出合理（检测到/未安装/active 状态正确）
- `./aether install` 后：
  - `kwinrc [org.kde.kdecoration2] library=org.kde.klassy` ✓
  - `klassyrc [Windeco] ButtonShape=Circle` ✓
  - `klassyrc [Windeco] DrawHighlightLine=false` ✓
  - `kwinrc [Plugins] roundcornersEnabled=false` ✓
  - Klassy 窗口装饰视觉生效（目测）
  - 面板/菜单模糊可见（目测）

---

## 十一、已知限制

| 限制 | 说明 |
|------|------|
| `corners=klassy` 无边框窗口无圆角 | Electron/部分 GTK 应用不受 Klassy 控制；使用 `corners=kwin` 解决 |
| Latte Dock Plasma 6 支持度 | Latte Dock 对 Plasma 6.x 支持为社区维护，可能有边缘 bug |
| Kirigami 内部分割线 | Kirigami 框架层分割线由框架样式控制，CSS/Kvantum 无法完全消除；已尽力压制但可能残留极细线 |
| `parseAndApplyKCSRC` 需处理多值类型 | Klassy kcsrc 的颜色值含 `#` 字符，需正确转义传给 kwriteconfig6 |
