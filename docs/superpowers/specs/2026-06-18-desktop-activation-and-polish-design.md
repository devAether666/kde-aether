# Aether-Dark — Live Activation & Visual Polish (Design)

**Date:** 2026-06-18
**Status:** Approved-pending-review
**Target system:** KDE Plasma 6.6.5 / KWin / Wayland on CachyOS
**Author:** session with zd

---

## 1. Problem statement

The previous sessions built a complete, well-tokenized theme into `dist/` and installed
several subsystems, and unit tests pass. **But tests only verify that templates *render* —
they never verify the theme is *activated and visible* on the running desktop.** Live
inspection of the user's session proved that multiple critical activation steps were never
done or were wrong, so a large amount of correct work is **inert**.

### Evidence (read from the live session, 2026-06-18)

| Subsystem | Generated | Actually active? | Finding |
|---|---|---|---|
| Klassy window decoration | yes | **yes** | live `~/.config/klassyrc` is byte-identical to `dist/klassy/Aether-Dark.kcsrc` (`DrawTitleBarSeparator=false`, `ButtonShape=Circle`, `CornerRadius=16`) |
| Color scheme | yes | yes | `kdeglobals ColorScheme=Aether-Dark` |
| Plasma desktop theme | yes | yes | `plasmarc Theme=Aether-Dark` |
| **Kvantum (Qt widget style)** | installed | **NO** | `kdeglobals widgetStyle=Klassy`, **not** `kvantum` → all Kvantum polish (separators, scrollbars, tooltips, padding) never loads |
| **GTK** | templated | **NO** | `gtk-theme=Breeze` → GTK separator elimination is inert |
| **Rounded-corner clipping** | n/a | **NO** | no corner/clip effect installed; orphan `[Effect-roundcorners]` config points at a non-existent binary |
| **Blur (frosted glass)** | n/a | **NO** | `kwin-effect-forceblur`/Better-Blur not installed; built-in blur needs translucent surfaces that don't exist |
| Icon theme | n/a | third-party | `WhiteSur-purple-dark` (kept by user) |
| Dock | default panel | small | standard `org.kde.panel` (formfactor=2), not an enlarged floating dock |

### Mapping evidence → the user's reported symptoms

1. **Titlebar "underline" + separator lines in System Settings / apps** → Qt apps use the
   Klassy/Breeze widget style, not Kvantum, so the header/toolbar separators are drawn and
   the "eliminate separators" work never runs.
2. **Buttons not circular** → Klassy config is already correct (circular traffic lights);
   the live decoration was almost certainly never reloaded (`KWin reconfigure`) after the
   write, or the user is judging in-app buttons (un-unified Qt style).
3. **Corner aliasing ("锯齿")** → nothing clips the square app content to the decoration's
   rounded corners on Wayland, so the square corner shows through the rounded mask. The
   previous "disable roundcorners" change removed the only clipping path.
4. **No frosted glass** → no Better-Blur effect + opaque surfaces + inert Kvantum.
5. **Dock too small** → it is a plain panel, never converted to a floating dock.
6. **Docs reference files that don't exist** → README activation paths drifted from the
   actual generated/installed paths.

### Root cause (one sentence)

**Build ≠ apply ≠ activate ≠ verify.** The pipeline stops at "rendered into `dist/`" and
the activation + live verification steps are missing, so correct output never reaches the
screen and regressions go unnoticed.

---

## 2. Goals & non-goals

### Goals
- **Full automation — no manual file copying or KCM clicking.** `aether install` performs the
  whole lifecycle end-to-end: build → deploy `dist/` into every target dir → install missing
  dependencies (Kvantum, the blur effect) via the detected pkg manager → activate (widgetStyle,
  themes, effects) → hot-reload (`KWin reconfigure`, restart plasmashell). The **only** manual
  touchpoints are (a) entering the **sudo password** when system packages/`/usr` writes are
  required, and (b) the **rare logout** for changes KWin cannot hot-apply. Everything else,
  including writing `klassyrc` directly (no "import preset" step) and copying SDDM via sudo, is
  automated. A `--no-deps` flag lets advanced users opt out of automatic package installs.
- Make the **already-correct** work actually visible (activation), verified on the live desktop.
- Clean, **anti-aliased**, **unified** rounded corners — no jaggies, consistent radius.
- Real **frosted-glass blur** on windows, panels, menus, and the dock.
- **Eliminate internal separator lines** in Qt (System Settings, Dolphin, Kate) and GTK apps,
  for the unified macOS/GNOME-50 panel look.
- macOS-style **floating, centered, enlarged dock** with blur and rounded corners.
- Fix titlebar app-icon margins and confirm circular window buttons.
- A **`doctor`/`verify` capability** so "built but not applied" can never silently happen again.
- Reconcile **docs** with reality; record session data.

