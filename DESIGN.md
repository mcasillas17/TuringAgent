---
version: alpha
name: Turing Multiverse Workbench
description: Local-first AI orchestration workbench inspired by Spider-Man Beyond the Spider-Verse — pairing Beyond Void cobalt-indigo ink surfaces and Earth-1610 Daylight Print paper with four-voice chromatic semantics (Prowler Magenta, Electric Ultraviolet, Dimensional Rift Cyan, Miles Spider-Crimson), the faceted Sovereign Shutter TuringMark emblem, and strict Operate-mode legibility.
colors:
  primary: "#C91282"
  on-primary: "#FFFFFF"
  brand-accent: "#FF48C4"
  brand-muted: "#9A0C63"
  violet: "#A678FF"
  cyan: "#24E5FF"
  background: "#06070F"
  surface: "#0D1021"
  surface-raised: "#161A33"
  border: "#283054"
  on-surface: "#F2F4FF"
  on-surface-muted: "#9EA9CC"
  success: "#22E3A6"
  warning: "#FFC42E"
  danger: "#FF4D6A"
  on-danger: "#1A040A"
  error-container: "#340F1D"
  on-error-container: "#FFD2DC"
  light-primary: "#B81077"
  light-violet: "#6628D6"
  light-cyan: "#006A8C"
  light-background: "#F4F3FC"
  light-surface: "#FFFFFF"
  light-surface-raised: "#EAE8F9"
  light-border: "#CFCBE8"
  light-on-surface: "#0D0E1B"
  light-on-surface-muted: "#53526E"
  light-success: "#0A704E"
  light-warning: "#915600"
  light-danger: "#BE1534"
  light-error-container: "#FDEBF0"
  light-on-error-container: "#7B1028"
typography:
  page-title:
    fontFamily: System UI
    fontSize: 24px
    fontWeight: 700
    lineHeight: 1.25
    letterSpacing: -0.3px
  section-title:
    fontFamily: System UI
    fontSize: 16px
    fontWeight: 600
    lineHeight: 1.35
    letterSpacing: -0.01em
  card-title:
    fontFamily: System UI
    fontSize: 14.5px
    fontWeight: 600
    lineHeight: 1.4
  body-reading:
    fontFamily: System UI
    fontSize: 15px
    fontWeight: 400
    lineHeight: 1.6
  body-ui:
    fontFamily: System UI
    fontSize: 14px
    fontWeight: 400
    lineHeight: 1.5
  body-muted:
    fontFamily: System UI
    fontSize: 12.5px
    fontWeight: 400
    lineHeight: 1.45
  label-action:
    fontFamily: System UI
    fontSize: 13.5px
    fontWeight: 600
    lineHeight: 1.3
  label-chip:
    fontFamily: System UI
    fontSize: 11.5px
    fontWeight: 600
    lineHeight: 1.25
  code-inline:
    fontFamily: Menlo
    fontSize: 13px
    fontWeight: 400
    lineHeight: 1.5
  metric-value:
    fontFamily: System UI
    fontSize: 18px
    fontWeight: 700
    lineHeight: 1.2
    fontFeature: '"tnum"'
spacing:
  unit: 4px
  xs: 4px
  sm: 8px
  md: 12px
  lg: 16px
  xl: 24px
  page-pad: 28px
  sidebar-width: 268px
  reading-measure: 820px
  workspace-measure: 760px
rounded:
  sm: 6px
  DEFAULT: 8px
  md: 10px
  lg: 12px
  xl: 14px
  pill: 9999px
