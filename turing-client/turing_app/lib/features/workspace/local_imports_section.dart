import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../models/integration.dart';
import '../../networking/api_client.dart';
import 'workspace_pages.dart';

/// Reversible local Markdown/JSON memory imports (CON-003), embedded on
/// [IntegrationsPage].
///
/// Enforces preview-before-commit bound to the payload SHA-256 hash, stages
/// every imported item strictly as an inert local_only inbox candidate until
/// explicitly promoted, and provides one-click full rollback removing every
/// derived inbox candidate and promoted belief.
class LocalImportsSection extends StatefulWidget {
  const LocalImportsSection({super.key, required this.apiClient});

  final TuringApi apiClient;

  @override
  State<LocalImportsSection> createState() => _LocalImportsSectionState();
}

class _LocalImportsSectionState extends State<LocalImportsSection> {
  List<LocalImportBatch> _imports = const [];
  Object? _error;
  bool _loading = true;
  bool _unsupported = false;
  bool _busy = false;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
      _unsupported = false;
    });
    try {
      final batches = await widget.apiClient.listLocalImports();
      if (!mounted) return;
      setState(() {
        _imports = batches;
        _loading = false;
      });
    } on TuringApiException catch (error) {
      if (!mounted) return;
      if (error.code == 'local_imports_unsupported' ||
          error.code == 'unimplemented') {
        setState(() {
          _unsupported = true;
          _loading = false;
        });
        return;
      }
      setState(() {
        _error = error;
        _loading = false;
      });
    } catch (error) {
      if (!mounted) return;
      setState(() {
        _error = error;
        _loading = false;
      });
    }
  }

  Future<void> _openImportDialog() async {
    if (_busy) return;
    final committed = await showDialog<bool>(
      context: context,
      builder: (_) => _LocalImportDialog(apiClient: widget.apiClient),
    );
    if (committed == true && mounted) {
      await _load();
    }
  }

  Future<void> _promoteItem(
    LocalImportBatch batch,
    LocalImportItemInfo item,
  ) async {
    if (_busy) return;
    setState(() => _busy = true);
    try {
      await widget.apiClient.promoteLocalImportItem(
        importId: batch.importId,
        itemId: item.itemId,
        expectedContentHash: item.contentHash,
      );
      if (!mounted) return;
      await _load();
    } catch (error) {
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text('Could not promote imported item: $error')),
      );
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _rollback(LocalImportBatch batch) async {
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (dialogContext) => AlertDialog(
        title: Text('Roll back import "${batch.sourceIdentity}"?'),
        content: const Text(
          'This removes every pending inbox candidate and every promoted '
          'belief, search projection, and revision derived from this import.',
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(dialogContext).pop(false),
            child: const Text('Cancel'),
          ),
          TextButton(
            onPressed: () => Navigator.of(dialogContext).pop(true),
            child: const Text('Roll back'),
          ),
        ],
      ),
    );
    if (confirmed != true || !mounted) return;
    setState(() => _busy = true);
    try {
      await widget.apiClient.rollbackLocalImport(importId: batch.importId);
      if (!mounted) return;
      await _load();
    } catch (error) {
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text('Could not roll back import: $error')),
      );
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    if (_unsupported) return const SizedBox.shrink();
    final palette = AppColors.of(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        const SizedBox(height: 26),
        Text(
          'Local Markdown & JSON imports',
          style: TextStyle(
            fontSize: 16,
            fontWeight: FontWeight.w600,
            color: palette.text,
          ),
        ),
        const SizedBox(height: 6),
        Text(
          'Import user-owned Markdown or JSON into inert memory inbox '
          'candidates with preview, SHA-256 deduplication, and full rollback. '
          'Imported text never enters your profile, beliefs, or policy without '
          'explicit promotion.',
          style: TextStyle(
            fontSize: 12.5,
            height: 1.45,
            color: palette.textMuted,
          ),
        ),
        const SizedBox(height: 12),
        if (_loading)
          const WorkspaceLoading()
        else if (_error != null)
          WorkspaceNotice(
            icon: Icons.error_outline,
            title: 'Local imports unavailable',
            body: '$_error',
            onRetry: _load,
            tone: AppColors.warning,
          )
        else ...[
          Align(
            alignment: Alignment.centerLeft,
            child: FilledButton.icon(
              key: const Key('openLocalImportButton'),
              onPressed: _busy ? null : _openImportDialog,
              icon: const Icon(Icons.upload_file_outlined, size: 18),
              label: const Text('Import Markdown or JSON'),
            ),
          ),
          const SizedBox(height: 12),
          if (_imports.isEmpty)
            WorkspaceNotice(
              icon: Icons.inventory_2_outlined,
              title: 'No local imports recorded',
              body:
                  'Preview and import Markdown headings or JSON note arrays as '
                  'reversible memory candidates.',
            )
          else
            for (final batch in _imports)
              Padding(
                padding: const EdgeInsets.only(bottom: 10),
                child: Container(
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
                          Icon(
                            Icons.description_outlined,
                            size: 18,
                            color: palette.brand,
                          ),
                          const SizedBox(width: 8),
                          Expanded(
                            child: Text(
                              batch.sourceIdentity,
                              style: TextStyle(
                                fontSize: 14.5,
                                fontWeight: FontWeight.w600,
                                color: palette.text,
                              ),
                            ),
                          ),
                          Container(
                            padding: const EdgeInsets.symmetric(
                              horizontal: 9,
                              vertical: 4,
                            ),
                            decoration: BoxDecoration(
                              color:
                                  (batch.isCommitted
                                          ? palette.brand
                                          : palette.textMuted)
                                      .withValues(alpha: 0.13),
                              borderRadius: BorderRadius.circular(20),
                            ),
                            child: Text(
                              batch.isCommitted ? 'Committed' : 'Rolled back',
                              style: TextStyle(
                                fontSize: 11.5,
                                fontWeight: FontWeight.w600,
                                color: batch.isCommitted
                                    ? palette.brand
                                    : palette.textMuted,
                              ),
                            ),
                          ),
                        ],
                      ),
                      const SizedBox(height: 6),
                      Text(
                        '${batch.format.name.toUpperCase()} • '
                        '${batch.itemCount} item(s) • '
                        '${batch.pendingCount} pending • '
                        '${batch.promotedCount} promoted',
                        style: TextStyle(
                          fontSize: 12.5,
                          color: palette.textMuted,
                        ),
                      ),
                      Text(
                        'SHA-256: ${batch.payloadSha256.length > 16 ? '${batch.payloadSha256.substring(0, 16)}…' : batch.payloadSha256}',
                        style: TextStyle(
                          fontSize: 12,
                          fontFamily: 'monospace',
                          color: palette.textMuted,
                        ),
                      ),
                      if (batch.isCommitted && batch.items.isNotEmpty) ...[
                        const SizedBox(height: 8),
                        for (final item in batch.items)
                          Padding(
                            padding: const EdgeInsets.only(bottom: 4),
                            child: Row(
                              children: [
                                Expanded(
                                  child: Text(
                                    '${item.title} (${item.status.name})',
                                    style: TextStyle(
                                      fontSize: 12.5,
                                      color: palette.text,
                                    ),
                                  ),
                                ),
                                if (item.status ==
                                    LocalImportItemStatusKind.pending)
                                  TextButton(
                                    onPressed: _busy
                                        ? null
                                        : () => _promoteItem(batch, item),
                                    child: const Text('Promote to beliefs'),
                                  ),
                              ],
                            ),
                          ),
                      ],
                      if (batch.isCommitted) ...[
                        const SizedBox(height: 6),
                        TextButton.icon(
                          onPressed: _busy ? null : () => _rollback(batch),
                          icon: const Icon(Icons.undo, size: 16),
                          label: const Text('Roll back import'),
                        ),
                      ],
                    ],
                  ),
                ),
              ),
        ],
      ],
    );
  }
}

