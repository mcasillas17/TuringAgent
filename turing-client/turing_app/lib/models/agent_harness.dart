import 'dart:convert';

/// Closed set of supported external agent harness execution transports.
enum AgentHarnessTransport {
  acpStdio('ACP (stdio)', wireName: 'acp_stdio'),
  cliExec('CLI exec', wireName: 'cli_exec'),
  httpAcp('HTTP ACP', wireName: 'http_acp'),

  /// A transport this build does not recognise, sent by a newer backend.
  unknown('Unrecognised transport', wireName: '');

  const AgentHarnessTransport(this.label, {required this.wireName});

  final String label;
  final String wireName;

  /// Transports selectable in the UI. [unknown] is excluded.
  static List<AgentHarnessTransport> get selectable =>
      values.where((t) => t != unknown).toList(growable: false);

  static AgentHarnessTransport fromWireName(String value) {
    switch (value.trim().toLowerCase()) {
      case 'acp_stdio':
        return acpStdio;
      case 'cli_exec':
        return cliExec;
      case 'http_acp':
        return httpAcp;
      default:
        return unknown;
    }
  }
}

/// Closed set of supported external agent harness vendors.
enum AgentHarnessVendor {
  claude(
    'Claude',
    wireName: 'claude',
    defaultTransport: AgentHarnessTransport.cliExec,
    suggestedProfileId: 'claude-local',
  ),
  codex(
    'Codex',
    wireName: 'codex',
    defaultTransport: AgentHarnessTransport.cliExec,
    suggestedProfileId: 'codex-local',
  ),
  copilot(
    'Copilot',
    wireName: 'copilot',
    defaultTransport: AgentHarnessTransport.acpStdio,
    suggestedProfileId: 'copilot-local',
  ),
  antigravity(
    'Antigravity',
    wireName: 'antigravity',
    defaultTransport: AgentHarnessTransport.acpStdio,
    suggestedProfileId: 'antigravity-local',
  ),
  acpCustom(
    'Custom ACP',
    wireName: 'acp_custom',
    defaultTransport: AgentHarnessTransport.acpStdio,
    suggestedProfileId: 'custom-acp',
  ),

  /// A vendor this build does not recognise, sent by a newer backend.
  unknown(
    'Unrecognised vendor',
    wireName: '',
    defaultTransport: AgentHarnessTransport.unknown,
    suggestedProfileId: '',
  );

  const AgentHarnessVendor(
    this.label, {
    required this.wireName,
    required this.defaultTransport,
    required this.suggestedProfileId,
  });

  final String label;
  final String wireName;
  final AgentHarnessTransport defaultTransport;
  final String suggestedProfileId;

  /// Transports permitted by the backend for this vendor.
  ///
  /// Both `antigravity` and `acp_custom` intentionally refuse `cli_exec`
  /// fail-closed on the backend and require ACP (`acp_stdio` or `http_acp`).
  List<AgentHarnessTransport> get allowedTransports {
    switch (this) {
      case claude:
      case codex:
      case copilot:
        return const [
          AgentHarnessTransport.acpStdio,
          AgentHarnessTransport.cliExec,
          AgentHarnessTransport.httpAcp,
        ];
      case antigravity:
      case acpCustom:
        return const [
          AgentHarnessTransport.acpStdio,
          AgentHarnessTransport.httpAcp,
        ];
      case unknown:
        return const [];
    }
  }

  /// Whether [transport] is permitted for this vendor.
  bool supportsTransport(AgentHarnessTransport transport) =>
      allowedTransports.contains(transport);

  /// Vendors selectable in the UI. [unknown] is excluded.
  static List<AgentHarnessVendor> get selectable =>
      values.where((v) => v != unknown).toList(growable: false);

  /// Whether [profileId] matches any vendor's built-in suggestion.
  static bool isSuggestedProfileId(String profileId) {
    final trimmed = profileId.trim();
    if (trimmed.isEmpty) return false;
    return values.any(
      (vendor) =>
          vendor.suggestedProfileId.isNotEmpty &&
          vendor.suggestedProfileId == trimmed,
    );
  }

  static AgentHarnessVendor fromWireName(String value) {
    switch (value.trim().toLowerCase()) {
      case 'claude':
        return claude;
      case 'codex':
        return codex;
      case 'copilot':
        return copilot;
      case 'antigravity':
        return antigravity;
      case 'acp_custom':
        return acpCustom;
      default:
        return unknown;
    }
  }
}

/// Controls tool and permission authority during a harness run.
enum AgentHarnessGovernanceMode {
  turingMcpOnly('Turing MCP only', wireName: 'turing_mcp_only'),
  harnessManagedDisclosed(
    'Harness-managed (disclosed)',
    wireName: 'harness_managed_disclosed',
  ),

  /// A governance mode this build does not recognise, sent by a newer backend.
  unknown('Unrecognised governance mode', wireName: '');

  const AgentHarnessGovernanceMode(this.label, {required this.wireName});

  final String label;
  final String wireName;

  /// True when authority is elevated beyond [turingMcpOnly], including any
  /// unrecognised governance mode from a newer backend (fail-closed).
  bool get isElevatedAuthority => this != turingMcpOnly;

