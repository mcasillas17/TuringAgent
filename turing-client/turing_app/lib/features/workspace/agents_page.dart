import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../models/agent_descriptor.dart';
import '../../models/external_agent.dart';
import '../../models/model_provider.dart';
import '../../networking/api_client.dart';
import 'a2a_peers_section.dart';
import 'inbound_a2a_section.dart';
import 'provider_section_header.dart';
import 'team_section.dart';
import 'workspace_pages.dart';

/// Turing's own assistant, its local specialist team, and integrations with
/// other standalone agents.
///
/// The model providers that power Turing itself (local DS4/Ollama engines and
/// cloud LLM APIs) are surfaced on `ProvidersPage`, keeping "what runs Turing"
/// cleanly separated from "other agents Turing talks to" (A2A peers and
/// always-on bridges such as OpenAI Dots, Claude Duet, Grok Bots, and Gemini
/// Spark).
class AgentsPage extends StatefulWidget {
  const AgentsPage({
    super.key,
    required this.apiClient,
    this.onOpenProviders,
    this.onOpenMcps,
  });

  final TuringApi apiClient;
  final VoidCallback? onOpenProviders;
  final VoidCallback? onOpenMcps;

  @override
  State<AgentsPage> createState() => _AgentsPageState();
}

class _AgentsPageState extends State<AgentsPage> {
  late Future<_LocalAgentsView> _view;

  @override
  void initState() {
    super.initState();
    _view = _load();
  }

  Future<LocalEnginesConfig> _loadLocalEnginesSafely() async {
    try {
      return await widget.apiClient.getLocalEnginesConfig();
    } catch (_) {
      return const LocalEnginesConfig();
    }
  }

  Future<_LocalAgentsView> _load() async {
    final agentsFuture = widget.apiClient.listAgents();
    final enginesFuture = _loadLocalEnginesSafely();
    final agents = await agentsFuture;
    final engines = await enginesFuture;
    return _LocalAgentsView(local: agents, localEngines: engines);
  }

  void _reload() {
    setState(() {
      _view = _load();
    });
  }

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    return WorkspacePage(
      title: 'Agents',
      subtitle:
          'Turing, its local specialist team, and integrations with other '
          'standalone agents. Model providers that power Turing itself (DS4, '
          'Ollama, and cloud LLM APIs) live under Providers.',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          FutureBuilder<_LocalAgentsView>(
            future: _view,
            builder: (context, snapshot) {
              if (snapshot.connectionState != ConnectionState.done) {
                return const WorkspaceLoading();
              }
              if (snapshot.hasError) {
                return WorkspaceNotice(
                  icon: Icons.error_outline,
                  title: 'Could not reach the backend',
                  body: '${snapshot.error}',
                  onRetry: _reload,
                  tone: AppColors.danger,
                );
              }
              final view =
                  snapshot.data ??
                  const _LocalAgentsView(
                    local: [],
                    localEngines: LocalEnginesConfig(),
                  );
              final engineNames = view.localEngines.availableEngines
                  .map((e) => e.effectiveLabel)
                  .toList(growable: false);
              return Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  for (final agent in view.local)
                    Padding(
                      padding: const EdgeInsets.only(bottom: 10),
                      child: _LocalAgentCard(
                        displayName: agent.displayName,
                        engineNames: engineNames,
                        palette: palette,
                        onOpenProviders: widget.onOpenProviders,
                      ),
                    ),
                ],
              );
            },
          ),
          const SizedBox(height: 24),
          TeamSection(apiClient: widget.apiClient),
          const SizedBox(height: 28),
          Divider(height: 1, color: palette.border),
          const SizedBox(height: 24),
          ProvidersSectionHeader(
            key: const Key('agents-other-integrations-section'),
            icon: Icons.compare_arrows,
            iconColor: palette.cyan,
            title: 'Integrations with Other Agents',
            badgeLabel: 'Not Turing\'s model provider',
            badgeColor: palette.cyan,
            subtitle:
                'These are other standalone agents that Turing exchanges tasks '
                'or events with — separate from the local (DS4, Ollama) or '
                'cloud model provider that powers Turing itself. Adding an '
                'agent bridge or A2A peer never changes which model answers '
                'your chats.',
          ),
          const SizedBox(height: 14),
          _AgentBridgesOverviewCard(
            key: const Key('agents-bridges-card'),
            palette: palette,
            onOpenMcps: widget.onOpenMcps,
            onOpenProviders: widget.onOpenProviders,
          ),
          A2aPeersSection(apiClient: widget.apiClient),
          InboundA2aSection(apiClient: widget.apiClient),
        ],
      ),
    );
  }
}

