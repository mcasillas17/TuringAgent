---
version: alpha
name: Turing Multiverse Workbench
description: Local-first AI orchestration workbench inspired by Spider-Man Beyond the Spider-Verse — pairing Earth-42 Void Ink surfaces with electric Prowler Magenta, Dimensional Cyan, Portal Emerald, chromatic registration splits, and strict Operate-mode legibility.
colors:
  primary: "#C8146A"
  on-primary: "#FFFFFF"
  brand-accent: "#FF4D9D"
  brand-muted: "#9C1053"
  cyan: "#33E1FF"
  background: "#08090F"
  surface: "#10131E"
  surface-raised: "#171C2B"
  border: "#262D42"
  on-surface: "#F1F4FC"
  on-surface-muted: "#9CA6C2"
  success: "#2CE5A8"
  warning: "#FFB838"
  danger: "#FF5C77"
  on-danger: "#1A050A"
  error-container: "#33101B"
  on-error-container: "#FFD0D9"
  light-primary: "#BF1264"
  light-cyan: "#006D87"
  light-background: "#F6F5FB"
  light-surface: "#FFFFFF"
  light-surface-raised: "#ECEAF6"
  light-border: "#D5D1E8"
  light-on-surface: "#10111A"
  light-on-surface-muted: "#57566E"
  light-success: "#0C7350"
  light-warning: "#945800"
  light-danger: "#B81D38"
  light-error-container: "#FDEBF0"
  light-on-error-container: "#7D1128"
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
    backgroundColor: "{colors.surface}"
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

TuringAgent fuses the discipline of a local-first AI orchestration workbench with the electric print-craft of **Spider-Man: Beyond the Spider-Verse** — Earth-42 Void Ink panels, Prowler Magenta conviction, Dimensional Cyan execution energy, Portal Emerald local trust, razor-sharp ink borders, and whisper-subtle Ben-Day halftone and tile-grid atmosphere. Dark appearance ("Earth-42 Void Ink") is the primary target for long dim-room sessions; light appearance ("Earth-65 Print Paper") derives from the luminous lavender-skyline poster palette with dedicated WCAG AA contrast ratios.

The surface remains firmly in **Operate** mode. Chromatic split offsets and Ben-Day halftones live strictly on brand marks, empty canvases, active selection rails, and high-stakes gates — never over reading prose, diffs, or dense forms. Every hue carries concrete operational truth: what Turing answered, which portal or specialist is running, and whether any byte leaves your machine.

## Colors

Colors pair deep ink neutrals with high-voltage Spider-Verse chromatic roles, verified mathematically to exceed WCAG AA 4.5:1 across both appearances.

- **Earth-42 Void Ink Ladder (Dark):** Canvas {colors.background}, primary panels and sidebar {colors.surface}, elevated code wells and notices {colors.surface-raised}, crisp indigo-ink borders {colors.border}.
- **Prowler Magenta (Primary Interactive):** Filled primary actions and Needs-you badges use {colors.primary} with {colors.on-primary} ink (5.58:1); pressed fills step to {colors.brand-muted}; dark-mode accent icons and highlights use {colors.brand-accent} (6.00:1 on surface).
- **Dimensional Cyan (Focus, Links & Active Execution):** Running tool calls, live delegation streams, markdown links, text buttons, and input focus rings use {colors.cyan} (11.78:1 on surface).
- **Typography Ink (Dark):** Cool comic white {colors.on-surface} (18.07:1 on canvas) paired with lavender-slate metadata {colors.on-surface-muted} (7.63:1 on surface).
- **Semantic Portal Ink (Dark):** Portal Emerald {colors.success} (11.36:1) confirms local-only trust, active specialists, and completed tools; Kinetic Amber {colors.warning} (10.73:1) marks approvals and remote egress; Spider Crimson {colors.danger} (6.22:1, with {colors.on-danger} at 6.59:1) signals failures and denials; error containers pair deep garnet {colors.error-container} with blush ink {colors.on-error-container} (12.41:1).
- **Earth-65 Print Paper (Light, WCAG AA):** Cool paper {colors.light-background}, crisp white cards {colors.light-surface}, fog-lilac wells {colors.light-surface-raised}, hairline borders {colors.light-border}, ink black {colors.light-on-surface}, slate muted {colors.light-on-surface-muted}, and print-saturated AA inks: Prowler Magenta {colors.light-primary} (6.02:1), Dimensional Teal-Cyan {colors.light-cyan} (5.94:1), Portal Emerald {colors.light-success} (5.86:1), Kinetic Ochre {colors.light-warning} (5.75:1), Spider Crimson {colors.light-danger} (6.42:1), and rose containers {colors.light-error-container} / {colors.light-on-error-container} (9.24:1).

