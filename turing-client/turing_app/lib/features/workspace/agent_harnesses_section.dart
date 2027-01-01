import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../models/agent_harness.dart';
import '../../networking/api_client.dart';
import 'provider_section_header.dart';
import 'workspace_pages.dart';

/// Section 3 of `ProvidersPage`: Cloud Agent Providers (external coding and
/// agent harnesses such as Claude, Codex, Copilot, Antigravity, and custom
/// ACP).
///
/// Distinct from both:
/// - Cloud Model Providers (where Turing runs its own tool loop against an
///   external LLM API), and
/// - Integrations with Other Agents on the Agents page (A2A peers, OpenAI Dots,
///   Claude Duet, Grok Bots, and Gemini Spark that Turing exchanges tasks or
///   events with rather than delegating its chat runtime to).
class CloudAgentHarnessesSection extends StatefulWidget {
  const CloudAgentHarnessesSection({super.key, required this.apiClient});

  final TuringApi apiClient;

  @override
  State<CloudAgentHarnessesSection> createState() =>
      _CloudAgentHarnessesSectionState();
}

class _CloudAgentHarnessesSectionState
    extends State<CloudAgentHarnessesSection> {
  late Future<_HarnessesView> _view;
  final Set<String> _pendingToggles = {};

  @override
  void initState() {
    super.initState();
    _view = _load();
  }

  @override
  void didUpdateWidget(covariant CloudAgentHarnessesSection oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.apiClient != widget.apiClient) {
      _pendingToggles.clear();
      _view = _load();
    }
  }

  Future<(AvailableHarnessProfilesResult?, String?)>
  _loadAvailableProfilesSafely() async {
    try {
      final result = await widget.apiClient.listAvailableHarnessProfiles();
      return (result, null);
    } catch (error) {
      if (isUnsupportedRpcError(
        error,
        clientCode: 'agent_harness_unsupported',
      )) {
        return (const AvailableHarnessProfilesResult(), null);
      }
      return (null, '$error');
    }
  }

  Future<_HarnessesView> _load() async {
    final harnessesFuture = widget.apiClient.listAgentHarnesses();
    final profilesFuture = _loadAvailableProfilesSafely();

    late final AgentHarnessListResult harnessesResult;
    try {
      harnessesResult = await harnessesFuture;
    } catch (error) {
      // Drain the parallel profile future so it never leaks if list failed.
      await profilesFuture;
      if (isUnsupportedRpcError(
        error,
        clientCode: 'agent_harness_unsupported',
      )) {
        return const _HarnessesView(
          harnesses: [],
          profiles: [],
          featureEnabled: false,
        );
      }
      rethrow;
    }

    final (profilesResult, profilesError) = await profilesFuture;
    return _HarnessesView(
      harnesses: harnessesResult.harnesses,
      profiles: profilesResult?.profiles ?? const [],
      featureEnabled: harnessesResult.featureEnabled,
      profilesError: profilesError,
    );
  }

  void _reload() {
    if (!mounted) return;
    setState(() {
      _view = _load();
    });
  }

  Future<void> _edit({
    AgentHarness? existing,
    AdvertisedHarnessProfile? initialProfile,
    List<AdvertisedHarnessProfile> availableProfiles = const [],
  }) async {
    final saved = await showDialog<bool>(
      context: context,
      builder: (_) => AgentHarnessEditor(
        apiClient: widget.apiClient,
        existing: existing,
        initialProfile: initialProfile,
        availableProfiles: availableProfiles,
      ),
    );
    if (saved == true && mounted) _reload();
  }

  Future<void> _toggleEnabled(AgentHarness harness, bool nextEnabled) async {
    if (_pendingToggles.contains(harness.harnessId)) return;
    setState(() => _pendingToggles.add(harness.harnessId));
    try {
      await widget.apiClient.updateAgentHarness(
        harnessId: harness.harnessId,
        displayName: harness.displayName,
        vendor: harness.vendor,
        transport: harness.transport,
        profileId: harness.profileId,
        modelOverride: harness.modelOverride,
        governanceMode: harness.governanceMode,
        turingMcpBridgeEnabled: harness.turingMcpBridgeEnabled,
        ephemeralSessionMode: harness.ephemeralSessionMode,
        enabled: nextEnabled,
      );
      if (!mounted) return;
      _reload();
    } catch (error) {
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text('Could not update agent provider: $error')),
      );
    } finally {
      if (mounted) {
        setState(() => _pendingToggles.remove(harness.harnessId));
      }
    }
  }

  Future<void> _delete(AgentHarness harness) async {
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (dialogContext) => AlertDialog(
        title: Text('Remove "${harness.displayName}"?'),
        content: const Text(
          'Any conversation currently routed to this agent provider returns '
          'to your Settings default (which may be a cloud fallback if '
          'configured). Runs already in progress are unaffected.',
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(dialogContext).pop(false),
            child: const Text('Cancel'),
          ),
          TextButton(
            onPressed: () => Navigator.of(dialogContext).pop(true),
            child: const Text('Remove'),
          ),
        ],
      ),
    );
    if (confirmed != true) return;
    try {
      await widget.apiClient.deleteAgentHarness(harnessId: harness.harnessId);
      if (!mounted) return;
      _reload();
    } catch (error) {
      if (!mounted) return;
      ScaffoldMessenger.of(
        context,
      ).showSnackBar(SnackBar(content: Text('Could not remove it: $error')));
    }
  }

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        ProvidersSectionHeader(
          icon: Icons.terminal_outlined,
          iconColor: palette.violet,
          title: 'Cloud Agent Providers (Harnesses)',
          badgeLabel: 'External agent · leaves your machine',
          badgeColor: AppColors.warning,
          subtitle:
              'Route chosen conversations to an external agent harness '
              '(Claude, Codex, Copilot, Antigravity, or custom ACP) backed by '
              'a host-vetted profile. Unlike Cloud Model Providers — where '
              'Turing runs its own loop against an LLM API — the vendor '
              'harness executes turns. Integrations with other standalone '
              'agents (Dots, Duet, Grok Bots, A2A peers) stay separate under '
              'Agents.',
          trailing: IconButton(
            tooltip: 'Refresh agent harnesses',
            icon: const Icon(Icons.refresh, size: 18),
            color: palette.textMuted,
            visualDensity: VisualDensity.compact,
            onPressed: _reload,
          ),
        ),
        const SizedBox(height: 14),
        FutureBuilder<_HarnessesView>(
          future: _view,
          builder: (context, snapshot) {
            if (snapshot.connectionState != ConnectionState.done) {
              return const WorkspaceLoading();
            }
            if (snapshot.hasError) {
              return WorkspaceNotice(
                icon: Icons.error_outline,
                title: 'Could not load agent harnesses',
                body: '${snapshot.error}',
                onRetry: _reload,
                tone: AppColors.danger,
              );
            }
            final view = snapshot.data ?? const _HarnessesView();
            return Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                if (!view.featureEnabled) ...[
                  const WorkspaceNotice(
                    key: Key('harnesses-feature-disabled-notice'),
                    icon: Icons.info_outline,
                    title: 'External agent harnesses are off on this host',
                    body:
                        'Agent harnesses are opt-in. Set '
                        'TURING_AGENT_HARNESS_ENABLED=true on the '
                        'orchestrator, configure host-vetted profiles in '
                        'TURING_HARNESS_PROFILES_JSON (use '
                        './turing harness detect to scaffold entries), and '
                        'connect a host-side turing-harness-worker. Saved '
                        'harness entries below remain editable while off.',
                  ),
                  const SizedBox(height: 14),
                ],
                if (view.profilesError != null) ...[
                  WorkspaceNotice(
                    icon: Icons.warning_amber_rounded,
                    title: 'Could not load live host profiles',
                    body: view.profilesError!,
                    onRetry: _reload,
                    tone: AppColors.warning,
                  ),
                  const SizedBox(height: 14),
                ] else if (view.profiles.isNotEmpty) ...[
                  _AvailableProfilesBlock(
                    profiles: view.profiles,
                    palette: palette,
                    onConfigureProfile: (profile) => _edit(
                      initialProfile: profile,
                      availableProfiles: view.profiles,
                    ),
                  ),
                  const SizedBox(height: 16),
                ] else if (view.featureEnabled) ...[
                  const WorkspaceNotice(
                    key: Key('harnesses-no-live-profiles-notice'),
                    icon: Icons.sensors_off_outlined,
                    title: 'No live worker harness profiles advertised',
                    body:
                        'No connected worker is currently advertising a '
                        'profile from TURING_HARNESS_PROFILES_JSON. Run '
                        './turing harness detect on the host and start '
                        'turing-harness-worker to make profiles available.',
                  ),
                  const SizedBox(height: 14),
                ],
                Align(
                  alignment: Alignment.centerLeft,
                  child: FilledButton.icon(
                    key: const Key('providers-add-harness-button'),
                    onPressed: () => _edit(availableProfiles: view.profiles),
                    icon: const Icon(Icons.add, size: 18),
                    label: const Text('Add agent provider'),
                  ),
                ),
                const SizedBox(height: 16),
                if (view.harnesses.isEmpty)
                  const WorkspaceNotice(
                    icon: Icons.terminal_outlined,
                    title: 'No cloud agent providers configured',
                    body:
                        'Add a host-vetted harness profile (Claude, Codex, '
                        'Copilot, Antigravity, or custom ACP) to route '
                        'selected conversations from the chat bar. Every '
                        'harness turn still requires explicit per-run egress '
                        'and governance confirmation.',
                  )
                else
                  for (final harness in view.harnesses)
                    Padding(
                      padding: const EdgeInsets.only(bottom: 10),
                      child: _AgentHarnessCard(
                        harness: harness,
                        featureEnabled: view.featureEnabled,
                        advertisedProfiles: view.profiles,
                        busy: _pendingToggles.contains(harness.harnessId),
                        palette: palette,
                        onToggleEnabled: (enabled) =>
                            _toggleEnabled(harness, enabled),
                        onEdit: () => _edit(
                          existing: harness,
                          availableProfiles: view.profiles,
                        ),
                        onDelete: () => _delete(harness),
                      ),
                    ),
              ],
            );
          },
        ),
      ],
    );
  }
}