class _LocalAgentsView {
  const _LocalAgentsView({required this.local, required this.localEngines});

  final List<AgentDescriptor> local;
  final LocalEnginesConfig localEngines;
}

class _LocalAgentCard extends StatelessWidget {
  const _LocalAgentCard({
    required this.displayName,
    required this.engineNames,
    required this.palette,
    this.onOpenProviders,
  });

  final String displayName;
  final List<String> engineNames;
  final AppPalette palette;
  final VoidCallback? onOpenProviders;

  @override
  Widget build(BuildContext context) {
    final providerSummary = engineNames.isEmpty
        ? 'your configured model provider'
        : 'your configured model provider (${engineNames.join(', ')})';
    return Container(
      padding: const EdgeInsets.all(16),
      decoration: BoxDecoration(
        color: palette.surface,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: palette.border),
      ),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Padding(
            padding: const EdgeInsets.only(top: 2),
            child: Icon(
              Icons.smart_toy_outlined,
              size: 18,
              color: palette.brand,
            ),
          ),
          const SizedBox(width: 12),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  displayName,
                  style: TextStyle(
                    fontSize: 14.5,
                    fontWeight: FontWeight.w600,
                    color: palette.text,
                  ),
                ),
                const SizedBox(height: 3),
                Text(
                  'Runs on this machine through $providerSummary. The default '
                  'for every conversation, and it cannot be removed. Switch '
                  'between local engines (DS4, Ollama) or add cloud model '
                  'providers under Providers.',
                  style: TextStyle(
                    fontSize: 12.5,
                    height: 1.45,
                    color: palette.textMuted,
                  ),
                ),
                if (onOpenProviders != null) ...[
                  const SizedBox(height: 8),
                  OutlinedButton.icon(
                    key: const Key('agents-open-providers-button'),
                    onPressed: onOpenProviders,
                    icon: const Icon(Icons.memory_outlined, size: 15),
                    label: const Text('Manage model providers'),
                  ),
                ],
              ],
            ),
          ),
        ],
      ),
    );
  }
}

class _AgentBridgesOverviewCard extends StatelessWidget {
  const _AgentBridgesOverviewCard({
    super.key,
    required this.palette,
    this.onOpenMcps,
    this.onOpenProviders,
  });

