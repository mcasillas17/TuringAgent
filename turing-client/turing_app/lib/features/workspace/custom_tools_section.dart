import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../models/xtool.dart';
import '../../networking/api_client.dart';
import '../approvals/approval_card.dart';

final RegExp _xtoolNamePattern = RegExp(r'^[a-z][a-z0-9_]{1,47}$');

/// Owner review & lifecycle management for sandboxed custom executable tool
/// candidates (XTOOL-001 / XTOOL-002), mounted on `McpsPage`.
///
/// Loads independently so backends or test fakes that do not implement
/// `XToolService` return `xtools_unsupported`/`unimplemented` and keep this
/// section hidden cleanly.
class CustomToolsSection extends StatefulWidget {
  const CustomToolsSection({super.key, required this.apiClient});

  final TuringApi apiClient;

  @override
  State<CustomToolsSection> createState() => _CustomToolsSectionState();
}

class _CustomToolsSectionState extends State<CustomToolsSection> {
  ToolCandidatesCatalog? _catalog;
  Object? _error;
  bool _loading = true;
  bool _unsupported = false;
  bool _mutating = false;

  bool get _locked => _loading || _mutating;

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
      final catalog = await widget.apiClient.listToolCandidates();
      if (!mounted) return;
      setState(() {
        _catalog = catalog;
        _loading = false;
      });
    } on TuringApiException catch (error) {
      if (!mounted) return;
      if (error.code == 'xtools_unsupported' || error.code == 'unimplemented') {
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

  Future<void> _runMutation(Future<void> Function() action) async {
    if (_locked) return;
    setState(() => _mutating = true);
    try {
      await action();
      if (mounted) await _load();
    } catch (error) {
      if (mounted) {
        ScaffoldMessenger.of(
          context,
        ).showSnackBar(SnackBar(content: Text('$error')));
        await _load();
      }
    } finally {
      if (mounted) setState(() => _mutating = false);
    }
  }

  Future<void> _openEditor({ToolCandidate? existing}) async {
    if (_locked) return;
    final saved = await showDialog<ToolCandidate>(
      context: context,
      barrierDismissible: false,
      builder: (_) => _ToolCandidateEditorDialog(
        apiClient: widget.apiClient,
        existing: existing,
        maxTimeoutMs: _catalog?.maxTimeoutMs ?? 10000,
        maxOutputBytes: _catalog?.maxOutputBytes ?? 16384,
      ),
    );
    if (saved != null && mounted) {
      await _load();
    }
  }

  Future<void> _confirmReject(ToolCandidate candidate) async {
    if (_locked) return;
    final controller = TextEditingController();
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (dialogContext) => AlertDialog(
        title: Text('Reject ${candidate.label}?'),
        content: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            const Text(
              'Rejected candidates stay inert and disabled and leave the Needs-you queue.',
            ),
            const SizedBox(height: 12),
            TextField(
              key: const Key('xtoolRejectReasonField'),
              controller: controller,
              decoration: const InputDecoration(
                labelText: 'Reason (optional)',
                border: OutlineInputBorder(),
              ),
              maxLines: 2,
            ),
          ],
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(dialogContext).pop(false),
            child: const Text('Cancel'),
          ),
          FilledButton(
            key: const Key('xtoolConfirmRejectButton'),
            onPressed: () => Navigator.of(dialogContext).pop(true),
            child: const Text('Reject'),
          ),
        ],
      ),
    );
    final reason = controller.text.trim();
    controller.dispose();
    if (confirmed != true || !mounted) return;
    await _runMutation(
      () => widget.apiClient.rejectToolCandidate(
        candidateId: candidate.candidateId,
        sourceSha256: candidate.sourceSha256,
        reason: reason,
      ),
    );
  }

  Future<void> _confirmDelete(ToolCandidate candidate) async {
    if (_locked) return;
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (dialogContext) => AlertDialog(
        title: Text('Delete ${candidate.label}?'),
        content: Text(
          'Permanently removes ${candidate.toolName} and its source revision (${candidate.shortHash}).',
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(dialogContext).pop(false),
            child: const Text('Cancel'),
          ),
          FilledButton(
            key: const Key('xtoolConfirmDeleteButton'),
            onPressed: () => Navigator.of(dialogContext).pop(true),
            child: const Text('Delete'),
          ),
        ],
      ),
    );
    if (confirmed != true || !mounted) return;
    await _runMutation(
      () => widget.apiClient.deleteToolCandidate(
        candidateId: candidate.candidateId,
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    if (_unsupported) return const SizedBox.shrink();
    final palette = AppColors.of(context);
    final catalog = _catalog;
    return Column(
      key: const Key('customToolsSection'),
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Row(
          children: [
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    'Custom Executable Tools',
                    style: TextStyle(
                      fontSize: 16,
                      fontWeight: FontWeight.w600,
                      color: palette.text,
                    ),
                  ),
                  const SizedBox(height: 4),
                  Text(
                    'Sandboxed out-of-process tools (XTOOL-001 / XTOOL-002). '
                    'New or edited candidates stay inert and disabled until you '
                    'review the SHA-256 hash, approve, and explicitly enable '
                    'them. Every runtime execution still requires a TUR-021 '
                    'approval preview.',
                    style: TextStyle(
                      fontSize: 13,
                      height: 1.45,
                      color: palette.textMuted,
                    ),
                  ),
                ],
              ),
            ),
            const SizedBox(width: 12),
            FilledButton.icon(
              key: const Key('xtoolNewCandidateButton'),
              onPressed: _locked ? null : () => _openEditor(),
              icon: const Icon(Icons.add, size: 16),
              label: const Text('New tool'),
            ),
          ],
        ),
        const SizedBox(height: 12),
        if (catalog != null)
          Container(
            padding: const EdgeInsets.all(12),
            decoration: BoxDecoration(
              color: palette.surface,
              borderRadius: BorderRadius.circular(10),
              border: Border.all(
                color: catalog.runtimeEnabled
                    ? palette.success.withValues(alpha: 0.45)
                    : palette.warning.withValues(alpha: 0.45),
              ),
            ),
            child: Row(
              children: [
                Icon(
                  catalog.runtimeEnabled
                      ? Icons.shield_outlined
                      : Icons.pause_circle_outline,
                  size: 18,
                  color: catalog.runtimeEnabled
                      ? palette.success
                      : palette.warning,
                ),
                const SizedBox(width: 10),
                Expanded(
                  child: Text(
                    catalog.runtimeEnabled
                        ? 'Sandboxed runtime enabled (ceilings: ${catalog.maxTimeoutMs} ms timeout, ${catalog.maxOutputBytes} B output, F7 scrubbed env, zero Docker socket).'
                        : 'Sandboxed runtime is disabled by default (TURING_XTOOLS_ENABLED=false). You can review and stage candidates here, but none can run until enabled on the orchestrator.',
                    style: TextStyle(fontSize: 12.5, color: palette.textMuted),
                  ),
                ),
              ],
            ),
          ),
        const SizedBox(height: 12),
        if (_loading)
          const Padding(
            padding: EdgeInsets.symmetric(vertical: 16),
            child: Center(child: CircularProgressIndicator(strokeWidth: 2)),
          )
        else if (_error != null)
          Container(
            padding: const EdgeInsets.all(12),
            decoration: BoxDecoration(
              color: palette.surface,
              borderRadius: BorderRadius.circular(10),
              border: Border.all(color: palette.danger),
            ),
            child: Row(
              children: [
                Expanded(
                  child: Text(
                    'Could not load custom tool candidates: $_error',
                    style: TextStyle(color: palette.danger, fontSize: 13),
                  ),
                ),
                TextButton(onPressed: _load, child: const Text('Retry')),
              ],
            ),
          )
        else if (catalog == null || catalog.candidates.isEmpty)
          Container(
            padding: const EdgeInsets.all(16),
            decoration: BoxDecoration(
              color: palette.surface,
              borderRadius: BorderRadius.circular(10),
              border: Border.all(color: palette.border),
            ),
            child: Text(
              'No custom tool candidates staged yet.',
              style: TextStyle(fontSize: 13, color: palette.textMuted),
            ),
          )
        else
          for (final candidate in catalog.candidates) ...[
            _ToolCandidateCard(
              candidate: candidate,
              busy: _locked,
              onApprove: () => _runMutation(
                () => widget.apiClient.approveToolCandidate(
                  candidateId: candidate.candidateId,
                  sourceSha256: candidate.sourceSha256,
                ),
              ),
              onReject: () => _confirmReject(candidate),
              onToggleEnabled: (enabled) => _runMutation(
                () => widget.apiClient.setToolCandidateEnabled(
                  candidateId: candidate.candidateId,
                  enabled: enabled,
                  sourceSha256: candidate.sourceSha256,
                ),
              ),
              onEdit: () => _openEditor(existing: candidate),
              onDelete: () => _confirmDelete(candidate),
            ),
            const SizedBox(height: 10),
          ],
      ],
    );
  }
}