### Non-goals
- No rewrite of the token/build architecture (it works).
- No change of icon theme (user keeps WhiteSur-purple).
- No Plasma-5 mechanisms (Latte Dock stays dead; use native Plasma 6 panels).
- No per-window-type variable radius (KWin can't easily express it; one window radius).

---

## 3. Design decisions (user-confirmed)

| Decision | Value |
|---|---|
| **Corner radius (concentric)** | window **12**, card/surface **10**, menu/popover **10**, button/input **7**, tooltip **8**, dock **16** |
| **Blur / translucency** | **medium frost**: panels/menus/popovers ~**85–90%** opaque + strong blur; readable |
| **Dock** | **macOS floating, centered**: ~**60px** thick, ~**48px** icons, rounded **16** + blur, icons-only task manager |
| **Accent** | **blue** (unchanged); icons remain WhiteSur-purple by user choice |

**Concentric principle (macOS Tahoe 26):** every nested element's radius sits inside its
container's radius (window 12 ⊃ card 10 ⊃ input 7). One source of truth in `tokens/`,
propagated to Klassy decoration, the blur effect, Kvantum, the Plasma theme, and GTK so all
radii agree.

---

## 4. Architecture & phases

Strategy: **surgical activation + live-verified polish**, not rewrite. Four phases, each
phase ends with a screenshot proof.

### Verification loop (applies to every visible change)
1. `spectacle -b -n` (full screen and/or the specific window) **before**.
2. Make change → write config → `qdbus6 org.kde.KWin /KWin reconfigure` (and/or restart the
   relevant component; logout only if unavoidable).
3. `spectacle` **after**; read the image; compare to intent.
4. Only claim done when the screenshot shows it. Save shots to `/tmp/aether-verify/`.

### Phase P0 — Activation & verification (highest ROI: makes existing work visible)
- **Switch Qt widget style to Kvantum**: `kdeglobals [KDE] widgetStyle=kvantum`; wire into the
  installer's `ApplySystemSettings` so it is idempotent. Verify a Qt app (System Settings)
  picks up Kvantum.
- **Activate GTK theme**: audit how the project ships GTK (named theme vs `gtk.css` injection);
  ensure GTK-3/4 actually use the Aether output (not Breeze). Verify a GTK app.
- **Audit the build→dist→install path** per subsystem: several `dist/` subdirs are empty even
  though the subsystem is installed (installer writes directly elsewhere). Make `dist/` the
  honest staging mirror of what gets installed; fix any subsystem that is built but not
  installed/activated.
- **Reload running components** so already-correct config (Klassy circular buttons, no
  separator) actually shows; confirm via screenshot.
- **`aether doctor`** command: diff *intended* vs *live* activation state — widgetStyle,
  ColorScheme, plasma theme, decoration theme, Kvantum theme, GTK theme, required KWin effects
  installed/enabled — and report PASS/FAIL per row. This is the regression guard.

### Phase P1 — Anti-aliased corners + frosted-glass blur
- **Install a Better-Blur-family effect for Plasma 6.6.5/Wayland.** Primary candidate
  `kwin-effects-glass-git` (explicitly Wayland 6.6+, AA rounded corners + force blur);
  fallback `kwin-effects-better-blur-dx` (stable 2.4.1). Verify it builds against 6.6.5;
  pick whichever builds + loads.
- **Disable the built-in blur**, enable the new effect; **remove the orphan
  `[Effect-roundcorners]`** stale config.
- **Configure the effect**: anti-aliasing on; corner radius = **12** (windows), with the
  effect's separate dock radius = **16** (menus follow the **10** Kvantum/decoration radius);
  medium frost
  brightness/saturation; force-blur the window classes that don't request blur (System
  Settings, Dolphin, Konsole, the panels) so glass is actually visible.
- **Make surfaces translucent** so there is something to blur: Kvantum translucency for app
  backgrounds, Plasma `translucent/` panel background, Klassy `BackgroundOpacity` aligned to
  the medium-frost target.
- **Revert the wrong "forceblur P6-incompatible" marking** (it referred to the AUR effect,
  which is P6-only); keep Latte-dock correctly marked dead.
- Verify: floating window over wallpaper shows blur; corners are smooth at 1× and check 1×
  scaling note (AA may glitch under fractional scaling — document if so).

### Phase P2 — Visual unification
- **Radius tokens → one concentric scale** (§3); reconcile `scale.json` (window 12) with the
  `user.json` override (currently 16 → set 12); propagate to Klassy `CornerRadius` /
  `IntegratedRoundedRectangleRadius`, the blur effect, Kvantum, Plasma theme SVGs, GTK CSS.
- **Eliminate Qt separators**: with Kvantum now active, set Kvantum to draw no toolbar/header/
  statusbar frames (already templated — verify it renders) **and** set the color scheme
  `[Colors:Header]`/header-inactive/`ViewSeparator` to match the background so Kirigami/Breeze
  apps show no divider lines (System Settings sidebar, Dolphin places panel, Kate).
