-- TUR-014: provider-reported cache token usage and measured provider timings.
--
-- Every column is nullable: NULL means "not reported / not measured", never
-- zero and never estimated. Provider-reported usage stays strictly distinct
-- from local context-budget estimates and inferred dollar costs.
ALTER TABLE agent_runs ADD COLUMN cache_read_tokens INTEGER;
ALTER TABLE agent_runs ADD COLUMN cache_creation_tokens INTEGER;
ALTER TABLE agent_runs ADD COLUMN provider_duration_ms INTEGER;
ALTER TABLE agent_runs ADD COLUMN first_token_ms INTEGER;
ALTER TABLE agent_runs ADD COLUMN model_turns INTEGER;