class _HarnessesView {
  const _HarnessesView({
    this.harnesses = const [],
    this.profiles = const [],
    this.featureEnabled = false,
    this.profilesError,
  });

  final List<AgentHarness> harnesses;
  final List<AdvertisedHarnessProfile> profiles;
  final bool featureEnabled;
  final String? profilesError;
}

class _AvailableProfilesBlock extends StatelessWidget {
  const _AvailableProfilesBlock({
    required this.profiles,
    required this.palette,
    required this.onConfigureProfile,
  });

  final List<AdvertisedHarnessProfile> profiles;
  final AppPalette palette;
  final ValueChanged<AdvertisedHarnessProfile> onConfigureProfile;

  @override
  Widget build(BuildContext context) {
    return Container(
      key: const Key('harnesses-available-profiles'),
      padding: const EdgeInsets.all(14),
      decoration: BoxDecoration(
        color: palette.raised,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: palette.border),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Icon(Icons.sensors_outlined, size: 16, color: palette.success),
              const SizedBox(width: 8),
              Expanded(
                child: Text(
                  'Available host profiles',
                  style: TextStyle(
                    fontSize: 13.5,
                    fontWeight: FontWeight.w600,
                    color: palette.text,
                  ),
                ),
              ),
            ],
          ),
          const SizedBox(height: 4),
          Text(
            'Advertised by connected workers from TURING_HARNESS_PROFILES_JSON. '
            'Profiles name host-vetted configurations only — never arbitrary '
            'commands or secrets.',
            style: TextStyle(
              fontSize: 12,
              height: 1.45,
              color: palette.textMuted,
            ),
          ),
          const SizedBox(height: 10),
          for (final profile in profiles)
            Padding(
              padding: const EdgeInsets.only(bottom: 8),
              child: Container(
                key: Key('advertised-profile-${profile.compositeKey}'),
                padding: const EdgeInsets.all(12),
                decoration: BoxDecoration(
                  color: palette.surface,
                  borderRadius: BorderRadius.circular(10),
                  border: Border.all(color: palette.border),
                ),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Row(
                      children: [
                        Expanded(
                          child: Text(
                            profile.effectiveLabel,
                            maxLines: 1,
                            overflow: TextOverflow.ellipsis,
                            style: TextStyle(
                              fontSize: 13.5,
                              fontWeight: FontWeight.w600,
                              color: palette.text,
                            ),
                          ),
                        ),
                        const SizedBox(width: 8),
                        OutlinedButton(
                          key: Key('harness-use-profile-${profile.compositeKey}'),
                          onPressed: profile.isRecognised
                              ? () => onConfigureProfile(profile)
                              : null,
                          style: OutlinedButton.styleFrom(
                            visualDensity: VisualDensity.compact,
                          ),
                          child: Text(
                            profile.isRecognised
                                ? 'Use profile'
                                : 'Unrecognised',
                          ),
                        ),
                      ],
                    ),
                    const SizedBox(height: 4),
                    Text(
                      [
                        profile.profileId,
                        profile.transport.label,
                        if (profile.defaultModel.isNotEmpty)
                          profile.defaultModel,
                        if (profile.endpointHost.isNotEmpty)
                          profile.endpointHost,
                      ].join(' · '),
                      maxLines: 2,
                      overflow: TextOverflow.ellipsis,
                      style: TextStyle(
                        fontSize: 12,
                        height: 1.4,
                        color: palette.textMuted,
                      ),
                    ),
                    const SizedBox(height: 8),
                    Wrap(
                      spacing: 6,
                      runSpacing: 4,
                      children: [
                        ProviderStatusChip(
                          label: profile.vendor.label,
                          color: palette.violet,
                          icon: Icons.smart_toy_outlined,
                        ),
                        ProviderStatusChip(
                          label: profile.transport.label,
                          color: palette.cyan,
                          icon: Icons.cable_outlined,
                        ),
                        ProviderStatusChip(
                          label: profile.supportsTuringMcpOnly
                              ? 'Turing MCP only supported'
                              : 'Harness-managed only',
                          color: profile.supportsTuringMcpOnly
                              ? AppColors.success
                              : AppColors.warning,
                          icon: profile.supportsTuringMcpOnly
                              ? Icons.verified_user_outlined
                              : Icons.warning_amber_rounded,
                        ),
                        ProviderStatusChip(
                          label: profile.supportsMcpBridge
                              ? 'MCP bridge ready'
                              : 'No MCP bridge',
                          color: profile.supportsMcpBridge
                              ? AppColors.success
                              : palette.textMuted,
                          icon: profile.supportsMcpBridge
                              ? Icons.hub_outlined
                              : Icons.link_off_outlined,
                        ),
                        if (profile.endpointHost.isNotEmpty)
                          ProviderStatusChip(
                            label: profile.endpointHost,
                            color: AppColors.warning,
                            icon: Icons.public_outlined,
                          ),
                      ],
                    ),
                  ],
                ),
              ),
            ),
        ],
      ),
    );
  }
}