class _ToolCandidateCard extends StatelessWidget {
  const _ToolCandidateCard({
    required this.candidate,
    required this.busy,
    required this.onApprove,
    required this.onReject,
    required this.onToggleEnabled,
    required this.onEdit,
    required this.onDelete,
  });

  final ToolCandidate candidate;
  final bool busy;
  final VoidCallback onApprove;
  final VoidCallback onReject;
  final ValueChanged<bool> onToggleEnabled;
  final VoidCallback onEdit;
  final VoidCallback onDelete;

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    final monoStyle = TextStyle(
      fontFamily: 'Menlo',
      fontFamilyFallback: const ['monospace'],
      fontSize: 12,
      height: 1.45,
      color: palette.text,
    );
    final (statusLabel, statusColor) = switch (candidate.status) {
      XToolCandidateStatus.approved when candidate.enabled => (
        'Enabled',
        palette.success,
      ),
      XToolCandidateStatus.approved => ('Approved (disabled)', palette.cyan),
      XToolCandidateStatus.rejected => ('Rejected', palette.danger),
      XToolCandidateStatus.pendingReview ||
      XToolCandidateStatus.unknown => ('Pending review', palette.warning),
    };
    return Card(
      key: Key('xtoolCard_${candidate.candidateId}'),
      color: palette.surface,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(10),
        side: BorderSide(color: palette.border),
      ),
      child: Padding(
        padding: const EdgeInsets.all(14),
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
                      Wrap(
                        spacing: 8,
                        runSpacing: 6,
                        crossAxisAlignment: WrapCrossAlignment.center,
                        children: [
                          Text(
                            candidate.label,
                            style: TextStyle(
                              fontSize: 14.5,
                              fontWeight: FontWeight.w600,
                              color: palette.text,
                            ),
                          ),
                          _StatusPill(label: statusLabel, color: statusColor),
                          _StatusPill(
                            label: candidate.runtimeLabel,
                            color: palette.violet,
                          ),
                          _StatusPill(
                            label:
                                candidate.origin == XToolCandidateOrigin.model
                                ? 'Model proposed'
                                : 'Owner authored',
                            color: palette.textMuted,
                          ),
                        ],
                      ),
                      const SizedBox(height: 4),
                      Text(
                        candidate.toolName,
                        style: monoStyle.copyWith(color: palette.cyan),
                      ),
                      const SizedBox(height: 4),
                      Text(
                        candidate.description,
                        style: TextStyle(
                          fontSize: 13,
                          color: palette.textMuted,
                        ),
                      ),
                    ],
                  ),
                ),
                const SizedBox(width: 8),
                if (candidate.isApprovedAtCurrentRevision)
                  Switch(
                    key: Key('xtoolEnableSwitch_${candidate.candidateId}'),
                    value: candidate.enabled,
                    onChanged: busy ? null : onToggleEnabled,
                  ),
              ],
            ),
            const SizedBox(height: 8),
            SelectableText(
              'SHA-256: ${candidate.sourceSha256}',
              style: monoStyle.copyWith(
                fontSize: 11.5,
                color: palette.textMuted,
              ),
            ),
            const SizedBox(height: 6),
            Wrap(
              spacing: 8,
              runSpacing: 4,
              children: [
                _StatusPill(
                  label: 'Timeout ${candidate.timeoutMs} ms',
                  color: palette.textMuted,
                ),
                _StatusPill(
                  label: 'Output <= ${candidate.maxOutputBytes} B',
                  color: palette.textMuted,
                ),
                _StatusPill(
                  label: candidate.declaredEnv.isEmpty
                      ? 'Env: scrubbed (empty)'
                      : 'Env: ${candidate.declaredEnv.join(", ")}',
                  color: palette.textMuted,
                ),
              ],
            ),
            if (candidate.scanFindings.isNotEmpty) ...[
              const SizedBox(height: 10),
              Container(
                width: double.infinity,
                padding: const EdgeInsets.all(10),
                decoration: BoxDecoration(
                  color: palette.background,
                  borderRadius: BorderRadius.circular(8),
                  border: Border.all(
                    color: palette.warning.withValues(alpha: 0.55),
                  ),
                ),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      'Static scan diagnostics (${candidate.scanFindings.length})',
                      style: TextStyle(
                        fontSize: 12,
                        fontWeight: FontWeight.w600,
                        color: palette.warning,
                      ),
                    ),
                    const SizedBox(height: 4),
                    for (final f in candidate.scanFindings)
                      Padding(
                        padding: const EdgeInsets.only(top: 2),
                        child: Text(
                          'L${f.line} [${f.severity.name.toUpperCase()}] ${f.code}: ${f.message}',
                          style: TextStyle(
                            fontSize: 12,
                            color: f.severity == XToolScanSeverity.high
                                ? palette.danger
                                : palette.textMuted,
                          ),
                        ),
                      ),
                  ],
                ),
              ),
            ],
            if (candidate.rejectionReason.isNotEmpty) ...[
              const SizedBox(height: 8),
              Text(
                'Rejection reason: ${candidate.rejectionReason}',
                style: TextStyle(fontSize: 12.5, color: palette.danger),
              ),
            ],
            ExpansionTile(
              dense: true,
              visualDensity: VisualDensity.compact,
              tilePadding: EdgeInsets.zero,
              childrenPadding: const EdgeInsets.only(bottom: 8),
              expandedCrossAxisAlignment: CrossAxisAlignment.start,
              title: Text(
                candidate.previousSourceCode.isNotEmpty
                    ? 'Inspect source diff & schema'
                    : 'Inspect source & schema',
                style: TextStyle(fontSize: 13, color: palette.text),
              ),
              children: [
                if (candidate.sourceDiff.isNotEmpty) ...[
                  Text(
                    'Source diff',
                    style: TextStyle(
                      fontSize: 12,
                      fontWeight: FontWeight.w600,
                      color: palette.textMuted,
                    ),
                  ),
                  const SizedBox(height: 4),
                  Container(
                    width: double.infinity,
                    padding: const EdgeInsets.all(10),
                    decoration: BoxDecoration(
                      color: palette.background,
                      borderRadius: BorderRadius.circular(8),
                      border: Border.all(color: palette.border),
                    ),
                    child: SelectableText.rich(
                      ApprovalCard.styledDiffSpan(
                        candidate.sourceDiff,
                        monoStyle,
                        palette,
                      ),
                    ),
                  ),
                  const SizedBox(height: 8),
                ],
                Text(
                  'Input JSON Schema',
                  style: TextStyle(
                    fontSize: 12,
                    fontWeight: FontWeight.w600,
                    color: palette.textMuted,
                  ),
                ),
                const SizedBox(height: 4),
                Container(
                  width: double.infinity,
                  padding: const EdgeInsets.all(10),
                  decoration: BoxDecoration(
                    color: palette.background,
                    borderRadius: BorderRadius.circular(8),
                    border: Border.all(color: palette.border),
                  ),
                  child: SelectableText(
                    candidate.inputSchemaJson,
                    style: monoStyle,
                  ),
                ),
              ],
            ),
            const SizedBox(height: 6),
            Wrap(
              spacing: 8,
              runSpacing: 8,
              children: [
                if (!candidate.isApprovedAtCurrentRevision)
                  FilledButton(
                    key: Key('xtoolApproveButton_${candidate.candidateId}'),
                    onPressed: busy ? null : onApprove,
                    child: const Text('Approve revision'),
                  ),
                if (candidate.status == XToolCandidateStatus.pendingReview)
                  OutlinedButton(
                    key: Key('xtoolRejectButton_${candidate.candidateId}'),
                    onPressed: busy ? null : onReject,
                    child: const Text('Reject'),
                  ),
                TextButton(
                  key: Key('xtoolEditButton_${candidate.candidateId}'),
                  onPressed: busy ? null : onEdit,
                  child: const Text('Edit'),
                ),
                TextButton(
                  key: Key('xtoolDeleteButton_${candidate.candidateId}'),
                  onPressed: busy ? null : onDelete,
                  style: TextButton.styleFrom(foregroundColor: palette.danger),
                  child: const Text('Delete'),
                ),
              ],
            ),
          ],
        ),
      ),
    );
  }
}