  /// Governance modes selectable in the UI. [unknown] is excluded.
  static List<AgentHarnessGovernanceMode> get selectable =>
      values.where((m) => m != unknown).toList(growable: false);

  static AgentHarnessGovernanceMode fromWireName(String value) {
    switch (value.trim().toLowerCase()) {
      case 'turing_mcp_only':
        return turingMcpOnly;
      case 'harness_managed_disclosed':
        return harnessManagedDisclosed;
      default:
        return unknown;
    }
  }
}

/// A configured external agent harness (Claude, Codex, Copilot, Antigravity,
/// or custom ACP) backed by a host-configured worker profile.
class AgentHarness {
  const AgentHarness({
    required this.harnessId,
    required this.displayName,
    required this.vendor,
    required this.transport,
    required this.profileId,
    this.modelOverride = '',
    this.governanceMode = AgentHarnessGovernanceMode.turingMcpOnly,
    this.turingMcpBridgeEnabled = false,
    this.ephemeralSessionMode = true,
    this.enabled = true,
    this.profileAvailable = false,
    this.createdAt,
    this.updatedAt,
  });

  final String harnessId;
  final String displayName;
  final AgentHarnessVendor vendor;
  final AgentHarnessTransport transport;

  /// Host-configured worker profile identifier — never a shell command or
  /// secret.
  final String profileId;
  final String modelOverride;
  final AgentHarnessGovernanceMode governanceMode;
  final bool turingMcpBridgeEnabled;
  final bool ephemeralSessionMode;
  final bool enabled;

  /// Whether at least one connected worker currently advertises [profileId]
  /// with a matching vendor, transport, and governance capability.
  final bool profileAvailable;
  final DateTime? createdAt;
  final DateTime? updatedAt;
}

/// A host-configured harness profile advertised by a live connected worker.
/// Carries capability metadata only — never host paths, commands, or secrets.
class AdvertisedHarnessProfile {
  const AdvertisedHarnessProfile({
    required this.profileId,
    required this.vendor,
    required this.transport,
    this.displayName = '',
    this.defaultModel = '',
    this.supportsTuringMcpOnly = false,
    this.endpointHost = '',
    this.supportsMcpBridge = false,
  });

  final String profileId;
  final AgentHarnessVendor vendor;
  final AgentHarnessTransport transport;
  final String displayName;
  final String defaultModel;
  final bool supportsTuringMcpOnly;

  /// Canonical remote endpoint host for `http_acp` profiles only.
  final String endpointHost;

  /// Whether the advertising worker has a valid loopback Turing MCP bridge
  /// configured (`TURING_HARNESS_MCP_BRIDGE_*`).
  final bool supportsMcpBridge;

  /// Composite identity matching backend deduplication
  /// `(profile_id, vendor, transport, endpoint_host)`.
  String get compositeKey =>
      '$profileId|${vendor.wireName}|${transport.wireName}|$endpointHost';

  /// True when this app build recognises both vendor and transport.
  bool get isRecognised =>
      vendor != AgentHarnessVendor.unknown &&
      transport != AgentHarnessTransport.unknown;

  String get effectiveLabel {
    final trimmed = displayName.trim();
    return trimmed.isNotEmpty ? trimmed : profileId;
  }
}

/// Result of `AgentHarnessService.ListAgentHarnesses`.
class AgentHarnessListResult {
  const AgentHarnessListResult({
    this.harnesses = const [],
    this.featureEnabled = false,
  });

  final List<AgentHarness> harnesses;
  final bool featureEnabled;
}

/// Result of `AgentHarnessService.ListAvailableHarnessProfiles`.
class AvailableHarnessProfilesResult {
  const AvailableHarnessProfilesResult({
    this.profiles = const [],
    this.featureEnabled = false,
  });

  final List<AdvertisedHarnessProfile> profiles;
  final bool featureEnabled;
}

/// Mirrors `egress.ValidateHarnessProfileID` on the backend.
final RegExp validHarnessProfileIdPattern = RegExp(
  r'^[a-zA-Z0-9][a-zA-Z0-9._-]{0,63}$',
);

/// Validates a host profile ID before sending to the backend.
String? validateHarnessProfileId(String raw) {
  final trimmed = raw.trim();
  if (trimmed.isEmpty) {
    return 'Profile ID is required.';
  }
  if (!validHarnessProfileIdPattern.hasMatch(trimmed)) {
    return 'Profile ID must start with a letter or digit and use only '
        'letters, digits, ".", "_", or "-" (max 64 characters).';
  }
  return null;
}

/// Validates an optional model override, mirroring
/// `egress.ValidateHarnessModelOverride` on the backend.
String? validateHarnessModelOverride(String raw) {
  final trimmed = raw.trim();
  if (trimmed.isEmpty) return null;
  if (utf8.encode(trimmed).length > 128) {
    return 'Model override must be 128 bytes or fewer.';
  }
  if (trimmed.startsWith('-')) {
    return 'Model override must not start with "-".';
  }
  for (final codeUnit in trimmed.runes) {
    if (codeUnit == 0 ||
        codeUnit < 0x20 ||
        codeUnit == 0x7F ||
        String.fromCharCode(codeUnit).trim().isEmpty) {
      return 'Model override must not contain spaces or control characters.';
    }
  }
  return null;
}
