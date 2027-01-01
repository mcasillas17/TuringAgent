---
version: 1
slug: "turing-client-turing-app-lib"
primary_target: "turing-client/turing_app/lib"
related_targets: []
---

# Surface Brief: Turing Flutter Desktop Workbench

## Scope & Mode

- **Primary target:** `turing-client/turing_app/lib`
- **Visitor mode:** `operate` (code-first by contract for Operate surfaces)
- **Autopilot disclosure:** Executed autonomously in Autopilot mode using canonical repo truth (`PRODUCT.md`, `docs/NORTH_STAR.md`, `CLAUDE.md`) and the owner's five *Spider-Man: Beyond the Spider-Verse* reference stills.

## Audience, Task & Constraints

- **Audience & job:** Single technical owner operating a local-first AI home hub on macOS/Linux desktop — chatting with local or disclosed remote models, reviewing preview-bound file diffs, approving/cancelling runs, managing memory/skills/MCPs/automations/team profiles, and triaging the cross-conversation Needs-you queue.
- **Constraints:** Preserve `package:material_ui`, `markdownStyleSheetFromTheme`, `appLocalizationsDelegates`, `SearchScreen` stay-open-until-dismissed contract (`tools/docs/status_claims_test.go`), `'Ask Turing anything'` home headline, `TeamSection` delegation status test hook, and WCAG AA >= 4.5:1 across Dark and Light modes.

## Direction contract

**THESIS:** Replace the timid pink-on-grey-navy dark mode and dead-void empty screens with a **Beyond the Spider-Verse Chromatic Ink Workbench** — pairing deep cobalt-ultraviolet void ink and luminous Earth-1610 daylight print paper with functional four-voice chromatic semantics (Prowler Magenta, Electric Ultraviolet, Dimensional Rift Cyan, Miles Spider-Crimson) and daily-driver desktop chat ergonomics, while refusing generic SaaS chat chrome, nested card boxes, and decorative glitch text over prose or diffs.

**OWN-WORLD:** Dark ("Beyond Void") steps `#06070F` canvas → `#0D1021` cobalt-ink shell/panels → `#161A33` ultraviolet-slate wells with `#283054` keyline borders; Light ("Earth-1610 Daylight Print") steps `#F4F3FC` sky-lavender paper → `#FFFFFF` print panels → `#EAE8F9` lilac wells with `#CFCBE8` borders. Four operational chromatic voices: Prowler Magenta (`#C91282` fill / `#FF48C4` accent; `#B81077` light) exclusively for primary actions and badges; Electric Ultraviolet (`#A678FF`; `#6628D6` light) for dimensional structure, specialists, memory accents, and the Magenta→Ultraviolet→Cyan hairline/chart ramp; Dimensional Rift Cyan (`#24E5FF`; `#006A8C` light) for focus rings, links, and live running work; Miles Spider-Crimson (`#FF4D6A`; `#BE1534` light) for failures/denials and the Sovereign Shutter port blade polarity; plus Portal Emerald (`#22E3A6`; `#0A704E` light) for local trust/completion and Solar Gold (`#FFC42E`; `#915600` light) for approvals/egress. Raises kept from dealt challengers: Star Atlas (tabular magnitude cues without shouting), Botanical Folio (unified inline card header/status anatomy), Monochrome Product Marketing (strict single solid-fill primary CTA per view), Vertical Video Feed (zero-friction clickable starter prompts on empty chat), Cassette J-Card (explicitly grouped sidebar rail with inline shortcut hints), Exposure Record Zone Sheets (stepped tonal zones with zero nested cards).

**STORY:** The owner immediately recognizes whether a conversation stays on-machine (Emerald) or leaves it (Solar Gold), spots live tool/specialist runs (Cyan/Ultraviolet) and pending decisions (Needs-you badge / Gold approval frame), drafts multiline prompts effortlessly (`Enter` to send, `Shift+Enter` for newline), copies replies with one click, loads earlier messages in long threads, verifies backend health/version right from Settings, and keeps their chosen dark/light theme across restarts.

**FIRST VIEWPORT:** Adaptive 268px cobalt-ink sidebar topped by a 2.5px Magenta→Ultraviolet→Cyan→Emerald `ChromaticHairline`, faceted hexagonal Sovereign Shutter `TuringMark` + `Turing` wordmark, outlined `+ New chat` utility action, two cleanly grouped navigation sections (Workbench: Needs you, Skills, Memory, Automations; Engine & Observability: Integrations, MCPs, Agents, Telemetry, Audit) using full-border tinted active selection pills (no one-sided bars) and true 28×28 row icons, scrollable Chats list with Search (`⌘K`/`Ctrl+K`) and Archive actions, and persistent theme-toggle + Settings footer. Beside it, the 820px centered stage opens either on the Beyond-Void radial dimensional launchpad (`Ask Turing anything` + color-coded capability pills + single solid primary `+ New chat`) or an active chat with anchored `SessionAgentBar`, clickable starter prompt chips when empty, non-overlapping "Load earlier messages" when paginated, one-click Copy on assistant replies, flat-bordered ultraviolet-tinted blockquotes, flush-aligned ToolCall/Approval (Emerald/Crimson diff lines)/Delegation cards, and an auto-growing multiline comic-ink composer dock whose Send button lights solid Prowler Magenta when non-empty.

**FORM:** Anaglyph Chromatic Portal Ledger (position 3 of 7 on grounded list, assigned by roll), `seed:537ba1007c1b6272`.

**FINISH:** unreviewed and undocumented is unfinished; this build ends with the finish review, the verdict, DESIGN.md, and every shipping raster carrying its provenance
