import 'dart:async';

import 'package:grpc/grpc.dart' show GrpcError, StatusCode;
import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../l10n/generated/app_localizations.dart';
import '../../models/approval.dart';
import '../../models/attention.dart';
import '../../models/delegation.dart';
import '../../models/mcp_elicitation.dart';
import '../../models/remote_egress.dart';
import '../../models/skill.dart';
import '../../models/watch.dart';
import '../../models/xtool.dart';
import '../../networking/api_client.dart';
import '../approvals/approval_card.dart';
import '../chat/delegation_card.dart';
import '../chat/elicitation_form_card.dart';
import '../chat/remote_egress_dialog.dart';
import '../workspace/automations_page.dart'
    show describeOccurrenceFailure, formatWhen;
import '../workspace/skill_proposal_review_panel.dart';
import '../workspace/workspace_pages.dart';
import 'attention_queue.dart';

/// Everything waiting on the owner, across conversations.
///
/// Each row is a summary built only from what `ListAttention` returned:
/// opening the list reads nothing else. Expanding a row is what mounts the
/// existing card and decision flow ([ApprovalCard], or a task's
/// [DelegationCard] with its consent dialog), and at most one row is expanded
/// at a time, because an approval's card reads its details, and prepares a
/// file preview, as soon as it is built. Every action goes through the RPC
/// the chat uses, which re-checks state, so a stale row's action is refused
/// rather than replayed; after any action the list is read again.
class NeedsYouPage extends StatefulWidget {
  const NeedsYouPage({
    super.key,
    required this.queue,
    required this.apiClient,
    required this.onOpenSession,
    required this.onOpenAutomations,
    required this.onRetryDeletion,
  });

  final AttentionQueue queue;
  final TuringApi apiClient;
  final ValueChanged<String> onOpenSession;
  final VoidCallback onOpenAutomations;

  /// Advances the conversation's withdrawal through the shell's own deletion
  /// path, which keeps the receipt bookkeeping and reports the outcome.
  final Future<void> Function(String sessionId) onRetryDeletion;

  @override
  State<NeedsYouPage> createState() => _NeedsYouPageState();
}

class _NeedsYouPageState extends State<NeedsYouPage> {
  String? _expanded;
  final Set<String> _acting = {};

  @override
  void initState() {
    super.initState();
    widget.queue.addListener(_onQueueChanged);
    // Opening the list is a reason to read it.
    widget.queue.requestRefresh();
  }

