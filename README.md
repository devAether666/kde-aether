# Aether KDE Theme

macOS Sonoma × GNOME 50 美学的 KDE Plasma 6 全局主题。基于设计令牌（Design Token）系统构建，支持暗色/亮色变体、三种强调色、逐项配置。单条命令完成构建与安装。

---

## 目录

1. [设计理念](#1-设计理念)
2. [架构总览](#2-架构总览)
3. [令牌系统](#3-令牌系统)
4. [模板系统](#4-模板系统)
5. [构建系统](#5-构建系统)
6. [主题覆盖范围](#6-主题覆盖范围)
7. [快速开始](#7-快速开始)
8. [配置参考](#8-配置参考)
9. [令牌参考](#9-令牌参考)
10. [开发者指南](#10-开发者指南)

---

## 1. 设计理念

### 视觉风格

- **层次感**：背景 → 浮层 → 弹出 → 强调，每层有独立的透明度与模糊值
- **材质感**：毛玻璃面板（72% 不透明）、半透明菜单（75%）、磨砂窗口（88%）
- **强调色系统**：蓝色（macOS 默认）/ 绿色 / 紫色，全局联动所有组件
- **字体**：界面字体 PingFang SC（苹方），等宽字体 Source Code Pro
- **圆角**：sm=6 / md=10 / lg=14 / xl=18，从输入框到对话框逐级放大
- **动效**：简洁过渡，AnimationSpeed=3，无抖动窗口

### 系统统一原则

所有界面层（KDE Shell、Qt 应用、GTK 应用、终端、登录屏、编辑器）共享同一套令牌，
改变一个令牌，所有层同步更新，无需逐一修改各组件配置文件。

---

## 2. 架构总览

```
tokens/                  设计令牌（纯数据，无格式）
├── primitive/           原始值层：灰度色阶、品牌色、模糊值、字号
│   ├── color.json
│   ├── blur.json
│   └── scale.json
├── semantic/            语义层：dark.json / light.json（引用原始值）
│   ├── dark.json
│   └── light.json
└── accent/              强调色覆盖层（覆盖 blue.* 命名空间）
    ├── blue.json
    ├── green.json
    └── purple.json

config/                  用户配置层（覆盖默认值）
├── defaults.json        所有可配置令牌的默认值
├── user.json            用户个人覆盖（gitignored）
└── presets/
    ├── minimal.json     无模糊、实色背景、低性能 GPU 适用
    ├── standard.json    平衡预设
    └── vivid.json       深度模糊、大圆角、最强 macOS 感

src/                     模板源文件（.tmpl 经渲染输出）
├── plasma-theme/        Plasma 桌面主题 SVG
├── kvantum/             Kvantum Qt 小部件主题
├── look-and-feel/       全局主题包（启动屏、默认值、布局）
├── gtk/                 GTK 3 + GTK 4 CSS
├── klassy/              Klassy 窗口装饰预设
├── konsole/             Konsole 配色方案 + 配置文件
├── kate/                Kate/KSyntaxHighlighting 语法高亮主题
├── sddm/                SDDM 登录屏 QML
├── kwin/                KWin 效果配置补丁
└── cursors/             光标主题入口

internal/                Go 内部包
├── tokens/              令牌加载、解析、合并
│   ├── loader.go        JSON 加载 + 嵌套键展平
│   ├── resolver.go      {key} 引用解析（最多 10 轮）
│   └── overrides.go     配置层合并逻辑
├── renderer/            模板渲染引擎
│   ├── renderer.go      文件/目录渲染
│   └── funcs.go         模板函数（hexToRGB 等）
└── installer/           主题安装与 KDE 系统设置应用
    ├── installer.go     安装函数 + ApplySystemSettings
    └── kwin.go          kwinrc 补丁应用

cmd/aether/main.go       CLI 入口（build / tokens / config / install）

dist/                    构建产物（gitignored）
├── color-scheme/        Aether-Dark.colors / Aether-Light.colors
├── plasma-theme/        Aether-Dark/ / Aether-Light/
├── kvantum/             Aether-Dark/ / Aether-Light/
├── look-and-feel/       com.aether.kde/
├── sddm/                Aether-Dark/ / Aether-Light/
├── gtk/                 Aether-Dark/ / Aether-Light/
├── klassy/              Aether-Dark.kcsrc / Aether-Light.kcsrc
├── konsole/             Aether-Dark.colorscheme + .profile 等
└── kate/                Aether-Dark.theme / Aether-Light.theme
```

### 数据流

```
primitive/color.json  ──┐
primitive/blur.json   ──┤  tokens.Load()
primitive/scale.json  ──┘
                         ↓
semantic/dark.json    ──→ tokens.Resolve()  →  展平 TokenMap (map[string]string)
accent/blue.json      ──→ tokens.MergeOverrides()        ↓
config/defaults.json  ──→ tokens.MergeOverrides()  →  renderer.New(tokenMap)
config/user.json      ──┘                                 ↓
                                                   src/**/*.tmpl  →  dist/**/*
```

---

## 3. 令牌系统

### 3.1 三层结构

#### 原始值层（Primitive）

原始值是不含语义的纯数值，只描述"是什么"，不描述"用在哪"。

```json
// tokens/primitive/color.json（节选）
{
  "gray": {
    "950": "#141416",   // 最深背景
    "900": "#1C1C1E",   // 基础背景
    "800": "#242428",   // 浮起背景
    "700": "#2C2C30",   // 覆盖层/弹出背景
    "100": "#F5F5F7"    // 主文字
  },
  "blue": {
    "600": "#0066CC",   // 按下状态
    "500": "#0A84FF",   // 强调默认（macOS 蓝）
    "400": "#409CFF",   // 悬停状态
    "alpha20": "rgba(10,132,255,0.20)"
  },
  "white": {
    "alpha08": "rgba(255,255,255,0.08)",
    "alpha12": "rgba(255,255,255,0.12)"
  }
}
```

键名规则：`{类别}.{级别}` 或 `{类别}.alpha{百分比}`

#### 语义层（Semantic）

语义层用 `{primitive.key}` 引用原始值，赋予使用语境。暗色/亮色分别在 `dark.json` 和 `light.json` 中定义，使得同一个模板自动适配两种变体。

```json
// tokens/semantic/dark.json（节选）
{
  "background": {
    "base":    "{gray.900}",     // 窗口/应用背景
    "raised":  "{gray.800}",     // 卡片、工具栏
    "overlay": "{gray.700}",     // 弹出层、菜单
    "desktop": "{gray.950}"      // 桌面底色
  },
  "accent": {
    "default":   "{blue.500}",   // 主强调色
    "hover":     "{blue.400}",
    "active":    "{blue.600}",
    "glow":      "{blue.alpha15}",
    "selection": "{blue.alpha30}"
  },
  "border": {
    "subtleAlpha":  "{white.alpha08}",
    "defaultAlpha": "{white.alpha12}"
  }
}
```

亮色变体（`light.json`）使用 `{black.alpha*}` 而非 `{white.alpha*}`，背景色也相应反转。

#### 配置层（Config）

配置层覆盖间距、模糊、圆角、字体等"可调参数"，不覆盖颜色语义。

```json
// config/defaults.json（节选）
{
  "radius.md":       "10",
  "blur.panel":      "32",
  "panel.opacity":   "0.72",
  "font.ui":         "PingFang SC",
  "font.ui.size":    "10",
  "cursor.theme":    "capitaine-cursors",
  "icon.theme":      "WhiteSur-purple-dark",
  "animation.speed": "3"
}
```

### 3.2 引用解析

令牌值中的 `{key}` 会被递归展开，最多 10 轮，直至所有引用都解析为字面值：

```
accent.default → {blue.500} → #0A84FF          ✓ 1 轮
accent.glow    → {blue.alpha15}                  1 轮
             → rgba(10,132,255,0.15)            ✓ 2 轮（blue.alpha15 本身已是字面值）
```

若 10 轮后仍存在未解析引用，构建报错并指出问题令牌。

### 3.3 令牌合并顺序

后层覆盖前层，同名键取最后定义：

```
primitive  <  semantic(dark/light)  <  accent(blue/green/purple)  <  defaults.json  <  preset  <  user.json  <  --set
```

强调色的机制是把 `purple.json` 中的 `blue.*` 键替换为紫色值，其余语义层引用 `{blue.500}` 时自然拿到紫色，无需修改语义层。

### 3.4 合成令牌

构建时由 CLI 注入，不在 JSON 文件中定义：

| 令牌 | 值 | 来源 |
|------|-----|------|
| `theme.name` | `Aether-Dark` 或 `Aether-Light` | `-variant` 标志 |

---

## 4. 模板系统

### 4.1 模板语法

所有 `.tmpl` 文件使用 Go `text/template`，分隔符为 `{{ }}`。

```
{{ token "KEY" }}              → 令牌的解析值（字符串）
{{ hexToRGB (token "K") }}     → "R,G,B"        用于 KDE .colors / Konsole
{{ hexToRGBA (token "K") "0.88" }} → "rgba(R,G,B,0.88)"  用于 CSS/SVG
{{ hexToQtARGB (token "K") "0.82" }} → "#D11C1C1E"       用于 QML 颜色属性
{{ stripHash (token "K") }}    → "RRGGBB"（去掉 #）      用于 "#{{ stripHash ... }}"
{{ atoi (token "radius.md") }} → int                      用于 SVG 坐标运算
{{ sub 100 (mul 2 (atoi (token "radius.md"))) }} → int
```

### 4.2 模板函数完整参考

| 函数 | 签名 | 输出格式 | 适用场景 |
|------|------|----------|----------|
| `token` | `token(key) string` | 令牌原始值 | 任意 |
| `hexToRGB` | `hexToRGB(hex) string` | `R,G,B` | KDE .colors、Konsole |
| `hexToRGBA` | `hexToRGBA(hex, alpha) string` | `rgba(R,G,B,A)` | CSS、SVG |
| `hexToQtARGB` | `hexToQtARGB(hex, alpha) string` | `#AARRGGBB` | QML 颜色属性 |
| `qtRgb` | `qtRgb(hex, alpha) string` | `Qt.rgba(r,g,b,a)` | QML 表达式 |
| `stripHash` | `stripHash(s) string` | `RRGGBB` | QML/JSON 字符串内嵌 |
| `atoi` | `atoi(s) int` | int | SVG 坐标运算 |
| `sub` | `sub(a, b int) int` | int | SVG 坐标运算 |
| `mul` | `mul(a, b int) int` | int | SVG 坐标运算 |

### 4.3 典型模板片段

**KDE 颜色方案（`.colors`）**
```ini
[Colors:Window]
BackgroundNormal={{ hexToRGB (token "background.base") }}
ForegroundNormal={{ hexToRGB (token "text.primary") }}
```

**GTK CSS**
```css
@define-color window_bg_color {{ token "background.base" }};
@define-color headerbar_bg_color {{ hexToRGBA (token "background.base") (token "window.opacity") }};
@define-color accent_color {{ token "accent.default" }};
```

**Plasma SVG（毛玻璃面板）**
```xml
<style>.bg { fill: {{ hexToRGBA (token "background.panel") (token "panel.opacity") }}; }</style>
```

**Konsole 配色方案**
```ini
[Background]
Color={{ hexToRGB (token "terminal.background") }}
[Color1]
Color={{ hexToRGB (token "terminal.red") }}
[General]
Opacity={{ token "terminal.opacity" }}
```

**QML（SDDM 登录屏）**
```qml
color: "#{{ stripHash (token "background.desktop") }}"
color: "{{ hexToQtARGB (token "background.base") "0.82" }}"
border.color: passField.activeFocus
    ? "#{{ stripHash (token "accent.default") }}"
    : "{{ token "border.subtleAlpha" }}"
```

**Kate 语法高亮**
```json
"editor-colors": {
    "BackgroundColor": "#{{ stripHash (token "background.base") }}",
    "SearchHighlight": "#{{ stripHash (token "accent.default") }}"
},
"text-styles": {
    "Keyword": { "text-color": "#{{ stripHash (token "terminal.red") }}", "bold": true }
}
```

---

## 5. 构建系统

### 5.1 CLI 命令

```
aether <command> [flags]

Commands:
  build       从设计令牌构建所有主题产物
  tokens      检视解析后的令牌值
  config      管理用户令牌覆盖
  install     构建 + 安装 + 应用系统设置
  uninstall   移除所有已安装的 Aether 主题文件
```

### 5.2 build

```bash
aether build [flags]

Flags:
  -variant  dark|light          暗色或亮色变体（默认: dark）
  -accent   blue|green|purple   强调色（默认: blue）
  -preset   minimal|standard|vivid
  -set      key=value[,...]     内联令牌覆盖
```

**示例**
```bash
aether build                                    # 暗色蓝色
aether build -variant light -accent purple      # 亮色紫色
aether build -preset vivid                      # 深度模糊预设
aether build -set "radius.md=12,panel.opacity=0.80"  # 临时覆盖
```

**构建产物**（输出至 `dist/`）

| 产物 | 路径 | 说明 |
|------|------|------|
| KDE 颜色方案 | `dist/color-scheme/Aether-Dark.colors` | Plasma 全局颜色 |
| Plasma 桌面主题 | `dist/plasma-theme/Aether-Dark/` | 面板/任务栏 SVG |
| Kvantum Qt 主题 | `dist/kvantum/Aether-Dark/` | Qt 小部件外观 |
| Look & Feel 包 | `dist/look-and-feel/com.aether.kde/` | 全局主题（含启动屏） |
| SDDM 登录屏 | `dist/sddm/Aether-Dark/` | QML 登录界面 |
| GTK 主题 | `dist/gtk/Aether-Dark/` | GTK 3 + GTK 4 CSS |
| Klassy 装饰预设 | `dist/klassy/Aether-Dark.kcsrc` | 窗口装饰配置 |
| Konsole 配色 | `dist/konsole/Aether-Dark.colorscheme` | 16 色 + Faint/Intense |
| Konsole 配置文件 | `dist/konsole/Aether-Dark.profile` | 字体、模糊、滚动 |
| Kate 主题 | `dist/kate/Aether-Dark.theme` | KSyntaxHighlighting |

### 5.3 install

```bash
aether install [flags]

Flags:
  -variant  dark|light          （默认: dark）
  -accent   blue|green|purple   （默认: blue）
  -apply    true|false          是否立即应用到当前 KDE 会话（默认: true）
```

`install` 在内部依次执行：
1. `build`（构建所有产物）
2. 复制文件到 XDG 目录（见下表）
3. 调用 `plasma-apply-*` 激活主题
4. 通过 `kwriteconfig6` 应用系统设置
5. `qdbus6` 通知 KWin 和 Plasma Shell 重载

**安装目标**

| 组件 | 安装路径 |
|------|---------|
| 颜色方案 | `~/.local/share/color-schemes/` |
| Plasma 桌面主题 | `~/.local/share/plasma/desktoptheme/Aether-Dark/` |
| Kvantum | `~/.config/Kvantum/Aether-Dark/` |
| Look & Feel | `~/.local/share/plasma/look-and-feel/com.aether.kde/` |
| SDDM | `~/.local/share/sddm/themes/Aether-Dark/` |
| GTK | `~/.local/share/themes/Aether-Dark/` |
| Klassy | `~/.config/klassy-aether-dark.kcsrc` |
| Konsole | `~/.local/share/konsole/` |
| Kate | `~/.local/share/org.kde.syntax-highlighting/themes/` |

**系统设置自动应用**（通过 `kwriteconfig6`）

| 设置 | 效果 |
|------|------|
| KRunner `FreeFloating=true` | 搜索框居中浮动（Spotlight 风格） |
| KWin `blurEnabled=true` | 窗口模糊 |
| KWin `overviewEnabled=true` | Mission Control 任务概览 |
| KWin `AnimationSpeed` | 动画速度（来自令牌） |
| KDE `SingleClick=false` | 双击打开文件（macOS 风格） |
| 字体 | PingFang SC UI 字体 + Source Code Pro 等宽 |
| 光标 | capitaine-cursors，尺寸 24 |
| 图标 | WhiteSur-purple-dark |
| Dolphin | 72px 图标预览，精简侧边栏 |

### 5.4 tokens

```bash
aether tokens -show                             # 暗色蓝色完整令牌表
aether tokens -show -variant light -accent green  # 亮色绿色令牌表
```

### 5.5 config

```bash
aether config -list     # 列出所有可配置令牌及默认值
```

### 5.6 uninstall

```bash
aether uninstall        # 移除所有已安装文件（不还原系统设置）
```

---

## 6. 主题覆盖范围

### 6.1 KDE Plasma Shell

**Plasma 桌面主题**（`src/plasma-theme/`）

共 12 个 SVG 模板，覆盖所有 Plasma 原生组件：

| 文件 | 组件 |
|------|------|
| `panel-background.svg.tmpl` | 面板背景（毛玻璃，72% 不透明） |
| `translucent/panel-background.svg.tmpl` | 透明面板变体 |
| `opaque/panel-background.svg.tmpl` | 不透明面板变体 |
| `widgets/tasks.svg.tmpl` | 任务栏按钮（normal/hover/active/attention/focus） |
| `widgets/button.svg.tmpl` | 通用按钮状态 |
| `widgets/scrollbar.svg.tmpl` | 滚动条滑块 |
| `widgets/slider.svg.tmpl` | 滑块控件 |
| `widgets/lineedit.svg.tmpl` | 输入框 |
| `widgets/tooltip.svg.tmpl` | 工具提示气泡 |
| `widgets/frame.svg.tmpl` | 通用框架 |
| `widgets/pager.svg.tmpl` | 虚拟桌面分页器 |
| `widgets/busywidget.svg.tmpl` | 加载指示器 |
| `widgets/separator.svg.tmpl` | 分隔线 |
| `widgets/background.svg.tmpl` | 通用组件背景 |
| `dialogs/background.svg.tmpl` | 对话框背景 |

Plasma SVG 使用 9-piece 系统（hint 元素控制边距，corner/edge/center 元素拼合）。

**KDE 颜色方案**（`.colors`）

提供完整的 KDE 颜色角色映射：Window、Button、View、Selection、Tooltip、Complementary、Header 等所有区域，包含 Normal/Link/Visited/Hover/Focus 等所有状态。

### 6.2 Qt 应用（Kvantum）

**Kvantum 主题**（`src/kvantum/`）

- `Aether.kvconfig.tmpl`：完整 Kvantum 样式配置，覆盖 40+ 小部件类型
- `Aether.svg.tmpl`：小部件图集（Widget Atlas），115 个 SVG 元素：
  - PanelButtonCommand / PanelButtonTool（工具栏按钮）
  - LineEdit / ComboBox（输入类控件）
  - CheckBox / RadioButton（选择控件）
  - ScrollBar（4 状态滑块：normal/hover/focused/pressed）
  - Slider / Progressbar
  - Tab / Menu / MenuItem / MenuBar
  - ToolTip / ItemView / Window

所有填充色均通过令牌驱动，深色/亮色变体使用不同的 `white.alpha*` / `black.alpha*` 系列。

### 6.3 GTK 应用

**GTK 3**（`src/gtk/gtk-3.0/gtk.css.tmpl`）

完整覆盖：
- `@define-color` 变量系统（20+ 颜色角色）
- Window / Headerbar / Toolbar 背景
- Entry / Button / Combobox 控件
- Popover / Menu / Tooltip 弹出层（毛玻璃）
- Sidebar / Pane 侧边栏
- Scrollbar / Switch / Slider
- Notebook（标签页）
- Selection / Link 状态

**GTK 4**（`src/gtk/gtk-4.0/gtk.css.tmpl`）

基于 GTK 4 libadwaita `@define-color` 规范，所有颜色变量均对接到同名 Aether 令牌。

### 6.4 窗口装饰（Klassy）

`src/klassy/Aether-Dark.kcsrc.tmpl` 提供 Klassy 装饰预设：

- 交通灯按钮（macOS 风格，close=#FF5F57 / minimize=#FFBD2E / maximize=#28C840）
- 圆角半径来自 `radius.window` 令牌
- 按钮间距、位置通过 `traffic.*` 令牌控制

安装后需在 **系统设置 > 窗口装饰 > Klassy > 导入预设** 手动加载 `~/.config/klassy-aether-dark.kcsrc`。

### 6.5 终端（Konsole）

**`Aether.colorscheme.tmpl`** — 完整 16 色 ANSI 配色方案：

| 角色 | 深色变体 | 亮色变体 |
|------|---------|---------|
| 前景 | #F5F5F7（text.primary） | #1C1C1E |
| 背景 | #1C1C1E（background.base） | #FFFFFF |
| 黑色 | #141416 | #1C1C1E |
| 红色 | #FF453A（semantic.destructive） | #FF453A |
| 绿色 | #30D158（semantic.success） | #1A7A35 |
| 黄色 | #FFD60A（semantic.warning） | #D4A017 |
| 蓝色 | #0A84FF（blue.500） | #0052A3（blue.600） |
| 洋红 | #BF5AF2（purple.500） | #BF5AF2 |
| 青色 | #64D2FF（semantic.info） | #2980B9 |
| 白色 | #F5F5F7（gray.100） | #48484C |

每种颜色均有 Faint（淡色）和 Intense（加深/加亮）变体，共 27 个色值。

**`Aether.profile.tmpl`** — Konsole 配置：
- 字体：Source Code Pro 12pt，抗锯齿，粗体加深
- 透明度：90%，背景模糊开启
- 滚动历史：10,000 行
- 光标：块形，闪烁

### 6.6 编辑器（Kate / KWrite）

**`Aether.theme.tmpl`** — KSyntaxHighlighting JSON 主题：

编辑器颜色（`editor-colors`）：背景、行号、当前行高亮、括号匹配、折叠、搜索高亮、选区、书签/断点标记等 25 个角色。

文本样式（`text-styles`）：

| 元素 | 颜色 | 样式 |
|------|------|------|
| Keyword | terminal.red | bold |
| Function | terminal.blue | — |
| Variable | terminal.magenta | — |
| DataType | terminal.cyan | italic |
| String | terminal.green | — |
| Comment | text.disabled | italic |
| Number | terminal.magenta | — |
| Alert | semantic.destructive | bold |
| Error | semantic.destructive | underline |

适用于 Kate、KWrite 以及任何使用 KSyntaxHighlighting 库的应用。

### 6.7 登录屏（SDDM）

**`Main.qml.tmpl`** — 完整 QML 登录界面：

- 时钟（72px 大字，居上 18%）
- 登录卡片（圆角，毛玻璃背景，垂直居中偏下）
- 用户头像（首字母圆形头像）
- 密码输入框（焦点状态：强调色边框）
- 登录按钮（三态颜色：默认/悬停/按下）
- 底栏：会话选择 ComboBox + 电源按钮组

所有颜色通过令牌驱动，QML 半透明色使用 `#AARRGGBB` 格式（`hexToQtARGB`）。

### 6.8 全局主题包（Look & Feel）

`src/look-and-feel/` 包含：

- `contents/defaults.tmpl`：注册颜色方案、桌面主题、字体、Kvantum 样式、Klassy 装饰、KWin 效果等所有全局默认值
- `contents/splash/Splash.qml.tmpl`：启动屏（动画加载条，强调色驱动）
- `contents/layouts/`：桌面布局 JS（底部面板，macOS Dock 风格）
- `metadata.json`：主题包元数据

---

## 7. 快速开始

### 7.1 前置依赖

```bash
# 必须
sudo pacman -S kvantum          # Qt 小部件主题引擎（必须）
# klassy 已安装（6.5.3-1）
# capitaine-cursors 已安装
# WhiteSur-purple-dark 图标已安装
```

确认 Go 环境：
```bash
go version   # 需要 Go 1.21+
```

### 7.2 构建并安装（一条命令）

```bash
cd ~/桌面/dev/kde-mine
./aether install
```

等价于手动执行：
```bash
./aether build
./aether install -apply=false  # 仅复制文件
# 然后应用主题 + 系统设置
```

### 7.3 安装后手动步骤

安装脚本会自动完成大部分配置，但以下两项需要手动操作：

**① 窗口装饰（必须）**

系统设置 → 外观 → 窗口装饰 → Klassy → 点击右上角菜单 → 导入预设
→ 选择 `~/.config/klassy-aether-dark.kcsrc`

**② Konsole 配置文件**

打开 Konsole → 设置 → 编辑当前配置文件 → 切换到 `Aether-Dark`

**③ Kate 颜色主题（可选）**

Kate → 设置 → 配置 Kate → 颜色与字体 → 选择 `Aether-Dark`

**④ SDDM 登录屏（可选，需 root）**

```bash
sudo cp -r dist/sddm/Aether-Dark /usr/share/sddm/themes/
# 然后在系统设置 → 启动与关机 → 登录屏幕 中选择 Aether-Dark
```

**⑤ 如果效果未立即生效**

注销并重新登录，或重启 KWin：
```bash
kwin_wayland --replace &   # Wayland
# 或
kwin_x11 --replace &       # X11
```

---

## 8. 配置参考

### 8.1 用户配置文件

创建 `config/user.json` 覆盖默认值（该文件已在 `.gitignore` 中）：

```json
{
  "radius.md":      "12",
  "panel.opacity":  "0.80",
  "font.ui":        "SF Pro Text",
  "icon.theme":     "WhiteSur-purple"
}
```

### 8.2 预设

| 预设 | 描述 | 适用场景 |
|------|------|---------|
| `minimal` | 无模糊、实色背景、小圆角 | 低性能 GPU、极简偏好 |
| `standard` | 平衡参数 | 大多数场景 |
| `vivid` | 深度模糊、大圆角、强阴影 | 高性能 GPU、最强视觉效果 |

```bash
aether build -preset vivid
aether install -preset vivid   # 注：install 当前不传 -preset，需扩展
```

### 8.3 可配置令牌完整列表

```bash
aether config -list
```

| 令牌 | 默认值 | 说明 |
|------|--------|------|
| `radius.window` | `12` | 窗口圆角半径（px） |
| `radius.sm` | `6` | 小圆角（按钮等） |
| `radius.md` | `10` | 中圆角（输入框等） |
| `radius.lg` | `14` | 大圆角（卡片等） |
| `radius.xl` | `18` | 超大圆角（对话框等） |
| `blur.panel` | `32` | 面板模糊半径 |
| `blur.menu` | `48` | 菜单/弹出层模糊半径 |
| `blur.window` | `20` | 窗口模糊半径 |
| `panel.opacity` | `0.72` | 面板不透明度 |
| `menu.opacity` | `0.75` | 菜单不透明度 |
| `window.opacity` | `0.88` | 窗口不透明度 |
| `font.ui` | `PingFang SC` | 界面字体 |
| `font.ui.size` | `10` | 界面字体大小（pt） |
| `font.mono` | `Source Code Pro` | 等宽字体 |
| `font.mono.size` | `12` | 等宽字体大小（pt） |
| `terminal.opacity` | `0.90` | 终端透明度 |
| `animation.speed` | `3` | KWin 动画速度（1-5） |
| `cursor.theme` | `capitaine-cursors` | 光标主题名称 |
| `cursor.size` | `24` | 光标大小（px） |
| `icon.theme` | `WhiteSur-purple-dark` | 图标主题名称 |

### 8.4 变体与强调色组合

```bash
# 6 种预设组合（可继续叠加 -preset / -set）
aether build -variant dark  -accent blue    # 默认：深色蓝色（macOS 风格）
aether build -variant dark  -accent green   # 深色绿色
aether build -variant dark  -accent purple  # 深色紫色
aether build -variant light -accent blue    # 亮色蓝色（GNOME 风格）
aether build -variant light -accent green   # 亮色绿色
aether build -variant light -accent purple  # 亮色紫色
```

---

## 9. 令牌参考

### 9.1 背景层

| 令牌 | 深色值 | 亮色值 | 用途 |
|------|--------|--------|------|
| `background.desktop` | `#141416` | `#E8E8ED` | 桌面底色 |
| `background.base` | `#1C1C1E` | `#FFFFFF` | 窗口/应用背景 |
| `background.raised` | `#242428` | `#F5F5F7` | 卡片、工具栏 |
| `background.overlay` | `#2C2C30` | `#EBEBF0` | 弹出层、菜单 |
| `background.panel` | `#1C1C1E` | `#F5F5F7` | 面板（不透明底色） |

### 9.2 文字

| 令牌 | 深色值 | 亮色值 | 用途 |
|------|--------|--------|------|
| `text.primary` | `#F5F5F7` | `#1C1C1E` | 主文字 |
| `text.secondary` | `#98989D` | `#6E6E73` | 次要文字 |
| `text.disabled` | `#6E6E73` | `#AEAEB2` | 禁用状态 |
| `text.onAccent` | `#FFFFFF` | `#FFFFFF` | 强调色上的文字 |

### 9.3 强调色（以蓝色为例）

| 令牌 | 值 | 用途 |
|------|-----|------|
| `accent.default` | `#0A84FF` | 主强调色 |
| `accent.hover` | `#409CFF` | 悬停 |
| `accent.active` | `#0066CC` | 按下 |
| `accent.muted` | `rgba(…,0.20)` | 切换按钮背景 |
| `accent.glow` | `rgba(…,0.15)` | 任务栏活跃指示 |
| `accent.selection` | `rgba(…,0.30)` | 文字选区 |
| `accent.focusBg` | `rgba(…,0.08)` | 焦点背景 |
| `accent.focusRing` | `rgba(…,0.25)` | 焦点环 |

紫色强调色时，以上令牌均指向紫色系值（`{purple.500}` 等）。

### 9.4 边框

| 令牌 | 深色值 | 用途 |
|------|--------|------|
| `border.subtle` | `#1E1E22` | 最细分隔线 |
| `border.subtleAlpha` | `rgba(255,255,255,0.08)` | SVG/CSS 半透明边框 |
| `border.defaultAlpha` | `rgba(255,255,255,0.12)` | 标准边框 |
| `border.input` | `rgba(255,255,255,0.10)` | 输入框边框 |

### 9.5 交通灯按钮

| 令牌 | 值 |
|------|-----|
| `traffic.close` | `#FF5F57` |
| `traffic.minimize` | `#FFBD2E` |
| `traffic.maximize` | `#28C840` |
| `traffic.inactive` | `#484848` |

---

## 10. 开发者指南

### 10.1 项目结构

```
aether.dev/kde           Go 模块名
├── cmd/aether/          CLI 入口
└── internal/
    ├── tokens/          令牌子系统（无外部依赖）
    ├── renderer/        渲染子系统（无外部依赖）
    └── installer/       安装子系统（调用外部 KDE 工具）
```

全项目仅依赖 Go 标准库，无第三方模块。

### 10.2 添加新令牌

1. 在 `tokens/primitive/color.json` 添加原始值（若需要）
2. 在 `tokens/semantic/dark.json` 和 `light.json` 中用 `{key}` 引用它
3. 在相关模板中使用 `{{ token "new.token" }}`
4. `./aether tokens -show` 验证解析结果

### 10.3 添加新模板

1. 在 `src/` 合适目录创建 `filename.ext.tmpl`（注意：`.tmpl` 扩展名会被去掉）
2. 在 `cmd/aether/main.go` 的对应 `build*` 函数中确认该目录已被 `renderDir` 遍历
3. `./aether build` 验证输出

### 10.4 添加新强调色

1. 创建 `tokens/accent/yourcolor.json`，覆盖 `blue.*` 命名空间：
   ```json
   {
     "blue": {
       "600": "#...",
       "500": "#...",
       "400": "#...",
       "alpha20": "rgba(...,0.20)",
       "alpha15": "rgba(...,0.15)"
     }
   }
   ```
2. 在 `internal/tokens/loader.go` 的 accent 加载逻辑中加入新名称
3. `aether build -accent yourcolor` 使用

### 10.5 运行测试

```bash
go test ./...                        # 全部测试（23 个）
go test ./internal/tokens/...        # 令牌子系统
go test ./internal/renderer/...      # 渲染子系统
```

测试覆盖：令牌加载与展平、引用解析、循环引用检测、合并覆盖、所有模板函数。

### 10.6 调试令牌

```bash
# 检查特定前缀的令牌
./aether tokens -show | grep "^accent\."

# 对比两种变体的同一令牌
./aether tokens -show -variant dark  | grep "border.subtleAlpha"
./aether tokens -show -variant light | grep "border.subtleAlpha"

# 临时覆盖测试
./aether build -set "panel.opacity=1.0,blur.panel=0"
```

### 10.7 模板调试

```bash
# 直接查看渲染结果
./aether build && cat dist/plasma-theme/Aether-Dark/widgets/tasks.svg

# 检查 QML 颜色格式
cat dist/sddm/Aether-Dark/Main.qml | grep "color:"
```

---

## 依赖清单

| 组件 | 包名 | 状态 |
|------|------|------|
| Klassy 窗口装饰 | `klassy` | ✓ 已安装 6.5.3-1 |
| Kvantum Qt 引擎 | `kvantum` | ✗ 需要安装 |
| capitaine-cursors | — | ✓ 已安装 |
| WhiteSur 图标 | — | ✓ 已安装（purple-dark 变体） |
| PingFang SC 字体 | — | ✓ 系统内置 |
| Source Code Pro | — | ✓ 已安装 |

安装缺失依赖：
```bash
sudo pacman -S kvantum
```

---

*由 `aether.dev/kde` 构建系统驱动 — 所有主题产物均从设计令牌自动生成，请勿直接编辑 `dist/` 目录中的文件。*