components:
  sidebar-shell:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.on-surface}"
    width: "{spacing.sidebar-width}"
    padding: "{spacing.md}"
  sidebar-nav-item:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.on-surface-muted}"
    typography: "{typography.label-action}"
    rounded: "{rounded.DEFAULT}"
    padding: "{spacing.sm}"
  sidebar-nav-item-selected:
    backgroundColor: "{colors.surface-raised}"
    textColor: "{colors.on-surface}"
    typography: "{typography.label-action}"
    rounded: "{rounded.DEFAULT}"
    padding: "{spacing.sm}"
  button-primary:
    backgroundColor: "{colors.primary}"
    textColor: "{colors.on-primary}"
    typography: "{typography.label-action}"
    rounded: "{rounded.DEFAULT}"
    padding: "{spacing.md}"
  button-primary-pressed:
    backgroundColor: "{colors.brand-muted}"
    textColor: "{colors.on-primary}"
    typography: "{typography.label-action}"
    rounded: "{rounded.DEFAULT}"
    padding: "{spacing.md}"
  button-primary-light:
    backgroundColor: "{colors.light-primary}"
    textColor: "{colors.on-primary}"
    typography: "{typography.label-action}"
    rounded: "{rounded.DEFAULT}"
    padding: "{spacing.md}"
  button-text:
    backgroundColor: "{colors.background}"
    textColor: "{colors.cyan}"
    typography: "{typography.label-action}"
    rounded: "{rounded.sm}"
    padding: "{spacing.sm}"
  button-text-light:
    backgroundColor: "{colors.light-background}"
    textColor: "{colors.light-cyan}"
    typography: "{typography.label-action}"
    rounded: "{rounded.sm}"
    padding: "{spacing.sm}"
  button-accent-text:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.brand-accent}"
    typography: "{typography.label-action}"
    rounded: "{rounded.sm}"
    padding: "{spacing.sm}"
  specialist-chip:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.violet}"
    typography: "{typography.label-chip}"
    rounded: "{rounded.pill}"
    padding: "{spacing.xs}"
  specialist-chip-light:
    backgroundColor: "{colors.light-surface}"
    textColor: "{colors.light-violet}"
    typography: "{typography.label-chip}"
    rounded: "{rounded.pill}"
    padding: "{spacing.xs}"
  composer-field:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.on-surface}"
    typography: "{typography.body-ui}"
    rounded: "{rounded.md}"
    padding: "{spacing.md}"
  chat-transcript:
    backgroundColor: "{colors.background}"
    textColor: "{colors.on-surface}"
    typography: "{typography.body-reading}"
    width: "{spacing.reading-measure}"
    padding: "{spacing.page-pad}"
  workspace-page-header:
    backgroundColor: "{colors.background}"
    textColor: "{colors.on-surface}"
    typography: "{typography.page-title}"
    width: "{spacing.workspace-measure}"
    padding: "{spacing.page-pad}"
  workspace-section-header:
    backgroundColor: "{colors.background}"
    textColor: "{colors.on-surface}"
    typography: "{typography.section-title}"
    padding: "{spacing.xs}"
  workspace-card:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.on-surface}"
    typography: "{typography.card-title}"
    rounded: "{rounded.md}"
    padding: "{spacing.lg}"
  workspace-notice:
    backgroundColor: "{colors.surface-raised}"
    textColor: "{colors.on-surface-muted}"
    typography: "{typography.body-muted}"
    rounded: "{rounded.lg}"
    padding: "{spacing.lg}"
  workspace-notice-light:
    backgroundColor: "{colors.light-surface-raised}"
    textColor: "{colors.light-on-surface-muted}"
    typography: "{typography.body-muted}"
    rounded: "{rounded.lg}"
    padding: "{spacing.lg}"
  workspace-card-light:
    backgroundColor: "{colors.light-surface}"
    textColor: "{colors.light-on-surface}"
    typography: "{typography.card-title}"
    rounded: "{rounded.md}"
    padding: "{spacing.lg}"
  page-canvas-light:
    backgroundColor: "{colors.light-background}"
    textColor: "{colors.light-on-surface}"
    typography: "{typography.body-ui}"
    padding: "{spacing.xl}"
  status-running-chip:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.cyan}"
    typography: "{typography.label-chip}"
    rounded: "{rounded.pill}"
    padding: "{spacing.xs}"
  status-success-chip:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.success}"
    typography: "{typography.label-chip}"
    rounded: "{rounded.pill}"
    padding: "{spacing.xs}"
  status-warning-chip:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.warning}"
    typography: "{typography.label-chip}"
    rounded: "{rounded.pill}"
    padding: "{spacing.xs}"
  status-danger-chip:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.danger}"
    typography: "{typography.label-chip}"
    rounded: "{rounded.pill}"
    padding: "{spacing.xs}"
  danger-badge:
    backgroundColor: "{colors.danger}"
    textColor: "{colors.on-danger}"
    typography: "{typography.label-chip}"
    rounded: "{rounded.pill}"
    padding: "{spacing.xs}"
  status-running-chip-light:
    backgroundColor: "{colors.light-surface}"
    textColor: "{colors.light-cyan}"
    typography: "{typography.label-chip}"
    rounded: "{rounded.pill}"
    padding: "{spacing.xs}"
  status-success-chip-light:
    backgroundColor: "{colors.light-surface}"
    textColor: "{colors.light-success}"
    typography: "{typography.label-chip}"
    rounded: "{rounded.pill}"
    padding: "{spacing.xs}"
  status-warning-chip-light:
    backgroundColor: "{colors.light-surface}"
    textColor: "{colors.light-warning}"
    typography: "{typography.label-chip}"
    rounded: "{rounded.pill}"
    padding: "{spacing.xs}"
  status-danger-chip-light:
    backgroundColor: "{colors.light-surface}"
    textColor: "{colors.light-danger}"
    typography: "{typography.label-chip}"
    rounded: "{rounded.pill}"
    padding: "{spacing.xs}"
  terminal-outcome-card:
    backgroundColor: "{colors.error-container}"
    textColor: "{colors.on-error-container}"
    typography: "{typography.body-ui}"
    rounded: "{rounded.DEFAULT}"
    padding: "{spacing.md}"
  terminal-outcome-card-light:
    backgroundColor: "{colors.light-error-container}"
    textColor: "{colors.light-on-error-container}"
    typography: "{typography.body-ui}"
    rounded: "{rounded.DEFAULT}"
    padding: "{spacing.md}"
  dialog-sheet:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.on-surface}"
    typography: "{typography.body-ui}"
    rounded: "{rounded.lg}"
    padding: "{spacing.xl}"
  bottom-sheet:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.on-surface}"
    typography: "{typography.body-ui}"
    rounded: "{rounded.xl}"
    padding: "{spacing.lg}"
  code-block:
    backgroundColor: "{colors.surface-raised}"
    textColor: "{colors.on-surface}"
    typography: "{typography.code-inline}"
    rounded: "{rounded.DEFAULT}"
    padding: "{spacing.md}"
  telemetry-stat:
    backgroundColor: "{colors.surface-raised}"
    textColor: "{colors.on-surface}"
    typography: "{typography.metric-value}"
    rounded: "{rounded.DEFAULT}"
    padding: "{spacing.md}"
  border-hairline-dark:
    backgroundColor: "{colors.border}"
    textColor: "{colors.on-surface}"
    padding: "{spacing.unit}"
  border-hairline-light:
    backgroundColor: "{colors.light-border}"
    textColor: "{colors.light-on-surface}"
    padding: "{spacing.unit}"