## Typography

One crisp system sans family handles UI hierarchy and long-form reading, paired with monospace (`Menlo` with platform `monospace` fallback) exclusively for tool names, diffs, hashes, URLs, and code blocks.

- **Reading Priority:** Assistant answers sit at {typography.body-reading} (15px, 1.6 line-height) directly on the Void Ink canvas so long technical transcripts stay effortless to scan.
- **Tight UI Scale:** Workspace titles sit at {typography.page-title} (24px, `-0.3px` tracking), section headers at {typography.section-title}, card headings at {typography.card-title}, UI copy at {typography.body-ui}, metadata at {typography.body-muted}, and status chips at {typography.label-chip}.
- **Tabular Figures:** Telemetry counts, durations, and dates enforce tabular numerals (`tnum`, {typography.metric-value}).
- **Sentence Case:** All buttons, navigation items, and headings stay in sentence case with zero uppercase eyebrow kickers.

## Layout & Spacing

Built on a strict {spacing.unit} base rhythm with generous reading margins and compact, deterministic navigation chrome.

- **Adaptive Two-Zone Shell:** Above `840px`, a {spacing.sidebar-width} Void Ink sidebar topped by a `2px` chromatic hairline sits beside the content canvas; below `840px`, it collapses into a drawer with an adaptive top bar carrying the active title and Needs-you badge.
- **Unified Reading Measure:** Chat transcript, docked composer, and `SessionAgentBar` share a centered {spacing.reading-measure} measure (`28px` edge padding below `876px`). Workspace pages center inside {spacing.workspace-measure} with {spacing.page-pad} padding; `Search` (`20px` padding), `DelegationTranscript` (`24px` padding), and `Settings` (`640px` max, `24px` padding) follow the same centered column rhythm.
- **Responsive Wrapping:** Controls, policy dropdowns, and metadata pills wrap cleanly without overflowing down to `300px` logical width.

## Elevation & Depth

Depth blends **stepped ink surfaces**, crisp `1.25px` comic-panel borders, and surgical **chromatic print-registration offsets** on focal moments — never muddy drop shadows or glass blur.

- **Three Ink Steps:** Void Ink canvas ({colors.background}) -> Panel/Sidebar/Card ({colors.surface}) -> Raised code well/Notice ({colors.surface-raised}).
- **Chromatic & Dimensional Accents:** `TuringMark` is a faceted hexagonal portal crest with a tri-color (magenta, cyan, emerald) sweep ring and central diamond authority core linked to three orbital nodes; user bubbles carry a crisp graphic `2px` cyan offset shadow so high-priority moments feel physically inked off the page.
- **Restrained Atmosphere:** Empty canvases (`_EmptyState` and `_EmptyConversation`) sit over a `RepaintBoundary`-isolated Spider-Verse tile grid (`4.5–5.5%` alpha), corner portal auras (`6–9%` alpha), and radiating Ben-Day halftone stipple (peaking at `11–14%` alpha near center and fading to `0%`), keeping foreground text contrast well above WCAG AA.

## Shapes

Sharp, architectural comic-panel geometry gives the workbench kinetic precision.