Iterable<AdvertisedHarnessProfile> _exactProfileMatches(
  List<AdvertisedHarnessProfile> profiles, {
  required String profileId,
  required AgentHarnessVendor vendor,
  required AgentHarnessTransport transport,
}) {
  final trimmedId = profileId.trim();
  if (trimmedId.isEmpty) return const Iterable.empty();
  return profiles.where(
    (p) =>
        p.profileId == trimmedId &&
        p.vendor == vendor &&
        p.transport == transport,
  );
}

/// True when `turingMcpBridgeEnabled` is on and live advertised profile(s)
/// match `(profileId, vendor, transport)`, yet no matching profile (that also
/// satisfies `turing_mcp_only` when selected) advertises `supportsMcpBridge`.
bool _hasMcpBridgeCapabilityMismatch({
  required bool turingMcpBridgeEnabled,
  required String profileId,
  required AgentHarnessVendor vendor,
  required AgentHarnessTransport transport,
  required AgentHarnessGovernanceMode governanceMode,
  required List<AdvertisedHarnessProfile> advertisedProfiles,
}) {
  if (!turingMcpBridgeEnabled) return false;
  final exactProtocol = _exactProfileMatches(
    advertisedProfiles,
    profileId: profileId,
    vendor: vendor,
    transport: transport,
  );
  if (exactProtocol.isEmpty) return false;
  if (exactProtocol.every((p) => !p.supportsMcpBridge)) {
    return true;
  }
  if (governanceMode == AgentHarnessGovernanceMode.turingMcpOnly) {
    final govEligible = exactProtocol.where((p) => p.supportsTuringMcpOnly);
    if (govEligible.isNotEmpty &&
        govEligible.every((p) => !p.supportsMcpBridge)) {
      return true;
    }
  }
  return false;
}

