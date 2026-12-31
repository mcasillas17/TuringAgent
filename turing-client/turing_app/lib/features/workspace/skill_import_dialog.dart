import 'dart:convert';

import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../models/skill.dart';
import '../../networking/api_client.dart';
import '../../ui/widgets/unified_diff_view.dart';

/// Quarantine staging & review dialog for SKL-002.
///
/// Incoming bundles are staged and validated via SKL-001's strict loader,
/// scanned for untrusted `allowed-tools` and inert executable content, diffed
/// against any installed version, and always installed **disabled** with zero
/// granted capabilities until the owner explicitly grants and enables them.
class SkillImportDialog extends StatefulWidget {
  const SkillImportDialog({
    super.key,
    required this.apiClient,
    this.initialStaged,
  });

  final TuringApi apiClient;

  /// When non-null, opens directly on the quarantine review step for an
  /// already-staged bundle.
  final StagedSkillImport? initialStaged;

  @override
  State<SkillImportDialog> createState() => _SkillImportDialogState();
}

class _SkillImportDialogState extends State<SkillImportDialog> {
  final _skillIdCtrl = TextEditingController();
  final _sourceUrlCtrl = TextEditingController();
  final _skillMdCtrl = TextEditingController(
    text:
        '---\n'
        'name: example-skill\n'
        'description: Describe when Turing should use this skill.\n'
        'license: MIT\n'
        'requires: []\n'
        '---\n'
        'Write concise instructions here.\n',
  );
  final List<_ReferenceDraft> _references = [];

  StagedSkillImport? _staged;
  bool _busy = false;
  String? _error;

  @override
  void initState() {
    super.initState();
    _staged = widget.initialStaged;
  }

  @override
  void dispose() {
    _skillIdCtrl.dispose();
    _sourceUrlCtrl.dispose();
    _skillMdCtrl.dispose();
    for (final ref in _references) {
      ref.dispose();
    }
    super.dispose();
  }

