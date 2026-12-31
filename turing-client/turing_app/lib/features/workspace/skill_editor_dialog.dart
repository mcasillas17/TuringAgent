import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../models/skill.dart';
import '../../networking/api_client.dart';
import '../../ui/widgets/unified_diff_view.dart';

/// In-app SKILL.md authoring & editing dialog (OPS-003 / F8b).
///
/// Validates via SKL-001, previews unified diff and scanner findings before
/// saving, enforces compare-and-set on `expectedContentHash`, and installs
/// changes disabled with zero granted capabilities via SKL-002's rollback path.
class SkillEditorDialog extends StatefulWidget {
  const SkillEditorDialog({
    super.key,
    required this.apiClient,
    this.existingDocument,
  });

  final TuringApi apiClient;

  /// Null when creating a brand-new skill; populated when editing an existing one.
  final SkillDocument? existingDocument;

  @override
  State<SkillEditorDialog> createState() => _SkillEditorDialogState();
}

class _SkillEditorDialogState extends State<SkillEditorDialog> {
  late bool _createNew;
  late final TextEditingController _skillIdCtrl;
  late final TextEditingController _contentCtrl;
  late String _expectedHash;
  late bool _writable;

  PreviewSkillEditResult? _preview;
  SkillDocument? _conflictDoc;
  bool _busy = false;
  String? _error;

  @override
  void initState() {
    super.initState();
    final doc = widget.existingDocument;
    _createNew = doc == null;
    _skillIdCtrl = TextEditingController(text: doc?.skill?.skillId ?? '');
    _contentCtrl = TextEditingController(
      text:
          doc?.rawContent ??
          '---\n'
              'name: New Skill\n'
              'description: Describe when Turing should select this skill.\n'
              'version: "1.0"\n'
              'license: MIT\n'
              'requires: []\n'
              '---\n'
              'Write clear, focused instructions here.\n',
    );
    _expectedHash = doc?.contentHash ?? '';
    _writable = doc?.writable ?? true;
  }

  @override
  void dispose() {
    _skillIdCtrl.dispose();
    _contentCtrl.dispose();
    super.dispose();
  }

