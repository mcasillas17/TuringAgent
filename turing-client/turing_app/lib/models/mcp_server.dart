import 'tool_descriptor.dart';

enum McpServerTier { unspecified, bundled, localContainer, remoteUrl }

enum McpServerLiveness { unspecified, unknown, up, down }

enum McpOAuthGrantType { unspecified, clientCredentials, refreshToken }

/// Write-only OAuth 2.0/2.1 client configuration for a registered remote MCP
/// server. Secrets ([clientSecret], [refreshToken]) are sent once to the
/// backend and never echoed back.
class McpOAuthConfigInput {
  McpOAuthConfigInput({
    required this.grantType,
    required this.tokenUrl,
    required this.clientId,
    this.clientSecret = '',
    this.refreshToken = '',
    List<String> scopes = const [],
    this.resource = '',
  }) : scopes = List.unmodifiable(scopes);

  final McpOAuthGrantType grantType;
  final String tokenUrl;
  final String clientId;
  final String clientSecret;
  final String refreshToken;
  final List<String> scopes;
  final String resource;
}

/// Read-only, non-sensitive summary of a server's OAuth client configuration.
/// Never carries client secrets, refresh tokens, or access tokens.
class McpOAuthConfigSummary {
  McpOAuthConfigSummary({
    required this.configured,
    this.grantType = McpOAuthGrantType.unspecified,
    this.tokenUrl = '',
    this.clientId = '',
    List<String> scopes = const [],
    this.resource = '',
  }) : scopes = List.unmodifiable(scopes);

  final bool configured;
  final McpOAuthGrantType grantType;
  final String tokenUrl;
  final String clientId;
  final List<String> scopes;
  final String resource;
}

class McpServer {
  McpServer({
    required this.serverId,
    required this.name,
    required this.transport,
    required this.url,
    required this.tier,
    required this.enabled,
    required this.liveness,
    required this.statusMessage,
    required this.sandboxConfined,
    required List<ToolDescriptor> tools,
    List<String> customHeaderNames = const [],
    this.oauth,
    this.bearerTokenConfigured = false,
  }) : tools = List.unmodifiable(tools),
       customHeaderNames = List.unmodifiable(customHeaderNames);

  final String serverId;
  final String name;
  final String transport;
  final String url;
  final McpServerTier tier;
  final bool enabled;
  final McpServerLiveness liveness;
  final String statusMessage;
  final bool sandboxConfined;
  final List<ToolDescriptor> tools;
  final List<String> customHeaderNames;
  final McpOAuthConfigSummary? oauth;
  final bool bearerTokenConfigured;
}

class UnsupportedMcpServer {
  const UnsupportedMcpServer({required this.name, required this.reason});

  final String name;
  final String reason;
}

class McpRegistrySnapshot {
  McpRegistrySnapshot({
    required List<McpServer> servers,
    required List<UnsupportedMcpServer> unsupported,
    this.registryDegraded = false,
    this.registryDegradationReason = '',
  }) : servers = List.unmodifiable(servers),
       unsupported = List.unmodifiable(unsupported);

  final List<McpServer> servers;
  final List<UnsupportedMcpServer> unsupported;
  // True when the backend could not safely return complete, healthy
  // registry state (more servers, more import issues, or a larger
  // aggregate tool-byte total than its own operating bounds allow) and
  // returned a safe, bounded, degraded view instead. When the server
  // *count* itself is the bound exceeded, [servers] is additionally
  // truncated to that operating cap rather than every server being
  // listed (an operator still retains enough identity — id, name,
  // endpoint — to find and delete whichever one is responsible, from
  // among that bounded subset); for the other two over-cap reasons (too
  // many import issues, or too large an aggregate tool-byte total),
  // every server is still listed, just with its own tools omitted. This
  // is a distinct, structured signal from `unsupported`, which only ever
  // describes ordinary per-entry mcp.json import refusals.
  final bool registryDegraded;
  // Set only when [registryDegraded] is true: a fixed, non-sensitive
  // explanation of which bound was exceeded.
  final String registryDegradationReason;
}

/// The outcome of reimporting the backend's mcp.json configuration: which
/// servers were newly registered, which were already present and left alone,
/// and which were refused, with the reason each was refused.
class McpImportReport {
  McpImportReport({
    required List<String> imported,
    required List<String> skipped,
    required List<UnsupportedMcpServer> refused,
  }) : imported = List.unmodifiable(imported),
       skipped = List.unmodifiable(skipped),
       refused = List.unmodifiable(refused);

  final List<String> imported;
  final List<String> skipped;
  final List<UnsupportedMcpServer> refused;
}

/// One read-only curated MCP server manifest entry (CON-REG-001).
class CuratedMcpCatalogEntry {
  CuratedMcpCatalogEntry({
    required this.entryId,
    required this.namespace,
    required this.name,
    required this.displayName,
    required this.description,
    required this.category,
    required this.version,
    required this.sha256,
    required this.sourceUrl,
    this.homepageUrl = '',
    required this.license,
    required this.tier,
    required this.endpointUrl,
    this.authHint = '',
    List<String> capabilities = const [],
    this.trustNote = '',
    this.sourceOrigin = '',
    this.alreadyRegistered = false,
  }) : capabilities = List.unmodifiable(capabilities);

  final String entryId;
  final String namespace;
  final String name;
  final String displayName;
  final String description;
  final String category;
  final String version;
  final String sha256;
  final String sourceUrl;
  final String homepageUrl;
  final String license;
  final McpServerTier tier;
  final String endpointUrl;
  final String authHint;
  final List<String> capabilities;
  final String trustNote;
  final String sourceOrigin;
  final bool alreadyRegistered;
}

class CuratedMcpCatalogSnapshot {
  CuratedMcpCatalogSnapshot({
    List<CuratedMcpCatalogEntry> entries = const [],
    this.catalogVersion = '',
    this.manifestSha256 = '',
    this.refreshedAt = '',
    this.refreshPolicy = '',
    List<String> warnings = const [],
  }) : entries = List.unmodifiable(entries),
       warnings = List.unmodifiable(warnings);

  final List<CuratedMcpCatalogEntry> entries;
  final String catalogVersion;
  final String manifestSha256;
  final String refreshedAt;
  final String refreshPolicy;
  final List<String> warnings;
}