- **Titlebar polish**: confirm `DrawTitleBarSeparator=false` renders (no underline); tune
  Klassy `InternalSpacingLeft/Right` + icon padding so the **app icon margin** is balanced;
  confirm **circular** traffic-light buttons on screen.
- **Dock**: convert the bottom panel to floating + centered + ~60px thick, Icons-Only Task
  Manager at ~48px, rounded 16 + blur. Express in the look-and-feel layout where possible so a
  fresh install reproduces it; otherwise patch `plasma-org.kde.plasma.desktop-appletsrc`
  idempotently. Verify on screen.
- **Cross-subsystem consistency pass**: menus, tooltips, popups, dialogs, comboboxes,
  scrollbars share the radius/blur/separator language. Screenshot each surface type.

### Phase P3 — Docs, doctor, session record
- Rewrite README activation section to match real generated/installed paths; document the
  effect install step and the `doctor` command; document fractional-scaling caveat if found.
- Update `memory/project_aether.md` (activation gaps + their fixes; the new doctor command;
  the effect dependency).
- Write `.remember/remember.md` handoff + session log.

---

## 4a. Install lifecycle & automation

`aether install` is the single entry point and is **idempotent** (safe to re-run). Order:

1. **Build** — render all templates from tokens into `dist/` (the honest staging mirror).
2. **Deps** — detect AUR helper (`paru`/`yay`) / `pacman`; for each missing dependency
   (Kvantum, the Better-Blur effect) run the install command (invokes `sudo`; user types
   password). Skipped with `--no-deps`; in that case `doctor` reports what's missing.
3. **Deploy** — copy `dist/` into the real target dirs automatically:
   `~/.local/share/{plasma/desktop-theme,plasma/look-and-feel,color-schemes,aurorae,icons}`,
   `~/.config/Kvantum/Aether-Dark/`, `~/.config/{gtk-3.0,gtk-4.0}/`, Konsole/Kate dirs,
   and write `~/.config/klassyrc` **directly** (no manual KCM import). SDDM to
   `/usr/share/sddm/themes/` via `sudo` when present.
4. **Activate** — set `widgetStyle=kvantum`, `ColorScheme`, plasma `Theme`, decoration
   `theme`, GTK theme, Kvantum `theme=Aether-Dark`, enable+configure the blur effect, disable
   the built-in blur, remove orphan effect config, apply the dock layout.
5. **Reload** — `qdbus6 org.kde.KWin /KWin reconfigure`; restart plasmashell if needed;
   print a one-line note only for the rare change that needs logout.
6. **Verify** — run `aether doctor`; print the PASS/FAIL table.

Flags: `--no-deps` (skip step 2), `--dry-run` (print actions, change nothing),
`--variant dark|light`, `--no-dock` (skip dock layout).

## 5. Components & boundaries

- **`tokens/`** — single source of truth for radius/blur/spacing. One concentric radius scale.
- **`internal/renderer`** — template funcs (unchanged; reused).
- **`internal/installer`** — owns the full lifecycle (§4a): dependency install, `dist/`→target
  deploy, `widgetStyle=kvantum`, GTK activation, effect enable/config, dock layout, hot-reload,
  and the `doctor` diff. Each apply step idempotent + verifiable; `--dry-run`/`--no-deps`.
- **`plugins/{blur,corners,dock}`** — reconciled to the real Plasma-6 mechanisms (Better-Blur
  effect for blur+corners; native panel for dock). Remove/repurpose P5-era assumptions.
- **`aether doctor`** — read-only command: intended-vs-live activation diff. No writes.

Each unit answerable: *what it does / how to use it / what it depends on.* The doctor command
makes the install path's correctness independently testable.

---

## 6. Risks & mitigations

- **AUR effect build fails on 6.6.5** → try primary then fallback fork; if both fail, fall back
  to Klassy-only corners and **disable rounding rather than ship jaggies**, and report clearly.
- **Fractional scaling + AA corners glitch** (known upstream) → detect user's scale; document;
  don't claim smooth if a screenshot shows otherwise.
- **widgetStyle=kvantum regresses some app** → screenshot System Settings/Dolphin/Kate before
  declaring done; keep the change idempotent and reversible.
- **Dock patch fragility** (appletsrc is stateful) → prefer look-and-feel layout; make any
  appletsrc patch idempotent and backed up.
- **Over-translucency hurts readability** → medium frost (85–90%) chosen; verify text contrast.

---

## 7. Testing & verification

- Existing Go unit tests (template rendering) stay green.
- **New**: `aether doctor` returns all-PASS on the live system after each phase.
- **Primary acceptance = screenshots** in `/tmp/aether-verify/` showing, per phase:
  P0 Kvantum/GTK active + no separators starting to disappear; P1 blur + smooth corners;
  P2 unified radii, no separators, balanced icon margin, circular buttons, floating dock;
  P3 docs match reality.

---

## 8. Out of scope / future
- Light variant parity pass (exists; not re-verified here).
- SDDM live test (needs root + logout).
- Accent/icon palette unification (user chose to keep blue accent + purple icons).