  final AppPalette palette;
  final VoidCallback? onOpenMcps;
  final VoidCallback? onOpenProviders;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.all(16),
      decoration: BoxDecoration(
        color: palette.surface,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: palette.border),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Icon(Icons.hub_outlined, size: 18, color: palette.violet),
              const SizedBox(width: 10),
              Expanded(
                child: Text(
                  'Always-On Agent Bridges',
                  style: TextStyle(
                    fontSize: 14.5,
                    fontWeight: FontWeight.w600,
                    color: palette.text,
                  ),
                ),
              ),
            ],
          ),
          const SizedBox(height: 6),
          Text(
            'Connect external agent hosts — OpenAI Dots, Claude Duet, Grok '
            'Bots, and Gemini Spark — to Turing through scoped Inbound MCP, '
            'MCP Events, Agent2Agent (A2A) peers below, and outbound webhooks. '
            'Those bridges let other agents call Turing\'s tools or delegate '
            'tasks while Turing keeps running on the provider you pick under '
            'Providers.',
            style: TextStyle(
              fontSize: 12.5,
              height: 1.5,
              color: palette.textMuted,
            ),
          ),
          const SizedBox(height: 10),
          Wrap(
            spacing: 6,
            runSpacing: 6,
            children: [
              _BridgeTag(label: 'OpenAI Dots', palette: palette),
              _BridgeTag(label: 'Claude Duet', palette: palette),
              _BridgeTag(label: 'Grok Bots', palette: palette),
              _BridgeTag(label: 'Gemini Spark', palette: palette),
              _BridgeTag(label: 'Inbound MCP & Events', palette: palette),
              _BridgeTag(label: 'A2A & Webhooks', palette: palette),
            ],
          ),
          if (onOpenMcps != null || onOpenProviders != null) ...[
            const SizedBox(height: 12),
            Wrap(
              spacing: 8,
              runSpacing: 8,
              children: [
                if (onOpenMcps != null)
                  OutlinedButton.icon(
                    key: const Key('agents-open-mcps-button'),
                    onPressed: onOpenMcps,
                    icon: const Icon(Icons.hub_outlined, size: 15),
                    label: const Text('Configure Inbound MCP bridges'),
                  ),
                if (onOpenProviders != null)
                  TextButton.icon(
                    onPressed: onOpenProviders,
                    icon: const Icon(Icons.memory_outlined, size: 15),
                    label: const Text('Go to Providers'),
                  ),
              ],
            ),
          ],
        ],
      ),
    );
  }
}

class _BridgeTag extends StatelessWidget {
  const _BridgeTag({required this.label, required this.palette});

  final String label;
  final AppPalette palette;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 3),
      decoration: BoxDecoration(
        color: palette.raised,
        borderRadius: BorderRadius.circular(14),
        border: Border.all(color: palette.border),
      ),
      child: Text(
        label,
        style: TextStyle(
          fontSize: 11.5,
          fontWeight: FontWeight.w500,
          color: palette.textMuted,
        ),
      ),
    );
  }
}

/// Non-local cloud LLM API providers backed by `ExternalAgentService`,
/// mounted as Section 2 on `ProvidersPage` (re-exported by `providers_page.dart`).
class CloudModelProvidersSection extends StatefulWidget {
  const CloudModelProvidersSection({super.key, required this.apiClient});

  final TuringApi apiClient;

  @override
  State<CloudModelProvidersSection> createState() =>
      _CloudModelProvidersSectionState();
}

