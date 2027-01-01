import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../models/model_provider.dart';
import '../../networking/api_client.dart';
import 'agent_harnesses_section.dart';
import 'cloud_model_providers_section.dart';
import 'provider_section_header.dart';
import 'workspace_pages.dart';

export 'agent_harnesses_section.dart'
    show AgentHarnessEditor, CloudAgentHarnessesSection;
export 'cloud_model_providers_section.dart'
    show CloudModelProvidersSection, ExternalAgentEditor;
export 'provider_section_header.dart'
    show ProviderStatusChip, ProvidersSectionHeader, formatProviderTokenCount;

/// Dedicated workspace surface for the model and agent providers powering
/// Turing itself.
///
/// Splits providers strictly into:
/// 1. [LocalModelProvidersSection] — local engines running on this machine
///    (DS4, Ollama, local OpenAI-compatible) with zero remote egress.
/// 2. [CloudModelProvidersSection] — non-local cloud LLM APIs (Anthropic,
///    OpenAI, Google Gemini, xAI, Other OpenAI-compatible) where routed
///    conversations leave this machine.
/// 3. [CloudAgentHarnessesSection] — external cloud agent harnesses (Claude,
///    Codex, Copilot, Antigravity, Custom ACP) backed by host-vetted profiles.
///
/// Integrations with other standalone agents (A2A peers, OpenAI Dots, Claude
/// Duet, Grok Bots, Gemini Spark) live separately under `Agents` and `MCPs`.
class ProvidersPage extends StatelessWidget {
  const ProvidersPage({
    super.key,
    required this.apiClient,
    this.additionalSections = const [],
  });

  final TuringApi apiClient;

  /// Optional extra provider sections rendered below
  /// [CloudAgentHarnessesSection].
  final List<Widget> additionalSections;

  @override
  Widget build(BuildContext context) {
    return WorkspacePage(
      title: 'Providers',
      subtitle:
          'What powers Turing itself: local engines on this machine, cloud '
          'model APIs, and cloud agent harnesses (Claude, Codex, Copilot, '
          'Antigravity). Integrations with other standalone agents live under '
          'Agents.',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          LocalModelProvidersSection(
            key: const Key('providers-local-section'),
            apiClient: apiClient,
          ),
          const SizedBox(height: 28),
          CloudModelProvidersSection(
            key: const Key('providers-cloud-section'),
            apiClient: apiClient,
          ),
          const SizedBox(height: 28),
          CloudAgentHarnessesSection(
            key: const Key('providers-harnesses-section'),
            apiClient: apiClient,
          ),
          for (final section in additionalSections) ...[
            const SizedBox(height: 28),
            section,
          ],
        ],
      ),
    );
  }
}

/// Section 1 of [ProvidersPage]: Local inference engines running on this
/// machine (DS4, Ollama, and any configured local OpenAI-compatible engine).
class LocalModelProvidersSection extends StatefulWidget {
  const LocalModelProvidersSection({super.key, required this.apiClient});

  final TuringApi apiClient;

  @override
  State<LocalModelProvidersSection> createState() =>
      _LocalModelProvidersSectionState();
}