class _StatusPill extends StatelessWidget {
  const _StatusPill({required this.label, required this.color});

  final String label;
  final Color color;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 3),
      decoration: BoxDecoration(
        color: color.withValues(alpha: 0.14),
        borderRadius: BorderRadius.circular(999),
        border: Border.all(color: color.withValues(alpha: 0.45)),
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

class _ToolCandidateEditorDialog extends StatefulWidget {
  const _ToolCandidateEditorDialog({
    required this.apiClient,
    required this.maxTimeoutMs,
    required this.maxOutputBytes,
    this.existing,
  });

  final TuringApi apiClient;
  final int maxTimeoutMs;
  final int maxOutputBytes;
  final ToolCandidate? existing;

  @override
  State<_ToolCandidateEditorDialog> createState() =>
      _ToolCandidateEditorDialogState();
}

class _ToolCandidateEditorDialogState
    extends State<_ToolCandidateEditorDialog> {
  late final TextEditingController _nameController;
  late final TextEditingController _displayNameController;
  late final TextEditingController _descriptionController;
  late final TextEditingController _schemaController;
  late final TextEditingController _sourceController;
  late final TextEditingController _envController;
  late final TextEditingController _timeoutController;
  late final TextEditingController _outputCapController;
  late XToolRuntime _runtime;
  bool _saving = false;
  String? _error;

  bool get _isEdit => widget.existing != null;

  @override
  void initState() {
    super.initState();
    final e = widget.existing;
    _nameController = TextEditingController(text: e?.name ?? '');
    _displayNameController = TextEditingController(text: e?.displayName ?? '');
    _descriptionController = TextEditingController(text: e?.description ?? '');
    _schemaController = TextEditingController(
      text:
          e?.inputSchemaJson ??
          '{"type":"object","additionalProperties":false,"properties":{}}',
    );
    _sourceController = TextEditingController(text: e?.sourceCode ?? '');
    _envController = TextEditingController(
      text: e?.declaredEnv.join(', ') ?? '',
    );
    _timeoutController = TextEditingController(
      text: '${e?.timeoutMs ?? widget.maxTimeoutMs}',
    );
    _outputCapController = TextEditingController(
      text: '${e?.maxOutputBytes ?? widget.maxOutputBytes}',
    );
    _runtime = e?.runtime ?? XToolRuntime.posixSh;
  }

  @override
  void dispose() {
    _nameController.dispose();
    _displayNameController.dispose();
    _descriptionController.dispose();
    _schemaController.dispose();
    _sourceController.dispose();
    _envController.dispose();
    _timeoutController.dispose();
    _outputCapController.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    final name = _nameController.text.trim().toLowerCase();
    if (!_isEdit && !_xtoolNamePattern.hasMatch(name)) {
      setState(
        () => _error = 'Name must match ^[a-z][a-z0-9_]{1,47}\$ (snake_case).',
      );
      return;
    }
    if (_descriptionController.text.trim().isEmpty ||
        _sourceController.text.trim().isEmpty) {
      setState(() => _error = 'Description and source code are required.');
      return;
    }
    final timeoutMs = int.tryParse(_timeoutController.text.trim()) ?? 0;
    final maxOutputBytes = int.tryParse(_outputCapController.text.trim()) ?? 0;
    final declaredEnv = _envController.text
        .split(',')
        .map((e) => e.trim())
        .where((e) => e.isNotEmpty)
        .toList(growable: false);
    setState(() {
      _saving = true;
      _error = null;
    });
    try {
      final saved = _isEdit
          ? await widget.apiClient.updateToolCandidate(
              candidateId: widget.existing!.candidateId,
              displayName: _displayNameController.text.trim(),
              description: _descriptionController.text.trim(),
              runtime: _runtime,
              inputSchemaJson: _schemaController.text.trim(),
              sourceCode: _sourceController.text,
              declaredEnv: declaredEnv,
              timeoutMs: timeoutMs,
              maxOutputBytes: maxOutputBytes,
            )
          : await widget.apiClient.createToolCandidate(
              name: name,
              displayName: _displayNameController.text.trim().isEmpty
                  ? name
                  : _displayNameController.text.trim(),
              description: _descriptionController.text.trim(),
              runtime: _runtime,
              inputSchemaJson: _schemaController.text.trim(),
              sourceCode: _sourceController.text,
              declaredEnv: declaredEnv,
              timeoutMs: timeoutMs,
              maxOutputBytes: maxOutputBytes,
            );
      if (!mounted) return;
      Navigator.of(context).pop(saved);
    } catch (error) {
      if (!mounted) return;
      setState(() {
        _error = '$error';
        _saving = false;
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    return AlertDialog(
      title: Text(
        _isEdit ? 'Edit ${widget.existing!.label}' : 'New custom tool candidate',
      ),
      content: SizedBox(
        width: 560,
        child: SingleChildScrollView(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              if (_isEdit)
                Padding(
                  padding: const EdgeInsets.only(bottom: 10),
                  child: Text(
                    'Saving changes invalidates any prior approval, disables execution, and stages a new pending review.',
                    style: TextStyle(fontSize: 12.5, color: palette.warning),
                  ),
                ),
              if (!_isEdit) ...[
                TextField(
                  key: const Key('xtoolEditorName'),
                  controller: _nameController,
                  decoration: const InputDecoration(
                    labelText: 'Tool name (snake_case)',
                    hintText: 'json_format',
                    border: OutlineInputBorder(),
                  ),
                ),
                const SizedBox(height: 10),
              ],
              TextField(
                key: const Key('xtoolEditorDisplayName'),
                controller: _displayNameController,
                decoration: const InputDecoration(
                  labelText: 'Display name',
                  border: OutlineInputBorder(),
                ),
              ),
              const SizedBox(height: 10),
              TextField(
                key: const Key('xtoolEditorDescription'),
                controller: _descriptionController,
                decoration: const InputDecoration(
                  labelText: 'Description',
                  border: OutlineInputBorder(),
                ),
              ),
              const SizedBox(height: 10),
              DropdownButtonFormField<XToolRuntime>(
                key: const Key('xtoolEditorRuntime'),
                initialValue: _runtime,
                decoration: const InputDecoration(
                  labelText: 'Sandboxed runtime',
                  border: OutlineInputBorder(),
                ),
                items: const [
                  DropdownMenuItem(
                    value: XToolRuntime.posixSh,
                    child: Text('POSIX sh (/bin/sh)'),
                  ),
                  DropdownMenuItem(
                    value: XToolRuntime.python3,
                    child: Text('Python 3 (-I -B)'),
                  ),
                ],
                onChanged: _saving
                    ? null
                    : (value) {
                        if (value != null) setState(() => _runtime = value);
                      },
              ),
              const SizedBox(height: 10),
              TextField(
                key: const Key('xtoolEditorSchema'),
                controller: _schemaController,
                maxLines: 3,
                style: const TextStyle(fontFamily: 'Menlo', fontSize: 12),
                decoration: const InputDecoration(
                  labelText: 'Input JSON Schema',
                  border: OutlineInputBorder(),
                ),
              ),
              const SizedBox(height: 10),
              TextField(
                key: const Key('xtoolEditorSource'),
                controller: _sourceController,
                maxLines: 6,
                style: const TextStyle(fontFamily: 'Menlo', fontSize: 12),
                decoration: const InputDecoration(
                  labelText: 'Executable source code',
                  border: OutlineInputBorder(),
                ),
              ),
              const SizedBox(height: 10),
              TextField(
                key: const Key('xtoolEditorDeclaredEnv'),
                controller: _envController,
                decoration: const InputDecoration(
                  labelText:
                      'Declared non-secret env vars (NAME=VALUE, comma-separated)',
                  hintText: 'FORMAT_MODE=compact, LOCALE_REGION=en_US',
                  border: OutlineInputBorder(),
                ),
              ),
              const SizedBox(height: 10),
              Row(
                children: [
                  Expanded(
                    child: TextField(
                      key: const Key('xtoolEditorTimeout'),
                      controller: _timeoutController,
                      decoration: const InputDecoration(
                        labelText: 'Timeout (ms)',
                        border: OutlineInputBorder(),
                      ),
                    ),
                  ),
                  const SizedBox(width: 10),
                  Expanded(
                    child: TextField(
                      key: const Key('xtoolEditorOutputCap'),
                      controller: _outputCapController,
                      decoration: const InputDecoration(
                        labelText: 'Max output (bytes)',
                        border: OutlineInputBorder(),
                      ),
                    ),
                  ),
                ],
              ),
              if (_error != null) ...[
                const SizedBox(height: 10),
                Text(
                  _error!,
                  style: TextStyle(color: palette.danger, fontSize: 12.5),
                ),
              ],
            ],
          ),
        ),
      ),
      actions: [
        TextButton(
          onPressed: _saving ? null : () => Navigator.of(context).pop(),
          child: const Text('Cancel'),
        ),
        FilledButton(
          key: const Key('xtoolEditorSaveButton'),
          onPressed: _saving ? null : _submit,
          child: Text(_saving ? 'Saving…' : 'Stage draft'),
        ),
      ],
    );
  }
}
