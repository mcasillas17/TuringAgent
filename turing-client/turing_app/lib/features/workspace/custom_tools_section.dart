import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../l10n/generated/app_localizations.dart';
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

  @override
  void didUpdateWidget(covariant CustomToolsSection oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.apiClient != widget.apiClient) {
      _load();
    }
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

  Future<void> _openSandboxTests(ToolCandidate candidate) async {
    if (_locked) return;
    final ran = await showDialog<bool>(
      context: context,
      barrierDismissible: false,
      builder: (_) => _ToolCandidateTestDialog(
        apiClient: widget.apiClient,
        candidate: candidate,
        networkIsolated: _catalog?.networkIsolated ?? false,
      ),
    );
    if (ran == true && mounted) {
      await _load();
    }
  }

  Future<void> _openRevisions(ToolCandidate candidate) async {
    if (_locked) return;
    final rolledBack = await showDialog<bool>(
      context: context,
      builder: (_) => _ToolCandidateRevisionsDialog(
        apiClient: widget.apiClient,
        candidate: candidate,
      ),
    );
    if (rolledBack == true && mounted) {
      await _load();
    }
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
                        ? 'Sandboxed runtime enabled (${catalog.sandboxMode} backend, ${catalog.networkIsolated ? "network isolated" : "shared container network"}, ceilings: ${catalog.maxTimeoutMs} ms timeout, ${catalog.maxOutputBytes} B output, F7 scrubbed env, zero Docker socket).'
                        : 'Sandboxed runtime is disabled by default (TURING_XTOOLS_ENABLED=false; backend: ${catalog.sandboxMode}). You can review and stage candidates here, but none can run until enabled on the orchestrator.',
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
              runtimeEnabled: catalog.runtimeEnabled,
              busy: _locked,
              onRunTests: () => _openSandboxTests(candidate),
              onOpenRevisions: () => _openRevisions(candidate),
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
    required this.runtimeEnabled,
    required this.busy,
    required this.onRunTests,
    required this.onOpenRevisions,
    required this.onApprove,
    required this.onReject,
    required this.onToggleEnabled,
    required this.onEdit,
    required this.onDelete,
  });

  final ToolCandidate candidate;
  final bool runtimeEnabled;
  final bool busy;
  final VoidCallback onRunTests;
  final VoidCallback onOpenRevisions;
  final VoidCallback onApprove;
  final VoidCallback onReject;
  final ValueChanged<bool> onToggleEnabled;
  final VoidCallback onEdit;
  final VoidCallback onDelete;

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context);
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
                if (candidate.hasCurrentTestSummary) ...[
                  _StatusPill(
                    label: candidate.lastTestSummary!.passed
                        ? l10n.xtoolTestPassBadge(
                            candidate.lastTestSummary!.passedCount,
                            candidate.lastTestSummary!.passedCount +
                                candidate.lastTestSummary!.failedCount,
                          )
                        : l10n.xtoolTestFailBadge(
                            candidate.lastTestSummary!.failedCount,
                            candidate.lastTestSummary!.passedCount +
                                candidate.lastTestSummary!.failedCount,
                          ),
                    color: candidate.lastTestSummary!.passed
                        ? palette.success
                        : palette.danger,
                  ),
                ],
              ],
            ),
            if (candidate.hasCurrentTestSummary) ...[
              const SizedBox(height: 10),
              Container(
                key: Key('xtoolTestSummary_${candidate.candidateId}'),
                width: double.infinity,
                padding: const EdgeInsets.all(10),
                decoration: BoxDecoration(
                  color: palette.background,
                  borderRadius: BorderRadius.circular(8),
                  border: Border.all(
                    color:
                        (candidate.lastTestSummary!.passed
                                ? palette.success
                                : palette.danger)
                            .withValues(alpha: 0.45),
                  ),
                ),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      'Sandbox test summary · ${candidate.lastTestSummary!.sandboxMode} · '
                      '${candidate.lastTestSummary!.networkIsolated ? "no network" : "shared network"} · '
                      'exit ${candidate.lastTestSummary!.exitCode} · '
                      '${candidate.lastTestSummary!.durationMs} ms',
                      style: TextStyle(
                        fontSize: 12,
                        fontWeight: FontWeight.w600,
                        color: candidate.lastTestSummary!.passed
                            ? palette.success
                            : palette.danger,
                      ),
                    ),
                    if (candidate
                        .lastTestSummary!
                        .outputPreview
                        .isNotEmpty) ...[
                      const SizedBox(height: 4),
                      SelectableText(
                        candidate.lastTestSummary!.outputPreview,
                        style: monoStyle.copyWith(fontSize: 11.5),
                      ),
                    ],
                  ],
                ),
              ),
            ],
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
                OutlinedButton.icon(
                  key: Key('xtoolTestButton_${candidate.candidateId}'),
                  onPressed: (busy || !runtimeEnabled) ? null : onRunTests,
                  icon: const Icon(Icons.play_arrow_outlined, size: 16),
                  label: Text(l10n.xtoolRunSandboxTestsButton),
                ),
                OutlinedButton.icon(
                  key: Key('xtoolRevisionsButton_${candidate.candidateId}'),
                  onPressed: busy ? null : onOpenRevisions,
                  icon: const Icon(Icons.history, size: 16),
                  label: Text(l10n.xtoolRevisionsButton(candidate.revisionCount)),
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

class _ToolCandidateTestDialog extends StatefulWidget {
  const _ToolCandidateTestDialog({
    required this.apiClient,
    required this.candidate,
    required this.networkIsolated,
  });

  final TuringApi apiClient;
  final ToolCandidate candidate;
  final bool networkIsolated;

  @override
  State<_ToolCandidateTestDialog> createState() =>
      _ToolCandidateTestDialogState();
}

class _ToolCandidateTestDialogState extends State<_ToolCandidateTestDialog> {
  final TextEditingController _nameController = TextEditingController(
    text: 'smoke',
  );
  final TextEditingController _inputController = TextEditingController(
    text: '{}',
  );
  final TextEditingController _exitCodeController = TextEditingController(
    text: '0',
  );
  final TextEditingController _stdoutContainsController =
      TextEditingController();
  bool _running = false;
  bool _ranAtLeastOnce = false;
  bool _subprocessAcknowledged = false;
  String? _error;
  XToolTestRunResult? _result;

  bool get _canRun =>
      !_running && (widget.networkIsolated || _subprocessAcknowledged);

  @override
  void dispose() {
    _nameController.dispose();
    _inputController.dispose();
    _exitCodeController.dispose();
    _stdoutContainsController.dispose();
    super.dispose();
  }

  Future<void> _run() async {
    final expectedExit = int.tryParse(_exitCodeController.text.trim());
    if (expectedExit == null || expectedExit < 0 || expectedExit > 255) {
      setState(
        () => _error = 'Expected exit code must be an integer between 0 and 255.',
      );
      return;
    }
    setState(() {
      _running = true;
      _error = null;
    });
    try {
      final res = await widget.apiClient.testXToolCandidate(
        candidateId: widget.candidate.candidateId,
        sourceSha256: widget.candidate.sourceSha256,
        allowUnisolatedSubprocess:
            !widget.networkIsolated && _subprocessAcknowledged,
        testCases: [
          XToolTestCaseInput(
            name: _nameController.text.trim().isEmpty
                ? 'smoke'
                : _nameController.text.trim(),
            inputJson: _inputController.text.trim().isEmpty
                ? '{}'
                : _inputController.text.trim(),
            expectedExitCode: expectedExit,
            expectedStdoutContains: _stdoutContainsController.text,
          ),
        ],
      );
      if (!mounted) return;
      setState(() {
        _result = res;
        _ranAtLeastOnce = true;
        _running = false;
      });
    } catch (error) {
      if (!mounted) return;
      setState(() {
        _error = '$error';
        _running = false;
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context);
    final palette = AppColors.of(context);
    final monoStyle = TextStyle(
      fontFamily: 'Menlo',
      fontFamilyFallback: const ['monospace'],
      fontSize: 12,
      height: 1.4,
      color: palette.text,
    );
    final summary = _result?.summary;
    return AlertDialog(
      key: const Key('xtoolTestDialog'),
      title: Text(l10n.xtoolTestDialogTitle(widget.candidate.label)),
      content: SizedBox(
        width: 560,
        child: SingleChildScrollView(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Text(
                l10n.xtoolTestDialogSubtitle,
                style: TextStyle(fontSize: 12.5, color: palette.textMuted),
              ),
              if (!widget.networkIsolated) ...[
                const SizedBox(height: 8),
                Container(
                  key: const Key('xtoolSubprocessWarningBanner'),
                  padding: const EdgeInsets.all(10),
                  decoration: BoxDecoration(
                    color: palette.background,
                    borderRadius: BorderRadius.circular(8),
                    border: Border.all(
                      color: palette.warning.withValues(alpha: 0.6),
                    ),
                  ),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        'Unisolated subprocess backend (shared network & same UID). '
                        'Only run code you have personally reviewed.',
                        style: TextStyle(
                          fontSize: 12,
                          fontWeight: FontWeight.w600,
                          color: palette.warning,
                        ),
                      ),
                      Material(
                        type: MaterialType.transparency,
                        child: CheckboxListTile(
                          key: const Key('xtoolSubprocessAckCheckbox'),
                          dense: true,
                          contentPadding: EdgeInsets.zero,
                          controlAffinity: ListTileControlAffinity.leading,
                          value: _subprocessAcknowledged,
                          onChanged: _running
                              ? null
                              : (checked) => setState(
                                  () => _subprocessAcknowledged =
                                      checked ?? false,
                                ),
                          title: Text(
                            'I have reviewed this code and accept running it in the unisolated subprocess.',
                            style: TextStyle(fontSize: 12, color: palette.text),
                          ),
                        ),
                      ),
                    ],
                  ),
                ),
              ],
              const SizedBox(height: 8),
              SelectableText(
                'SHA-256: ${widget.candidate.sourceSha256}',
                style: monoStyle.copyWith(
                  fontSize: 11.5,
                  color: palette.textMuted,
                ),
              ),
              const SizedBox(height: 10),
              TextField(
                key: const Key('xtoolTestCaseNameField'),
                controller: _nameController,
                decoration: const InputDecoration(
                  labelText: 'Fixture name',
                  border: OutlineInputBorder(),
                ),
              ),
              const SizedBox(height: 10),
              TextField(
                key: const Key('xtoolTestInputJsonField'),
                controller: _inputController,
                maxLines: 3,
                style: monoStyle,
                decoration: const InputDecoration(
                  labelText: 'Fixture input JSON',
                  border: OutlineInputBorder(),
                ),
              ),
              const SizedBox(height: 10),
              Row(
                children: [
                  Expanded(
                    child: TextField(
                      key: const Key('xtoolTestExpectedExitField'),
                      controller: _exitCodeController,
                      decoration: const InputDecoration(
                        labelText: 'Expected exit code',
                        border: OutlineInputBorder(),
                      ),
                    ),
                  ),
                  const SizedBox(width: 10),
                  Expanded(
                    flex: 2,
                    child: TextField(
                      key: const Key('xtoolTestExpectedStdoutField'),
                      controller: _stdoutContainsController,
                      decoration: const InputDecoration(
                        labelText: 'Expected stdout substring (optional)',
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
              if (summary != null) ...[
                const SizedBox(height: 12),
                Container(
                  key: const Key('xtoolTestDialogResult'),
                  padding: const EdgeInsets.all(10),
                  decoration: BoxDecoration(
                    color: palette.background,
                    borderRadius: BorderRadius.circular(8),
                    border: Border.all(
                      color: summary.passed ? palette.success : palette.danger,
                    ),
                  ),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        summary.passed
                            ? l10n.xtoolTestPassBadge(
                                summary.passedCount,
                                summary.passedCount + summary.failedCount,
                              )
                            : l10n.xtoolTestFailBadge(
                                summary.failedCount,
                                summary.passedCount + summary.failedCount,
                              ),
                        style: TextStyle(
                          fontSize: 13,
                          fontWeight: FontWeight.w600,
                          color: summary.passed
                              ? palette.success
                              : palette.danger,
                        ),
                      ),
                      const SizedBox(height: 4),
                      Text(
                        '${summary.sandboxMode} · ${summary.networkIsolated ? "no network" : "shared network"} · exit ${summary.exitCode} · ${summary.durationMs} ms',
                        style: TextStyle(
                          fontSize: 12,
                          color: palette.textMuted,
                        ),
                      ),
                      if (summary.outputPreview.isNotEmpty) ...[
                        const SizedBox(height: 6),
                        SelectableText(
                          summary.outputPreview,
                          style: monoStyle,
                        ),
                      ],
                    ],
                  ),
                ),
              ],
            ],
          ),
        ),
      ),
      actions: [
        TextButton(
          key: const Key('xtoolTestCloseButton'),
          onPressed: _running
              ? null
              : () => Navigator.of(context).pop(_ranAtLeastOnce),
          child: const Text('Close'),
        ),
        FilledButton(
          key: const Key('xtoolTestRunButton'),
          onPressed: _canRun ? _run : null,
          child: Text(_running ? 'Running…' : l10n.xtoolRunSandboxTestsButton),
        ),
      ],
    );
  }
}