  @override
  void didUpdateWidget(NeedsYouPage oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.queue != widget.queue) {
      oldWidget.queue.removeListener(_onQueueChanged);
      widget.queue.addListener(_onQueueChanged);
      widget.queue.requestRefresh();
    }
  }

  @override
  void dispose() {
    widget.queue.removeListener(_onQueueChanged);
    super.dispose();
  }

  /// A row the fresh list no longer holds, or holds at a stage with nothing
  /// to review, loses its expansion; one it still holds keeps its open card.
  void _onQueueChanged() {
    if (!mounted) return;
    setState(() {
      final expanded = _expanded;
      if (expanded != null &&
          !_keyed(
            widget.queue.rows,
          ).any((entry) => entry.key == expanded && _reviewable(entry.row))) {
        _expanded = null;
      }
    });
  }

  /// Each row with a key unique in this list. A subject is one row, but a
  /// kind this build cannot identify (a future source's) could repeat a key,
  /// and a repeated key would break the list rather than one row.
  static List<({String key, AttentionRow row})> _keyed(
    List<AttentionRow> rows,
  ) {
    final seen = <String, int>{};
    return [
      for (final row in rows)
        (
          key: switch (seen.update(
            row.key,
            (count) => count + 1,
            ifAbsent: () => 0,
          )) {
            0 => row.key,
            final repeat => '${row.key}#$repeat',
          },
          row: row,
        ),
    ];
  }

  static bool _reviewable(AttentionRow row) =>
      row.stage == AttentionStage.approval ||
      row.stage == AttentionStage.consent ||
      row.stage == AttentionStage.input ||
      (row.stage == AttentionStage.proposal &&
          (row.watchThreadId.isNotEmpty ||
              row.skillProposalId.isNotEmpty ||
              row.toolCandidateId.isNotEmpty));

  void _toggle(String key) {
    setState(() => _expanded = _expanded == key ? null : key);
  }

  /// The decision was recorded: the row is the server's to drop now.
  void _resolved(String key) {
    if (mounted && _expanded == key) setState(() => _expanded = null);
    widget.queue.requestRefresh();
  }

  void _report(String message) {
    if (!mounted) return;
    ScaffoldMessenger.maybeOf(context)
        ?.showSnackBar(SnackBar(content: Text(message)));
  }

  Future<void> _act(
    String key,
    Future<void> Function() action, {
    required String failure,
  }) async {
    if (!_acting.add(key)) return;
    setState(() {});
    try {
      await action();
    } on Exception catch (error) {
      _report(_attentionProblem(failure, error));
    } finally {
      _acting.remove(key);
      if (mounted) setState(() {});
      widget.queue.requestRefresh();
    }
  }

  Future<void> _dismiss(String key, AttentionRow row) => _act(
    key,
    () => widget.apiClient.dismissAttention(
      automationId: row.automationId,
      occurrenceKey: row.occurrenceKey,
    ),
    failure: 'Could not dismiss it',
  );

  Future<void> _dismissProposal(String key, AttentionRow row) => _act(
    key,
    () => widget.apiClient.dismissWatchProposal(threadId: row.watchThreadId),
    failure: 'Could not dismiss the proposal',
  );

  Future<void> _rejectSkillProposal(String key, AttentionRow row) => _act(
    key,
    () => widget.apiClient.rejectSkillProposal(
      proposalId: row.skillProposalId,
    ),
    failure: 'Could not discard the skill proposal',
  );

  Future<void> _resumeWatch(String key, AttentionRow row) => _act(
    key,
    () => widget.apiClient.resumeWatch(watchId: row.watchId),
    failure: 'Could not resume the watch',
  );

  Future<void> _retryDeletion(String key, AttentionRow row) => _act(
    key,
    () => widget.onRetryDeletion(row.sessionId),
    failure: 'Could not retry the deletion',
  );

  Future<void> _completeReminder(String key, AttentionRow row) => _act(
    key,
    () => widget.apiClient.completeReminder(reminderId: row.reminderId),
    failure: 'Could not complete the reminder',
  );

  Future<void> _snoozeReminder(String key, AttentionRow row, int minutes) =>
      _act(
        key,
        () => widget.apiClient.snoozeReminder(
          reminderId: row.reminderId,
          durationMinutes: minutes,
        ),
        failure: 'Could not snooze the reminder',
      );

  @override
  Widget build(BuildContext context) {
    return WorkspacePage(
      title: 'Needs you',
      subtitle:
          'Everything waiting on you, across conversations: approvals, tools '
          'a task wants to use off this machine, blocked automations and '
          'deletions to retry. It updates when something changes.',
      child: _content(),
    );
  }

  Widget _content() {
    final queue = widget.queue;
    if (queue.unsupported) {
      return const WorkspaceNotice(
        icon: Icons.info_outline,
        title: 'Not available',
        body: 'This backend cannot list what needs you.',
      );
    }
    if (!queue.loaded) {
      if (!queue.failed) return const WorkspaceLoading();
      return WorkspaceNotice(
        icon: Icons.error_outline,
        title: 'Could not check what needs you.',
        body: 'Nothing is known about what waits on you until it loads.',
        onRetry: queue.requestRefresh,
        tone: AppColors.danger,
      );
    }
    final rows = queue.rows;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (queue.failed)
          Padding(
            padding: const EdgeInsets.only(bottom: 12),
            child: WorkspaceNotice(
              icon: Icons.error_outline,
              title: 'Could not refresh',
              body: 'This list may be out of date.',
              onRetry: queue.requestRefresh,
              tone: AppColors.danger,
              compact: true,
            ),
          ),
        if (rows.isEmpty)
          const WorkspaceNotice(
            icon: Icons.check_circle_outline,
            title: 'Nothing needs you right now.',
            body:
                'Approvals, egress requests, blocked automations, and '
                'pending deletions appear here when they need a decision.',
            tone: AppColors.success,
          ),
        for (final (:key, :row) in _keyed(rows))
          KeyedSubtree(
            key: ValueKey(key),
            child: Padding(
              padding: const EdgeInsets.only(bottom: 10),
              child: _AttentionRowCard(
                row: row,
                expanded: _expanded == key && _reviewable(row),
                acting: _acting.contains(key),
                onToggle: () => _toggle(key),
                onDismiss: () => _dismiss(key, row),
                onDismissProposal: () => _dismissProposal(key, row),
                onRejectSkillProposal: () => _rejectSkillProposal(key, row),
                onResumeWatch: () => _resumeWatch(key, row),
                onRetryDeletion: () => _retryDeletion(key, row),
                onCompleteReminder: () => _completeReminder(key, row),
                onSnoozeReminder: (minutes) =>
                    _snoozeReminder(key, row, minutes),
                onOpenSession: () => widget.onOpenSession(row.sessionId),
                onOpenAutomations: widget.onOpenAutomations,
                review: _review(key, row),
              ),
            ),
          ),
        if (queue.nextCursor != null)
          Wrap(
            crossAxisAlignment: WrapCrossAlignment.center,
            spacing: 8,
            children: [
              TextButton(
                onPressed: queue.loadingMore ? null : queue.loadMore,
                child: Text(queue.loadingMore ? 'Loading...' : 'Load more'),
              ),
              if (queue.loadMoreFailed) const Text('Could not load more.'),
            ],
          ),
      ],
    );
  }

  Widget? _review(String key, AttentionRow row) {
    if (_expanded != key) return null;
    return switch (row.stage) {
      AttentionStage.approval => _ApprovalReview(
        key: ValueKey('review-$key'),
        row: row,
        apiClient: widget.apiClient,
        onResolved: () => _resolved(key),
        onStale: widget.queue.requestRefresh,
        onProblem: _report,
      ),
      AttentionStage.consent => _ConsentReview(
        key: ValueKey('review-$key'),
        row: row,
        apiClient: widget.apiClient,
        onResolved: () => _resolved(key),
        onStale: widget.queue.requestRefresh,
        onProblem: _report,
      ),
      AttentionStage.proposal when row.watchThreadId.isNotEmpty =>
        _ProposalReview(
          key: ValueKey('review-$key'),
          row: row,
          apiClient: widget.apiClient,
          onAccepted: (sessionId) {
            _resolved(key);
            if (sessionId.isNotEmpty) widget.onOpenSession(sessionId);
          },
          onDismissed: () => _resolved(key),
          onStale: widget.queue.requestRefresh,
          onProblem: _report,
        ),
      AttentionStage.proposal when row.skillProposalId.isNotEmpty =>
        _SkillProposalAttentionReview(
          key: ValueKey('review-$key'),
          row: row,
          apiClient: widget.apiClient,
          onResolved: () => _resolved(key),
          onStale: widget.queue.requestRefresh,
          onProblem: _report,
        ),
      AttentionStage.proposal when row.toolCandidateId.isNotEmpty =>
        _ToolCandidateReview(
          key: ValueKey('review-$key'),
          row: row,
          apiClient: widget.apiClient,
          onResolved: () => _resolved(key),
          onStale: widget.queue.requestRefresh,
          onProblem: _report,
        ),
      AttentionStage.input => _ElicitationReview(
        key: ValueKey('review-$key'),
        row: row,
        apiClient: widget.apiClient,
        onResolved: () => _resolved(key),
        onStale: widget.queue.requestRefresh,
        onProblem: _report,
      ),
      _ => null,
    };
  }
}

/// A refusal the orchestrator explains (the item changed, expired or is
/// gone) is shown in its words; anything else is not echoed. The approval and
/// session calls surface gRPC statuses unmapped, so both shapes are read.
String _attentionProblem(String lead, Exception error) {
  final explained = switch (error) {
    TuringApiException(:final code, :final message)
        when code == 'failed_precondition' ||
            code == 'not_found' ||
            code == 'invalid_argument' =>
      message,
    GrpcError(:final code, :final message)
        when code == StatusCode.failedPrecondition ||
            code == StatusCode.notFound ||
            code == StatusCode.invalidArgument =>
      message,
    _ => null,
  };
  return explained == null || explained.isEmpty
      ? '$lead. Try again.'
      : '$lead: $explained';
}

class _AttentionRowCard extends StatelessWidget {
  const _AttentionRowCard({
    required this.row,
    required this.expanded,
    required this.acting,
    required this.onToggle,
    required this.onDismiss,
    required this.onDismissProposal,
    required this.onRejectSkillProposal,
    required this.onResumeWatch,
    required this.onRetryDeletion,
    required this.onCompleteReminder,
    required this.onSnoozeReminder,
    required this.onOpenSession,
    required this.onOpenAutomations,
    required this.review,
  });

