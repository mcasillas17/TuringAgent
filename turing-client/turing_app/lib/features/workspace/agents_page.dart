import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../models/agent_descriptor.dart';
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