class _LocalImportDialog extends StatefulWidget {
  const _LocalImportDialog({required this.apiClient});

  final TuringApi apiClient;

  @override
  State<_LocalImportDialog> createState() => _LocalImportDialogState();
}

class _LocalImportDialogState extends State<_LocalImportDialog> {
  LocalImportFormatKind _format = LocalImportFormatKind.markdown;
  final TextEditingController _source = TextEditingController();
  final TextEditingController _content = TextEditingController();
  LocalImportPreview? _preview;
  bool _busy = false;
  String? _error;

  @override
  void dispose() {
    _source.dispose();
    _content.dispose();
    super.dispose();
  }

  void _invalidatePreview() {
    if (_preview != null) {
      setState(() => _preview = null);
    }
  }

  Future<void> _runPreview() async {
    if (_busy) return;
    if (_source.text.trim().isEmpty || _content.text.trim().isEmpty) {
      setState(() => _error = 'Enter a source name and content to preview.');
      return;
    }
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      final preview = await widget.apiClient.previewLocalImport(
        sourceIdentity: _source.text.trim(),
        format: _format,
        content: _content.text,
      );
      if (!mounted) return;
      setState(() {
        _preview = preview;
        _busy = false;
      });
    } catch (error) {
      if (!mounted) return;
      setState(() {
        _busy = false;
        _error = '$error';
      });
    }
  }

  Future<void> _commit() async {
    final preview = _preview;
    if (_busy || preview == null) return;
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      await widget.apiClient.commitLocalImport(
        sourceIdentity: _source.text.trim(),
        format: _format,
        content: _content.text,
        expectedPayloadSha256: preview.payloadSha256,
      );
      if (!mounted) return;
      Navigator.of(context).pop(true);
    } catch (error) {
      if (!mounted) return;
      setState(() {
        _busy = false;
        _error = '$error';
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    final preview = _preview;
    return AlertDialog(
      title: const Text('Import Markdown or JSON'),
      content: ConstrainedBox(
        constraints: const BoxConstraints(maxWidth: 500),
        child: SingleChildScrollView(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Wrap(
                spacing: 8,
                children: [
                  ChoiceChip(
                    label: const Text('Markdown'),
                    selected: _format == LocalImportFormatKind.markdown,
                    onSelected: (_) => setState(() {
                      _format = LocalImportFormatKind.markdown;
                      _preview = null;
                    }),
                  ),
                  ChoiceChip(
                    label: const Text('JSON'),
                    selected: _format == LocalImportFormatKind.json,
                    onSelected: (_) => setState(() {
                      _format = LocalImportFormatKind.json;
                      _preview = null;
                    }),
                  ),
                ],
              ),
              const SizedBox(height: 12),
              TextField(
                controller: _source,
                onChanged: (_) => _invalidatePreview(),
                decoration: const InputDecoration(
                  labelText: 'Source identity',
                  helperText: 'For example notes/preferences.md',
                ),
              ),
              const SizedBox(height: 10),
              TextField(
                controller: _content,
                onChanged: (_) => _invalidatePreview(),
                minLines: 4,
                maxLines: 8,
                decoration: InputDecoration(
                  labelText: _format == LocalImportFormatKind.markdown
                      ? 'Markdown content'
                      : 'JSON content',
                ),
              ),
              if (preview != null) ...[
                const SizedBox(height: 14),
                Text(
                  'Preview (${preview.newItemCount} new, ${preview.duplicateItemCount} duplicate)',
                  style: TextStyle(
                    fontSize: 13,
                    fontWeight: FontWeight.w700,
                    color: palette.text,
                  ),
                ),
                const SizedBox(height: 4),
                Text(
                  'SHA-256: ${preview.payloadSha256}',
                  style: TextStyle(
                    fontSize: 11.5,
                    fontFamily: 'monospace',
                    color: palette.textMuted,
                  ),
                ),
                if (preview.alreadyImported) ...[
                  const SizedBox(height: 6),
                  Text(
                    'Identical payload already imported (${preview.existingImportId}); committing is an idempotent no-op.',
                    style: TextStyle(fontSize: 12.5, color: palette.warning),
                  ),
                ],
                for (final warn in preview.warnings) ...[
                  const SizedBox(height: 4),
                  Text(
                    'Warning: $warn',
                    style: TextStyle(fontSize: 12.5, color: palette.warning),
                  ),
                ],
                const SizedBox(height: 6),
                for (final item in preview.items)
                  Padding(
                    padding: const EdgeInsets.only(bottom: 4),
                    child: Text(
                      '• ${item.title} [${item.alreadyImported ? 'duplicate' : 'new -> inbox belief'}]',
                      style: TextStyle(fontSize: 12.5, color: palette.text),
                    ),
                  ),
              ],
              if (_error != null) ...[
                const SizedBox(height: 10),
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
          onPressed: _busy ? null : () => Navigator.of(context).pop(false),
          child: const Text('Cancel'),
        ),
        TextButton(
          onPressed: _busy ? null : _runPreview,
          child: const Text('Preview'),
        ),
        FilledButton(
          onPressed: (_busy || preview == null) ? null : _commit,
          child: const Text('Commit to inbox'),
        ),
      ],
    );
  }
}