  final AttentionRow row;
  final bool expanded;
  final bool acting;
  final VoidCallback onToggle;
  final VoidCallback onDismiss;
  final VoidCallback onDismissProposal;
  final VoidCallback onRejectSkillProposal;
  final VoidCallback onResumeWatch;
  final VoidCallback onRetryDeletion;
  final VoidCallback onCompleteReminder;
  final ValueChanged<int> onSnoozeReminder;
  final VoidCallback onOpenSession;
  final VoidCallback onOpenAutomations;
  final Widget? review;

  bool get _isAutomation =>
      row.stage == AttentionStage.blocked &&
      row.kind == AttentionSourceKind.automation;

  bool get _isWatch =>
      row.stage == AttentionStage.blocked &&
      row.kind == AttentionSourceKind.watch;

  bool get _isProposal =>
      row.stage == AttentionStage.proposal &&
      row.kind == AttentionSourceKind.proposal;

  bool get _isReminder =>
      row.stage == AttentionStage.reminder &&
      row.kind == AttentionSourceKind.reminder;

  bool get _isMissedReminder =>
      _isReminder &&
      (row.reminderDeliveryStatus == 'missed' ||
          row.reminderDeliveryStatus == 'refused' ||
          row.reminderDeliveryStatus == 'skipped_quiet');

  bool get _isSkillProposal =>
      row.stage == AttentionStage.proposal &&
      row.kind == AttentionSourceKind.skillProposal;

  bool get _isToolCandidate =>
      row.stage == AttentionStage.proposal &&
      row.kind == AttentionSourceKind.toolCandidate;

  String _headline(BuildContext context) {
    final l10n = Localizations.of<AppLocalizations>(context, AppLocalizations);
    return switch (row.stage) {
      AttentionStage.approval =>
        row.delegationId.isEmpty
            ? 'Approval needed'
            : 'A delegated task needs approval',
      AttentionStage.consent => 'Consent needed',
      AttentionStage.input =>
        row.toolName.isEmpty
            ? (l10n?.elicitationNeedsYouHeadline ??
                  'Input requested by MCP tool')
            : 'Input requested: ${row.serverName.isEmpty ? row.toolName : '${row.serverName}/${row.toolName}'}',
      AttentionStage.blocked =>
        _isAutomation ? 'Automation blocked' : 'Watch suspended',
      AttentionStage.deletion => 'Deletion did not finish',
      AttentionStage.proposal =>
        _isSkillProposal
            ? (row.skillProposalKind == 'improvement'
                  ? 'Skill improvement proposal'
                  : 'Self-authored skill candidate')
            : (_isToolCandidate ? 'Custom tool candidate' : 'Watch proposal'),
      AttentionStage.reminder =>
        _isMissedReminder ? 'Missed reminder delivery' : 'Reminder due',
      AttentionStage.unavailable => "Turing couldn't read this item",
    };
  }

  /// Untrusted: the owner's or a model's words, shown as plain text only.
  String get _name {
    if (row.kind == AttentionSourceKind.automation &&
        row.automationName.isNotEmpty) {
      return row.automationName;
    }
    if (_isWatch && row.watchName.isNotEmpty) {
      return row.watchName;
    }
    if (_isSkillProposal && row.skillId.isNotEmpty) {
      return row.skillId;
    }
    if (_isToolCandidate) {
      if (row.toolCandidateName.isNotEmpty) return row.toolCandidateName;
      if (row.toolName.isNotEmpty) return row.toolName;
    }
    if (_isProposal) {
      if (row.repository.isNotEmpty && row.issueNumber > 0) {
        return '${row.repository}#${row.issueNumber}';
      }
      if (row.watchName.isNotEmpty) return row.watchName;
    }
    if (_isReminder && row.reminderTitle.isNotEmpty) {
      return row.reminderTitle;
    }
    if (row.stage == AttentionStage.deletion) {
      return 'A conversation you deleted';
    }
    return row.sessionTitle.isEmpty ? 'New chat' : row.sessionTitle;
  }

  String _detail(BuildContext context) {
    final since = row.reminderDueAt ?? row.since;
    final cause = _cause(context);
    final shortSha = row.toolCandidateSha256.length > 12
        ? 'sha256:${row.toolCandidateSha256.substring(0, 12)}'
        : (row.toolCandidateSha256.isNotEmpty
              ? 'sha256:${row.toolCandidateSha256}'
              : '');
    return [
      if (since != null)
        _isReminder
            ? 'Due ${formatWhen(since.toLocal())}'
            : 'Since ${formatWhen(since.toLocal())}',
      if (_isProposal && row.watchName.isNotEmpty) row.watchName,
      if (_isProposal && row.eventKind.isNotEmpty) row.eventKind,
      if (_isSkillProposal && row.sessionTitle.isNotEmpty) row.sessionTitle,
      if (_isToolCandidate && row.toolCandidateRuntime.isNotEmpty)
        row.toolCandidateRuntime,
      if (_isToolCandidate && shortSha.isNotEmpty) shortSha,
      ?cause,
    ].join(' · ');
  }

  String? _cause(BuildContext context) {
    final l10n = Localizations.of<AppLocalizations>(context, AppLocalizations);
    return switch (row.stage) {
      AttentionStage.blocked when _isAutomation => _describeAttentionCause(
        row.cause,
      ),
      AttentionStage.blocked when _isWatch => _describeWatchCause(row.cause),
      AttentionStage.consent => 'A task wants tools that leave this machine.',
      AttentionStage.input =>
        l10n?.elicitationNeedsYouDetail ??
            'A safe MCP tool is waiting for your form answers.',
      AttentionStage.reminder => _describeReminderDelivery(
        row.reminderDeliveryStatus,
        row.cause,
      ),
      AttentionStage.proposal when _isSkillProposal =>
        row.cause == 'capability_changed'
            ? 'Staged in quarantine; capability changes require explicit re-grant.'
            : 'Staged in SKL-002 quarantine; installs disabled until you enable it.',
      _ when row.cause.isNotEmpty => 'Reason: ${row.cause}',
      _ => null,
    };
  }

  IconData get _icon => switch (row.stage) {
    AttentionStage.approval => Icons.pending_actions,
    AttentionStage.consent => Icons.cloud_upload_outlined,
    AttentionStage.input => Icons.edit_note_outlined,
    AttentionStage.blocked =>
      _isAutomation ? Icons.event_busy_outlined : Icons.visibility_off_outlined,
    AttentionStage.deletion => Icons.delete_sweep_outlined,
    AttentionStage.proposal =>
      _isSkillProposal
          ? (row.skillProposalKind == 'improvement'
                ? Icons.auto_fix_high_outlined
                : Icons.note_add_outlined)
          : (_isToolCandidate
                ? Icons.terminal_outlined
                : Icons.lightbulb_outline),
    AttentionStage.reminder =>
      _isMissedReminder ? Icons.alarm_off_outlined : Icons.alarm_on_outlined,
    AttentionStage.unavailable => Icons.help_outline,
  };