class _CloudModelProvidersSectionState
    extends State<CloudModelProvidersSection> {
  late Future<List<ExternalAgent>> _providers;

  @override
  void initState() {
    super.initState();
    _providers = widget.apiClient.listExternalAgents();
  }

  void _reload() {
    setState(() {
      _providers = widget.apiClient.listExternalAgents();
    });
  }

  Future<void> _edit({ExternalAgent? existing}) async {
    final saved = await showDialog<bool>(
      context: context,
      builder: (_) =>
          ExternalAgentEditor(apiClient: widget.apiClient, existing: existing),
    );
    if (saved == true) _reload();
  }

  Future<void> _delete(ExternalAgent provider) async {
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (dialogContext) => AlertDialog(
        title: Text('Remove "${provider.displayName}"?'),
        content: const Text(
          'Any conversation currently routed here goes back to Turing on this '
          'machine. Replies already being generated are unaffected — they were '
          'given this provider\'s details when you sent the message.',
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
      await widget.apiClient.deleteExternalAgent(agentId: provider.agentId);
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
        const ProvidersSectionHeader(
          icon: Icons.cloud_outlined,
          iconColor: AppColors.warning,
          title: 'Cloud Model Providers',
          badgeLabel: 'Messages leave your machine',
          badgeColor: AppColors.warning,
          subtitle:
              'External LLM APIs — Anthropic (Claude), OpenAI, Google Gemini, '
              'xAI, or another OpenAI-compatible gateway — that you can route '
              'individual conversations to from the chat bar.',
        ),
        const SizedBox(height: 14),
        FutureBuilder<List<ExternalAgent>>(
          future: _providers,
          builder: (context, snapshot) {
            if (snapshot.connectionState != ConnectionState.done) {
              return const WorkspaceLoading();
            }
            if (snapshot.hasError) {
              return WorkspaceNotice(
                icon: Icons.error_outline,
                title: 'Could not reach the backend',
                body: '${snapshot.error}',
                onRetry: _reload,
                tone: AppColors.danger,
              );
            }
            final external = snapshot.data ?? const <ExternalAgent>[];
            return Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Align(
                  alignment: Alignment.centerLeft,
                  child: FilledButton.icon(
                    key: const Key('providers-add-cloud-button'),
                    onPressed: () => _edit(),
                    icon: const Icon(Icons.add, size: 18),
                    label: const Text('Add cloud provider'),
                  ),
                ),
                const SizedBox(height: 16),
                if (external.isEmpty)
                  const WorkspaceNotice(
                    icon: Icons.cloud_off_outlined,
                    title: 'No conversation leaves this machine',
                    body:
                        'You have not added a cloud model provider. Add one '
                        'and you can send a chosen conversation to it — every '
                        'message in that conversation, and everything the '
                        'model reads with your tools, goes to that company. '
                        'Conversations you do not route stay here.',
                  )
                else ...[
                  const WorkspaceNotice(
                    icon: Icons.cloud_upload_outlined,
                    title: 'These receive whatever you send them',
                    body:
                        'A conversation routed to a cloud model provider sends '
                        'its whole transcript there, along with the results of '
                        'any tool it runs on your files. Nothing is routed '
                        'automatically — you pick a destination per '
                        'conversation, and the bar above the messages says '
                        'which one it is.',
                    tone: AppColors.warning,
                  ),
                  const SizedBox(height: 12),
                  for (final agent in external)
                    Padding(
                      padding: const EdgeInsets.only(bottom: 10),
                      child: _CloudProviderCard(
                        agent: agent,
                        palette: palette,
                        onEdit: () => _edit(existing: agent),
                        onDelete: () => _delete(agent),
                      ),
                    ),
                ],
              ],
            );
          },
        ),
      ],
    );
  }
}

class _CloudProviderCard extends StatelessWidget {
  const _CloudProviderCard({
    required this.agent,
    required this.palette,
    required this.onEdit,
    required this.onDelete,
  });

  final ExternalAgent agent;
  final AppPalette palette;
  final VoidCallback onEdit;
  final VoidCallback onDelete;

