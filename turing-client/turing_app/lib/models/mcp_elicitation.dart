/// Public, bounded projection of an MCP 2026-07-28 user-answered form or
/// opt-in URL-mode elicitation request (MCPP-007). Never holds opaque
/// `requestState`, remote `taskId`, or previously submitted user form values.
enum McpElicitationFieldType {
  string,
  number,
  integer,
  boolean,
  singleEnum,
  multiEnum,
  unknown,
}

class McpElicitationEnumOption {
  const McpElicitationEnumOption({
    required this.value,
    this.title = '',
  });

  final String value;
  final String title;

  String get displayLabel => title.isNotEmpty ? title : value;
}

class McpElicitationField {
  const McpElicitationField({
    required this.name,
    required this.type,
    this.title = '',
    this.description = '',
    this.required = false,
    this.format = '',
    this.minLength,
    this.maxLength,
    this.minimum,
    this.maximum,
    this.minItems,
    this.maxItems,
    this.enumOptions = const [],
    this.defaultValue,
  });

  final String name;
  final McpElicitationFieldType type;
  final String title;
  final String description;
  final bool required;
  final String format;
  final int? minLength;
  final int? maxLength;
  final double? minimum;
  final double? maximum;
  final int? minItems;
  final int? maxItems;
  final List<McpElicitationEnumOption> enumOptions;
  final dynamic defaultValue;

  String get displayLabel => title.isNotEmpty ? title : name;
}

class McpElicitationFormPrompt {
  const McpElicitationFormPrompt({
    required this.requestKey,
    required this.message,
    required this.fields,
  });

  final String requestKey;
  final String message;
  final List<McpElicitationField> fields;
}

class McpElicitationRequest {
  const McpElicitationRequest({
    required this.elicitationId,
    required this.sessionId,
    required this.runId,
    this.operationId = '',
    this.serverId = '',
    this.serverName = '',
    this.toolName = '',
    this.endpoint = '',
    this.endpointHost = '',
    this.mode = 'inline_mrtr',
    this.roundNumber = 1,
    this.maxRounds = 3,
    this.status = 'pending',
    this.resolutionAction = '',
    this.resolutionNote = '',
    this.disclosureSummary = '',
    this.prompts = const [],
    this.createdAt = '',
    this.updatedAt = '',
    this.expiresAt = '',
    this.resolvedAt = '',
    this.elicitationMode = 'form',
    this.targetUrl = '',
    this.targetHost = '',
    this.externalElicitationId = '',
  });

  final String elicitationId;
  final String sessionId;
  final String runId;
  final String operationId;
  final String serverId;
  final String serverName;
  final String toolName;
  final String endpoint;
  final String endpointHost;
  final String mode;
  final int roundNumber;
  final int maxRounds;

  /// One of: `pending`, `submitted`, `declined`, `cancelled`, `expired`, `failed`.
  final String status;
  final String resolutionAction;
  final String resolutionNote;
  final String disclosureSummary;
  final List<McpElicitationFormPrompt> prompts;
  final String createdAt;
  final String updatedAt;
  final String expiresAt;
  final String resolvedAt;

  /// Interaction mode: `'form'` (default) or `'url'`.
  final String elicitationMode;

  /// Verified, IDNA-normalized public HTTPS URL when [isUrlMode] and pending.
  /// Never auto-opened; empty once terminal.
  final String targetUrl;

  /// Verified, IDNA-normalized ASCII host (with non-default port if present).
  final String targetHost;

  /// Optional server-assigned `elicitationId` from URL-mode params.
  final String externalElicitationId;

  bool get isUrlMode => elicitationMode == 'url';

  bool get isPending => status == 'pending';

  String get toolLabel =>
      serverName.isEmpty ? toolName : '$serverName/$toolName';
}