  List<Widget> _actions() {
    final busy = acting;
    return [
      if (row.stage == AttentionStage.approval ||
          row.stage == AttentionStage.consent ||
          row.stage == AttentionStage.input ||
          (_isProposal && row.watchThreadId.isNotEmpty) ||
          (_isSkillProposal && row.skillProposalId.isNotEmpty) ||
          (_isToolCandidate && row.toolCandidateId.isNotEmpty))
        FilledButton.tonal(
          onPressed: onToggle,
          child: Text(expanded ? 'Hide' : 'Review'),
        ),
      if (_isAutomation)
        FilledButton.tonal(
          onPressed: busy ? null : onDismiss,
          child: const Text('Dismiss'),
        ),
      if (_isProposal && row.watchThreadId.isNotEmpty)
        OutlinedButton(
          onPressed: busy ? null : onDismissProposal,
          child: const Text('Dismiss'),
        ),
      if (_isSkillProposal && row.skillProposalId.isNotEmpty)
        OutlinedButton(
          onPressed: busy ? null : onRejectSkillProposal,
          child: const Text('Discard'),
        ),
      if (_isWatch && row.watchId.isNotEmpty)
        FilledButton.tonal(
          onPressed: busy ? null : onResumeWatch,
          child: const Text('Resume'),
        ),
      if (_isReminder && row.reminderId.isNotEmpty) ...[
        FilledButton.tonal(
          onPressed: busy ? null : onCompleteReminder,
          child: const Text('Complete'),
        ),
        OutlinedButton(
          onPressed: busy ? null : () => onSnoozeReminder(15),
          child: const Text('Snooze 15m'),
        ),
        OutlinedButton(
          onPressed: busy ? null : () => onSnoozeReminder(60),
          child: const Text('Snooze 1h'),
        ),
      ],
      if (row.stage == AttentionStage.deletion &&
          row.kind == AttentionSourceKind.deletion)
        FilledButton.tonal(
          onPressed: busy ? null : onRetryDeletion,
          child: const Text('Retry deletion'),
        ),
      if (row.stage != AttentionStage.deletion && row.sessionId.isNotEmpty)
        TextButton(onPressed: onOpenSession, child: const Text('Open chat'))
      else if (_isAutomation || _isWatch || _isReminder)
        TextButton(
          onPressed: onOpenAutomations,
          child: Text(
            _isWatch
                ? 'Watches'
                : (_isReminder ? 'Reminders' : 'Automations'),
          ),
        ),
    ];
  }

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    final detail = _detail(context);
    final tone = switch (row.stage) {
      AttentionStage.approval ||
      AttentionStage.consent ||
      AttentionStage.input => palette.warning,
      AttentionStage.blocked || AttentionStage.deletion => palette.danger,
      AttentionStage.proposal => palette.brand,
      AttentionStage.reminder =>
        _isMissedReminder ? palette.danger : palette.cyan,
      AttentionStage.unavailable => palette.textMuted,
    };
    final borderColor = row.stage == AttentionStage.unavailable
        ? palette.border
        : tone.withValues(alpha: palette.isDark ? 0.35 : 0.30);
    return Semantics(
      container: true,
      child: Container(
        key: const ValueKey('attention-row'),
        padding: const EdgeInsets.fromLTRB(16, 14, 16, 10),
        decoration: BoxDecoration(
          color: palette.surface,
          borderRadius: BorderRadius.circular(12),
          border: Border.all(color: borderColor),
        ),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Icon(_icon, size: 18, color: tone),
                const SizedBox(width: 10),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        _headline(context),
                        style: TextStyle(
                          fontSize: 12,
                          fontWeight: FontWeight.w600,
                          letterSpacing: 0.3,
                          color: palette.textMuted,
                        ),
                      ),
                      const SizedBox(height: 3),
                      Text(
                        _name,
                        maxLines: 2,
                        overflow: TextOverflow.ellipsis,
                        style: TextStyle(
                          fontSize: 14.5,
                          fontWeight: FontWeight.w600,
                          color: palette.text,
                        ),
                      ),
                      if (detail.isNotEmpty) ...[
                        const SizedBox(height: 3),
                        Text(
                          detail,
                          style: TextStyle(
                            fontSize: 12.5,
                            height: 1.45,
                            color: palette.textMuted,
                          ),
                        ),
                      ],
                    ],
                  ),
                ),
              ],
            ),
            const SizedBox(height: 8),
            Wrap(spacing: 8, runSpacing: 4, children: _actions()),
            ?review,
          ],
        ),
      ),
    );
  }
}

/// What an automation's closed failure code means, in words.
String _describeAttentionCause(String code) => switch (code) {
  '' => 'Its latest run failed.',
  'automation_tool_not_allowlisted' =>
    'It tried a tool its allowlist does not include.',
  'automation_grant_revoked' => 'A tool it relies on is no longer allowed.',
  'remote_egress_requires_interactive_consent' ||
  'remote_egress_configuration_invalid' => describeOccurrenceFailure(code),
  _ => 'Reason: $code',
};

String? _describeReminderDelivery(String deliveryStatus, String code) =>
    switch (deliveryStatus) {
      'skipped_quiet' =>
        'Channel delivery was held by your quiet switch.',
      'missed' => code.isEmpty
          ? 'Outward channel delivery missed.'
          : 'Outward channel delivery missed ($code).',
      'refused' =>
        'Outward channel delivery was refused to avoid truncating content.',
      'in_app_only' => 'In-app reminder.',
      _ => code.isEmpty ? null : 'Reason: $code',
    };

String _describeWatchCause(String code) => switch (code) {
  'http_401' => 'GitHub rejected the connection credential (HTTP 401).',
  'http_403' => 'GitHub denied access three times in a row (HTTP 403).',
  'http_404' => 'Repository not accessible three times in a row (HTTP 404).',
  'http_410' => 'Repository stream is gone (HTTP 410).',
  'connection_unavailable' =>
    'Its GitHub connection was revoked or changed; reconnect or update it.',
  'unexpected_redirect' =>
    'GitHub returned an unexpected redirect on a repository-id stream.',
  '' => 'Suspended by a source failure.',
  _ => 'Suspended ($code).',
};

