import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../models/skill.dart';
import '../../networking/api_client.dart';
import 'workspace_pages.dart';

/// A read-only browser for the SKILL.md files mounted into the backend.
/// TuringAgent owns only enablement and per-capability consent.
class SkillsPage extends StatefulWidget {
  const SkillsPage({super.key, required this.apiClient});

  final TuringApi apiClient;

  @override
  State<SkillsPage> createState() => _SkillsPageState();
}

class _SkillsPageState extends State<SkillsPage> {
  late Future<List<Skill>> _skills;
  final Set<String> _busy = {};

  @override
  void initState() {
    super.initState();
    _skills = widget.apiClient.listSkills();
  }

  void _reload() {
    setState(() {
      _skills = widget.apiClient.listSkills();
    });
  }

  Future<void> _setEnabled(Skill skill, bool enabled) async {
    await _mutate(
      skill,
      () => widget.apiClient.setSkillEnabled(
        skillId: skill.skillId,
        enabled: enabled,
      ),
      'change enablement',
    );
  }

  Future<void> _setCapability(
    Skill skill,
    String capability,
    bool granted,
  ) async {
    await _mutate(
      skill,
      () => widget.apiClient.setSkillCapabilityGrant(
        skillId: skill.skillId,
        capability: capability,
        granted: granted,
      ),
      'change capability consent',
    );
  }

  Future<void> _mutate(
    Skill skill,
    Future<Skill> Function() request,
    String operation,
  ) async {
    if (_busy.contains(skill.skillId)) return;
    setState(() => _busy.add(skill.skillId));
    try {
      final updated = await request();
      final current = await _skills;
      final next = [...current];
      final index = next.indexWhere((item) => item.skillId == skill.skillId);
      if (index >= 0) next[index] = updated;
      if (!mounted) return;
      setState(() => _skills = Future.value(List.unmodifiable(next)));
    } catch (error) {
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(
          content: Text('Could not $operation for ${skill.skillId}: $error'),
        ),
      );
    } finally {
      if (mounted) setState(() => _busy.remove(skill.skillId));
    }
  }

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    return WorkspacePage(
      title: 'Skills',
      subtitle:
          'Skills are files in turing-backend/skills. Enabled skill metadata '
          'is available on every request; the agent reads a body only when it '
          'selects that skill or you name its path explicitly. Editing a skill '
          'can require fresh capability consent so a remove-and-restore cannot '
          'silently reuse an old grant.',
      child: FutureBuilder<List<Skill>>(
        future: _skills,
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
          final skills = snapshot.data ?? const <Skill>[];
          if (skills.isEmpty) {
            return WorkspaceNotice(
              icon: Icons.description_outlined,
              title: 'No skill files found',
              body:
                  'Create turing-backend/skills/<category>/<skill>/SKILL.md, '
                  'then refresh this page. New folders start disabled.',
              onRetry: _reload,
            );
          }
          return Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              for (final skill in skills)
                Padding(
                  padding: const EdgeInsets.only(bottom: 12),
                  child: _SkillCard(
                    skill: skill,
                    palette: palette,
                    busy: _busy.contains(skill.skillId),
                    onEnabled: (value) => _setEnabled(skill, value),
                    onCapability: (capability, granted) =>
                        _setCapability(skill, capability, granted),
                  ),
                ),
            ],
          );
        },
      ),
    );
  }
}

class _SkillCard extends StatelessWidget {
  const _SkillCard({
    required this.skill,
    required this.palette,
    required this.busy,
    required this.onEnabled,
    required this.onCapability,
  });

  final Skill skill;
  final AppPalette palette;
  final bool busy;
  final ValueChanged<bool> onEnabled;
  final void Function(String capability, bool granted) onCapability;