const String _mcpBridgeMismatchTitle =
    'Profile does not advertise a Turing MCP bridge';

const String _mcpBridgeMismatchBody =
    'The matching live worker profile does not currently advertise a Turing '
    'MCP bridge, so runs will fail closed unless '
    'TURING_HARNESS_MCP_BRIDGE_* is configured on the worker or the Turing '
    'MCP bridge toggle is turned off.';

class _AgentHarnessCard extends StatelessWidget {
  const _AgentHarnessCard({
    required this.harness,
    required this.featureEnabled,
    required this.advertisedProfiles,
    required this.busy,
    required this.palette,
    required this.onToggleEnabled,
    required this.onEdit,
    required this.onDelete,
  });

  final AgentHarness harness;
  final bool featureEnabled;
  final List<AdvertisedHarnessProfile> advertisedProfiles;
  final bool busy;
  final AppPalette palette;
  final ValueChanged<bool> onToggleEnabled;
  final VoidCallback onEdit;
  final VoidCallback onDelete;

  bool get _hasUnrecognisedFields =>
      harness.vendor == AgentHarnessVendor.unknown ||
      harness.transport == AgentHarnessTransport.unknown ||
      harness.governanceMode == AgentHarnessGovernanceMode.unknown;

  bool get _hasMcpBridgeMismatch =>
      featureEnabled &&
      !harness.profileAvailable &&
      _hasMcpBridgeCapabilityMismatch(
        turingMcpBridgeEnabled: harness.turingMcpBridgeEnabled,
        profileId: harness.profileId,
        vendor: harness.vendor,
        transport: harness.transport,
        governanceMode: harness.governanceMode,
        advertisedProfiles: advertisedProfiles,
      );

  ProviderStatusChip _unavailableChip() {
    final exactProtocol = _exactProfileMatches(
      advertisedProfiles,
      profileId: harness.profileId,
      vendor: harness.vendor,
      transport: harness.transport,
    );
    if (exactProtocol.isEmpty) {
      if (advertisedProfiles.any((p) => p.profileId == harness.profileId)) {
        return const ProviderStatusChip(
          label: 'Profile vendor/transport mismatch',
          color: AppColors.warning,
          icon: Icons.sync_problem_outlined,
        );
      }
      return const ProviderStatusChip(
        label: 'Profile offline',
        color: AppColors.warning,
        icon: Icons.cloud_off_outlined,
      );
    }
    if (harness.governanceMode == AgentHarnessGovernanceMode.turingMcpOnly &&
        exactProtocol.every((p) => !p.supportsTuringMcpOnly)) {
      return const ProviderStatusChip(
        label: 'Profile requires harness-managed',
        color: AppColors.warning,
        icon: Icons.warning_amber_rounded,
      );
    }
    if (harness.turingMcpBridgeEnabled &&
        exactProtocol.every((p) => !p.supportsMcpBridge)) {
      return const ProviderStatusChip(
        label: 'Profile lacks MCP bridge',
        color: AppColors.warning,
        icon: Icons.warning_amber_rounded,
      );
    }
    if (harness.governanceMode == AgentHarnessGovernanceMode.turingMcpOnly &&
        harness.turingMcpBridgeEnabled &&
        !exactProtocol.any(
          (p) => p.supportsTuringMcpOnly && p.supportsMcpBridge,
        )) {
      return const ProviderStatusChip(
        label: 'No profile offers MCP-only + bridge',
        color: AppColors.warning,
        icon: Icons.warning_amber_rounded,
      );
    }
    return const ProviderStatusChip(
      label: 'Profile unavailable',
      color: AppColors.warning,
      icon: Icons.warning_amber_rounded,
    );
  }