/// An approval row's review: one `GetApprovalDetails` read, handed to the
/// [ApprovalCard] the chat uses, so mounting the card does not read twice.
/// Its Retry and Refresh read again, as they do in the chat, and so does a
/// refused decision, whose review may be what went stale. A delegated task's
/// approval also reads the task, so the card names who is asking.
class _ApprovalReview extends StatefulWidget {
  const _ApprovalReview({
    super.key,
    required this.row,
    required this.apiClient,
    required this.onResolved,
    required this.onStale,
    required this.onProblem,
  });

  final AttentionRow row;
  final TuringApi apiClient;
  final VoidCallback onResolved;

  /// The row may no longer be the server's: read the list again.
  final VoidCallback onStale;
  final ValueChanged<String> onProblem;

  @override
  State<_ApprovalReview> createState() => _ApprovalReviewState();
}

class _ApprovalReviewState extends State<_ApprovalReview> {
  ApprovalDetails? _first;
  String? _requester;
  bool _handedOver = false;
  bool _failed = false;
  bool _busy = false;

  @override
  void initState() {
    super.initState();
    unawaited(_read());
  }

  /// A delegated task's approval is on the task's own conversation, while
  /// its row is listed under the parent's, so only the approval and its run
  /// are compared for one.
  bool _matches(ApprovalDetails details) =>
      details.approvalId == widget.row.approvalId &&
      details.runId == widget.row.runId &&
      (widget.row.delegationId.isNotEmpty ||
          details.sessionId == widget.row.sessionId);

  Future<ApprovalDetails> _details(bool refresh) async {
    final details = await widget.apiClient.getApprovalDetails(
      widget.row.approvalId,
      refreshPreview: refresh,
    );
    if (!_matches(details)) {
      throw const TuringApiException(
        code: 'approval_unavailable',
        message: 'This approval is no longer available',
      );
    }
    return details;
  }

  Future<void> _read() async {
    setState(() {
      _failed = false;
      _first = null;
      _handedOver = false;
    });
    final requester = widget.row.delegationId.isEmpty
        ? Future<String?>.value()
        : _readRequester();
    try {
      final details = await _details(false);
      final specialist = await requester;
      if (!mounted) return;
      setState(() {
        _first = details;
        _requester = specialist;
      });
      if (details.status != 'pending') widget.onStale();
    } on Exception {
      if (!mounted) return;
      setState(() => _failed = true);
      widget.onStale();
    }
  }

  /// Who asks is context, not authority: a task that cannot be read leaves
  /// the card without a name rather than without a decision.
  Future<String?> _readRequester() async {
    try {
      final delegation = await widget.apiClient.getDelegation(
        delegationId: widget.row.delegationId,
      );
      return delegation.delegationId == widget.row.delegationId &&
              delegation.childRunId == widget.row.runId &&
              delegation.specialist.isNotEmpty
          ? delegation.specialist
          : null;
    } on Exception {
      return null;
    }
  }

  Future<ApprovalDetails> _load(bool refresh) {
    final first = _first;
    if (!refresh && !_handedOver && first != null) {
      _handedOver = true;
      return Future.value(first);
    }
    return _details(refresh);
  }

  Future<void> _decide(Future<void> Function() decision, String lead) async {
    if (_busy) return;
    setState(() => _busy = true);
    try {
      await decision();
      widget.onResolved();
    } on Exception catch (error) {
      widget.onProblem(_attentionProblem(lead, error));
      widget.onStale();
      if (mounted) {
        setState(() => _busy = false);
        unawaited(_read());
      }
      return;
    }
    if (mounted) setState(() => _busy = false);
  }

  void _approve(ApprovalDetails details) {
    if (!_matches(details) || !details.canApproveAt(DateTime.now())) return;
    unawaited(
      _decide(
        () => widget.apiClient.approveReviewedApproval(details),
        'Could not record your approval',
      ),
    );
  }

  void _deny() => unawaited(
    _decide(
      () => widget.apiClient.denyApproval(widget.row.approvalId),
      'Could not record your denial',
    ),
  );

  @override
  Widget build(BuildContext context) {
    final first = _first;
    if (_failed) {
      return _ReviewProblem(
        message: 'This approval could not be loaded.',
        onRetry: _read,
      );
    }
    if (first == null) return const _ReviewLoading();
    return ApprovalCard(
      approvalId: widget.row.approvalId,
      toolName: first.toolName,
      requester: _requester,
      loadDetails: _load,
      onApprove: _approve,
      onDeny: _deny,
      busy: _busy,
    );
  }
}

/// A consent row's review: one `GetDelegation` read for the task's card,
/// whose Allow… opens the consent dialog the chat uses.
class _ConsentReview extends StatefulWidget {
  const _ConsentReview({
    super.key,
    required this.row,
    required this.apiClient,
    required this.onResolved,
    required this.onStale,
    required this.onProblem,
  });

  final AttentionRow row;
  final TuringApi apiClient;
  final VoidCallback onResolved;
  final VoidCallback onStale;
  final ValueChanged<String> onProblem;

  @override
  State<_ConsentReview> createState() => _ConsentReviewState();
}

class _ConsentReviewState extends State<_ConsentReview> {
  Delegation? _delegation;
  bool _failed = false;
  bool _deciding = false;

  @override
  void initState() {
    super.initState();
    unawaited(_read());
  }

  Future<void> _read() async {
    setState(() {
      _failed = false;
      _delegation = null;
    });
    try {
      final delegation = await widget.apiClient.getDelegation(
        delegationId: widget.row.delegationId,
      );
      if (delegation.delegationId != widget.row.delegationId ||
          (widget.row.runId.isNotEmpty &&
              delegation.childRunId != widget.row.runId)) {
        throw const TuringApiException(
          code: 'delegation_unavailable',
          message: 'This task is no longer available',
        );
      }
      if (!mounted) return;
      setState(() => _delegation = delegation);
      if (!delegation.waitingForConsent) widget.onStale();
    } on Exception {
      if (!mounted) return;
      setState(() => _failed = true);
      widget.onStale();
    }
  }

  Future<void> _decide(Future<void> Function(Delegation) decide) async {
    final delegation = _delegation;
    if (delegation == null || _deciding) return;
    setState(() => _deciding = true);
    try {
      await decide(delegation);
    } finally {
      if (mounted) setState(() => _deciding = false);
    }
  }

  Future<void> _record(
    Delegation delegation,
    RemoteEgressConsent? consent,
  ) async {
    try {
      await widget.apiClient.decideDelegationEgress(
        delegationId: delegation.delegationId,
        consent: consent,
      );
      widget.onResolved();
    } on Exception catch (error) {
      widget.onProblem(
        _attentionProblem(
          "Could not record your decision for ${delegation.specialist}'s task",
          error,
        ),
      );
      widget.onStale();
    }
  }