class _LocalModelProvidersSectionState
    extends State<LocalModelProvidersSection> {
  late Future<LocalEnginesConfig> _config;

  @override
  void initState() {
    super.initState();
    _config = widget.apiClient.getLocalEnginesConfig();
  }

  void _reload() {
    setState(() {
      _config = widget.apiClient.getLocalEnginesConfig();
    });
  }

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        ProvidersSectionHeader(
          icon: Icons.computer_outlined,
          iconColor: AppColors.success,
          title: 'Local Model Providers',
          badgeLabel: 'Stays on your machine',
          badgeColor: AppColors.success,
          subtitle:
              'Run models directly on this machine via DS4, Ollama, or a '
              'local OpenAI-compatible server. Conversations routed here never '
              'leave your computer unless you explicitly allow a remote tool.',
          trailing: IconButton(
            tooltip: 'Refresh local engines',
            icon: const Icon(Icons.refresh, size: 18),
            color: palette.textMuted,
            visualDensity: VisualDensity.compact,
            onPressed: _reload,
          ),
        ),
        const SizedBox(height: 14),
        FutureBuilder<LocalEnginesConfig>(
          future: _config,
          builder: (context, snapshot) {
            if (snapshot.connectionState != ConnectionState.done) {
              return const WorkspaceLoading();
            }
            if (snapshot.hasError) {
              return WorkspaceNotice(
                icon: Icons.error_outline,
                title: 'Could not load local engines',
                body: '${snapshot.error}',
                onRetry: _reload,
                tone: AppColors.danger,
              );
            }
            final config = snapshot.data ?? const LocalEnginesConfig();
            final engines = LocalEnginesConfig.withFirstClassEngines(
              config.engines,
            );
            return Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                for (final engine in engines)
                  Padding(
                    padding: const EdgeInsets.only(bottom: 10),
                    child: _LocalEngineCard(
                      engine: engine,
                      isDefault: config.isDefaultEngine(engine),
                      palette: palette,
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

class _LocalEngineCard extends StatelessWidget {
  const _LocalEngineCard({
    required this.engine,
    required this.isDefault,
    required this.palette,
  });

  final LocalEngineDescriptor engine;
  final bool isDefault;
  final AppPalette palette;

  @override
  Widget build(BuildContext context) {
    final details = <String>[
      if (engine.model.isNotEmpty) engine.model,
      if (engine.maxContextTokens > 0)
        '${formatProviderTokenCount(engine.maxContextTokens)} ctx',
      if (engine.capabilities != null &&
          engine.capabilities!.maxOutputTokens > 0)
        '${formatProviderTokenCount(engine.capabilities!.maxOutputTokens)} out',
    ];
    return Container(
      key: Key('provider-local-card-${engine.engineId}'),
      padding: const EdgeInsets.all(16),
      decoration: BoxDecoration(
        color: palette.surface,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(
          color: engine.available && isDefault
              ? palette.success.withValues(alpha: 0.55)
              : palette.border,
        ),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Wrap(
            spacing: 8,
            runSpacing: 6,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  Icon(
                    engine.available
                        ? Icons.memory_outlined
                        : Icons.computer_outlined,
                    size: 18,
                    color: engine.available
                        ? palette.success
                        : palette.textMuted,
                  ),
                  const SizedBox(width: 8),
                  Flexible(
                    child: Text(
                      engine.effectiveLabel,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: TextStyle(
                        fontSize: 14.5,
                        fontWeight: FontWeight.w600,
                        color: palette.text,
                      ),
                    ),
                  ),
                ],
              ),
              if (engine.available)
                const ProviderStatusChip(
                  label: 'Available',
                  color: AppColors.success,
                  icon: Icons.check_circle_outline,
                )
              else
                ProviderStatusChip(
                  label: 'Not available',
                  color: palette.textMuted,
                  icon: Icons.radio_button_unchecked,
                ),
              if (isDefault && engine.available)
                ProviderStatusChip(
                  label: 'Default',
                  color: palette.cyan,
                  icon: Icons.star_outline,
                ),
            ],
          ),
          const SizedBox(height: 6),
          if (engine.available) ...[
            if (details.isNotEmpty)
              Text(
                details.join(' · '),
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
                if (engine.supportsVision)
                  ProviderStatusChip(
                    label: 'Vision',
                    color: palette.cyan,
                    icon: Icons.image_outlined,
                  ),
                if (engine.capabilities != null) ...[
                  ProviderStatusChip(
                    label: engine.capabilities!.supportedModalities.join(', '),
                    color: palette.cyan,
                    icon: Icons.layers_outlined,
                  ),
                  ProviderStatusChip(
                    label: engine.capabilities!.supportsTools
                        ? 'Tools supported'
                        : 'No tool calling',
                    color: engine.capabilities!.supportsTools
                        ? AppColors.success
                        : AppColors.warning,
                    icon: Icons.build_outlined,
                  ),
                  if (engine.capabilities!.supportsReasoning)
                    ProviderStatusChip(
                      label: 'Reasoning',
                      color: palette.violet,
                      icon: Icons.psychology_outlined,
                    ),
                ],
              ],
            ),
          ] else
            Text(
              engine.setupHint,
              style: TextStyle(
                fontSize: 12.5,
                height: 1.45,
                color: palette.textMuted,
              ),
            ),
        ],
      ),
    );
  }
}
