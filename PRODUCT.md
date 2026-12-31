# Product

<!-- impeccable:product-schema 1 -->

## Platform

adaptive

## Users

A single technical owner running a private AI home hub on their own desktop machine (macOS Apple Silicon or Linux desktop; inferred from `docs/NORTH_STAR.md` and `README.md` under autopilot mode without a live interview). They use Turing during focused work sessions to chat with local or disclosed remote models, inspect and edit sandboxed files under preview-bound approvals, query GitHub repositories, manage an Obsidian-compatible Markdown memory vault, run scheduled unattended automations, and review queued approvals or consent gates across conversations.

## Product Purpose

TuringAgent is a local-first AI orchestration platform: a thin, protocol-driven Flutter desktop client backed by a Go gRPC orchestrator and agent runtime. Its job is to make personal AI genuinely capable while keeping the owner in complete, verifiable control of data ownership, permissions, and off-machine egress. Success means the owner can tell at a glance what ran, what stayed on their machine, what wants approval or consent, and what memory or tools are active.

## Positioning

"Turing gets more useful as it learns who you are, but never more powerful than the permissions you knowingly gave it." Unlike cloud-first assistants or unsandboxed local agent shells, Turing pairs an authoritative Go control plane with argument-bound single-use file diff approvals, signed per-run remote egress consent, explicit idempotent run cancellation, user-owned Markdown memory promotion, and least-privilege internal service boundaries.

## Operating Context

- Primary scene: long focused desktop sessions (often in a dim room, with a light appearance available for bright workspaces) on the same machine hosting the Docker Compose backend (`127.0.0.1:3000`).
- Companion host tools: `./turing` host CLI for setup/engine checks and Obsidian (or any Markdown editor) for `turing-backend/memory/`, `turing-backend/skills/`, and `turing-backend/team/`.
- Real usage states that occur routinely: streaming replies, multi-step tool calls, pending file-diff approval gates, remote egress disclosures, delegated specialist cards, offline/stream-ended recovery banners, empty workspaces, and cross-conversation Needs-you queues.

## Capabilities and Constraints

- Shipped desktop surfaces: `Chats`, `Needs you`, `Skills`, `Memory`, `Integrations` (GitHub functional; IMAP/CalDAV/Notion/Google/Microsoft/Slack honestly shown unsupported), `MCPs` (MCP `2025-11-25` Streamable HTTP registry), `Automations` (interval/daily + owner quiet switch), `Agents` (local default + external model routes including native Anthropic/Gemini/OpenAI + experimental specialist team profiles), `Telemetry` (local-only usage aggregates), `Audit` (redacted, filtered audit log viewer), `Search` (exact-phrase FTS5; stays open on hit selection until dismissed per guarded contract), and `Settings` (connection, health probe, model provider, appearance, and paired devices).
- Technical constraints: Flutter `>=3.47.0` / Dart `^3.13.0` using `package:material_ui` (never deprecated `package:flutter/material.dart`); `flutter_markdown_plus` uses `markdownStyleSheetFromTheme` and `appLocalizationsDelegates`; `tools/docs` status guard tests enforce specific UI/wiring contracts.
- Deliberate absences (must never be fabricated in UI): no native Flutter/Dart mobile blind-relay client transport yet (`MOB-002` mobile client half pending; `SEC-001`, `MOB-001` client packaging/pairing, `cmd/turing-relay` `serve` + `edge-proxy`, and the opt-in orchestrator blind-relay hub bridge `TURING_BLIND_RELAY_ENABLED` are shipped), no WhatsApp/Teams channels, no fake telemetry or mock dashboards.

## Brand Commitments

- Name: **Turing** / **Project Turing** / **TuringAgent** (the orchestrator agent is always "Turing", never "concierge").
- Binding visual inspiration provided by the owner in this session: five *Spider-Man: Beyond the Spider-Verse* reference stills emphasizing high-contrast abyssal ink, electric Prowler Magenta, Ultraviolet Purple, Dimensional Rift Cyan, Miles Spider-Crimson, chromatic registration splits, and crisp comic-panel geometry — applied with strict Operate-mode legibility.

## Evidence on Hand

- Canonical roadmap & architecture docs: `docs/NORTH_STAR.md`, `CLAUDE.md`, `README.md`, `turing-client/turing_app/README.md`.
- Incumbent screenshots: `docs/assets/turing-home-dark.png`, `docs/assets/turing-chat-dark.png`, `docs/assets/turing-chat-light.png`, `docs/assets/turing-telemetry-dark.png`.
- Existing automated test suite: 79 Dart test files under `turing-client/turing_app/test/` including WCAG AA contrast tests (`test/ui/design_system_test.dart`).

## Product Principles

1. **Honest protocol truth:** Never pretend a capability, egress boundary, or run state is safer or more complete than the orchestrator actually reports.
2. **Local-first by default:** Staying on-machine is the calm baseline; anything leaving the machine or mutating files stands out unmistakably.
3. **Operate-mode clarity:** Expressive visual identity lives in brand marks, structural framing, state semantics, and empty canvases — never obscuring prose, diffs, hashes, or approval decisions.
4. **Earned familiarity:** Keyboard shortcuts, multiline drafting, clear hierarchy, and predictable desktop controls make daily operation effortless.

## Accessibility & Inclusion

- WCAG AA contrast (`>= 4.5:1` for text, chips, semantic inks, and error containers) enforced programmatically across both dark and light appearances.
- Screen-reader live regions (`Semantics`) on tool calls, search results, notices, and run outcomes; responsive wrapping down to 300px logical width and compact/wide breakpoint continuity at 840px.