---

# Design System: Turing Multiverse Workbench

## Overview

**Creative North Star: "Anaglyph Chromatic Portal Ledger"** — TuringAgent fuses the discipline of a local-first AI orchestration workbench with the graphic print-craft of **Spider-Man: Beyond the Spider-Verse**: deep **Beyond Void** cobalt-indigo ink panels, electric **Prowler Magenta** conviction, **Electric Ultraviolet** dimensional structure, **Dimensional Rift Cyan** execution energy, **Miles Spider-Crimson** failure and anaglyph registration accents, **Portal Emerald** local trust, and **Solar Gold** approval gates. Dark appearance (**Beyond Void**) is the primary target for long dim-room desktop sessions; light appearance (**Earth-1610 Daylight Print**) derives from the luminous sky-lavender skyline palette with dedicated WCAG AA contrast pairs, and theme choices persist across restarts through local client storage.

The surface stays strictly in **Operate** mode. Faceted chromatic accents, radial dimensional warp rays, concentric rift rings, and Ben-Day halftones live exclusively on the `TuringMark` emblem, empty launchpad canvases, shell hairlines, and telemetry activity ramps — never over reading prose, diffs, hashes, or dense forms.

## Colors

Colors pair deep cobalt-indigo ink neutrals with a four-voice Beyond the Spider-Verse chromatic system, verified mathematically to exceed WCAG AA 4.5:1 across all 58 dark and light contrast pairs (`test/ui/design_system_test.dart`).