  @override
  Widget build(BuildContext context) {
    final details = <String>[
      if (agent.wireProtocol != ExternalAgentWireProtocol.auto)
        agent.wireProtocol.label,
      if (agent.contextWindowTokens > 0)
        '${formatProviderTokenCount(agent.contextWindowTokens)} ctx',
      if (agent.maxOutputTokens > 0)
        '${formatProviderTokenCount(agent.maxOutputTokens)} out',
    ];
    return Container(
      padding: const EdgeInsets.all(16),
      decoration: BoxDecoration(
        color: palette.surface,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: palette.border),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Icon(Icons.cloud_outlined, size: 18, color: palette.warning),
              const SizedBox(width: 10),
              Expanded(
                child: Text(
                  agent.displayName,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: TextStyle(
                    fontSize: 14.5,
                    fontWeight: FontWeight.w600,
                    color: palette.text,
                  ),
                ),
              ),
              IconButton(
                icon: const Icon(Icons.edit_outlined, size: 17),
                tooltip: 'Edit provider',
                color: palette.textMuted,
                visualDensity: VisualDensity.compact,
                onPressed: onEdit,
              ),
              IconButton(
                icon: const Icon(Icons.delete_outline, size: 17),
                tooltip: 'Remove provider',
                color: palette.textMuted,
                visualDensity: VisualDensity.compact,
                onPressed: onDelete,
              ),
            ],
          ),
          const SizedBox(height: 6),
          Text(
            '${agent.provider.label} · ${agent.model} · ${agent.endpointHost}',
            maxLines: 2,
            overflow: TextOverflow.ellipsis,
            style: TextStyle(
              fontSize: 12.5,
              height: 1.5,
              color: palette.textMuted,
            ),
          ),
          if (details.isNotEmpty) ...[
            const SizedBox(height: 2),
            Text(
              details.join(' · '),
              maxLines: 2,
              overflow: TextOverflow.ellipsis,
              style: TextStyle(
                fontSize: 12,
                height: 1.4,
                color: palette.textMuted,
              ),
            ),
          ],
          if (agent.capabilities != null) ...[
            const SizedBox(height: 6),
            Wrap(
              spacing: 6,
              runSpacing: 4,
              children: [
                ProviderStatusChip(
                  label: agent.capabilities!.supportedModalities.join(', '),
                  color: palette.cyan,
                  icon: Icons.layers_outlined,
                ),
                ProviderStatusChip(
                  label: agent.capabilities!.supportsTools
                      ? 'Tools supported'
                      : 'No tool calling',
                  color: agent.capabilities!.supportsTools
                      ? AppColors.success
                      : AppColors.warning,
                  icon: Icons.build_outlined,
                ),
                if (agent.capabilities!.supportsReasoning)
                  ProviderStatusChip(
                    label: 'Reasoning',
                    color: palette.violet,
                    icon: Icons.psychology_outlined,
                  ),
              ],
            ),
          ],
          const SizedBox(height: 8),
          if (agent.credentialAvailable)
            ProviderStatusChip(
              label: 'API key "${agent.credentialRef}" found',
              color: AppColors.success,
              icon: Icons.key_outlined,
            )
          else
            ProviderStatusChip(
              label:
                  'No API key named "${agent.credentialRef}" — add it and '
                  'restart the backend',
              color: AppColors.danger,
              icon: Icons.key_off_outlined,
            ),
        ],
      ),
    );
  }
}

/// The form for adding or changing a cloud model provider (backed by
/// `ExternalAgentService`).
///
/// Public so widget tests can pump it directly rather than driving taps to
/// reach it.
class ExternalAgentEditor extends StatefulWidget {
  const ExternalAgentEditor({
    super.key,
    required this.apiClient,
    this.existing,
  });

  final TuringApi apiClient;
  final ExternalAgent? existing;

  @override
  State<ExternalAgentEditor> createState() => _ExternalAgentEditorState();
}

class _ExternalAgentEditorState extends State<ExternalAgentEditor> {
  static const int _maxTokenBudget = 16777216;

  static String _initialTokenText(int tokens) => tokens > 0 ? '$tokens' : '';

  late final TextEditingController _name = TextEditingController(
    text: widget.existing?.displayName ?? '',
  );
  late final TextEditingController _baseUrl = TextEditingController(
    text:
        widget.existing?.baseUrl ??
        ExternalAgentProvider.anthropic.suggestedBaseUrl,
  );
  late final TextEditingController _model = TextEditingController(
    text: widget.existing?.model ?? '',
  );
  late final TextEditingController _credentialRef = TextEditingController(
    text: widget.existing?.credentialRef ?? '',
  );
  late final TextEditingController _contextWindow = TextEditingController(
    text: _initialTokenText(
      widget.existing != null
          ? widget.existing!.contextWindowTokens
          : ExternalAgentProvider.anthropic.suggestedContextWindowTokens,
    ),
  );
  late final TextEditingController _maxOutput = TextEditingController(
    text: _initialTokenText(
      widget.existing != null
          ? widget.existing!.maxOutputTokens
          : ExternalAgentProvider.anthropic.suggestedMaxOutputTokens,
    ),
  );
  late ExternalAgentProvider _provider =
      widget.existing?.provider ?? ExternalAgentProvider.anthropic;
  late ExternalAgentWireProtocol _wireProtocol =
      widget.existing?.wireProtocol ?? ExternalAgentWireProtocol.auto;
  late bool _supportsVision = widget.existing?.supportsVision ?? false;
  bool _saving = false;
  String? _error;