  @override
  Widget build(BuildContext context) {
    final displayPath = skill.folderPath.startsWith('/skills')
        ? 'turing-backend/skills${skill.folderPath.substring('/skills'.length)}'
        : skill.folderPath;
    final metadata = <String>[
      if (skill.version.isNotEmpty) 'Version ${skill.version}',
      if (skill.author.isNotEmpty) 'Author ${skill.author}',
      if (skill.license.isNotEmpty) 'License ${skill.license}',
    ];
    final metadataEntries = skill.metadata.entries.toList()
      ..sort((left, right) => left.key.compareTo(right.key));
    return Material(
      color: palette.surface,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(12),
        side: BorderSide(color: palette.border),
      ),
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        skill.name.isEmpty ? skill.skillId : skill.name,
                        style: TextStyle(
                          fontSize: 15,
                          fontWeight: FontWeight.w700,
                          color: palette.text,
                        ),
                      ),
                      const SizedBox(height: 3),
                      SelectableText(
                        skill.skillId,
                        style: TextStyle(
                          fontSize: 12.5,
                          color: palette.textMuted,
                        ),
                      ),
                    ],
                  ),
                ),
                const SizedBox(width: 12),
                Switch(
                  value: skill.enabled,
                  onChanged: busy ? null : onEnabled,
                ),
              ],
            ),
            const SizedBox(height: 8),
            SelectableText(
              displayPath,
              style: TextStyle(fontSize: 12, color: palette.textMuted),
            ),
            if (metadata.isNotEmpty) ...[
              const SizedBox(height: 6),
              Text(
                metadata.join(' · '),
                style: TextStyle(fontSize: 12.5, color: palette.textMuted),
              ),
            ],
            if (skill.parseError.isNotEmpty) ...[
              const SizedBox(height: 12),
              _ParseErrorBanner(
                palette: palette,
                text: 'SKILL.md could not be parsed: ${skill.parseError}',
              ),
            ] else ...[
              if (skill.compatibility.isNotEmpty) ...[
                const SizedBox(height: 10),
                _CompatibilityBox(
                  palette: palette,
                  compatibility: skill.compatibility,
                ),
              ],
              if (metadataEntries.isNotEmpty) ...[
                const SizedBox(height: 10),
                Wrap(
                  spacing: 6,
                  runSpacing: 6,
                  children: [
                    for (final entry in metadataEntries)
                      _MetadataPill(
                        palette: palette,
                        label: '${entry.key}: ${entry.value}',
                      ),
                  ],
                ),
              ],
              if (skill.description.isNotEmpty) ...[
                const SizedBox(height: 12),
                Text(
                  skill.description,
                  style: TextStyle(fontSize: 13.5, color: palette.textMuted),
                ),
              ],
              if (skill.body.isNotEmpty) ...[
                const SizedBox(height: 12),
                SelectableText(
                  skill.body,
                  style: TextStyle(
                    fontSize: 13.5,
                    height: 1.5,
                    color: palette.text,
                  ),
                ),
              ],
              if (skill.allowedTools.isNotEmpty) ...[
                const SizedBox(height: 12),
                _AllowedToolsNotice(
                  palette: palette,
                  allowedTools: skill.allowedTools,
                ),
              ],
              if (skill.unsupportedContent.isNotEmpty) ...[
                const SizedBox(height: 12),
                _UnsupportedContentNotice(
                  palette: palette,
                  entries: skill.unsupportedContent,
                ),
              ],
              const SizedBox(height: 12),
              _StatusBox(
                icon: _statusIcon(skill),
                text: _statusText(skill),
                color: _statusColor(skill),
              ),
              if (skill.requires.isNotEmpty) ...[
                const SizedBox(height: 10),
                Text(
                  'Capability consent',
                  style: TextStyle(
                    fontSize: 12.5,
                    fontWeight: FontWeight.w600,
                    color: palette.text,
                  ),
                ),
                for (final capability in skill.requires)
                  CheckboxListTile(
                    dense: true,
                    contentPadding: EdgeInsets.zero,
                    controlAffinity: ListTileControlAffinity.leading,
                    title: Text(capability),
                    value: skill.grantedCapabilities.contains(capability),
                    onChanged: busy
                        ? null
                        : (value) => onCapability(capability, value ?? false),
                  ),
              ],
            ],
          ],
        ),
      ),
    );
  }

  static String _statusText(Skill skill) {
    if (!skill.enabled) return 'Disabled';
    if (skill.missingCapabilities.isNotEmpty) {
      return 'Withheld until every capability is granted: '
          '${skill.missingCapabilities.join(', ')}';
    }
    return 'Ready to load';
  }

  static IconData _statusIcon(Skill skill) {
    if (!skill.enabled) return Icons.pause_circle_outline;
    if (skill.missingCapabilities.isNotEmpty) return Icons.lock_outline;
    return Icons.check_circle_outline;
  }

  static Color _statusColor(Skill skill) {
    if (!skill.enabled || skill.missingCapabilities.isNotEmpty) {
      return AppColors.warning;
    }
    return AppColors.success;
  }
}

