-- Sealed custom HTTP headers and OAuth 2.0/2.1 client authentication
-- (client_credentials and refresh_token grants) for registered third-party MCP
-- servers. Every secret value is sealed with secretbox.Sealer bound to the
-- server identity; plaintext secrets are never stored or echoed on read RPCs.
CREATE TABLE mcp_server_headers (
  mcp_server_id TEXT NOT NULL REFERENCES mcp_servers(id) ON DELETE CASCADE,
  header_name TEXT NOT NULL,
  sealed_value BLOB NOT NULL,
  PRIMARY KEY (mcp_server_id, header_name)
);

CREATE TABLE mcp_server_oauth (
  mcp_server_id TEXT NOT NULL PRIMARY KEY REFERENCES mcp_servers(id) ON DELETE CASCADE,
  grant_type TEXT NOT NULL CHECK (grant_type IN ('client_credentials','refresh_token')),
  token_url TEXT NOT NULL,
  client_id TEXT NOT NULL,
  sealed_client_secret BLOB,
  sealed_refresh_token BLOB,
  scopes_json TEXT NOT NULL DEFAULT '[]'
    CHECK (json_valid(scopes_json) AND json_type(scopes_json) = 'array'),
  resource TEXT NOT NULL DEFAULT '',
  sealed_access_token BLOB,
  access_token_expires_at TEXT,
  updated_at TEXT NOT NULL
);