  /// The dropdown's options.
  ///
  /// A provider stored by a newer backend can carry a vendor this build does
  /// not know. Its row still has to be editable, and a dropdown whose value is
  /// absent from its items throws — so the unrecognised value is listed while
  /// it is the current one. Saving it is refused below: relabelling it as a
  /// vendor the user did not pick would change who receives the conversation.
  List<ExternalAgentProvider> get _providerChoices => [
    if (_provider == ExternalAgentProvider.unknown) _provider,
    ...ExternalAgentProvider.selectable,
  ];

  /// Same forward-compatibility rule for the wire protocol: an unrecognised
  /// value stays selectable in place so the dialog opens, and saving it is
  /// refused until a known protocol is chosen.
  List<ExternalAgentWireProtocol> get _wireProtocolChoices => [
    if (_wireProtocol == ExternalAgentWireProtocol.unknown) _wireProtocol,
    ...ExternalAgentWireProtocol.selectable,
  ];

  @override
  void dispose() {
    _name.dispose();
    _baseUrl.dispose();
    _model.dispose();
    _credentialRef.dispose();
    _contextWindow.dispose();
    _maxOutput.dispose();
    super.dispose();
  }

  void _selectProvider(ExternalAgentProvider provider) {
    final wasSuggestedUrl = ExternalAgentProvider.isSuggestedBaseUrl(
      _baseUrl.text,
    );
    final wasSuggestedContext = ExternalAgentProvider.isSuggestedContextWindow(
      _contextWindow.text,
    );
    final wasSuggestedOutput = ExternalAgentProvider.isSuggestedMaxOutput(
      _maxOutput.text,
    );
    setState(() {
      _provider = provider;
      if ((wasSuggestedUrl || _baseUrl.text.trim().isEmpty) &&
          provider.suggestedBaseUrl.isNotEmpty) {
        _baseUrl.text = provider.suggestedBaseUrl;
      }
      if (wasSuggestedContext || _contextWindow.text.trim().isEmpty) {
        _contextWindow.text = _initialTokenText(
          provider.suggestedContextWindowTokens,
        );
      }
      if (wasSuggestedOutput || _maxOutput.text.trim().isEmpty) {
        _maxOutput.text = _initialTokenText(provider.suggestedMaxOutputTokens);
      }
    });
  }

  (int?, String?) _parseTokenBudget(
    String raw, {
    required String fieldLabel,
    required int minPositive,
    int maxAllowed = _maxTokenBudget,
  }) {
    final trimmed = raw.trim();
    if (trimmed.isEmpty) return (0, null);
    if (!RegExp(r'^-?\d+$').hasMatch(trimmed)) {
      return (null, '$fieldLabel must be a whole number.');
    }
    if (trimmed.startsWith('-')) {
      return (
        null,
        minPositive == 1
            ? '$fieldLabel must be a positive whole number (or leave blank for '
                  'the default).'
            : '$fieldLabel must be at least $minPositive (or leave blank for '
                  'the default).',
      );
    }
    final parsed = int.tryParse(trimmed, radix: 10);
    if (parsed == null || parsed > maxAllowed) {
      return (null, '$fieldLabel must be at most $maxAllowed.');
    }
    if (parsed < minPositive) {
      return (
        null,
        minPositive == 1
            ? '$fieldLabel must be a positive whole number (or leave blank for '
                  'the default).'
            : '$fieldLabel must be at least $minPositive (or leave blank for '
                  'the default).',
      );
    }
    return (parsed, null);
  }