- **Panels & Modals:** `Card` surfaces use {rounded.md} (`10px`); `WorkspaceNotice`, workspace containers, and dialogs use {rounded.lg} (`12px`); bottom sheets use {rounded.xl} (`14px`).
- **Controls & Inputs:** Buttons, text inputs, navigation rows, and code blocks use {rounded.DEFAULT} (`8px`); telemetry stat tiles use `9px`; text buttons and tooltips use {rounded.sm} (`6px`).
- **Status Chips:** Policy selectors, state pills, and Needs-you badges use {rounded.pill}.

## Components

### Hexagonal TuringMark & Navigation Rail

The sidebar opens beneath a `2px` magenta-to-cyan-to-emerald `ChromaticHairline` with the faceted hexagonal **TuringMark** portal crest beside the `Turing` wordmark, leaving the sparkle glyph exclusively for `Skills`. Selected navigation rows show a `3px` vertical magenta-to-cyan gradient indicator bar with crisp ink contrast. Desktop shortcuts (`Cmd/Ctrl+K` Search, `Cmd/Ctrl+N` New chat, `Cmd/Ctrl+,` Settings) stay live inside a shell-owned `FocusScope`.

### Conversation Stage, Egress Strip & Composer

`SessionAgentBar` stays anchored above every chat with Portal Emerald (`{colors.success}`) when local-only and Kinetic Amber (`{colors.warning}`) when messages leave the machine. User prompts sit right-aligned in magenta-tinted ink blocks with a crisp `2px` cyan graphic offset; assistant replies flow left-aligned directly on Void Ink as selectable Markdown with Dimensional Cyan links and magenta-ruled blockquotes. The docked composer features a cyan focus ring and electric Prowler Magenta send control.

### Inline Execution, Approval & Delegation Cards

- **ToolCallCard:** Renders monospace tool names with Dimensional Cyan (`{colors.cyan}`) while running, Portal Emerald (`{colors.success}`) on completion, and Spider Crimson (`{colors.danger}`) on failure or denial.
- **ApprovalCard:** Framed with a `1.5px` amber comic-panel border, recessed `{colors.background}` monospace diff/argument wells, and unmistakable `Approve` / `Deny` actions.
- **DelegationCard:** Pairs every delegation state with its semantic icon and ink (`running` cyan, `waiting_approval` / `waiting_consent` amber, `completed` emerald, `failed` crimson) plus inline approval relay.
- **TelemetryPage:** Renders daily activity bars with a vertical Dimensional Cyan to Prowler Magenta gradient and hover tooltips.

### Stitch Generation Notes

For future Stitch explorations, describe: *"Local-first desktop AI workbench inspired by Spider-Man Beyond the Spider-Verse: deep Earth-42 Void Ink canvas (#08090F), panel surfaces (#10131E), raised code wells (#171C2B), crisp 1.25px indigo-slate borders (#262D42), Prowler Magenta primary actions (#C8146A fill, #FF4D9D accents), Dimensional Cyan live execution and links (#33E1FF), Portal Emerald local trust (#2CE5A8), Kinetic Amber approvals (#FFB838), Spider Crimson errors (#FF5C77), razor-sharp comic-panel 8–10px corners, faceted hexagonal tri-color portal Turing hub crest, subtle empty-state Ben-Day halftone tile grid, centered 820px reading measure, zero glass blur or eyebrow kickers."*

## Do's and Don'ts

- **Do** resolve every brand, cyan, and semantic ink through `AppPalette` (`AppColors.of(context)`) so both Earth-42 Dark and Earth-65 Light exceed WCAG AA 4.5:1.
- **Do** reserve chromatic split offsets, Ben-Day halftones, and gradient hairlines for brand marks, empty canvases, active selection rails, and telemetry bars — keeping transcript prose, diffs, and forms razor-clean.
- **Do** keep Dimensional Cyan strictly for focus, links, and active/running execution, Portal Emerald for local trust and completion, Amber for approval/egress gates, and Crimson for failures.
- **Don't** apply chromatic glitch text effects to body prose, diffs, hashes, or error messages.
- **Don't** add decorative glass blur, uppercase eyebrow kickers, fake telemetry, or hard-coded dark-only colors on light backgrounds.
- **Don't** obscure or soften local-first trust and remote egress disclosures.

