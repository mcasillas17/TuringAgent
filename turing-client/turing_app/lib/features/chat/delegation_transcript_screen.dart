import 'package:material_ui/material_ui.dart';
import 'package:flutter_markdown_plus/flutter_markdown_plus.dart';

import '../../constants/app_colors.dart';
import '../../models/delegation.dart';
import '../../models/message.dart';
import '../../networking/api_client.dart';
import '../../utils/content_presence.dart';
import 'markdown_style.dart';

/// What a specialist did on a task, read-only: the task as Turing asked it,
/// then the specialist's own conversation. The framed brief the specialist
/// received is left out; its task is the header.
class DelegationTranscriptScreen extends StatefulWidget {
  const DelegationTranscriptScreen({
    super.key,
    required this.delegation,
    required this.apiClient,
    this.onInspectAudit,
  });

  final Delegation delegation;
  final TuringApi apiClient;

  /// Optional callback to open the AUD-001 audit viewer filtered to this
  /// delegation's correlation ID.
  final VoidCallback? onInspectAudit;

  @override
  State<DelegationTranscriptScreen> createState() =>
      _DelegationTranscriptScreenState();
}

class _DelegationTranscriptScreenState
    extends State<DelegationTranscriptScreen> {
  late Delegation _delegation;
  List<Message>? _messages;
  bool _failed = false;

  @override
  void initState() {
    super.initState();
    _delegation = widget.delegation;
    _load();
  }

  @override
  void didUpdateWidget(covariant DelegationTranscriptScreen oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (widget.delegation != oldWidget.delegation) {
      _delegation = widget.delegation;
    }
  }

  void _reload() {
    setState(() {
      _messages = null;
      _failed = false;
    });
    _load();
  }

  Future<void> _load() async {
    Delegation latest = _delegation;
    if (_delegation.delegationId.isNotEmpty) {
      try {
        latest = await widget.apiClient.getDelegation(
          delegationId: _delegation.delegationId,
        );
      } on Object {
        // Older backends or minimal test fakes may not support getDelegation;
        // retain the snapshot passed in and still load messages.
      }
    }
    try {
      final messages = await widget.apiClient.listMessages(
        sessionId: latest.childSessionId,
      );
      if (mounted) {
        setState(() {
          _delegation = latest;
          _messages = messages;
        });
      }
    } on Exception {
      if (mounted) {
        setState(() {
          _delegation = latest;
          _failed = true;
        });
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final palette = AppColors.of(context);
    final delegation = _delegation;
    final briefMessage = _messages
        ?.where(
          (message) =>
              message.contentType == 'delegation_brief' &&
              hasDisplayableContent(message.content),
        )
        .firstOrNull;
    final messages = _messages
        ?.where(
          (message) =>
              message.contentType != 'delegation_brief' &&
              hasDisplayableContent(message.content),
        )
        .toList();
    return Scaffold(
      appBar: AppBar(
        title: Text(delegation.specialist),
        actions: [
          if (widget.onInspectAudit != null &&
              delegation.auditCorrelationId.isNotEmpty)
            TextButton.icon(
              icon: const Icon(Icons.fact_check_outlined, size: 18),
              label: const Text('Audit'),
              onPressed: widget.onInspectAudit,
            ),
          IconButton(
            tooltip: 'Refresh',
            icon: const Icon(Icons.refresh),
            onPressed: _messages == null && !_failed ? null : _reload,
          ),
        ],
      ),
      body: SingleChildScrollView(
        padding: const EdgeInsets.fromLTRB(24, 20, 24, 32),
        child: Center(
          child: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 760),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Material(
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
                      Text('Task', style: theme.textTheme.labelMedium),
                      if (delegation.isBrokered) ...[
                        const SizedBox(height: 4),
                        Text(
                          'Asked by ${delegation.askedBySpecialist}',
                          style: theme.textTheme.bodySmall?.copyWith(
                            color: palette.textMuted,
                          ),
                        ),
                      ],
                      const SizedBox(height: 6),
                      Text(
                        delegation.task.isEmpty
                            ? 'Not recorded'
                            : delegation.task,
                        style: theme.textTheme.titleMedium,
                      ),
                      if (delegation.summary.isNotEmpty) ...[
                        const SizedBox(height: 6),
                        Text(
                          delegation.summary,
                          style: theme.textTheme.bodySmall,
                        ),
                      ],
                      if (delegation.stepSummary.isNotEmpty) ...[
                        const SizedBox(height: 10),
                        _TranscriptMetaLine(
                          label: 'Step',
                          value: delegation.stepSummary,
                          palette: palette,
                        ),
                      ],
                      if (delegation.toolCallCount > 0) ...[
                        const SizedBox(height: 6),
                        _TranscriptMetaLine(
                          label: 'Tool calls',
                          value: '${delegation.toolCallCount}',
                          palette: palette,
                        ),
                      ],
                      if (delegation.selectedTools.isNotEmpty) ...[
                        const SizedBox(height: 6),
                        _TranscriptMetaLine(
                          label: 'Tool scope',
                          value: delegation.selectedTools.join(', '),
                          palette: palette,
                        ),
                      ],
                      if (delegation.egressTools.isNotEmpty) ...[
                        const SizedBox(height: 6),
                        _TranscriptMetaLine(
                          label: 'Egress tools',
                          value:
                              '${delegation.egressTools.join(', ')}'
                              '${delegation.egressConsent.isEmpty ? '' : ' (${delegation.egressConsent})'}',
                          palette: palette,
                        ),
                      ],
                      if (delegation.handoffFiles.isNotEmpty) ...[
                        const SizedBox(height: 6),
                        _TranscriptMetaLine(
                          label: delegation.handoffState.isEmpty
                              ? 'Handoff files'
                              : 'Handoff files (${delegation.handoffState})',
                          value: delegation.handoffFiles.join(', '),
                          palette: palette,
                        ),
                      ],
                      if (delegation.returnArtifacts.isNotEmpty) ...[
                        const SizedBox(height: 6),
                        _TranscriptMetaLine(
                          label: 'Returned artifacts',
                          value: delegation.returnArtifacts.join(', '),
                          palette: palette,
                        ),
                      ],
                      if (delegation.errorCode.isNotEmpty) ...[
                        const SizedBox(height: 6),
                        _TranscriptMetaLine(
                          label: 'Outcome code',
                          value: delegation.errorCode,
                          palette: palette,
                          monospace: true,
                        ),
                      ],
                      if (delegation.parentRunId.isNotEmpty ||
                          delegation.childRunId.isNotEmpty ||
                          delegation.traceId.isNotEmpty) ...[
                        const SizedBox(height: 10),
                        Divider(height: 1, color: palette.border),
                        const SizedBox(height: 8),
                        if (delegation.parentRunId.isNotEmpty)
                          _TranscriptMetaLine(
                            label: 'Audit correlation (parent run)',
                            value: delegation.parentRunId,
                            palette: palette,
                            monospace: true,
                          ),
                        if (delegation.childRunId.isNotEmpty) ...[
                          const SizedBox(height: 4),
                          _TranscriptMetaLine(
                            label: 'Specialist run',
                            value: delegation.childRunId,
                            palette: palette,
                            monospace: true,
                          ),
                        ],
                        if (delegation.traceId.isNotEmpty) ...[
                          const SizedBox(height: 4),
                          _TranscriptMetaLine(
                            label: 'Trace ID',
                            value: delegation.traceId,
                            palette: palette,
                            monospace: true,
                          ),
                        ],
                      ],
                      if (briefMessage != null) ...[
                        const SizedBox(height: 8),
                        ExpansionTile(
                          tilePadding: EdgeInsets.zero,
                          childrenPadding: const EdgeInsets.only(top: 6),
                          title: Text(
                            'Delegation brief',
                            style: theme.textTheme.labelMedium?.copyWith(
                              color: palette.textMuted,
                            ),
                          ),
                          children: [
                            SelectableText(
                              _displayableBrief(briefMessage.content),
                              style: theme.textTheme.bodySmall?.copyWith(
                                fontFamily: 'monospace',
                                color: palette.textMuted,
                              ),
                            ),
                          ],
                        ),
                      ],
                    ],
                  ),
                ),
              ),
                const SizedBox(height: 20),
                if (_failed)
                  const Text(
                    "This task's work could not be loaded. Refresh to retry.",
                  )
                else if (messages == null)
                  const Padding(
                    padding: EdgeInsets.symmetric(vertical: 32),
                    child: Center(child: CircularProgressIndicator()),
                  )
                else if (messages.isEmpty)
                  Text(
                    'Nothing to show yet.',
                    style: TextStyle(color: palette.textMuted),
                  )
                else
                  for (final message in messages)
                    Padding(
                      padding: const EdgeInsets.only(bottom: 14),
                      child: message.contentType == 'delegation_results'
                          ? Container(
                              padding: const EdgeInsets.all(12),
                              decoration: BoxDecoration(
                                color: palette.surface,
                                borderRadius: BorderRadius.circular(10),
                                border: Border.all(color: palette.border),
                              ),
                              child: Column(
                                crossAxisAlignment: CrossAxisAlignment.start,
                                children: [
                                  Text(
                                    'Peer specialist results',
                                    style: theme.textTheme.labelMedium
                                        ?.copyWith(color: palette.textMuted),
                                  ),
                                  const SizedBox(height: 6),
                                  MarkdownBody(
                                    data: message.content,
                                    selectable: true,
                                    styleSheet: markdownStyleSheetFromTheme(
                                      theme,
                                    ),
                                  ),
                                ],
                              ),
                            )
                          : MarkdownBody(
                              data: message.content,
                              selectable: true,
                              styleSheet: markdownStyleSheetFromTheme(theme),
                            ),
                    ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

String _displayableBrief(String raw) {
  final lines = raw.split('\n').where((line) {
    final trimmed = line.trim();
    return !trimmed.startsWith('BEGIN TURING_RETRIEVED_') &&
        !trimmed.startsWith('END TURING_RETRIEVED_');
  });
  return lines.join('\n').trim();
}

class _TranscriptMetaLine extends StatelessWidget {
  const _TranscriptMetaLine({
    required this.label,
    required this.value,
    required this.palette,
    this.monospace = false,
  });

  final String label;
  final String value;
  final AppPalette palette;
  final bool monospace;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    return Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          '$label: ',
          style: theme.textTheme.labelSmall?.copyWith(
            color: palette.textMuted,
            fontWeight: FontWeight.w600,
          ),
        ),
        Expanded(
          child: SelectableText(
            value,
            style: theme.textTheme.bodySmall?.copyWith(
              color: palette.text,
              fontFamily: monospace ? 'monospace' : null,
            ),
          ),
        ),
      ],
    );
  }
}