  Future<void> _stage() async {
    final skillId = _skillIdCtrl.text.trim();
    if (skillId.isEmpty) {
      setState(() => _error = 'Enter a skill ID in <category>/<skill> form.');
      return;
    }
    final files = <SkillBundleFile>[
      SkillBundleFile(
        path: 'SKILL.md',
        content: utf8.encode(_skillMdCtrl.text),
      ),
    ];
    for (final ref in _references) {
      final relPath = ref.pathCtrl.text.trim();
      if (relPath.isEmpty) continue;
      files.add(
        SkillBundleFile(
          path: relPath,
          content: utf8.encode(ref.contentCtrl.text),
        ),
      );
    }

    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      final staged = await widget.apiClient.stageSkillImport(
        skillId: skillId,
        files: files,
        sourceUrl: _sourceUrlCtrl.text.trim(),
      );
      if (!mounted) return;
      setState(() {
        _staged = staged;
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

  Future<void> _install() async {
    final staged = _staged;
    if (staged == null || _busy) return;
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      await widget.apiClient.installStagedSkill(
        importId: staged.importId,
        expectedBundleHash: staged.bundleHash,
      );
      if (!mounted) return;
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

  Future<void> _discard() async {
    final staged = _staged;
    if (staged == null || _busy) return;
    if (staged.importId.isEmpty) {
      Navigator.of(context).pop(false);
      return;
    }
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      await widget.apiClient.discardStagedSkillImport(
        importId: staged.importId,
      );
      if (!mounted) return;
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

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    final staged = _staged;
    return AlertDialog(
      backgroundColor: palette.surface,
      title: Row(
        children: [
          Icon(Icons.security_outlined, size: 18, color: palette.violet),
          const SizedBox(width: 8),
          Expanded(
            child: Text(
              staged == null
                  ? 'Import skill into quarantine'
                  : 'Review quarantined skill: ${staged.skillId}',
              style: TextStyle(fontSize: 16, color: palette.text),
            ),
          ),
        ],
      ),
      content: SizedBox(
        width: 640,
        child: SingleChildScrollView(
          child: staged == null
              ? _buildStageForm(palette)
              : _buildReviewPanel(palette, staged),
        ),
      ),
      actions: staged == null
          ? [
              TextButton(
                onPressed: _busy ? null : () => Navigator.of(context).pop(),
                child: const Text('Cancel'),
              ),
              FilledButton.icon(
                key: const Key('skill-import-stage-button'),
                onPressed: _busy ? null : _stage,
                icon: _busy
                    ? const SizedBox.square(
                        dimension: 14,
                        child: CircularProgressIndicator(strokeWidth: 2),
                      )
                    : const Icon(Icons.shield_outlined, size: 16),
                label: Text(_busy ? 'Scanning...' : 'Stage & scan'),
              ),
            ]
          : [
              TextButton(
                onPressed: _busy ? null : () => Navigator.of(context).pop(),
                child: const Text('Close'),
              ),
              if (!staged.idempotentNoChange && staged.importId.isNotEmpty) ...[
                OutlinedButton(
                  key: const Key('skill-import-discard-button'),
                  onPressed: _busy ? null : _discard,
                  child: const Text('Discard'),
                ),
                FilledButton.icon(
                  key: const Key('skill-import-install-button'),
                  onPressed: _busy ? null : _install,
                  icon: _busy
                      ? const SizedBox.square(
                          dimension: 14,
                          child: CircularProgressIndicator(strokeWidth: 2),
                        )
                      : const Icon(Icons.download_done_outlined, size: 16),
                  label: Text(_busy ? 'Installing...' : 'Install (disabled)'),
                ),
              ],
            ],
    );
  }

  Widget _buildStageForm(AppPalette palette) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      mainAxisSize: MainAxisSize.min,
      children: [
        Text(
          'Bundles are validated with strict path/size confinement and held '
          'in quarantine until you review findings and diff. Installed skills '
          'always start disabled with zero granted capabilities.',
          style: TextStyle(fontSize: 12.5, height: 1.45, color: palette.textMuted),
        ),
        const SizedBox(height: 12),
        if (_error != null) ...[
          _ErrorBox(palette: palette, text: _error!),
          const SizedBox(height: 12),
        ],
        TextField(
          key: const Key('skill-import-id-field'),
          controller: _skillIdCtrl,
          decoration: const InputDecoration(
            labelText: 'Skill ID (<category>/<skill>)',
            hintText: 'docs/pdf-processing',
          ),
        ),
        const SizedBox(height: 10),
        TextField(
          key: const Key('skill-import-source-field'),
          controller: _sourceUrlCtrl,
          decoration: const InputDecoration(
            labelText: 'Source URL (optional provenance)',
            hintText: 'https://example.com/skills/pdf-processing',
          ),
        ),
        const SizedBox(height: 10),
        TextField(
          key: const Key('skill-import-content-field'),
          controller: _skillMdCtrl,
          maxLines: 12,
          style: const TextStyle(
            fontSize: 12.5,
            fontFamily: 'Menlo',
            fontFamilyFallback: ['monospace'],
          ),
          decoration: const InputDecoration(
            labelText: 'SKILL.md content',
            alignLabelWithHint: true,
          ),
        ),
        const SizedBox(height: 10),
        Row(
          children: [
            Expanded(
              child: Text(
                'Optional bundle files (e.g. references/guide.md)',
                style: TextStyle(
                  fontSize: 12,
                  fontWeight: FontWeight.w600,
                  color: palette.textMuted,
                ),
              ),
            ),
            TextButton.icon(
              onPressed: _busy
                  ? null
                  : () => setState(() => _references.add(_ReferenceDraft())),
              icon: const Icon(Icons.add, size: 16),
              label: const Text('Add file'),
            ),
          ],
        ),
        for (int i = 0; i < _references.length; i++) ...[
          const SizedBox(height: 8),
          Container(
            padding: const EdgeInsets.all(10),
            decoration: BoxDecoration(
              color: palette.raised,
              borderRadius: BorderRadius.circular(8),
              border: Border.all(color: palette.border),
            ),
            child: Column(
              children: [
                Row(
                  children: [
                    Expanded(
                      child: TextField(
                        controller: _references[i].pathCtrl,
                        decoration: const InputDecoration(
                          labelText: 'Relative path',
                          hintText: 'references/guide.md',
                        ),
                      ),
                    ),
                    IconButton(
                      tooltip: 'Remove file',
                      icon: const Icon(Icons.delete_outline, size: 18),
                      onPressed: () {
                        setState(() {
                          _references.removeAt(i).dispose();
                        });
                      },
                    ),
                  ],
                ),
                const SizedBox(height: 6),
                TextField(
                  controller: _references[i].contentCtrl,
                  maxLines: 4,
                  decoration: const InputDecoration(labelText: 'File content'),
                ),
              ],
            ),
          ),
        ],
      ],
    );
  }

  Widget _buildReviewPanel(AppPalette palette, StagedSkillImport staged) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      mainAxisSize: MainAxisSize.min,
      children: [
        if (_error != null) ...[
          _ErrorBox(palette: palette, text: _error!),
          const SizedBox(height: 12),
        ],
        if (staged.idempotentNoChange) ...[
          Container(
            padding: const EdgeInsets.all(12),
            decoration: BoxDecoration(
              color: palette.raised,
              borderRadius: BorderRadius.circular(10),
              border: Border.all(color: palette.success.withValues(alpha: 0.5)),
            ),
            child: Row(
              children: [
                Icon(Icons.check_circle_outline, size: 18, color: palette.success),
                const SizedBox(width: 8),
                Expanded(
                  child: Text(
                    'Identical bundle is already installed (idempotent re-import — no changes required).',
                    style: TextStyle(fontSize: 12.5, color: palette.text),
                  ),
                ),
              ],
            ),
          ),
          const SizedBox(height: 12),
        ],
        Wrap(
          spacing: 8,
          runSpacing: 6,
          children: [
            _InfoChip(
              palette: palette,
              label: staged.diff.isNewSkill ? 'New skill' : 'Update',
              color: palette.cyan,
            ),
            _InfoChip(
              palette: palette,
              label: 'SHA ${staged.bundleHash.substring(0, staged.bundleHash.length >= 12 ? 12 : staged.bundleHash.length)}',
              color: palette.violet,
            ),
            if (staged.license.isNotEmpty)
              _InfoChip(
                palette: palette,
                label: 'License: ${staged.license}',
                color: palette.textMuted,
              ),
          ],
        ),
        if (staged.sourceUrl.isNotEmpty) ...[
          const SizedBox(height: 6),
          SelectableText(
            'Source: ${staged.sourceUrl}',
            style: TextStyle(fontSize: 12, color: palette.textMuted),
          ),
        ],
        if (staged.findings.isNotEmpty) ...[
          const SizedBox(height: 12),
          Text(
            'Scanner findings (${staged.findings.length})',
            style: TextStyle(
              fontSize: 12.5,
              fontWeight: FontWeight.w600,
              color: palette.text,
            ),
          ),
          const SizedBox(height: 6),
          for (final finding in staged.findings)
            Padding(
              padding: const EdgeInsets.only(bottom: 6),
              child: Container(
                padding: const EdgeInsets.all(10),
                decoration: BoxDecoration(
                  color: palette.raised,
                  borderRadius: BorderRadius.circular(8),
                  border: Border.all(
                    color: finding.severity == SkillImportFindingSeverity.warning
                        ? palette.warning.withValues(alpha: 0.6)
                        : palette.border,
                  ),
                ),
                child: Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Icon(
                      finding.severity == SkillImportFindingSeverity.warning
                          ? Icons.warning_amber_rounded
                          : Icons.info_outline,
                      size: 15,
                      color:
                          finding.severity == SkillImportFindingSeverity.warning
                          ? palette.warning
                          : palette.cyan,
                    ),
                    const SizedBox(width: 8),
                    Expanded(
                      child: Text(
                        '${finding.path}: ${finding.message}',
                        style: TextStyle(
                          fontSize: 12,
                          height: 1.4,
                          color: palette.text,
                        ),
                      ),
                    ),
                  ],
                ),
              ),
            ),
        ],
        if (staged.diff.addedRequires.isNotEmpty ||
            staged.diff.removedRequires.isNotEmpty) ...[
          const SizedBox(height: 10),
          Text(
            'Capability delta: '
            '${staged.diff.addedRequires.isNotEmpty ? "+[${staged.diff.addedRequires.join(', ')}] " : ""}'
            '${staged.diff.removedRequires.isNotEmpty ? "-[${staged.diff.removedRequires.join(', ')}]" : ""}',
            style: TextStyle(
              fontSize: 12,
              fontWeight: FontWeight.w600,
              color: palette.warning,
            ),
          ),
        ],
        const SizedBox(height: 12),
        if (staged.diff.addedFiles.isNotEmpty ||
            staged.diff.modifiedFiles.isNotEmpty ||
            staged.diff.removedFiles.isNotEmpty) ...[
          Text(
            'Bundle file changes',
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
              for (final f in staged.diff.addedFiles)
                _InfoChip(palette: palette, label: '+ $f', color: palette.success),
              for (final f in staged.diff.modifiedFiles)
                _InfoChip(palette: palette, label: '~ $f', color: palette.cyan),
              for (final f in staged.diff.removedFiles)
                _InfoChip(palette: palette, label: '- $f', color: palette.danger),
            ],
          ),
          const SizedBox(height: 12),
        ],
        Text(
          'SKILL.md diff',
          style: TextStyle(
            fontSize: 12.5,
            fontWeight: FontWeight.w600,
            color: palette.text,
          ),
        ),
        const SizedBox(height: 6),
        UnifiedDiffView(diff: staged.diff.skillMdDiff),
        for (final fileDiff in staged.diff.fileDiffs) ...[
          const SizedBox(height: 12),
          Text(
            '${fileDiff.path} diff',
            style: TextStyle(
              fontSize: 12.5,
              fontWeight: FontWeight.w600,
              color: palette.text,
            ),
          ),
          const SizedBox(height: 6),
          UnifiedDiffView(diff: fileDiff.diff),
        ],
        const SizedBox(height: 10),
        Text(
          'Installing writes this bundle disabled with zero granted '
          'capabilities and captures a rollback snapshot. You can enable and '
          'grant capabilities explicitly on the Skills page afterward.',
          style: TextStyle(fontSize: 11.5, color: palette.textMuted),
        ),
      ],
    );
  }
}

