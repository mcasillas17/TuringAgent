-- Per-external-agent wire protocol and token budgets (PROV-001 / PROV-002).
--
-- Existing rows default to `wire_protocol = 'auto'` (preserving OpenAI-compatible
-- proxies while upgrading native Anthropic and Google endpoints cleanly) and zero
-- token budgets (inheriting the runtime's global remote defaults).
ALTER TABLE external_agents ADD COLUMN wire_protocol TEXT NOT NULL DEFAULT 'auto';
ALTER TABLE external_agents ADD COLUMN context_window_tokens INTEGER NOT NULL DEFAULT 0;
ALTER TABLE external_agents ADD COLUMN max_output_tokens INTEGER NOT NULL DEFAULT 0;