  Future<void> _allow() => _decide((delegation) async {
    final RemoteEgressDisclosure disclosure;
    try {
      disclosure = await widget.apiClient.prepareDelegationEgress(
        delegationId: delegation.delegationId,
      );
    } on Exception catch (error) {
      widget.onProblem(
        _attentionProblem(
          "Could not open ${delegation.specialist}'s request",
          error,
        ),
      );
      widget.onStale();
      return;
    }
    if (!mounted) return;
    final allowed = await showRemoteEgressDialog(
      context,
      disclosure,
      requester: delegation.specialist,
    );
    if (!allowed || !mounted) return;
    await _record(
      delegation,
      RemoteEgressConsent(
        challenge: disclosure.challenge,
        acknowledgedDataCategories: disclosure.dataCategories,
      ),
    );
  });

  Future<void> _decline() => _decide((delegation) => _record(delegation, null));

  @override
  Widget build(BuildContext context) {
    final delegation = _delegation;
    if (_failed) {
      return _ReviewProblem(
        message: 'This task could not be loaded.',
        onRetry: _read,
      );
    }
    if (delegation == null) return const _ReviewLoading();
    return DelegationCard(
      delegation: delegation,
      deciding: _deciding,
      onAllowEgress: _allow,
      onDeclineEgress: _decline,
    );
  }
}

class _ProposalReview extends StatefulWidget {
  const _ProposalReview({
    super.key,
    required this.row,
    required this.apiClient,
    required this.onAccepted,
    required this.onDismissed,
    required this.onStale,
    required this.onProblem,
  });

  final AttentionRow row;
  final TuringApi apiClient;
  final ValueChanged<String> onAccepted;
  final VoidCallback onDismissed;
  final VoidCallback onStale;
  final ValueChanged<String> onProblem;

  @override
  State<_ProposalReview> createState() => _ProposalReviewState();
}

class _ProposalReviewState extends State<_ProposalReview> {
  WatchProposal? _proposal;
  String _selectedAutomationId = '';
  bool _failed = false;
  bool _submitting = false;

  @override
  void initState() {
    super.initState();
    unawaited(_read());
  }

  Future<void> _read() async {
    setState(() {
      _failed = false;
      _proposal = null;
    });
    try {
      final proposal = await widget.apiClient.getWatchProposal(
        threadId: widget.row.watchThreadId,
      );
      if (!mounted) return;
      String initialAuto = '';
      for (final m in proposal.matches) {
        if (m.startable) {
          initialAuto = m.automationId;
          break;
        }
      }
      setState(() {
        _proposal = proposal;
        _selectedAutomationId = initialAuto;
      });
    } on Exception {
      if (!mounted) return;
      setState(() => _failed = true);
      widget.onStale();
    }
  }

  Future<void> _confirmStart(WatchProposal proposal) async {
    if (_submitting) return;
    setState(() => _submitting = true);
    try {
      final result = await widget.apiClient.acceptWatchProposal(
        threadId: proposal.threadId,
        excerptRevision: proposal.excerptRevision,
        automationId: proposal.matches.isEmpty ? '' : _selectedAutomationId,
      );
      if (!mounted) return;
      widget.onAccepted(result.sessionId);
    } on Exception catch (error) {
      if (!mounted) return;
      widget.onProblem(_attentionProblem('Could not start this proposal', error));
      // Reload preview in case an edit updated excerpt_revision.
      unawaited(_read());
      widget.onStale();
    } finally {
      if (mounted) setState(() => _submitting = false);
    }
  }

  Future<void> _dismiss(WatchProposal proposal) async {
    if (_submitting) return;
    setState(() => _submitting = true);
    try {
      await widget.apiClient.dismissWatchProposal(threadId: proposal.threadId);
      if (!mounted) return;
      widget.onDismissed();
    } on Exception catch (error) {
      if (!mounted) return;
      widget.onProblem(_attentionProblem('Could not dismiss this thread', error));
      widget.onStale();
    } finally {
      if (mounted) setState(() => _submitting = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final proposal = _proposal;
    if (_failed) {
      return _ReviewProblem(
        message: 'This proposal could not be loaded.',
        onRetry: _read,
      );
    }
    if (proposal == null) return const _ReviewLoading();
    final palette = AppColors.of(context);
    final canStart =
        proposal.matches.isEmpty ||
        proposal.matches.any(
          (m) => m.startable && m.automationId == _selectedAutomationId,
        );
    return Padding(
      padding: const EdgeInsets.only(top: 10),
      child: Container(
        key: const ValueKey('proposal-review-panel'),
        padding: const EdgeInsets.all(14),
        decoration: BoxDecoration(
          color: palette.raised,
          borderRadius: BorderRadius.circular(10),
          border: Border.all(color: palette.border),
        ),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Wrap(
              spacing: 8,
              runSpacing: 4,
              children: [
                Text(
                  '${proposal.repository} (last seen) · #${proposal.issueNumber}',
                  style: TextStyle(
                    fontSize: 12.5,
                    fontWeight: FontWeight.w600,
                    color: palette.text,
                  ),
                ),
                if (proposal.authorLogin.isNotEmpty)
                  Text(
                    'by ${proposal.authorLogin}${proposal.authorIsBot ? ' [bot]' : ''}',
                    style: TextStyle(fontSize: 12.5, color: palette.textMuted),
                  ),
                if (proposal.observeOnly)
                  Text(
                    'Observe-only (edited or delayed)',
                    style: TextStyle(
                      fontSize: 12,
                      fontWeight: FontWeight.w600,
                      color: palette.warning,
                    ),
                  ),
              ],
            ),
            if (proposal.labels.isNotEmpty) ...[
              const SizedBox(height: 6),
              Text(
                'Labels: ${proposal.labels.join(', ')}',
                style: TextStyle(fontSize: 12, color: palette.textMuted),
              ),
            ],
            const SizedBox(height: 10),
            Container(
              width: double.infinity,
              padding: const EdgeInsets.all(10),
              decoration: BoxDecoration(
                color: palette.surface,
                borderRadius: BorderRadius.circular(8),
                border: Border.all(color: palette.border),
              ),
              child: SelectableText(
                proposal.excerpt.isEmpty ? '(No body text)' : proposal.excerpt,
                style: TextStyle(
                  fontSize: 13,
                  height: 1.5,
                  color: palette.text,
                ),
              ),
            ),
            if (proposal.matches.isNotEmpty) ...[
              const SizedBox(height: 10),
              Text(
                'Matched rules (runs locally without persona, profile, recall, or skills):',
                style: TextStyle(
                  fontSize: 12,
                  fontWeight: FontWeight.w600,
                  color: palette.textMuted,
                ),
              ),
              const SizedBox(height: 6),
              for (final match in proposal.matches)
                Padding(
                  padding: const EdgeInsets.only(bottom: 4),
                  child: Row(
                    children: [
                      if (match.startable)
                        ChoiceChip(
                          label: Text(match.automationName),
                          selected: _selectedAutomationId == match.automationId,
                          onSelected: _submitting
                              ? null
                              : (_) => setState(
                                  () =>
                                      _selectedAutomationId = match.automationId,
                                ),
                        )
                      else
                        Chip(
                          label: Text(
                            '${match.automationName} (blocked: ${match.unstartableReason})',
                          ),
                        ),
                    ],
                  ),
                ),
            ] else ...[
              const SizedBox(height: 8),
              Text(
                'Starts a confined local conversation with no tools, recall, persona, profile, or skills.',
                style: TextStyle(fontSize: 12, color: palette.textMuted),
              ),
            ],
            const SizedBox(height: 10),
            Wrap(
              spacing: 8,
              runSpacing: 6,
              children: [
                FilledButton(
                  key: const ValueKey('proposal-confirm-start'),
                  onPressed: (_submitting || !canStart)
                      ? null
                      : () => _confirmStart(proposal),
                  child: Text(_submitting ? 'Starting…' : 'Confirm & start'),
                ),
                OutlinedButton(
                  key: const ValueKey('proposal-dismiss-thread'),
                  onPressed: _submitting ? null : () => _dismiss(proposal),
                  child: const Text('Dismiss thread'),
                ),
              ],
            ),
          ],
        ),
      ),
    );
  }
}

