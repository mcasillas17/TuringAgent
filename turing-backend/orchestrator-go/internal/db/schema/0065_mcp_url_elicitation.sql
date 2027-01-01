-- Opt-in MCP 2026-07-28 URL-mode elicitation custody (extending MCPP-007).
--
-- Adds interaction mode ('form' | 'url'), verified IDNA ASCII target_host,
-- optional bounded external_elicitation_id, and sealed_target_url (encrypted
-- with secretbox so sensitive URL query parameters never sit in plaintext on
-- disk and are purged to NULL on every terminal transition).
ALTER TABLE mcp_elicitation_requests
  ADD COLUMN elicitation_mode TEXT NOT NULL DEFAULT 'form'
  CHECK (elicitation_mode IN ('form', 'url'));

ALTER TABLE mcp_elicitation_requests
  ADD COLUMN target_host TEXT NOT NULL DEFAULT '';

ALTER TABLE mcp_elicitation_requests
  ADD COLUMN external_elicitation_id TEXT NOT NULL DEFAULT '';

ALTER TABLE mcp_elicitation_requests
  ADD COLUMN sealed_target_url BLOB;

CREATE TRIGGER mcp_elicitation_requests_url_host_insert
BEFORE INSERT ON mcp_elicitation_requests
WHEN NEW.elicitation_mode = 'url'
  AND (NEW.target_host = '' OR (NEW.status = 'pending' AND NEW.sealed_target_url IS NULL))
BEGIN
  SELECT RAISE(ABORT, 'url-mode elicitation requires target_host and pending sealed_target_url');
END;

CREATE TRIGGER mcp_elicitation_requests_sealed_url_insert
BEFORE INSERT ON mcp_elicitation_requests
WHEN NEW.status <> 'pending' AND NEW.sealed_target_url IS NOT NULL
BEGIN
  SELECT RAISE(ABORT, 'sealed_target_url must be NULL when status is not pending');
END;

CREATE TRIGGER mcp_elicitation_requests_sealed_url_update
BEFORE UPDATE ON mcp_elicitation_requests
WHEN NEW.status <> 'pending' AND NEW.sealed_target_url IS NOT NULL
BEGIN
  SELECT RAISE(ABORT, 'sealed_target_url must be NULL when status is not pending');
END;