- **Beyond Void Ink Ladder (Dark):** Canvas {colors.background}, primary panels and sidebar {colors.surface}, elevated code wells and notices {colors.surface-raised}, crisp indigo-violet borders {colors.border}.
- **Prowler Magenta (Primary Interactive):** Solid filled primary actions (`New chat`, `Send`, `Approve`, `Save`) and Needs-you badges use {colors.primary} with {colors.on-primary} ink (5.40:1); pressed fills step to {colors.brand-muted} (8.06:1); dark-mode active accents use {colors.brand-accent} (6.27:1 on surface).
- **Electric Ultraviolet (Dimensional & Specialist Structure):** Specialist continuation chips, memory/settings section glyphs, active pill tints, opaque user-prompt surfaces, full-bordered Markdown blockquotes, and the midpoint of the shell hairline and telemetry chart ramp use {colors.violet} (6.07:1 on surface).
- **Dimensional Rift Cyan (Focus, Links & Live Execution):** Running tool calls, live delegation streams, markdown links, text buttons, connection probes, and input focus rings use {colors.cyan} (12.33:1 on surface).
- **Typography Ink (Dark):** Cool comic white {colors.on-surface} (18.33:1 on canvas) paired with lavender-slate metadata {colors.on-surface-muted} (8.09:1 on surface).
- **Semantic Portal Ink (Dark):** Portal Emerald {colors.success} (11.32:1) confirms local-only trust, healthy connections, copied state, and completed tools; Solar Gold {colors.warning} (11.85:1) marks approvals and remote egress; Miles Spider-Crimson {colors.danger} (5.86:1, with {colors.on-danger} at 6.12:1) signals failures and denials; error containers pair {colors.error-container} with {colors.on-error-container} (12.58:1). The `TuringMark` Sovereign Shutter emblem uses fixed calibrated dark/light gradient and facet hex values derived from these voices rather than dynamic UI tokens so the vector mark and exported platform icons stay identical.
- **Earth-1610 Daylight Print (Light, WCAG AA):** Sky-lavender paper {colors.light-background}, print-white cards {colors.light-surface}, cobalt-lilac wells {colors.light-surface-raised}, ink-violet borders {colors.light-border}, comic-ink black {colors.light-on-surface}, slate muted {colors.light-on-surface-muted}, and print-saturated AA inks: Prowler Magenta {colors.light-primary} (6.22:1), Electric Ultraviolet {colors.light-violet} (7.40:1), Dimensional Rift Cyan {colors.light-cyan} (6.10:1), Portal Emerald {colors.light-success} (6.10:1), Solar Ochre {colors.light-warning} (5.94:1), Spider-Crimson {colors.light-danger} (6.28:1), and rose containers {colors.light-error-container} / {colors.light-on-error-container} (9.41:1).

**The Single-Fill Action Rule.** Reserve solid Prowler Magenta fills exclusively for the single primary action per view (`New chat` on Home, `Send` when a draft is non-empty, `Approve`, `Save`); secondary and persistent utility controls (sidebar `New chat`, `Test connection`, `Pair device`, `Deny`, `Load earlier messages`, empty-composer `Send`) stay outlined, tonal, or text-only.

## Typography

One crisp platform sans family inherited from `ThemeData`'s base `textTheme` handles UI hierarchy and long-form reading, paired with monospace (`Menlo` with `monospace` fallback) exclusively for tool names, diffs, hashes, shortcut badges, URLs, and code blocks.

- **Reading Priority:** Assistant answers sit at {typography.body-reading} (15px, 1.6 line-height) directly on the Beyond Void canvas with a full-contrast one-click copy action aligned cleanly beside the reply.
- **Tight UI Scale:** Workspace titles sit at {typography.page-title} (24px, `-0.3px` tracking), section headers at {typography.section-title}, card headings at {typography.card-title}, UI copy at {typography.body-ui}, metadata at {typography.body-muted}, and status chips at {typography.label-chip}.
- **Tabular Figures:** Telemetry counts, durations, and dates enforce tabular numerals (`tnum`, {typography.metric-value}).
- **Sentence Case:** All buttons, navigation items, and headings stay in sentence case with zero uppercase eyebrow kickers.

## Layout & Spacing

Built on a strict {spacing.unit} base rhythm with generous reading margins and deterministic desktop/compact adaptation.