/// An MCP form elicitation row's review: reads `GetElicitation` only when the
/// row is expanded and mounts [ElicitationFormCard] with explicit destination
/// disclosure.
class _ElicitationReview extends StatefulWidget {
  const _ElicitationReview({
    super.key,
    required this.row,
    required this.apiClient,
    required this.onResolved,
    required this.onStale,
    required this.onProblem,
  });

  final AttentionRow row;
  final TuringApi apiClient;
  final VoidCallback onResolved;
  final VoidCallback onStale;
  final ValueChanged<String> onProblem;

  @override
  State<_ElicitationReview> createState() => _ElicitationReviewState();
}

class _ElicitationReviewState extends State<_ElicitationReview> {
  McpElicitationRequest? _request;
  bool _failed = false;
  bool _busy = false;

  @override
  void initState() {
    super.initState();
    unawaited(_read());
  }

  Future<void> _read({bool preserveCurrent = false}) async {
    if (!preserveCurrent) {
      setState(() {
        _failed = false;
        _request = null;
      });
    }
    try {
      final fetched = await widget.apiClient.getElicitation(
        elicitationId: widget.row.elicitationId,
      );
      if (fetched.elicitationId != widget.row.elicitationId) {
        throw const TuringApiException(
          code: 'elicitation_unavailable',
          message: 'This input request is no longer available',
        );
      }
      if (!mounted) return;
      if (!fetched.isPending) {
        setState(() => _request = fetched);
        widget.onStale();
        return;
      }
      if (!preserveCurrent || _request == null) {
        setState(() {
          _failed = false;
          _request = fetched;
        });
      }
    } on Exception {
      if (!mounted) return;
      if (!preserveCurrent || _request == null) {
        setState(() => _failed = true);
      }
      widget.onStale();
    }
  }

  Future<void> _submit(
    Map<String, Map<String, dynamic>> answers,
    bool egressAcknowledged,
  ) async {
    if (_busy) return;
    final isUrlMode = _request?.isUrlMode ?? false;
    setState(() => _busy = true);
    try {
      await widget.apiClient.submitElicitationResponse(
        elicitationId: widget.row.elicitationId,
        answers: isUrlMode ? const {} : answers,
        egressAcknowledged: egressAcknowledged,
        urlCompleted: isUrlMode,
      );
      widget.onResolved();
    } on Exception catch (error) {
      widget.onProblem(
        _attentionProblem(
          isUrlMode
              ? 'Could not confirm external browser completion'
              : 'Could not submit your form answers',
          error,
        ),
      );
      widget.onStale();
      if (mounted) {
        setState(() => _busy = false);
        // Keep the current ElicitationFormCard mounted so validation or
        // transient submit errors never erase the user's typed answers.
        unawaited(_read(preserveCurrent: true));
      }
      return;
    }
    if (mounted) setState(() => _busy = false);
  }

  Future<void> _decline() async {
    if (_busy) return;
    setState(() => _busy = true);
    try {
      await widget.apiClient.declineElicitation(
        elicitationId: widget.row.elicitationId,
      );
      widget.onResolved();
    } on Exception catch (error) {
      widget.onProblem(
        _attentionProblem('Could not decline this input request', error),
      );
      widget.onStale();
      if (mounted) {
        setState(() => _busy = false);
        unawaited(_read(preserveCurrent: true));
      }
      return;
    }
    if (mounted) setState(() => _busy = false);
  }

  @override
  Widget build(BuildContext context) {
    final l10n = Localizations.of<AppLocalizations>(context, AppLocalizations);
    final request = _request;
    if (_failed) {
      return _ReviewProblem(
        message:
            l10n?.elicitationLoadError ??
            'This input request could not be loaded.',
        onRetry: _read,
      );
    }
    if (request == null) return const _ReviewLoading();
    return ElicitationFormCard(
      request: request,
      embedded: true,
      busy: _busy,
      onSubmit: _submit,
      onDecline: _decline,
    );
  }
}

/// Reads `GetSkillProposal` only when a pending skill candidate/improvement
/// Needs-you row is expanded, then mounts [SkillProposalReviewPanel].
class _SkillProposalAttentionReview extends StatefulWidget {
  const _SkillProposalAttentionReview({
    super.key,
    required this.row,
    required this.apiClient,
    required this.onResolved,
    required this.onStale,
    required this.onProblem,
  });

  final AttentionRow row;
  final TuringApi apiClient;
  final VoidCallback onResolved;
  final VoidCallback onStale;
  final ValueChanged<String> onProblem;

  @override
  State<_SkillProposalAttentionReview> createState() =>
      _SkillProposalAttentionReviewState();
}