  @override
  Widget build(BuildContext context) {
    final availabilityChip = !featureEnabled
        ? ProviderStatusChip(
            label: 'Feature off on host',
            color: palette.textMuted,
            icon: Icons.pause_circle_outline,
          )
        : !harness.enabled
        ? ProviderStatusChip(
            label: 'Disabled',
            color: palette.textMuted,
            icon: Icons.block_outlined,
          )
        : harness.profileAvailable
        ? const ProviderStatusChip(
            label: 'Profile available',
            color: AppColors.success,
            icon: Icons.check_circle_outline,
          )
        : _unavailableChip();

    final governanceChip = switch (harness.governanceMode) {
      AgentHarnessGovernanceMode.turingMcpOnly => const ProviderStatusChip(
        label: 'Turing MCP only',
        color: AppColors.success,
        icon: Icons.verified_user_outlined,
      ),
      AgentHarnessGovernanceMode.harnessManagedDisclosed =>
        const ProviderStatusChip(
          label: 'Harness-managed (disclosed)',
          color: AppColors.warning,
          icon: Icons.warning_amber_rounded,
        ),
      AgentHarnessGovernanceMode.unknown => const ProviderStatusChip(
        label: 'Unrecognised governance',
        color: AppColors.danger,
        icon: Icons.help_outline,
      ),
    };

    return Container(
      key: Key('provider-harness-card-${harness.harnessId}'),
      padding: const EdgeInsets.all(16),
      decoration: BoxDecoration(
        color: palette.surface,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(
          color: harness.enabled && featureEnabled && harness.profileAvailable
              ? palette.violet.withValues(alpha: 0.45)
              : palette.border,
        ),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Icon(
                Icons.terminal_outlined,
                size: 18,
                color: harness.enabled ? palette.violet : palette.textMuted,
              ),
              const SizedBox(width: 8),
              Expanded(
                child: Text(
                  harness.displayName,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: TextStyle(
                    fontSize: 14.5,
                    fontWeight: FontWeight.w600,
                    color: harness.enabled ? palette.text : palette.textMuted,
                  ),
                ),
              ),
              Switch(
                key: Key('harness-enabled-switch-${harness.harnessId}'),
                value: harness.enabled,
                onChanged: (busy || _hasUnrecognisedFields)
                    ? null
                    : onToggleEnabled,
              ),
              IconButton(
                key: Key('harness-edit-${harness.harnessId}'),
                icon: const Icon(Icons.edit_outlined, size: 17),
                tooltip: 'Edit agent provider',
                color: palette.textMuted,
                visualDensity: VisualDensity.compact,
                onPressed: busy ? null : onEdit,
              ),
              IconButton(
                key: Key('harness-delete-${harness.harnessId}'),
                icon: const Icon(Icons.delete_outline, size: 17),
                tooltip: 'Remove agent provider',
                color: palette.textMuted,
                visualDensity: VisualDensity.compact,
                onPressed: busy ? null : onDelete,
              ),
            ],
          ),
          const SizedBox(height: 4),
          Text(
            [
              harness.profileId,
              harness.transport.label,
              if (harness.modelOverride.isNotEmpty)
                harness.modelOverride
              else
                'default model',
            ].join(' · '),
            maxLines: 2,
            overflow: TextOverflow.ellipsis,
            style: TextStyle(
              fontSize: 12.5,
              height: 1.45,
              color: palette.textMuted,
            ),
          ),
          const SizedBox(height: 8),
          Wrap(
            spacing: 6,
            runSpacing: 4,
            children: [
              ProviderStatusChip(
                label: harness.vendor.label,
                color: palette.violet,
                icon: Icons.smart_toy_outlined,
              ),
              availabilityChip,
              governanceChip,
              if (harness.turingMcpBridgeEnabled)
                ProviderStatusChip(
                  label: 'Turing MCP bridge',
                  color: palette.cyan,
                  icon: Icons.hub_outlined,
                ),
              ProviderStatusChip(
                label: harness.ephemeralSessionMode
                    ? 'Ephemeral session'
                    : 'Vendor session persists',
                color: harness.ephemeralSessionMode
                    ? palette.cyan
                    : AppColors.warning,
                icon: harness.ephemeralSessionMode
                    ? Icons.auto_delete_outlined
                    : Icons.history_outlined,
              ),
            ],
          ),
          if (_hasMcpBridgeMismatch) ...[
            const SizedBox(height: 10),
            _HarnessWarningBox(
              key: Key('harness-card-mcp-bridge-mismatch-${harness.harnessId}'),
              palette: palette,
              title: _mcpBridgeMismatchTitle,
              body: _mcpBridgeMismatchBody,
            ),
          ],
        ],
      ),
    );
  }
}

/// Dialog for creating or editing a configured Cloud Agent Provider
/// (`AgentHarness`).
///
/// Public so widget tests can pump it directly.
class AgentHarnessEditor extends StatefulWidget {
  const AgentHarnessEditor({
    super.key,
    required this.apiClient,
    this.existing,
    this.initialProfile,
    this.availableProfiles = const [],
  });

  final TuringApi apiClient;
  final AgentHarness? existing;
  final AdvertisedHarnessProfile? initialProfile;
  final List<AdvertisedHarnessProfile> availableProfiles;

  @override
  State<AgentHarnessEditor> createState() => _AgentHarnessEditorState();
}

class _AgentHarnessEditorState extends State<AgentHarnessEditor> {
  late AgentHarnessVendor _vendor =
      widget.existing?.vendor ??
      widget.initialProfile?.vendor ??
      AgentHarnessVendor.claude;

  late AgentHarnessTransport _transport =
      widget.existing?.transport ??
      widget.initialProfile?.transport ??
      _vendor.defaultTransport;

  late AgentHarnessGovernanceMode _governanceMode =
      widget.existing?.governanceMode ??
      AgentHarnessGovernanceMode.turingMcpOnly;

  late final TextEditingController _name = TextEditingController(
    text:
        widget.existing?.displayName ??
        widget.initialProfile?.effectiveLabel ??
        '',
  );

  late final TextEditingController _profileId = TextEditingController(
    text:
        widget.existing?.profileId ??
        widget.initialProfile?.profileId ??
        _vendor.suggestedProfileId,
  );

  late final TextEditingController _modelOverride = TextEditingController(
    text: widget.existing?.modelOverride ?? '',
  );

  late bool _turingMcpBridgeEnabled =
      widget.existing?.turingMcpBridgeEnabled ?? false;
  late bool _ephemeralSessionMode =
      widget.existing?.ephemeralSessionMode ?? true;
  late bool _enabled = widget.existing?.enabled ?? true;
  bool _saving = false;
  String? _error;

  List<AgentHarnessVendor> get _vendorChoices => [
    if (_vendor == AgentHarnessVendor.unknown) _vendor,
    ...AgentHarnessVendor.selectable,
  ];

  List<AgentHarnessTransport> get _transportChoices {
    final allowed = _vendor.allowedTransports;
    return [
      if (!allowed.contains(_transport)) _transport,
      ...allowed,
    ];
  }

  List<AgentHarnessGovernanceMode> get _governanceChoices => [
    if (_governanceMode == AgentHarnessGovernanceMode.unknown) _governanceMode,
    ...AgentHarnessGovernanceMode.selectable,
  ];

