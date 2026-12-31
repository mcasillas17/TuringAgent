import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../models/mcp_server.dart';
import '../../models/skill.dart';
import '../../networking/api_client.dart';

/// CON-REG-001 read-only curated Agent Skill catalog browser for [SkillsPage].
/// Staging routes strictly into SKL-002 quarantine review (disabled, zero grants).
class CuratedSkillCatalogSection extends StatefulWidget {
  const CuratedSkillCatalogSection({
    super.key,
    required this.apiClient,
    required this.skillsRootWritable,
    required this.onStaged,
  });

  final TuringApi apiClient;
  final bool skillsRootWritable;
  final ValueChanged<StagedSkillImport> onStaged;

  @override
  State<CuratedSkillCatalogSection> createState() =>
      _CuratedSkillCatalogSectionState();
}

class _CuratedSkillCatalogSectionState
    extends State<CuratedSkillCatalogSection> {
  final _searchCtrl = TextEditingController();
  CuratedSkillCatalogSnapshot? _catalog;
  bool _unsupported = false;
  bool _loading = true;
  final Set<String> _staging = {};

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void dispose() {
    _searchCtrl.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    setState(() => _loading = true);
    try {
      final snap = await widget.apiClient.listCuratedSkillCatalog(
        query: _searchCtrl.text.trim(),
      );
      if (!mounted) return;
      setState(() {
        _catalog = snap;
        _loading = false;
      });
    } on TuringApiException catch (err) {
      if (!mounted) return;
      if (err.code == 'skills_catalog_unsupported' ||
          err.code == 'unimplemented') {
        setState(() {
          _unsupported = true;
          _loading = false;
        });
        return;
      }
      setState(() => _loading = false);
    } catch (_) {
      if (mounted) setState(() => _loading = false);
    }
  }

  Future<void> _stage(CuratedSkillCatalogEntry entry) async {
    if (_staging.contains(entry.entryId)) return;
    setState(() => _staging.add(entry.entryId));
    try {
      final staged = await widget.apiClient.stageCuratedSkill(
        entryId: entry.entryId,
        expectedBundleSha256: entry.bundleSha256,
      );
      if (!mounted) return;
      widget.onStaged(staged);
    } catch (error) {
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text('Could not stage ${entry.skillId}: $error')),
      );
    } finally {
      if (mounted) setState(() => _staging.remove(entry.entryId));
    }
  }

  @override
  Widget build(BuildContext context) {
    if (_unsupported) return const SizedBox.shrink();
    final catalog = _catalog;
    if (!_loading && catalog == null) return const SizedBox.shrink();
    final palette = AppColors.of(context);
    return Container(
      key: const Key('curated-skill-catalog-section'),
      padding: const EdgeInsets.all(14),
      decoration: BoxDecoration(
        color: palette.surface,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: palette.border),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Row(
            children: [
              Icon(Icons.explore_outlined, size: 16, color: palette.cyan),
              const SizedBox(width: 8),
              Expanded(
                child: Text(
                  'Curated Skill Registry',
                  style: TextStyle(
                    fontSize: 14,
                    fontWeight: FontWeight.w600,
                    color: palette.text,
                  ),
                ),
              ),
              if (catalog != null && catalog.catalogVersion.isNotEmpty)
                Text(
                  'v${catalog.catalogVersion} · offline verified',
                  style: TextStyle(fontSize: 11.5, color: palette.textMuted),
                ),
            ],
          ),
          const SizedBox(height: 6),
          Text(
            'Registry listing is not trust. Discovery never installs or '
            'enables skills automatically; staging routes through SKL-002 '
            'quarantine review with zero granted capabilities.',
            style: TextStyle(fontSize: 12, height: 1.4, color: palette.textMuted),
          ),
          if (catalog != null && catalog.warnings.isNotEmpty) ...[
            const SizedBox(height: 8),
            _CatalogWarningsBanner(
              palette: palette,
              warnings: catalog.warnings,
            ),
          ],
          const SizedBox(height: 10),
          TextField(
            key: const Key('curated-skill-search-field'),
            controller: _searchCtrl,
            decoration: InputDecoration(
              hintText: 'Filter curated skills…',
              isDense: true,
              prefixIcon: const Icon(Icons.search, size: 16),
              suffixIcon: IconButton(
                tooltip: 'Search curated skills',
                icon: const Icon(Icons.refresh, size: 16),
                onPressed: _load,
              ),
            ),
            onSubmitted: (_) => _load(),
          ),
          const SizedBox(height: 10),
          if (_loading)
            const Padding(
              padding: EdgeInsets.symmetric(vertical: 12),
              child: Center(child: CircularProgressIndicator(strokeWidth: 2)),
            )
          else if (catalog == null || catalog.entries.isEmpty)
            Text(
              'No curated skills match this filter.',
              style: TextStyle(fontSize: 12.5, color: palette.textMuted),
            )
          else
            for (final entry in catalog.entries)
              Padding(
                padding: const EdgeInsets.only(bottom: 8),
                child: Container(
                  padding: const EdgeInsets.all(12),
                  decoration: BoxDecoration(
                    color: palette.raised,
                    borderRadius: BorderRadius.circular(10),
                    border: Border.all(color: palette.border),
                  ),
                  child: Row(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Expanded(
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            Text(
                              '${entry.name} (${entry.skillId})',
                              style: TextStyle(
                                fontSize: 13,
                                fontWeight: FontWeight.w600,
                                color: palette.text,
                              ),
                            ),
                            const SizedBox(height: 3),
                            Text(
                              entry.description,
                              style: TextStyle(
                                fontSize: 12,
                                height: 1.4,
                                color: palette.textMuted,
                              ),
                            ),
                            const SizedBox(height: 5),
                            Text(
                              '${_originLabel(entry.sourceOrigin)} · ${entry.namespace} · v${entry.version} · ${entry.license}'
                              ' · SHA ${entry.bundleSha256.substring(0, entry.bundleSha256.length >= 10 ? 10 : entry.bundleSha256.length)}'
                              '${entry.requires.isNotEmpty ? " · requires: ${entry.requires.join(', ')}" : ""}',
                              style: TextStyle(
                                fontSize: 11,
                                color: palette.textMuted,
                              ),
                            ),
                            if (entry.trustNote.isNotEmpty) ...[
                              const SizedBox(height: 3),
                              Text(
                                entry.trustNote,
                                style: TextStyle(
                                  fontSize: 11,
                                  color: palette.textMuted,
                                ),
                              ),
                            ],
                          ],
                        ),
                      ),
                      const SizedBox(width: 10),
                      FilledButton.tonal(
                        key: ValueKey('curated-skill-stage-${entry.entryId}'),
                        onPressed: !widget.skillsRootWritable ||
                                _staging.contains(entry.entryId)
                            ? null
                            : () => _stage(entry),
                        child: Text(
                          _staging.contains(entry.entryId)
                              ? 'Staging…'
                              : entry.alreadyInstalled
                              ? 'Stage update'
                              : 'Stage in quarantine',
                        ),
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

/// CON-REG-001 read-only curated MCP server catalog browser for [McpsPage].
/// Importing registers the server disabled with zero credentials and
/// approval-required tool policies.
class CuratedMcpCatalogSection extends StatefulWidget {
  const CuratedMcpCatalogSection({
    super.key,
    required this.apiClient,
    required this.onImported,
  });

  final TuringApi apiClient;
  final VoidCallback onImported;

  @override
  State<CuratedMcpCatalogSection> createState() =>
      _CuratedMcpCatalogSectionState();
}

class _CuratedMcpCatalogSectionState extends State<CuratedMcpCatalogSection> {
  final _searchCtrl = TextEditingController();
  CuratedMcpCatalogSnapshot? _catalog;
  bool _unsupported = false;
  bool _loading = true;
  final Set<String> _importing = {};

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void dispose() {
    _searchCtrl.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    setState(() => _loading = true);
    try {
      final snap = await widget.apiClient.listCuratedMcpCatalog(
        query: _searchCtrl.text.trim(),
      );
      if (!mounted) return;
      setState(() {
        _catalog = snap;
        _loading = false;
      });
    } on TuringApiException catch (err) {
      if (!mounted) return;
      if (err.code == 'mcp_catalog_unsupported' ||
          err.code == 'unimplemented') {
        setState(() {
          _unsupported = true;
          _loading = false;
        });
        return;
      }
      setState(() => _loading = false);
    } catch (_) {
      if (mounted) setState(() => _loading = false);
    }
  }

  Future<void> _import(CuratedMcpCatalogEntry entry) async {
    if (_importing.contains(entry.entryId)) return;
    setState(() => _importing.add(entry.entryId));
    try {
      await widget.apiClient.importCuratedMcpServer(
        entryId: entry.entryId,
        expectedSha256: entry.sha256,
      );
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(
          content: Text(
            'Registered ${entry.name} (disabled, approval-required policies).',
          ),
        ),
      );
      widget.onImported();
      _load();
    } catch (error) {
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text('Could not import ${entry.name}: $error')),
      );
    } finally {
      if (mounted) setState(() => _importing.remove(entry.entryId));
    }
  }

  @override
  Widget build(BuildContext context) {
    if (_unsupported) return const SizedBox.shrink();
    final catalog = _catalog;
    if (!_loading && catalog == null) return const SizedBox.shrink();
    final palette = AppColors.of(context);
    return Padding(
      padding: const EdgeInsets.only(top: 16),
      child: Container(
        key: const Key('curated-mcp-catalog-section'),
        padding: const EdgeInsets.all(14),
        decoration: BoxDecoration(
          color: palette.surface,
          borderRadius: BorderRadius.circular(12),
          border: Border.all(color: palette.border),
        ),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Row(
              children: [
                Icon(Icons.explore_outlined, size: 16, color: palette.cyan),
                const SizedBox(width: 8),
                Expanded(
                  child: Text(
                    'Curated MCP Registry',
                    style: TextStyle(
                      fontSize: 14,
                      fontWeight: FontWeight.w600,
                      color: palette.text,
                    ),
                  ),
                ),
                if (catalog != null && catalog.catalogVersion.isNotEmpty)
                  Text(
                    'v${catalog.catalogVersion} · offline verified',
                    style: TextStyle(fontSize: 11.5, color: palette.textMuted),
                  ),
              ],
            ),
            const SizedBox(height: 6),
            Text(
              'Registry listing is not trust. Imported servers always register '
              'disabled with zero stored credentials and approval-required '
              'tool policies.',
              style: TextStyle(
                fontSize: 12,
                height: 1.4,
                color: palette.textMuted,
              ),
            ),
            if (catalog != null && catalog.warnings.isNotEmpty) ...[
              const SizedBox(height: 8),
              _CatalogWarningsBanner(
                palette: palette,
                warnings: catalog.warnings,
              ),
            ],
            const SizedBox(height: 10),
            TextField(
              key: const Key('curated-mcp-search-field'),
              controller: _searchCtrl,
              decoration: InputDecoration(
                hintText: 'Filter curated MCP servers…',
                isDense: true,
                prefixIcon: const Icon(Icons.search, size: 16),
                suffixIcon: IconButton(
                  tooltip: 'Search curated MCP servers',
                  icon: const Icon(Icons.refresh, size: 16),
                  onPressed: _load,
                ),
              ),
              onSubmitted: (_) => _load(),
            ),
            const SizedBox(height: 10),
            if (_loading)
              const Padding(
                padding: EdgeInsets.symmetric(vertical: 12),
                child: Center(child: CircularProgressIndicator(strokeWidth: 2)),
              )
            else if (catalog == null || catalog.entries.isEmpty)
              Text(
                'No curated MCP servers match this filter.',
                style: TextStyle(fontSize: 12.5, color: palette.textMuted),
              )
            else
              for (final entry in catalog.entries)
                Padding(
                  padding: const EdgeInsets.only(bottom: 8),
                  child: Container(
                    padding: const EdgeInsets.all(12),
                    decoration: BoxDecoration(
                      color: palette.raised,
                      borderRadius: BorderRadius.circular(10),
                      border: Border.all(color: palette.border),
                    ),
                    child: Row(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Expanded(
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              Text(
                                '${entry.displayName} (${entry.name})',
                                style: TextStyle(
                                  fontSize: 13,
                                  fontWeight: FontWeight.w600,
                                  color: palette.text,
                                ),
                              ),
                              const SizedBox(height: 3),
                              Text(
                                entry.description,
                                style: TextStyle(
                                  fontSize: 12,
                                  height: 1.4,
                                  color: palette.textMuted,
                                ),
                              ),
                              const SizedBox(height: 4),
                              SelectableText(
                                '${_originLabel(entry.sourceOrigin)} · ${entry.namespace} · v${entry.version} · ${entry.license} · ${entry.endpointUrl}',
                                style: TextStyle(
                                  fontSize: 11,
                                  color: palette.textMuted,
                                ),
                              ),
                              if (entry.trustNote.isNotEmpty) ...[
                                const SizedBox(height: 3),
                                Text(
                                  entry.trustNote,
                                  style: TextStyle(
                                    fontSize: 11,
                                    color: palette.textMuted,
                                  ),
                                ),
                              ],
                              if (entry.authHint.isNotEmpty) ...[
                                const SizedBox(height: 3),
                                Text(
                                  entry.authHint,
                                  style: TextStyle(
                                    fontSize: 11,
                                    color: palette.warning,
                                  ),
                                ),
                              ],
                            ],
                          ),
                        ),
                        const SizedBox(width: 10),
                        FilledButton.tonal(
                          key: ValueKey('curated-mcp-import-${entry.entryId}'),
                          onPressed: entry.alreadyRegistered ||
                                  _importing.contains(entry.entryId)
                              ? null
                              : () => _import(entry),
                          child: Text(
                            _importing.contains(entry.entryId)
                                ? 'Importing…'
                                : entry.alreadyRegistered
                                ? 'Registered'
                                : 'Import (disabled)',
                          ),
                        ),
                      ],
                    ),
                  ),
                ),
          ],
        ),
      ),
    );
  }
}

String _originLabel(String sourceOrigin) {
  return switch (sourceOrigin) {
    'local_manifest' => 'Local manifest',
    'bundled' => 'Bundled',
    _ => sourceOrigin.isEmpty ? 'Bundled' : sourceOrigin,
  };
}

class _CatalogWarningsBanner extends StatelessWidget {
  const _CatalogWarningsBanner({
    required this.palette,
    required this.warnings,
  });

  final AppPalette palette;
  final List<String> warnings;

  @override
  Widget build(BuildContext context) {
    return Container(
      key: const Key('curated-catalog-warnings-banner'),
      padding: const EdgeInsets.all(10),
      decoration: BoxDecoration(
        color: palette.warning.withValues(alpha: 0.10),
        borderRadius: BorderRadius.circular(8),
        border: Border.all(color: palette.warning.withValues(alpha: 0.45)),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          for (final w in warnings)
            Text(
              '• $w',
              style: TextStyle(
                fontSize: 11.5,
                height: 1.4,
                color: palette.warning,
              ),
            ),
        ],
      ),
    );
  }
}