class _SkillProposalAttentionReviewState
    extends State<_SkillProposalAttentionReview> {
  SkillProposal? _proposal;
  bool _failed = false;

  @override
  void initState() {
    super.initState();
    unawaited(_read());
  }

  Future<void> _read() async {
    setState(() {
      _failed = false;
      _proposal = null;
    });
    try {
      final fetched = await widget.apiClient.getSkillProposal(
        proposalId: widget.row.skillProposalId,
      );
      if (!mounted) return;
      if (fetched.status != SkillProposalStatus.pending) {
        setState(() => _proposal = fetched);
        widget.onStale();
        return;
      }
      setState(() => _proposal = fetched);
    } on Exception {
      if (!mounted) return;
      setState(() => _failed = true);
      widget.onStale();
    }
  }

  @override
  Widget build(BuildContext context) {
    final proposal = _proposal;
    if (_failed) {
      return _ReviewProblem(
        message: 'This skill proposal could not be loaded.',
        onRetry: _read,
      );
    }
    if (proposal == null) return const _ReviewLoading();
    final palette = AppColors.of(context);
    return Container(
      padding: const EdgeInsets.all(12),
      decoration: BoxDecoration(
        color: palette.raised,
        borderRadius: BorderRadius.circular(10),
        border: Border.all(color: palette.border),
      ),
      child: SkillProposalReviewPanel(
        proposal: proposal,
        apiClient: widget.apiClient,
        onAccepted: (_) => widget.onResolved(),
        onRejected: widget.onResolved,
        onProblem: widget.onProblem,
      ),
    );
  }
}

class _ToolCandidateReview extends StatefulWidget {
  const _ToolCandidateReview({
    super.key,
    required this.row,
    required this.apiClient,
    required this.onResolved,
    required this.onStale,
    required this.onProblem,
  });

  final AttentionRow row;
  final TuringApi apiClient;
  final VoidCallback onResolved;
  final VoidCallback onStale;
  final ValueChanged<String> onProblem;

  @override
  State<_ToolCandidateReview> createState() => _ToolCandidateReviewState();
}

class _ToolCandidateReviewState extends State<_ToolCandidateReview> {
  ToolCandidate? _candidate;
  bool _loading = true;
  bool _acting = false;
  bool _failed = false;

  @override
  void initState() {
    super.initState();
    unawaited(_load());
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _failed = false;
    });
    try {
      final candidate = await widget.apiClient.getToolCandidate(
        candidateId: widget.row.toolCandidateId,
      );
      if (!mounted) return;
      setState(() {
        _candidate = candidate;
        _loading = false;
      });
    } on Exception {
      if (!mounted) return;
      setState(() {
        _loading = false;
        _failed = true;
      });
    }
  }

  Future<void> _decide(bool approve) async {
    final candidate = _candidate;
    if (_acting || candidate == null) return;
    setState(() => _acting = true);
    try {
      if (approve) {
        await widget.apiClient.approveToolCandidate(
          candidateId: candidate.candidateId,
          sourceSha256: candidate.sourceSha256,
        );
      } else {
        await widget.apiClient.rejectToolCandidate(
          candidateId: candidate.candidateId,
          sourceSha256: candidate.sourceSha256,
        );
      }
      if (!mounted) return;
      widget.onResolved();
    } on Exception catch (error) {
      if (!mounted) return;
      widget.onProblem(
        _attentionProblem(
          approve
              ? 'Could not approve the tool candidate'
              : 'Could not reject the tool candidate',
          error,
        ),
      );
      widget.onStale();
    } finally {
      if (mounted) setState(() => _acting = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    if (_loading) return const _ReviewLoading();
    final candidate = _candidate;
    if (_failed || candidate == null) {
      return _ReviewProblem(
        message: 'Could not load this tool candidate.',
        onRetry: _load,
      );
    }
    final palette = AppColors.of(context);
    final monoStyle = TextStyle(
      fontFamily: 'Menlo',
      fontFamilyFallback: const ['monospace'],
      fontSize: 12,
      height: 1.45,
      color: palette.text,
    );
    return Padding(
      key: Key('needsYouToolCandidateReview_${candidate.candidateId}'),
      padding: const EdgeInsets.only(top: 10),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            '${candidate.toolName} · ${candidate.runtimeLabel} · timeout ${candidate.timeoutMs} ms · output <= ${candidate.maxOutputBytes} B',
            style: monoStyle.copyWith(color: palette.cyan),
          ),
          const SizedBox(height: 4),
          SelectableText(
            'SHA-256: ${candidate.sourceSha256}',
            style: monoStyle.copyWith(fontSize: 11.5, color: palette.textMuted),
          ),
          const SizedBox(height: 6),
          Text(
            candidate.description,
            style: TextStyle(fontSize: 13, color: palette.textMuted),
          ),
          const SizedBox(height: 6),
          Text(
            candidate.declaredEnv.isEmpty
                ? 'Declared env: scrubbed (empty)'
                : 'Declared env: ${candidate.declaredEnv.join(", ")}',
            style: monoStyle.copyWith(fontSize: 11.5, color: palette.textMuted),
          ),
          if (candidate.inputSchemaJson.isNotEmpty) ...[
            const SizedBox(height: 6),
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
              padding: const EdgeInsets.all(8),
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
          if (candidate.scanFindings.isNotEmpty) ...[
            const SizedBox(height: 8),
            for (final f in candidate.scanFindings)
              Text(
                'L${f.line} [${f.severity.name.toUpperCase()}] ${f.code}: ${f.message}',
                style: TextStyle(
                  fontSize: 12,
                  color: f.severity == XToolScanSeverity.high
                      ? palette.danger
                      : palette.warning,
                ),
              ),
          ],
          if (candidate.sourceDiff.isNotEmpty) ...[
            const SizedBox(height: 8),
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
          ],
          const SizedBox(height: 10),
          Wrap(
            spacing: 8,
            runSpacing: 8,
            children: [
              FilledButton(
                key: Key('needsYouApproveToolCandidate_${candidate.candidateId}'),
                onPressed: _acting ? null : () => _decide(true),
                child: const Text('Approve revision'),
              ),
              OutlinedButton(
                key: Key('needsYouRejectToolCandidate_${candidate.candidateId}'),
                onPressed: _acting ? null : () => _decide(false),
                child: const Text('Reject'),
              ),
            ],
          ),
        ],
      ),
    );
  }
}

class _ReviewLoading extends StatelessWidget {
  const _ReviewLoading();

  @override
  Widget build(BuildContext context) => const Padding(
    padding: EdgeInsets.symmetric(vertical: 12),
    child: SizedBox.square(
      dimension: 20,
      child: CircularProgressIndicator(strokeWidth: 2),
    ),
  );
}

class _ReviewProblem extends StatelessWidget {
  const _ReviewProblem({required this.message, required this.onRetry});

  final String message;
  final VoidCallback onRetry;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.only(top: 8),
    child: Row(
      children: [
        Expanded(child: Text(message)),
        TextButton(onPressed: onRetry, child: const Text('Try again')),
      ],
    ),
  );
}