class _ReferenceDraft {
  final pathCtrl = TextEditingController(text: 'references/guide.md');
  final contentCtrl = TextEditingController();

  void dispose() {
    pathCtrl.dispose();
    contentCtrl.dispose();
  }
}

class _ErrorBox extends StatelessWidget {
  const _ErrorBox({required this.palette, required this.text});

  final AppPalette palette;
  final String text;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.all(10),
      decoration: BoxDecoration(
        color: palette.errorContainer,
        borderRadius: BorderRadius.circular(8),
        border: Border.all(color: palette.danger.withValues(alpha: 0.5)),
      ),
      child: Text(
        text,
        style: TextStyle(fontSize: 12, color: palette.onErrorContainer),
      ),
    );
  }
}

class _InfoChip extends StatelessWidget {
  const _InfoChip({
    required this.palette,
    required this.label,
    required this.color,
  });

  final AppPalette palette;
  final String label;
  final Color color;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 3),
      decoration: BoxDecoration(
        color: palette.raised,
        borderRadius: BorderRadius.circular(9999),
        border: Border.all(color: color.withValues(alpha: 0.5)),
      ),
      child: Text(
        label,
        style: TextStyle(
          fontSize: 11.5,
          fontWeight: FontWeight.w600,
          color: color,
        ),
      ),
    );
  }
}