  @override
  void dispose() {
    _name.dispose();
    _profileId.dispose();
    _modelOverride.dispose();
    super.dispose();
  }

  void _selectVendor(AgentHarnessVendor vendor) {
    final wasSuggested = AgentHarnessVendor.isSuggestedProfileId(
      _profileId.text,
    );
    setState(() {
      _vendor = vendor;
      _transport = vendor.defaultTransport;
      if ((wasSuggested || _profileId.text.trim().isEmpty) &&
          vendor.suggestedProfileId.isNotEmpty) {
        _profileId.text = vendor.suggestedProfileId;
      }
      _error = null;
    });
  }

  void _applyAdvertisedProfile(AdvertisedHarnessProfile profile) {
    if (!profile.isRecognised) return;
    setState(() {
      _vendor = profile.vendor;
      _transport = profile.transport;
      _profileId.text = profile.profileId;
      if (_name.text.trim().isEmpty) {
        _name.text = profile.effectiveLabel;
      }
      _error = null;
    });
  }

  /// True when the currently configured (profileId, vendor, transport) matches
  /// live advertised profile(s) none of which support `turing_mcp_only`, while
  /// the editor still has `turing_mcp_only` selected.
  bool get _selectedProfileRequiresHarnessManaged {
    if (_governanceMode != AgentHarnessGovernanceMode.turingMcpOnly) {
      return false;
    }
    final matching = _exactProfileMatches(
      widget.availableProfiles,
      profileId: _profileId.text,
      vendor: _vendor,
      transport: _transport,
    );
    return matching.isNotEmpty && matching.every((p) => !p.supportsTuringMcpOnly);
  }

  /// True when editing an existing harness whose backend-authoritative
  /// `profileAvailable` flag is already true for the current capability tuple
  /// (which can occur when deduplicated `ListAvailableHarnessProfiles` keeps
  /// a higher-ranked worker's flags while another worker serves this harness).
  bool get _matchesAvailableExistingConfiguration {
    final existing = widget.existing;
    if (existing == null || !existing.profileAvailable) return false;
    return existing.profileId == _profileId.text.trim() &&
        existing.vendor == _vendor &&
        existing.transport == _transport &&
        existing.governanceMode == _governanceMode &&
        existing.turingMcpBridgeEnabled == _turingMcpBridgeEnabled;
  }

  /// True when `turingMcpBridgeEnabled` is on and the currently configured
  /// (profileId, vendor, transport) matches live advertised profile(s), none
  /// of which advertise MCP bridge support for the selected governance mode.
  bool get _selectedProfileLacksMcpBridge =>
      !_matchesAvailableExistingConfiguration &&
      _hasMcpBridgeCapabilityMismatch(
        turingMcpBridgeEnabled: _turingMcpBridgeEnabled,
        profileId: _profileId.text,
        vendor: _vendor,
        transport: _transport,
        governanceMode: _governanceMode,
        advertisedProfiles: widget.availableProfiles,
      );

