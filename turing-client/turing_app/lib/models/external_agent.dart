/// Which HTTP wire protocol the runtime speaks to an external agent's endpoint.
///
/// [auto] chooses the vendor's native API for Anthropic and Google when
/// pointed at a native endpoint, and OpenAI Chat Completions otherwise.
enum ExternalAgentWireProtocol {
  auto('Auto (native when available)'),
  openaiChatCompletions('OpenAI Chat Completions'),
  openaiResponses('OpenAI Responses'),
  anthropicMessages('Anthropic Messages'),
  googleGemini('Google Gemini'),

  /// A value this build does not know, sent by a newer backend. Named rather
  /// than folded into [auto] so editing an agent never silently rewrites how
  /// requests are sent.
  unknown('Unrecognised protocol');

  const ExternalAgentWireProtocol(this.label);

  final String label;

  /// The protocols a person can pick. [unknown] is excluded: it describes
  /// something the backend sent, never something to choose.
  static List<ExternalAgentWireProtocol> get selectable =>
      values.where((p) => p != unknown).toList(growable: false);
}

/// Which company an external agent belongs to.
///
/// Shapes labels, suggested endpoints, and default token budgets, and lets
/// [ExternalAgentWireProtocol.auto] choose the vendor's native API when
/// pointed at a native endpoint.
enum ExternalAgentProvider {
  anthropic(
    'Anthropic',
    'https://api.anthropic.com/v1',
    suggestedContextWindowTokens: 200000,
    suggestedMaxOutputTokens: 8192,
  ),
  openai(
    'OpenAI',
    'https://api.openai.com/v1',
    suggestedContextWindowTokens: 128000,
    suggestedMaxOutputTokens: 16384,
  ),
  google(
    'Google',
    'https://generativelanguage.googleapis.com/v1beta',
    suggestedContextWindowTokens: 1048576,
    suggestedMaxOutputTokens: 8192,
  ),
  xai(
    'xAI',
    'https://api.x.ai/v1',
    suggestedContextWindowTokens: 131072,
    suggestedMaxOutputTokens: 8192,
  ),
  other(
    'Other OpenAI-compatible',
    '',
    suggestedContextWindowTokens: 0,
    suggestedMaxOutputTokens: 0,
  ),

  /// A value this build does not know, sent by a newer backend. Named rather
  /// than folded into [other], because the label says who receives the
  /// conversation and guessing that wrong is the one mistake this section
  /// cannot afford.
  unknown(
    'Unrecognised provider',
    '',
    suggestedContextWindowTokens: 0,
    suggestedMaxOutputTokens: 0,
  );

  const ExternalAgentProvider(
    this.label,
    this.suggestedBaseUrl, {
    required this.suggestedContextWindowTokens,
    required this.suggestedMaxOutputTokens,
  });

  final String label;

  /// A starting point for the endpoint field, not a guarantee. Vendors move
  /// these, so it is prefilled and editable rather than fixed.
  final String suggestedBaseUrl;

  /// Suggested per-agent context window in tokens, or 0 to inherit the
  /// backend default.
  final int suggestedContextWindowTokens;

  /// Suggested per-agent max output tokens, or 0 to inherit the backend
  /// default.
  final int suggestedMaxOutputTokens;

  /// Older suggested URLs still recognised when switching providers in the
  /// editor so they can be replaced non-destructively.
  static const List<String> legacySuggestedBaseUrls = [
    'https://generativelanguage.googleapis.com/v1beta/openai',
  ];

  /// Whether [url] matches a current or legacy suggested endpoint.
  static bool isSuggestedBaseUrl(String url) {
    final trimmed = url.trim();
    if (trimmed.isEmpty) return false;
    return values.any(
          (candidate) =>
              candidate.suggestedBaseUrl.isNotEmpty &&
              candidate.suggestedBaseUrl == trimmed,
        ) ||
        legacySuggestedBaseUrls.contains(trimmed);
  }

  /// Whether [text] matches any provider's suggested context window.
  static bool isSuggestedContextWindow(String text) {
    final trimmed = text.trim();
    if (trimmed.isEmpty) return false;
    return values.any(
      (candidate) =>
          candidate.suggestedContextWindowTokens > 0 &&
          '${candidate.suggestedContextWindowTokens}' == trimmed,
    );
  }

  /// Whether [text] matches any provider's suggested max output budget.
  static bool isSuggestedMaxOutput(String text) {
    final trimmed = text.trim();
    if (trimmed.isEmpty) return false;
    return values.any(
      (candidate) =>
          candidate.suggestedMaxOutputTokens > 0 &&
          '${candidate.suggestedMaxOutputTokens}' == trimmed,
    );
  }

  /// The providers a person can pick. [unknown] is excluded: it describes
  /// something the backend sent, never something to choose.
  static List<ExternalAgentProvider> get selectable =>
      values.where((p) => p != unknown).toList(growable: false);
}

/// An assistant that does not run on this machine.
///
/// Turing's own assistant is not one of these — it is the default, it cannot
/// be removed, and it is the only destination that keeps a conversation local.
class ExternalAgent {
  const ExternalAgent({
    required this.agentId,
    required this.displayName,
    required this.provider,
    required this.baseUrl,
    required this.model,
    required this.credentialRef,
    required this.credentialAvailable,
    this.wireProtocol = ExternalAgentWireProtocol.auto,
    this.contextWindowTokens = 0,
    this.maxOutputTokens = 0,
    this.supportsVision = false,
    this.capabilities,
  });

  final String agentId;
  final String displayName;
  final ExternalAgentProvider provider;
  final String baseUrl;
  final String model;

  /// The NAME of an API key, never the key. The key lives in the backend's
  /// environment; the client neither sends nor receives one.
  final String credentialRef;

  /// Whether the backend can currently find a key by that name. False means
  /// this agent will fail the moment it is used, which is worth saying before
  /// someone sends a message rather than after.
  final bool credentialAvailable;

  /// Wire protocol spoken to [baseUrl]. [ExternalAgentWireProtocol.auto] picks
  /// the vendor's native API when available.
  final ExternalAgentWireProtocol wireProtocol;

  /// Per-agent context window in tokens, or 0 to inherit the backend default.
  final int contextWindowTokens;

  /// Per-agent output token reservation, or 0 to inherit the backend default.
  final int maxOutputTokens;

  /// Operator-declared vision capability for this external agent.
  final bool supportsVision;

  /// Versioned PROV-002 capability metadata resolved for this agent.
  final ProviderCapabilitySummary? capabilities;

  /// The part of the endpoint worth showing: who receives the conversation.
  String get endpointHost {
    final uri = Uri.tryParse(baseUrl);
    if (uri == null || uri.host.isEmpty) return baseUrl;
    return uri.host;
  }
}

/// Versioned PROV-002 provider capability summary displayed on agent cards.
class ProviderCapabilitySummary {
  const ProviderCapabilitySummary({
    this.version = 1,
    this.source = 'fallback',
    this.contextWindowTokens = 0,
    this.maxOutputTokens = 0,
    this.supportedModalities = const ['text'],
    this.supportsTools = true,
    this.supportsNativeUsage = true,
    this.supportsReasoning = false,
  });

  final int version;
  final String source;
  final int contextWindowTokens;
  final int maxOutputTokens;
  final List<String> supportedModalities;
  final bool supportsTools;
  final bool supportsNativeUsage;
  final bool supportsReasoning;
}