class _ParseErrorBanner extends StatelessWidget {
  const _ParseErrorBanner({required this.palette, required this.text});

  final AppPalette palette;
  final String text;

  @override
  Widget build(BuildContext context) {
    return Container(
      width: double.infinity,
      padding: const EdgeInsets.all(12),
      decoration: BoxDecoration(
        color: palette.errorContainer,
        borderRadius: BorderRadius.circular(10),
        border: Border.all(color: palette.danger.withValues(alpha: 0.5)),
      ),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Icon(Icons.warning_amber_rounded, size: 16, color: palette.danger),
          const SizedBox(width: 8),
          Expanded(
            child: SelectableText(
              text,
              style: TextStyle(
                fontSize: 12.5,
                height: 1.4,
                color: palette.onErrorContainer,
              ),
            ),
          ),
        ],
      ),
    );
  }
}

class _CompatibilityBox extends StatelessWidget {
  const _CompatibilityBox({required this.palette, required this.compatibility});

  final AppPalette palette;
  final String compatibility;

  @override
  Widget build(BuildContext context) {
    return Container(
      width: double.infinity,
      padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 8),
      decoration: BoxDecoration(
        color: palette.raised,
        borderRadius: BorderRadius.circular(8),
        border: Border.all(color: palette.violet.withValues(alpha: 0.35)),
      ),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Icon(Icons.tune_rounded, size: 15, color: palette.violet),
          const SizedBox(width: 7),
          Expanded(
            child: Text(
              'Compatibility: $compatibility',
              style: TextStyle(
                fontSize: 12.5,
                height: 1.35,
                color: palette.textMuted,
              ),
            ),
          ),
        ],
      ),
    );
  }
}

class _MetadataPill extends StatelessWidget {
  const _MetadataPill({required this.palette, required this.label});

  final AppPalette palette;
  final String label;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 9, vertical: 4),
      decoration: BoxDecoration(
        color: palette.raised,
        borderRadius: BorderRadius.circular(9999),
        border: Border.all(color: palette.border),
      ),
      child: Text(
        label,
        style: TextStyle(
          fontSize: 11.5,
          fontWeight: FontWeight.w600,
          color: palette.textMuted,
        ),
      ),
    );
  }
}

class _AllowedToolsNotice extends StatelessWidget {
  const _AllowedToolsNotice({
    required this.palette,
    required this.allowedTools,
  });

  final AppPalette palette;
  final List<String> allowedTools;