  Future<void> _save() async {
    if (_saving) return;
    final name = _name.text.trim();
    final profileId = _profileId.text.trim();
    final modelOverride = _modelOverride.text.trim();

    if (name.isEmpty) {
      setState(() => _error = 'Display name is required.');
      return;
    }
    if (name.runes.length > 120) {
      setState(() => _error = 'Display name must be 120 characters or fewer.');
      return;
    }
    if (_vendor == AgentHarnessVendor.unknown) {
      setState(
        () => _error =
            'This harness vendor is not recognised by this app version. Pick '
            'a supported vendor before saving.',
      );
      return;
    }
    if (_transport == AgentHarnessTransport.unknown ||
        !_vendor.supportsTransport(_transport)) {
      setState(
        () => _error =
            '${_vendor.label} does not support ${_transport.label}. Pick a '
            'supported transport (ACP is required for Antigravity and Custom '
            'ACP).',
      );
      return;
    }
    final profileError = validateHarnessProfileId(profileId);
    if (profileError != null) {
      setState(() => _error = profileError);
      return;
    }
    final modelError = validateHarnessModelOverride(modelOverride);
    if (modelError != null) {
      setState(() => _error = modelError);
      return;
    }
    if (_governanceMode == AgentHarnessGovernanceMode.unknown) {
      setState(
        () => _error =
            'Pick a recognised governance mode before saving.',
      );
      return;
    }

    setState(() {
      _saving = true;
      _error = null;
    });
    try {
      final existing = widget.existing;
      if (existing == null) {
        await widget.apiClient.createAgentHarness(
          displayName: name,
          vendor: _vendor,
          transport: _transport,
          profileId: profileId,
          modelOverride: modelOverride,
          governanceMode: _governanceMode,
          turingMcpBridgeEnabled: _turingMcpBridgeEnabled,
          ephemeralSessionMode: _ephemeralSessionMode,
          enabled: _enabled,
        );
      } else {
        await widget.apiClient.updateAgentHarness(
          harnessId: existing.harnessId,
          displayName: name,
          vendor: _vendor,
          transport: _transport,
          profileId: profileId,
          modelOverride: modelOverride,
          governanceMode: _governanceMode,
          turingMcpBridgeEnabled: _turingMcpBridgeEnabled,
          ephemeralSessionMode: _ephemeralSessionMode,
          enabled: _enabled,
        );
      }
      if (!mounted) return;
      Navigator.of(context).pop(true);
    } catch (error) {
      if (!mounted) return;
      setState(() {
        _saving = false;
        _error = '$error';
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    final available = MediaQuery.of(context).size.width - 160;
    final width = available < 0 ? 0.0 : available;
    final matchingProfiles = widget.availableProfiles
        .where((p) => p.vendor == _vendor)
        .toList(growable: false);
    final otherProfiles = widget.availableProfiles
        .where((p) => p.vendor != _vendor)
        .toList(growable: false);
    final requiresAcp =
        _vendor == AgentHarnessVendor.antigravity ||
        _vendor == AgentHarnessVendor.acpCustom;

    return AlertDialog(
      title: Text(
        widget.existing == null
            ? 'Add cloud agent provider'
            : 'Edit cloud agent provider',
      ),
      content: SizedBox(
        width: width < 480 ? width : 480,
        child: SingleChildScrollView(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              TextField(
                key: const Key('harness-editor-name'),
                controller: _name,
                autofocus: widget.existing == null && widget.initialProfile == null,
                decoration: const InputDecoration(
                  labelText: 'Display name',
                  helperText: 'How this agent provider appears in the chat bar',
                ),
              ),
              const SizedBox(height: 16),
              KeyedSubtree(
                key: const Key('harness-editor-vendor'),
                child: DropdownButtonFormField<AgentHarnessVendor>(
                  key: ValueKey('harness-vendor-field-${_vendor.wireName}'),
                  initialValue: _vendor,
                  isExpanded: true,
                  decoration: const InputDecoration(labelText: 'Vendor'),
                  items: [
                    for (final vendor in _vendorChoices)
                      DropdownMenuItem(
                        value: vendor,
                        child: Text(
                          vendor.label,
                          overflow: TextOverflow.ellipsis,
                        ),
                      ),
                  ],
                  onChanged: _saving
                      ? null
                      : (value) {
                          if (value != null) _selectVendor(value);
                        },
                ),
              ),
              const SizedBox(height: 16),
              KeyedSubtree(
                key: const Key('harness-editor-transport'),
                child: DropdownButtonFormField<AgentHarnessTransport>(
                  key: ValueKey(
                    'harness-transport-field-${_vendor.wireName}-${_transport.wireName}',
                  ),
                  initialValue: _transport,
                  isExpanded: true,
                  decoration: InputDecoration(
                    labelText: 'Transport',
                    helperText: requiresAcp
                        ? 'ACP (stdio or HTTP ACP) is required for '
                              '${_vendor.label}; CLI exec is refused by the '
                              'backend.'
                        : 'Must match the transport advertised by the host '
                              'worker profile.',
                    helperMaxLines: 3,
                  ),
                  items: [
                    for (final transport in _transportChoices)
                      DropdownMenuItem(
                        value: transport,
                        child: Text(
                          transport.label,
                          overflow: TextOverflow.ellipsis,
                        ),
                      ),
                  ],
                  onChanged: _saving
                      ? null
                      : (value) {
                          if (value != null) {
                            setState(() {
                              _transport = value;
                              _error = null;
                            });
                          }
                        },
                ),
              ),
              if (widget.availableProfiles.isNotEmpty) ...[
                const SizedBox(height: 16),
                Text(
                  'Pick from live worker profiles',
                  style: TextStyle(
                    fontSize: 12.5,
                    fontWeight: FontWeight.w600,
                    color: palette.text,
                  ),
                ),
                const SizedBox(height: 6),
                Wrap(
                  spacing: 6,
                  runSpacing: 6,
                  children: [
                    for (final profile in [
                      ...matchingProfiles,
                      ...otherProfiles,
                    ])
                      ActionChip(
                        key: Key('harness-editor-pick-${profile.compositeKey}'),
                        avatar: Icon(
                          profile.vendor == _vendor
                              ? Icons.check_circle_outline
                              : Icons.sensors_outlined,
                          size: 16,
                        ),
                        label: Text(
                          '${profile.profileId} (${profile.vendor.label} · '
                          '${profile.transport.label}'
                          '${profile.endpointHost.isNotEmpty ? ' · ${profile.endpointHost}' : ''})',
                          overflow: TextOverflow.ellipsis,
                        ),
                        onPressed: (_saving || !profile.isRecognised)
                            ? null
                            : () => _applyAdvertisedProfile(profile),
                      ),
                  ],
                ),
              ],
              const SizedBox(height: 16),
              TextField(
                key: const Key('harness-editor-profile-id'),
                controller: _profileId,
                onChanged: (_) => setState(() {}),
                decoration: const InputDecoration(
                  labelText: 'Host profile ID',
                  helperText:
                      'Names a host-vetted profile from '
                      'TURING_HARNESS_PROFILES_JSON — never a shell command, '
                      'file path, or secret.',
                  helperMaxLines: 3,
                ),
              ),
              const SizedBox(height: 16),
              TextField(
                key: const Key('harness-editor-model'),
                controller: _modelOverride,
                decoration: const InputDecoration(
                  labelText: 'Model override (optional)',
                  helperText:
                      'Leave blank to use the host profile\'s default model.',
                ),
              ),
              const SizedBox(height: 16),
              KeyedSubtree(
                key: const Key('harness-editor-governance'),
                child: DropdownButtonFormField<AgentHarnessGovernanceMode>(
                  key: ValueKey(
                    'harness-governance-field-${_governanceMode.wireName}',
                  ),
                  initialValue: _governanceMode,
                  isExpanded: true,
                  decoration: const InputDecoration(
                    labelText: 'Governance mode',
                    helperText:
                        'Turing MCP only keeps tool permissions inside Turing. '
                        'Harness-managed grants elevated vendor tool authority.',
                    helperMaxLines: 3,
                  ),
                  items: [
                    for (final mode in _governanceChoices)
                      DropdownMenuItem(
                        value: mode,
                        child: Text(
                          mode.label,
                          overflow: TextOverflow.ellipsis,
                        ),
                      ),
                  ],
                  onChanged: _saving
                      ? null
                      : (value) {
                          if (value != null) {
                            setState(() {
                              _governanceMode = value;
                              _error = null;
                            });
                          }
                        },
                ),
              ),
              if (_selectedProfileRequiresHarnessManaged) ...[
                const SizedBox(height: 10),
                _HarnessWarningBox(
                  key: const Key('harness-editor-profile-governance-mismatch'),
                  palette: palette,
                  title: 'Profile does not support Turing MCP only',
                  body:
                      'The matching live worker profile does not advertise '
                      'Turing MCP only support. Explicitly select '
                      'Harness-managed (disclosed) above only if you accept '
                      'elevated vendor tool authority.',
                ),
              ],
              if (_governanceMode.isElevatedAuthority) ...[
                const SizedBox(height: 10),
                _HarnessWarningBox(
                  key: const Key('harness-editor-governance-warning'),
                  palette: palette,
                  title: _governanceMode == AgentHarnessGovernanceMode.unknown
                      ? 'Unrecognised governance mode (treat as elevated)'
                      : 'Elevated tool authority',
                  body: _governanceMode == AgentHarnessGovernanceMode.unknown
                      ? 'This governance mode was created by a newer backend '
                            'and is not recognised by this app. Choose a '
                            'supported governance mode before saving.'
                      : 'Harness-managed (disclosed) lets the external vendor '
                            'harness invoke its own built-in tools outside '
                            'Turing\'s per-call approval gate. Tool schemas, '
                            'arguments, and results will be disclosed before '
                            'every run.',
                ),
              ],
              const SizedBox(height: 12),
              SwitchListTile(
                key: const Key('harness-editor-mcp-bridge'),
                contentPadding: EdgeInsets.zero,
                title: const Text('Turing MCP bridge'),
                subtitle: const Text(
                  'Expose Turing\'s MCP tools to this harness. Tool schemas, '
                  'arguments, and results are disclosed in egress consent.',
                ),
                value: _turingMcpBridgeEnabled,
                onChanged: _saving
                    ? null
                    : (value) =>
                          setState(() => _turingMcpBridgeEnabled = value),
              ),
              if (_selectedProfileLacksMcpBridge) ...[
                const SizedBox(height: 6),
                _HarnessWarningBox(
                  key: const Key('harness-editor-mcp-bridge-mismatch'),
                  palette: palette,
                  title: _mcpBridgeMismatchTitle,
                  body: _mcpBridgeMismatchBody,
                ),
              ],
              SwitchListTile(
                key: const Key('harness-editor-ephemeral'),
                contentPadding: EdgeInsets.zero,
                title: const Text('Ephemeral session mode'),
                subtitle: const Text(
                  'Run each turn without persisting vendor-side session state.',
                ),
                value: _ephemeralSessionMode,
                onChanged: _saving
                    ? null
                    : (value) => setState(() => _ephemeralSessionMode = value),
              ),
              if (!_ephemeralSessionMode) ...[
                const SizedBox(height: 6),
                _HarnessWarningBox(
                  key: const Key('harness-editor-ephemeral-warning'),
                  palette: palette,
                  title: 'Vendor session state persists outside Turing',
                  body:
                      'Turning off ephemeral mode lets the vendor harness '
                      'retain conversation state on its side. Deleting a chat '
                      'in Turing cannot withdraw state persisted inside the '
                      'vendor harness.',
                ),
              ],
              SwitchListTile(
                key: const Key('harness-editor-enabled'),
                contentPadding: EdgeInsets.zero,
                title: const Text('Enabled'),
                subtitle: const Text(
                  'Disabled agent providers cannot be selected or run.',
                ),
                value: _enabled,
                onChanged: _saving
                    ? null
                    : (value) => setState(() => _enabled = value),
              ),
              if (_error != null) ...[
                const SizedBox(height: 12),
                Text(
                  _error!,
                  style: TextStyle(fontSize: 13, color: palette.danger),
                ),
              ],
            ],
          ),
        ),
      ),
      actions: [
        TextButton(
          onPressed: _saving ? null : () => Navigator.of(context).pop(false),
          child: const Text('Cancel'),
        ),
        FilledButton(
          key: const Key('harness-editor-save'),
          onPressed: _saving ? null : _save,
          child: Text(_saving ? 'Saving...' : 'Save'),
        ),
      ],
    );
  }
}

class _HarnessWarningBox extends StatelessWidget {
  const _HarnessWarningBox({
    super.key,
    required this.palette,
    required this.title,
    required this.body,
  });

  final AppPalette palette;
  final String title;
  final String body;

  @override
  Widget build(BuildContext context) {
    final warning = palette.warning;
    return Container(
      padding: const EdgeInsets.all(10),
      decoration: BoxDecoration(
        color: warning.withValues(alpha: palette.isDark ? 0.14 : 0.10),
        borderRadius: BorderRadius.circular(8),
        border: Border.all(color: warning.withValues(alpha: 0.45)),
      ),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Icon(Icons.warning_amber_rounded, size: 17, color: warning),
          const SizedBox(width: 8),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  title,
                  style: TextStyle(
                    fontSize: 12.5,
                    fontWeight: FontWeight.w600,
                    color: palette.text,
                  ),
                ),
                const SizedBox(height: 2),
                Text(
                  body,
                  style: TextStyle(
                    fontSize: 12,
                    height: 1.4,
                    color: palette.textMuted,
                  ),
                ),
              ],
            ),
          ),
        ],
      ),
    );
  }
}