  Future<void> _runPreview() async {
    final skillId = _skillIdCtrl.text.trim();
    if (skillId.isEmpty) {
      setState(() => _error = 'Skill ID (<category>/<skill>) is required.');
      return;
    }
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      final result = await widget.apiClient.previewSkillEdit(
        skillId: skillId,
        rawContent: _contentCtrl.text,
        expectedContentHash: _expectedHash,
      );
      if (!mounted) return;
      setState(() {
        _preview = result;
        _writable = result.writable;
        _busy = false;
      });
    } on TuringApiException catch (err) {
      if (!mounted) return;
      setState(() {
        _error = err.message;
        _busy = false;
      });
    } catch (err) {
      if (!mounted) return;
      setState(() {
        _error = '$err';
        _busy = false;
      });
    }
  }

  Future<void> _save() async {
    final skillId = _skillIdCtrl.text.trim();
    if (skillId.isEmpty) {
      setState(() => _error = 'Skill ID (<category>/<skill>) is required.');
      return;
    }
    setState(() {
      _busy = true;
      _error = null;
      _conflictDoc = null;
    });
    try {
      final result = await widget.apiClient.saveSkillDocument(
        skillId: skillId,
        rawContent: _contentCtrl.text,
        expectedContentHash: _expectedHash,
        createNew: _createNew,
      );
      if (!mounted) return;
      if (result.stale) {
        setState(() {
          _conflictDoc = result.document;
          _busy = false;
        });
        return;
      }
      Navigator.of(context).pop(true);
    } on TuringApiException catch (err) {
      if (!mounted) return;
      setState(() {
        _error = err.message;
        _busy = false;
      });
    } catch (err) {
      if (!mounted) return;
      setState(() {
        _error = '$err';
        _busy = false;
      });
    }
  }

  void _reloadFromConflict() {
    final doc = _conflictDoc;
    if (doc == null) return;
    setState(() {
      if (doc.contentHash.isNotEmpty) {
        _createNew = false;
      }
      _contentCtrl.text = doc.rawContent;
      _expectedHash = doc.contentHash;
      _conflictDoc = null;
      _preview = null;
    });
  }

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    return AlertDialog(
      backgroundColor: palette.surface,
      title: Row(
        children: [
          Icon(Icons.edit_document, size: 18, color: palette.violet),
          const SizedBox(width: 8),
          Expanded(
            child: Text(
              _createNew ? 'New skill' : 'Edit ${_skillIdCtrl.text}',
              style: TextStyle(fontSize: 16, color: palette.text),
            ),
          ),
        ],
      ),
      content: SizedBox(
        width: 660,
        child: SingleChildScrollView(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            mainAxisSize: MainAxisSize.min,
            children: [
              if (!_writable) ...[
                _Banner(
                  palette: palette,
                  tone: palette.warning,
                  text:
                      'skills/ is not writable from this orchestrator; edit SKILL.md on the host.',
                ),
                const SizedBox(height: 10),
              ],
              if (_conflictDoc != null) ...[
                _Banner(
                  palette: palette,
                  tone: palette.warning,
                  text:
                      'SKILL.md changed on disk since you opened it. Your draft was kept; reload the latest bytes before saving.',
                  actionLabel: 'Reload latest',
                  onAction: _reloadFromConflict,
                ),
                const SizedBox(height: 10),
              ],
              if (_error != null) ...[
                _Banner(
                  palette: palette,
                  tone: palette.danger,
                  text: _error!,
                ),
                const SizedBox(height: 10),
              ],
              TextField(
                key: const Key('skill-editor-id-field'),
                controller: _skillIdCtrl,
                readOnly: !_createNew,
                decoration: const InputDecoration(
                  labelText: 'Skill ID (<category>/<skill>)',
                  hintText: 'writing/tone',
                ),
              ),
              const SizedBox(height: 10),
              TextField(
                key: const Key('skill-editor-content-field'),
                controller: _contentCtrl,
                readOnly: !_writable,
                maxLines: 14,
                style: const TextStyle(
                  fontSize: 12.5,
                  fontFamily: 'Menlo',
                  fontFamilyFallback: ['monospace'],
                ),
                decoration: const InputDecoration(
                  labelText: 'SKILL.md (YAML frontmatter + Markdown body)',
                  alignLabelWithHint: true,
                ),
              ),
              if (_preview != null) ...[
                const SizedBox(height: 12),
                Text(
                  'Diff preview',
                  style: TextStyle(
                    fontSize: 12.5,
                    fontWeight: FontWeight.w600,
                    color: palette.text,
                  ),
                ),
                const SizedBox(height: 6),
                UnifiedDiffView(diff: _preview!.diff.skillMdDiff),
                if (_preview!.findings.isNotEmpty) ...[
                  const SizedBox(height: 10),
                  for (final f in _preview!.findings)
                    Padding(
                      padding: const EdgeInsets.only(bottom: 4),
                      child: Text(
                        '• [${f.severity.name}] ${f.path}: ${f.message}',
                        style: TextStyle(
                          fontSize: 11.5,
                          color: f.severity == SkillImportFindingSeverity.warning
                              ? palette.warning
                              : palette.textMuted,
                        ),
                      ),
                    ),
                ],
              ],
              const SizedBox(height: 8),
              Text(
                'Saving uses compare-and-set on the content hash, preserves '
                'references/, records a rollback snapshot, and installs '
                'changed skills disabled with zero granted capabilities.',
                style: TextStyle(fontSize: 11.5, color: palette.textMuted),
              ),
            ],
          ),
        ),
      ),
      actions: [
        TextButton(
          onPressed: _busy ? null : () => Navigator.of(context).pop(),
          child: const Text('Cancel'),
        ),
        OutlinedButton.icon(
          key: const Key('skill-editor-preview-button'),
          onPressed: _busy ? null : _runPreview,
          icon: const Icon(Icons.difference_outlined, size: 16),
          label: const Text('Preview diff'),
        ),
        FilledButton.icon(
          key: const Key('skill-editor-save-button'),
          onPressed: (_busy || !_writable) ? null : _save,
          icon: _busy
              ? const SizedBox.square(
                  dimension: 14,
                  child: CircularProgressIndicator(strokeWidth: 2),
                )
              : const Icon(Icons.save_outlined, size: 16),
          label: Text(_busy ? 'Saving...' : 'Save (disabled)'),
        ),
      ],
    );
  }
}

class _Banner extends StatelessWidget {
  const _Banner({
    required this.palette,
    required this.tone,
    required this.text,
    this.actionLabel,
    this.onAction,
  });

  final AppPalette palette;
  final Color tone;
  final String text;
  final String? actionLabel;
  final VoidCallback? onAction;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.all(10),
      decoration: BoxDecoration(
        color: palette.raised,
        borderRadius: BorderRadius.circular(8),
        border: Border.all(color: tone.withValues(alpha: 0.6)),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(text, style: TextStyle(fontSize: 12, color: palette.text)),
          if (actionLabel != null && onAction != null) ...[
            const SizedBox(height: 6),
            TextButton(
              onPressed: onAction,
              style: TextButton.styleFrom(
                padding: EdgeInsets.zero,
                minimumSize: Size.zero,
                tapTargetSize: MaterialTapTargetSize.shrinkWrap,
              ),
              child: Text(actionLabel!),
            ),
          ],
        ],
      ),
    );
  }
}