- **Adaptive Two-Zone Shell:** Above `840px`, a {spacing.sidebar-width} cobalt-ink sidebar topped by a `2.5px` four-voice `ChromaticHairline` sits beside the content canvas; below `840px`, it collapses into a drawer with an adaptive top bar carrying the active title and Needs-you badge.
- **Explicit Rail Grouping:** Sidebar navigation separates primary workbench destinations (`Needs you`, `Skills`, `Memory`, `Automations`) from engine, connection, and observability destinations (`Integrations`, `MCPs`, `Agents`, `Telemetry`, `Audit`) with a quiet horizontal hairline and platform-aware shortcut cues (`⌘K` / `Ctrl+K`, `⌘N` / `Ctrl+N`, `⌘,` / `Ctrl+,`).
- **Unified Reading Measure:** Chat transcript, docked multiline composer, and `SessionAgentBar` share a centered {spacing.reading-measure} measure (`28px` edge padding below `876px`). Workspace pages center inside {spacing.workspace-measure} with {spacing.page-pad} padding; `Search` (`20px`), `DelegationTranscript` (`24px`), and `Settings` (`640px` max, `20px` horizontal) follow the same centered column rhythm.
- **Responsive Wrapping:** Controls, policy dropdowns, starter prompt chips, and metadata pills wrap cleanly without overflowing down to `300px` logical width.

## Elevation & Depth

Depth uses **stepped cobalt-ink surfaces**, crisp `1.25px` full-perimeter borders, and restrained soft-blur chromatic elevation — never nested card boxes, one-sided left bars on rounded containers, hard zero-blur block shadows, or decorative glass blur.

- **Three Ink Steps:** Beyond Void canvas ({colors.background}) -> Panel/Sidebar/Card ({colors.surface}) -> Raised code well/Notice ({colors.surface-raised}).
- **The Zero-Nesting Rule.** Never place bordered stat tiles or sub-cards inside an outer bordered card; Telemetry's `Tokens` section sits directly on the canvas matching `Conversations` and `Automations`.
- **Sovereign Shutter & Dimensional Atmosphere:** `TuringMark` renders the six-blade Sovereign Shutter hexagonal shield — bevelled ultraviolet/violet shutter blades with Spider-Crimson port and Rift Cyan starboard chromatic polarity closing around a glowing Portal Emerald local `T` core above a Solar Gold owner-consent sill — natively from the 128×128 vector grid in Dark, Light, and 1-color monochrome modes (shared with all desktop, mobile, and web app icons). Empty canvases (`_EmptyState` and `_EmptyConversation`) sit over a `RepaintBoundary`-isolated, bounds-clipped `SpiderVerseBackdrop` combining tri-corner Cyan/Ultraviolet/Magenta auras (`6–10%` alpha), radially faded warp rays (`5.5–6.5%` alpha), faint concentric rift rings, and dual-channel Ben-Day halftone stippling (`11–14%` peak alpha).

## Shapes

Sharp, architectural comic-panel geometry gives the workbench kinetic precision.

- **Panels & Modals:** `Card` surfaces use {rounded.md} (`10px`); `WorkspaceNotice`, workspace containers, and dialogs use {rounded.lg} (`12px`); bottom sheets use {rounded.xl} (`14px`).
- **Controls & Inputs:** Buttons, text inputs, navigation pills, blockquotes, and code blocks use {rounded.DEFAULT} (`8px`); telemetry stat tiles use `9px`; text buttons, shortcut badges, and tooltips use {rounded.sm} (`6px`).
- **Status Chips & Pills:** Policy selectors, state pills, capability cues, `Load earlier messages` header pill, connection health pills, and Needs-you badges use {rounded.pill}.

## Components

### Sovereign Shutter TuringMark & Grouped Navigation Rail

The sidebar opens beneath a `2.5px` Prowler Magenta -> Electric Ultraviolet -> Dimensional Rift Cyan -> Portal Emerald `ChromaticHairline` with the faceted hexagonal **TuringMark** (Sovereign Shutter) beside `Turing`, a clickable platform shortcut badge (`⌘K` / `Ctrl+K`), and an outlined `New chat` utility button so each canvas keeps its own single solid primary CTA. Selected navigation and session rows use a full `1.25px` Prowler Magenta perimeter border over an Electric Ultraviolet tint — never a one-sided bar — and keep true `28×28` shrink-wrapped row action icons (without compact density shrinkage) so hover/selection never jumps row height or crowds touch targets. Desktop shortcuts stay live inside a shell-owned `FocusScope`, and the sidebar footer persists Dark/Light appearance toggles across restarts.