  @override
  Widget build(BuildContext context) {
    return Container(
      width: double.infinity,
      padding: const EdgeInsets.all(12),
      decoration: BoxDecoration(
        color: palette.raised,
        borderRadius: BorderRadius.circular(10),
        border: Border.all(color: palette.warning.withValues(alpha: 0.45)),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Icon(Icons.shield_outlined, size: 16, color: palette.warning),
              const SizedBox(width: 7),
              Expanded(
                child: Text(
                  'Requested tools (untrusted — not honored)',
                  style: TextStyle(
                    fontSize: 12.5,
                    fontWeight: FontWeight.w600,
                    color: palette.warning,
                  ),
                ),
              ),
            ],
          ),
          const SizedBox(height: 4),
          Text(
            'Listed by SKILL.md allowed-tools for inspection only. Turing '
            'never uses allowed-tools to enable tools, grant capabilities, or '
            'authorize calls.',
            style: TextStyle(
              fontSize: 12,
              height: 1.4,
              color: palette.textMuted,
            ),
          ),
          const SizedBox(height: 8),
          Wrap(
            spacing: 6,
            runSpacing: 6,
            children: [
              for (final tool in allowedTools)
                Container(
                  padding: const EdgeInsets.symmetric(
                    horizontal: 8,
                    vertical: 4,
                  ),
                  decoration: BoxDecoration(
                    color: palette.surface,
                    borderRadius: BorderRadius.circular(9999),
                    border: Border.all(color: palette.border),
                  ),
                  child: Text(
                    tool,
                    style: TextStyle(
                      fontFamily: 'Menlo',
                      fontSize: 12,
                      color: palette.text,
                    ),
                  ),
                ),
            ],
          ),
        ],
      ),
    );
  }
}

class _UnsupportedContentNotice extends StatelessWidget {
  const _UnsupportedContentNotice({
    required this.palette,
    required this.entries,
  });

  final AppPalette palette;
  final List<SkillUnsupportedContent> entries;

  @override
  Widget build(BuildContext context) {
    return Container(
      width: double.infinity,
      padding: const EdgeInsets.all(12),
      decoration: BoxDecoration(
        color: palette.raised,
        borderRadius: BorderRadius.circular(10),
        border: Border.all(color: palette.warning.withValues(alpha: 0.55)),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Icon(
                Icons.warning_amber_rounded,
                size: 16,
                color: palette.warning,
              ),
              const SizedBox(width: 7),
              Expanded(
                child: Text(
                  'Unsupported executable content (inert)',
                  style: TextStyle(
                    fontSize: 12.5,
                    fontWeight: FontWeight.w600,
                    color: palette.warning,
                  ),
                ),
              ),
            ],
          ),
          const SizedBox(height: 4),
          Text(
            'Turing never executes skill bundle files. Scripts and '
            'non-reference files are also excluded from prompts.',
            style: TextStyle(
              fontSize: 12,
              height: 1.4,
              color: palette.textMuted,
            ),
          ),
          const SizedBox(height: 8),
          for (var index = 0; index < entries.length; index++) ...[
            if (index > 0) const SizedBox(height: 6),
            SelectableText.rich(
              TextSpan(
                children: [
                  TextSpan(
                    text: entries[index].path,
                    style: TextStyle(
                      fontFamily: 'Menlo',
                      fontSize: 12,
                      fontWeight: FontWeight.w600,
                      color: palette.text,
                    ),
                  ),
                  TextSpan(
                    text: ' — ${entries[index].reason}',
                    style: TextStyle(
                      fontSize: 12,
                      height: 1.35,
                      color: palette.textMuted,
                    ),
                  ),
                ],
              ),
            ),
          ],
        ],
      ),
    );
  }
}

class _StatusBox extends StatelessWidget {
  const _StatusBox({
    required this.icon,
    required this.text,
    required this.color,
  });

  final IconData icon;
  final String text;
  final Color color;

  @override
  Widget build(BuildContext context) {
    final resolved = AppColors.of(context).resolveSemantic(color);
    return Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Icon(icon, size: 16, color: resolved),
        const SizedBox(width: 7),
        Expanded(
          child: Text(
            text,
            style: TextStyle(fontSize: 12.5, height: 1.35, color: resolved),
          ),
        ),
      ],
    );
  }
}