class _ToolCandidateRevisionsDialog extends StatefulWidget {
  const _ToolCandidateRevisionsDialog({
    required this.apiClient,
    required this.candidate,
  });

  final TuringApi apiClient;
  final ToolCandidate candidate;

  @override
  State<_ToolCandidateRevisionsDialog> createState() =>
      _ToolCandidateRevisionsDialogState();
}

class _ToolCandidateRevisionsDialogState
    extends State<_ToolCandidateRevisionsDialog> {
  List<XToolRevision>? _revisions;
  String? _error;
  bool _loading = true;
  bool _rollingBack = false;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final revs = await widget.apiClient.listXToolRevisions(
        candidateId: widget.candidate.candidateId,
      );
      if (!mounted) return;
      setState(() {
        _revisions = revs;
        _loading = false;
      });
    } catch (error) {
      if (!mounted) return;
      setState(() {
        _error = '$error';
        _loading = false;
      });
    }
  }

  Future<void> _rollback(XToolRevision rev) async {
    if (_rollingBack) return;
    final l10n = AppLocalizations.of(context);
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (dialogContext) => AlertDialog(
        title: Text(
          l10n.xtoolRollbackConfirmTitle(
            widget.candidate.label,
            rev.revisionNumber,
          ),
        ),
        content: Text(
          l10n.xtoolRollbackConfirmBody(rev.revisionNumber, rev.shortHash),
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(dialogContext).pop(false),
            child: const Text('Cancel'),
          ),
          FilledButton(
            key: const Key('xtoolConfirmRollbackButton'),
            onPressed: () => Navigator.of(dialogContext).pop(true),
            child: Text(l10n.xtoolRollbackButton),
          ),
        ],
      ),
    );
    if (confirmed != true || !mounted) return;
    setState(() {
      _rollingBack = true;
      _error = null;
    });
    try {
      await widget.apiClient.rollbackXToolCandidate(
        candidateId: widget.candidate.candidateId,
        targetRevisionId: rev.revisionId,
        expectedCurrentSourceSha256: widget.candidate.sourceSha256,
      );
      if (!mounted) return;
      Navigator.of(context).pop(true);
    } catch (error) {
      if (!mounted) return;
      setState(() {
        _error = '$error';
        _rollingBack = false;
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context);
    final palette = AppColors.of(context);
    final monoStyle = TextStyle(
      fontFamily: 'Menlo',
      fontFamilyFallback: const ['monospace'],
      fontSize: 11.5,
      color: palette.textMuted,
    );
    final revisions = _revisions;
    return AlertDialog(
      key: const Key('xtoolRevisionsDialog'),
      title: Text(l10n.xtoolRevisionsDialogTitle(widget.candidate.label)),
      content: SizedBox(
        width: 560,
        child: _loading
            ? const Padding(
                padding: EdgeInsets.symmetric(vertical: 20),
                child: Center(child: CircularProgressIndicator(strokeWidth: 2)),
              )
            : SingleChildScrollView(
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    if (_error != null) ...[
                      Text(
                        _error!,
                        style: TextStyle(color: palette.danger, fontSize: 12.5),
                      ),
                      const SizedBox(height: 8),
                    ],
                    if (revisions == null || revisions.isEmpty)
                      Text(
                        l10n.xtoolRevisionsEmpty,
                        style: TextStyle(
                          fontSize: 13,
                          color: palette.textMuted,
                        ),
                      )
                    else
                      for (var i = 0; i < revisions.length; i++) ...[
                        Builder(
                          builder: (context) {
                            final rev = revisions[i];
                            final isCurrent =
                                i == 0 &&
                                widget.candidate.isApprovedAtCurrentRevision &&
                                rev.sourceSha256 ==
                                    widget.candidate.sourceSha256;
                            return Container(
                              key: Key('xtoolRevisionRow_${rev.revisionId}'),
                              margin: const EdgeInsets.only(bottom: 8),
                              padding: const EdgeInsets.all(10),
                              decoration: BoxDecoration(
                                color: palette.background,
                                borderRadius: BorderRadius.circular(8),
                                border: Border.all(color: palette.border),
                              ),
                              child: Row(
                                crossAxisAlignment: CrossAxisAlignment.start,
                                children: [
                                  Expanded(
                                    child: Column(
                                      crossAxisAlignment:
                                          CrossAxisAlignment.start,
                                      children: [
                                        Wrap(
                                          spacing: 6,
                                          runSpacing: 4,
                                          crossAxisAlignment:
                                              WrapCrossAlignment.center,
                                          children: [
                                            Text(
                                              'Revision #${rev.revisionNumber}',
                                              style: TextStyle(
                                                fontSize: 13,
                                                fontWeight: FontWeight.w600,
                                                color: palette.text,
                                              ),
                                            ),
                                            _StatusPill(
                                              label: rev.action,
                                              color: rev.action == 'rolled_back'
                                                  ? palette.warning
                                                  : palette.cyan,
                                            ),
                                            if (isCurrent)
                                              _StatusPill(
                                                label: 'Current',
                                                color: palette.success,
                                              ),
                                          ],
                                        ),
                                        const SizedBox(height: 4),
                                        Text(
                                          'SHA-256: ${rev.shortHash} · ${rev.actorType}',
                                          style: monoStyle,
                                        ),
                                        const SizedBox(height: 2),
                                        Text(
                                          rev.description,
                                          style: TextStyle(
                                            fontSize: 12,
                                            color: palette.textMuted,
                                          ),
                                        ),
                                      ],
                                    ),
                                  ),
                                  const SizedBox(width: 8),
                                  OutlinedButton(
                                    key: Key(
                                      'xtoolRollbackButton_${rev.revisionId}',
                                    ),
                                    onPressed: (_rollingBack || isCurrent)
                                        ? null
                                        : () => _rollback(rev),
                                    child: Text(l10n.xtoolRollbackButton),
                                  ),
                                ],
                              ),
                            );
                          },
                        ),
                      ],
                  ],
                ),
              ),
      ),
      actions: [
        TextButton(
          onPressed: _rollingBack ? null : () => Navigator.of(context).pop(),
          child: const Text('Close'),
        ),
      ],
    );
  }
}