  Future<void> _save() async {
    if (_saving) return;
    final name = _name.text.trim();
    final baseUrl = _baseUrl.text.trim();
    final model = _model.text.trim();
    final credentialRef = _credentialRef.text.trim();
    if (name.isEmpty ||
        baseUrl.isEmpty ||
        model.isEmpty ||
        credentialRef.isEmpty) {
      setState(() => _error = 'Every field is required.');
      return;
    }
    if (_provider == ExternalAgentProvider.unknown) {
      setState(
        () => _error =
            'This provider was set up by a newer version and its vendor is not '
            'one this app recognises. Pick one before saving.',
      );
      return;
    }
    if (_wireProtocol == ExternalAgentWireProtocol.unknown) {
      setState(
        () => _error =
            'This provider was set up by a newer version and its wire protocol '
            'is not one this app recognises. Pick one before saving.',
      );
      return;
    }
    final (contextWindowTokens, contextError) = _parseTokenBudget(
      _contextWindow.text,
      fieldLabel: 'Context window tokens',
      minPositive: 2,
    );
    if (contextError != null || contextWindowTokens == null) {
      setState(() => _error = contextError);
      return;
    }
    final (maxOutputTokens, outputError) = _parseTokenBudget(
      _maxOutput.text,
      fieldLabel: 'Max output tokens',
      minPositive: 1,
      maxAllowed: _maxTokenBudget - 1,
    );
    if (outputError != null || maxOutputTokens == null) {
      setState(() => _error = outputError);
      return;
    }
    if (maxOutputTokens > 0 && contextWindowTokens == 0) {
      setState(
        () => _error =
            'Set Context window tokens when specifying Max output tokens.',
      );
      return;
    }
    if (contextWindowTokens > 0 &&
        maxOutputTokens > 0 &&
        maxOutputTokens >= contextWindowTokens) {
      setState(
        () => _error =
            'Max output tokens must be less than context window tokens.',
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
        await widget.apiClient.createExternalAgent(
          displayName: name,
          provider: _provider,
          baseUrl: baseUrl,
          model: model,
          credentialRef: credentialRef,
          wireProtocol: _wireProtocol,
          contextWindowTokens: contextWindowTokens,
          maxOutputTokens: maxOutputTokens,
          supportsVision: _supportsVision,
        );
      } else {
        await widget.apiClient.updateExternalAgent(
          agentId: existing.agentId,
          displayName: name,
          provider: _provider,
          baseUrl: baseUrl,
          model: model,
          credentialRef: credentialRef,
          wireProtocol: _wireProtocol,
          contextWindowTokens: contextWindowTokens,
          maxOutputTokens: maxOutputTokens,
          supportsVision: _supportsVision,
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
    // Bounded by the window as well as by taste: a fixed 460 overflows a phone
    // in portrait, which is exactly where the compact layout puts this dialog.
    // 160 is the dialog's own inset padding plus its content padding, doubled.
    final available = MediaQuery.of(context).size.width - 160;
    final width = available < 0 ? 0.0 : available;
    return AlertDialog(
      title: Text(
        widget.existing == null
            ? 'Add cloud model provider'
            : 'Edit cloud model provider',
      ),
      content: SizedBox(
        width: width < 460 ? width : 460,
        child: SingleChildScrollView(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              TextField(
                controller: _name,
                autofocus: true,
                decoration: const InputDecoration(
                  labelText: 'Name',
                  helperText: 'How you will recognise it in a list',
                ),
              ),
              const SizedBox(height: 16),
              DropdownButtonFormField<ExternalAgentProvider>(
                initialValue: _provider,
                // Without this the field sizes itself to its widest item and
                // does not ellipsize, so the longest provider label pushes the
                // dialog wider than a phone.
                isExpanded: true,
                decoration: const InputDecoration(labelText: 'Provider'),
                items: [
                  for (final provider in _providerChoices)
                    DropdownMenuItem(
                      value: provider,
                      child: Text(
                        provider.label,
                        overflow: TextOverflow.ellipsis,
                      ),
                    ),
                ],
                onChanged: (value) {
                  if (value != null) _selectProvider(value);
                },
              ),
              const SizedBox(height: 16),
              DropdownButtonFormField<ExternalAgentWireProtocol>(
                initialValue: _wireProtocol,
                isExpanded: true,
                decoration: const InputDecoration(
                  labelText: 'Wire protocol',
                  helperText:
                      'Auto uses the vendor\'s native API when available; pick '
                      'an explicit protocol for proxies or custom gateways.',
                ),
                items: [
                  for (final protocol in _wireProtocolChoices)
                    DropdownMenuItem(
                      value: protocol,
                      child: Text(
                        protocol.label,
                        overflow: TextOverflow.ellipsis,
                      ),
                    ),
                ],
                onChanged: (value) {
                  if (value != null) setState(() => _wireProtocol = value);
                },
              ),
              const SizedBox(height: 16),
              TextField(
                controller: _baseUrl,
                decoration: const InputDecoration(
                  labelText: 'Endpoint',
                  helperText:
                      'Base URL for the provider\'s API. Prefilled as a '
                      'starting point — check it against the vendor. A '
                      'gateway on this machine is reached at '
                      'host.docker.internal, not localhost, because the '
                      'backend runs in a container.',
                ),
              ),
              const SizedBox(height: 16),
              TextField(
                controller: _model,
                decoration: const InputDecoration(
                  labelText: 'Model',
                  helperText: 'Exactly as the vendor names it',
                ),
              ),
              const SizedBox(height: 16),
              TextField(
                controller: _credentialRef,
                decoration: const InputDecoration(
                  labelText: 'API key name',
                  helperText:
                      'A name, not the key. Put the key itself in '
                      'TURING_AGENT_API_KEYS in turing-backend/.env, then '
                      'restart the backend.',
                ),
              ),
              const SizedBox(height: 16),
              TextField(
                controller: _contextWindow,
                keyboardType: TextInputType.number,
                decoration: const InputDecoration(
                  labelText: 'Context window tokens',
                  helperText:
                      'Optional. Leave blank to inherit the backend default.',
                ),
              ),
              const SizedBox(height: 16),
              TextField(
                controller: _maxOutput,
                keyboardType: TextInputType.number,
                decoration: const InputDecoration(
                  labelText: 'Max output tokens',
                  helperText:
                      'Optional. Leave blank to inherit the backend default.',
                ),
              ),
              const SizedBox(height: 12),
              SwitchListTile(
                key: const Key('agent-supports-vision-toggle'),
                contentPadding: EdgeInsets.zero,
                title: const Text('Supports vision (image attachments)'),
                subtitle: const Text(
                  'Enable only if this model accepts image inputs. Images '
                  'still require explicit remote egress consent on every run.',
                ),
                value: _supportsVision,
                onChanged: _saving
                    ? null
                    : (value) => setState(() => _supportsVision = value),
              ),
              if (_error != null) ...[
                const SizedBox(height: 14),
                Text(
                  _error!,
                  style: TextStyle(fontSize: 13, color: palette.danger),
                ),
              ],
              const SizedBox(height: 14),
              Text(
                'The key never passes through this app and is never stored in '
                'the database — only its name is. A conversation you send here '
                'leaves your machine in full.',
                style: TextStyle(fontSize: 12.5, color: palette.textMuted),
              ),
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
          onPressed: _saving ? null : _save,
          child: Text(_saving ? 'Saving...' : 'Save'),
        ),
      ],
    );
  }
}