### Conversation Stage, Multiline Composer & Pagination

`SessionAgentBar` stays anchored above every chat with Portal Emerald (`{colors.success}`) when local-only and Solar Gold (`{colors.warning}`) when messages leave the machine. Empty chats offer concise clickable starter prompt chips (`List sandbox files`, `Check memory vault`, `Show enabled skills`) that seed an empty composer without auto-sending and disable cleanly whenever the composer is disabled. User turns sit right-aligned on an opaque ultraviolet-blended surface (`AppPalette.userBubbleFill`) with a `1.25px` magenta border and subtle soft elevation; assistant replies flow left-aligned directly on Beyond Void as selectable Markdown with full-bordered ultraviolet blockquotes, Rift Cyan links, and a full-contrast one-click Copy button beside each answer. Scrolling to the top of a 50+ message thread (`pixels <= 12`) reveals a slim `Load earlier messages` bar above the transcript (zero row occlusion) that fetches `listMessages(before: ...)` without running pending-send adoption and, when the reader stays at the top while loading, steps to align the prior top row via `GlobalObjectKey` + `Scrollable.ensureVisible`. The auto-growing multiline composer (`1–6` lines) sends on plain `Enter` (lighting up solid Prowler Magenta once non-empty), inserts newlines on `Shift+Enter`, respects active IME composition, swallows key repeats, and returns focus when the route remains current.

### Inline Execution, Approval, Delegation, Settings & Telemetry

- **ToolCallCard:** Monospace tool names with Rift Cyan (`{colors.cyan}`) while running, Portal Emerald (`{colors.success}`) on completion, and Miles Spider-Crimson (`{colors.danger}`) on failure or denial.
- **ApprovalCard:** Aligned flush with the `820px` transcript column, framed with a `1.5px` Solar Gold border, recessed `{colors.background}` monospace diff wells coloring `+` additions in Portal Emerald, `-` removals in Miles Spider-Crimson, and `@@` hunks in Rift Cyan, and unmistakable `Approve` / `Deny` actions.
- **DelegationCard & ContinuationChip:** Semantic state ink (`running` cyan, `waiting_*` gold, `completed` emerald, `failed` crimson) paired with Electric Ultraviolet specialist continuation chips.
- **SettingsScreen:** Explicit `Connection` (`Backend URL`, `API key`, live `Test connection` health/version probe that clears only on actual text edits) + themed `ModelProviderSelector` (no Material grey underline) saved by `Save`, followed by an immediate persisted `Appearance` (`Dark` / `Light`) selector and outlined `Pair device` controls.
- **TelemetryPage & AuditPage:** Flat non-nested metric sections, full-width tool/model rows, a three-voice Prowler Magenta -> Electric Ultraviolet -> Rift Cyan daily activity bar chart, and the redacted `Audit` log viewer.

## Do's and Don'ts

- **Do** resolve every UI brand, violet, cyan, and semantic ink through `AppPalette` (`AppColors.of(context)`) so both Beyond Void Dark and Earth-1610 Daylight Print exceed WCAG AA 4.5:1 (except fixed calibrated emblem artwork in `TuringMark`, which matches exported platform icons).
- **Do** clip custom backdrop painters to `Offset.zero & size` and shade radial rays along their own vector (`ui.Gradient.linear(start, end, ...)`).
- **Do** keep faceted chromatic emblem gradients, warp rays, and Ben-Day halftones strictly on `TuringMark`, empty canvases, hairlines, and telemetry bars — keeping transcript prose, diffs, and forms razor-clean.
- **Do** use opaque `Color.alphaBlend` fills behind elevated surfaces so shadows never muddy bubble hue.
- **Don't** apply chromatic glitch text effects to body prose, diffs, hashes, or error messages.
- **Don't** use one-sided accent bars inside rounded boxes, hard zero-blur block shadows, nested cards, uppercase eyebrow kickers, decorative glass blur, or fake telemetry.
- **Don't** obscure or soften local-first trust and remote egress disclosures.


