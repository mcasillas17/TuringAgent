import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../l10n/audit_localizations.dart';
import '../../l10n/generated/app_localizations.dart';
import '../../l10n/memory_localizations.dart';
import '../../models/audit.dart';
import '../../networking/api_client.dart';
import 'learning_journey_model.dart';
import 'learning_journey_screen.dart';
import 'workspace_pages.dart';

const List<String> _knownAuditActions = [
  'tool.call.before',
  'tool.call.after',
  'approval.requested',
  'approval.approved',
  'approval.denied',
  'approval.consumed',
  'approval.expired',
  'egress.consent.recorded',
  'automation.tool.blocked',
  'automation.remote_egress_blocked',
  'automation.routing_unavailable',
  'automation.blocked.database_locked',
  'unattended.quiet.changed',
  'watch.created',
  'watch.updated',
  'watch.enabled',
  'watch.disabled',
  'watch.mode.changed',
  'watch.auto.enabled',
  'watch.resumed',
  'watch.deleted',
  'watch.suspended',
  'watch.proposal.accepted',
  'watch.proposal.dismissed',
  'watch.thread.rewatched',
  'watch.thread.detached',
  'watch.thread.session_full',
  'integration.connected',
  'integration.revoked',
  'integration.deleted',
  'integration.oauth_client.registered',
  'integration.oauth_client.revoked',
  'integration.oauth_client.deleted',
  'integration.oauth.auth_started',
  'integration.oauth.authorized',
  'integration.credential.rotated',
  'connector.source_deleted',
  'mcp.server.registered',
  'mcp.server.enabled',
  'mcp.server.disabled',
  'mcp.server.deleted',
  'mcp.server.tool_policy_changed',
  'mcp.server.token_rotated',
  'mcp.server.token_cleared',
  'mcp.server.headers_updated',
  'mcp.server.headers_cleared',
  'mcp.server.oauth_updated',
  'mcp.server.oauth_cleared',
  'mcp.server.reimported',
  'mcp.catalog.imported',
  'mcp.operation.started',
  'mcp.operation.updated',
  'mcp.operation.cancel_requested',
  'mcp.operation.finished',
  'mcp.elicitation.requested',
  'mcp.elicitation.submitted',
  'mcp.elicitation.declined',
  'mcp.elicitation.refused',
  'inbound_mcp.client.created',
  'inbound_mcp.client.scopes_updated',
  'inbound_mcp.client.token_rotated',
  'inbound_mcp.client.revoked',
  'inbound_mcp.client.deleted',
  'inbound_mcp.client.egress_policy_updated',
  'inbound_mcp.auth.failed',
  'inbound_mcp.origin.rejected',
  'inbound_mcp.tool.called',
  'inbound_mcp.tool.denied',
  'inbound_mcp.task.read',
  'inbound_mcp.task.denied',
  'inbound_mcp.task.cancelled',
  'inbound_mcp.oauth.dcr_rejected',
  'inbound_mcp.oauth.client_registered',
  'inbound_mcp.oauth.authorize_rate_limited',
  'inbound_mcp.oauth.authorize_requested',
  'inbound_mcp.oauth.authorize_approved',
  'inbound_mcp.oauth.authorize_denied',
  'inbound_mcp.oauth.token_rejected',
  'inbound_mcp.oauth.token_issued',
  'inbound_mcp.oauth.token_refreshed',
  'inbound_mcp.oauth.refresh_reuse_detected',
  'inbound_mcp.oauth.token_revoked',
  'inbound_mcp.subscription.created',
  'inbound_mcp.subscription.revoked',
  'inbound_mcp.event.delivered',
  'inbound_mcp.event.delivery_failed',
  'inbound_a2a.peer.created',
  'inbound_a2a.peer.policy_updated',
  'inbound_a2a.peer.token_rotated',
  'inbound_a2a.peer.revoked',
  'inbound_a2a.peer.deleted',
  'inbound_a2a.origin.rejected',
  'inbound_a2a.auth.failed',
  'inbound_a2a.rate_limited',
  'inbound_a2a.denied',
  'inbound_a2a.card.read',
  'inbound_a2a.task.submitted',
  'inbound_a2a.task.read',
  'inbound_a2a.task.cancelled',
  'blind_relay.connected',
  'blind_relay.outage',
  'blind_relay.envelope.rejected',
  'blind_relay.peer.revoked',
  'channel.binding.created',
  'channel.binding.tokens_rotated',
  'channel.binding.revoked',
  'channel.binding.deleted',
  'channel.inbound.accepted',
  'channel.inbound.rejected',
  'channel.delivery.sent',
  'channel.delivery.dropped',
  'channel.delivery.gone',
  'channel.delivery.uncertain',
  'webhook.created',
  'webhook.revoked',
  'webhook.deleted',
  'webhook.triggered',
  'a2a.peer.registered',
  'a2a.peer.enabled',
  'a2a.peer.disabled',
  'a2a.peer.card_refreshed',
  'a2a.peer.credential_rotated',
  'a2a.peer.credential_cleared',
  'a2a.peer.deleted',
  'team.delegate',
  'team.ask',
  'team.handoff.completed',
  'team.handoff.failed',
  'team.profile.saved',
  'skill.import.staged',
  'skill.import.installed',
  'skill.import.discarded',
  'skill.import.rolled_back',
  'skill.document.saved',
  'skill.catalog.staged',
  'skill.proposal.created',
  'skill.proposal.accepted',
  'skill.proposal.rejected',
  'skill.proposal.rolled_back',
  'xtool.candidate.created',
  'xtool.candidate.proposed',
  'xtool.candidate.updated',
  'xtool.candidate.approved',
  'xtool.candidate.rejected',
  'xtool.candidate.enabled',
  'xtool.candidate.disabled',
  'xtool.candidate.deleted',
  'xtool.executed',
  'retention.sweep.completed',
  'database.encryption.migrated',
  'database.encryption.rolled_back',
  'database.key.rotated',
  'database.legacy_skill_recovery.dropped',
  'database.key_loss.recovered',
  'database.retired',
  'database.backup.created',
  'database.predecessor.destroyed',
  'voice.transcribed',
  'voice.synthesized',
  'attachment.uploaded',
  'attachment.deleted',
  'attachment.expired',
  'attachment.cleanup.failed',
  'reminder.created',
  'reminder.updated',
  'reminder.snoozed',
  'reminder.completed',
  'reminder.cancelled',
  'reminder.deleted',
  'local_import.committed',
  'local_import.item_promoted',
  'local_import.rolled_back',
  'server.settings.updated',
  'memory.enabled_changed',
  'memory.auto_extract.changed',
  'memory.persona.saved',
  'memory.profile.saved',
  'memory.tool.proposed',
  'memory.candidate.extracted',
  'memory.candidate.expired',
  'memory.candidate.promoted',
  'memory.candidate.rejected',
  'memory.candidate.withdrawn',
  'memory.candidate.profile_apply_reset',
  'memory.profile.applied',
  'memory.note.indexed',
  'memory.note.superseded',
  'memory.note.reverted',
  'memory.note.deleted',
  'memory.note.withdrawn',
  'memory.note.removed',
  'memory.note.refs_rewritten',
  'memory.candidate.orphan_removed',
  'memory.reservation.bound',
  'memory.reservation.released',
  'memory.sensitivity.changed',
  'memory.sensitivity.override_set',
  'memory.sensitivity.override_revoked',
  'memory.sensitivity.override_used',
  'memory.session_settings.changed',
  'message.deleted',
  'session.summary.saved',
  'session.summary.invalidated',
  'session.deleted',
  'session.routed',
  'session.unrouted',
  'agent_harness.created',
  'agent_harness.updated',
  'agent_harness.deleted',
  'session.agent_harness.set',
  'session.agent_harness.cleared',
  'session.local_engine.set',
  'session.local_engine.cleared',
  'session.artifact.cleanup.failed',
  'session.vault_artifact.cleanup.failed',
  'device.paired',
  'device.token.issued',
  'device.revoked',
  'run.cancel',
  'auth.failed',
];

const List<String> _baseActorTypes = [
  'client',
  'device',
  'runtime',
  'automation',
  'mcp',
  'channel-gateway',
  'system',
];

const Set<String> _dangerAuditActions = {
  'approval.denied',
  'auth.failed',
  'inbound_mcp.auth.failed',
  'inbound_mcp.origin.rejected',
  'inbound_mcp.tool.denied',
  'inbound_mcp.task.denied',
  'inbound_mcp.oauth.dcr_rejected',
  'inbound_mcp.oauth.authorize_rate_limited',
  'inbound_mcp.oauth.authorize_denied',
  'inbound_mcp.oauth.token_rejected',
  'inbound_mcp.oauth.refresh_reuse_detected',
  'inbound_mcp.event.delivery_failed',
  'inbound_a2a.origin.rejected',
  'inbound_a2a.auth.failed',
  'inbound_a2a.rate_limited',
  'inbound_a2a.denied',
  'blind_relay.outage',
  'blind_relay.envelope.rejected',
  'channel.inbound.rejected',
  'channel.delivery.gone',
  'automation.tool.blocked',
  'automation.remote_egress_blocked',
  'automation.routing_unavailable',
  'automation.blocked.database_locked',
  'mcp.elicitation.refused',
  'watch.suspended',
  'team.handoff.failed',
  'database.retired',
  'attachment.cleanup.failed',
  'session.artifact.cleanup.failed',
  'session.vault_artifact.cleanup.failed',
};

const Set<String> _warningAuditActions = {
  'egress.consent.recorded',
  'unattended.quiet.changed',
  'watch.disabled',
  'watch.auto.enabled',
  'watch.deleted',
  'watch.proposal.dismissed',
  'watch.thread.detached',
  'watch.thread.session_full',
  'device.revoked',
  'inbound_mcp.client.revoked',
  'inbound_mcp.client.deleted',
  'inbound_mcp.client.egress_policy_updated',
  'inbound_mcp.task.cancelled',
  'inbound_mcp.oauth.authorize_requested',
  'inbound_mcp.oauth.token_revoked',
  'inbound_mcp.subscription.revoked',
  'inbound_a2a.peer.revoked',
  'inbound_a2a.peer.deleted',
  'inbound_a2a.task.cancelled',
  'blind_relay.peer.revoked',
  'channel.binding.revoked',
  'channel.binding.deleted',
  'channel.delivery.dropped',
  'channel.delivery.uncertain',
  'mcp.operation.cancel_requested',
  'mcp.elicitation.requested',
  'mcp.elicitation.declined',
  'webhook.revoked',
  'webhook.deleted',
  'a2a.peer.disabled',
  'a2a.peer.deleted',
  'a2a.peer.credential_cleared',
  'mcp.server.headers_cleared',
  'mcp.server.oauth_cleared',
  'memory.note.superseded',
  'memory.note.reverted',
  'memory.note.deleted',
  'memory.auto_extract.changed',
  'memory.candidate.expired',
  'memory.session_settings.changed',
  'message.deleted',
  'session.summary.invalidated',
  'skill.import.discarded',
  'skill.import.rolled_back',
  'skill.proposal.created',
  'skill.proposal.rejected',
  'skill.proposal.rolled_back',
  'xtool.candidate.created',
  'xtool.candidate.proposed',
  'xtool.candidate.updated',
  'xtool.candidate.rejected',
  'xtool.candidate.disabled',
  'xtool.candidate.deleted',
  'database.encryption.rolled_back',
  'database.legacy_skill_recovery.dropped',
  'database.key_loss.recovered',
  'database.predecessor.destroyed',
  'attachment.deleted',
  'attachment.expired',
  'reminder.snoozed',
  'reminder.cancelled',
  'reminder.deleted',
  'integration.oauth_client.revoked',
  'integration.oauth_client.deleted',
  'integration.oauth.auth_started',
  'connector.source_deleted',
  'local_import.rolled_back',
  'agent_harness.deleted',
  'session.agent_harness.cleared',
  'session.local_engine.cleared',
  'server.settings.updated',
};

const Set<String> _successAuditActions = {
  'tool.call.after',
  'integration.connected',
  'integration.oauth_client.registered',
  'integration.oauth.authorized',
  'integration.credential.rotated',
  'mcp.server.registered',
  'mcp.server.enabled',
  'mcp.server.headers_updated',
  'mcp.server.oauth_updated',
  'mcp.catalog.imported',
  'mcp.operation.started',
  'mcp.operation.finished',
  'mcp.elicitation.submitted',
  'watch.created',
  'watch.updated',
  'watch.enabled',
  'watch.mode.changed',
  'watch.resumed',
  'watch.proposal.accepted',
  'watch.thread.rewatched',
  'team.delegate',
  'team.handoff.completed',
  'inbound_mcp.client.created',
  'inbound_mcp.client.scopes_updated',
  'inbound_mcp.client.token_rotated',
  'inbound_mcp.oauth.client_registered',
  'inbound_mcp.oauth.authorize_approved',
  'inbound_mcp.oauth.token_issued',
  'inbound_mcp.oauth.token_refreshed',
  'inbound_mcp.task.read',
  'inbound_mcp.subscription.created',
  'inbound_mcp.event.delivered',
  'inbound_mcp.tool.called',
  'inbound_a2a.peer.created',
  'inbound_a2a.peer.policy_updated',
  'inbound_a2a.peer.token_rotated',
  'inbound_a2a.card.read',
  'inbound_a2a.task.submitted',
  'inbound_a2a.task.read',
  'blind_relay.connected',
  'channel.binding.created',
  'channel.binding.tokens_rotated',
  'channel.inbound.accepted',
  'channel.delivery.sent',
  'memory.candidate.extracted',
  'session.summary.saved',
  'team.ask',
  'team.profile.saved',
  'skill.import.staged',
  'skill.import.installed',
  'skill.document.saved',
  'skill.catalog.staged',
  'skill.proposal.accepted',
  'xtool.candidate.approved',
  'xtool.candidate.enabled',
  'xtool.executed',
  'retention.sweep.completed',
  'database.encryption.migrated',
  'database.key.rotated',
  'database.backup.created',
  'voice.transcribed',
  'voice.synthesized',
  'attachment.uploaded',
  'reminder.created',
  'reminder.updated',
  'reminder.completed',
  'local_import.committed',
  'local_import.item_promoted',
  'agent_harness.created',
  'agent_harness.updated',
  'session.agent_harness.set',
  'session.local_engine.set',
  'webhook.created',
  'webhook.triggered',
  'a2a.peer.registered',
  'a2a.peer.enabled',
  'a2a.peer.card_refreshed',
  'a2a.peer.credential_rotated',
  'device.paired',
};

const TextStyle _monoStyle = TextStyle(
  fontFamily: 'Menlo',
  fontFamilyFallback: ['monospace'],
  fontSize: 12.5,
);

const List<FontFeature> _tabularFigures = [FontFeature.tabularFigures()];

enum _AuditTimePreset { all, last24h, last7d, last30d, custom }

enum _AuditValidationError { format, range }

@immutable
class _FrozenAuditQuery {
  const _FrozenAuditQuery({
    this.correlationId,
    this.action,
    this.createdAtStart,
    this.createdAtEnd,
    required this.order,
  });

  final String? correlationId;
  final String? action;
  final DateTime? createdAtStart;
  final DateTime? createdAtEnd;
  final AuditOrder order;

  bool get hasServerFilters =>
      correlationId != null ||
      action != null ||
      createdAtStart != null ||
      createdAtEnd != null;
}

/// Parses a user-entered UTC bound (`YYYY-MM-DD`, `YYYY-MM-DD HH:MM`,
/// `YYYY-MM-DD HH:MM:SS`, or RFC3339/ISO-8601) into a UTC [DateTime].
@visibleForTesting
DateTime? parseAuditUtcBound(String raw) {
  final trimmed = raw.trim();
  if (trimmed.isEmpty) return null;
  final dateOnly = RegExp(r'^(\d{4})-(\d{2})-(\d{2})$').firstMatch(trimmed);
  if (dateOnly != null) {
    return _strictUtcDateTime(
      int.parse(dateOnly.group(1)!),
      int.parse(dateOnly.group(2)!),
      int.parse(dateOnly.group(3)!),
    );
  }
  final dateTime = RegExp(
    r'^(\d{4})-(\d{2})-(\d{2})[ T](\d{2}):(\d{2})(?::(\d{2}))?$',
  ).firstMatch(trimmed);
  if (dateTime != null) {
    return _strictUtcDateTime(
      int.parse(dateTime.group(1)!),
      int.parse(dateTime.group(2)!),
      int.parse(dateTime.group(3)!),
      int.parse(dateTime.group(4)!),
      int.parse(dateTime.group(5)!),
      dateTime.group(6) == null ? 0 : int.parse(dateTime.group(6)!),
    );
  }
  final zoned = RegExp(
    r'^(\d{4})-(\d{2})-(\d{2})[Tt ](\d{2}):(\d{2})(?::(\d{2})(?:\.(\d{1,9}))?)?(Z|z|[+-]\d{2}:\d{2})$',
  ).firstMatch(trimmed);
  if (zoned == null) return null;
  final validated = _strictUtcDateTime(
    int.parse(zoned.group(1)!),
    int.parse(zoned.group(2)!),
    int.parse(zoned.group(3)!),
    int.parse(zoned.group(4)!),
    int.parse(zoned.group(5)!),
    zoned.group(6) == null ? 0 : int.parse(zoned.group(6)!),
  );
  if (validated == null) return null;
  final offset = zoned.group(8)!;
  if (offset != 'Z' && offset != 'z') {
    final offHour = int.parse(offset.substring(1, 3));
    final offMin = int.parse(offset.substring(4, 6));
    if (offHour > 23 || offMin > 59) return null;
  }
  return DateTime.tryParse(trimmed)?.toUtc();
}

DateTime? _strictUtcDateTime(
  int year,
  int month,
  int day, [
  int hour = 0,
  int minute = 0,
  int second = 0,
]) {
  if (month < 1 ||
      month > 12 ||
      day < 1 ||
      day > 31 ||
      hour < 0 ||
      hour > 23 ||
      minute < 0 ||
      minute > 59 ||
      second < 0 ||
      second > 59) {
    return null;
  }
  final parsed = DateTime.utc(year, month, day, hour, minute, second);
  if (parsed.year != year || parsed.month != month || parsed.day != day) {
    return null;
  }
  return parsed;
}

String _formatDatePart(DateTime utc) =>
    '${utc.year.toString().padLeft(4, '0')}-'
    '${utc.month.toString().padLeft(2, '0')}-'
    '${utc.day.toString().padLeft(2, '0')}';

String _formatTimePart(DateTime utc) =>
    '${utc.hour.toString().padLeft(2, '0')}:'
    '${utc.minute.toString().padLeft(2, '0')}:'
    '${utc.second.toString().padLeft(2, '0')}';

String _formatPickerBound(DateTime utc) =>
    '${_formatDatePart(utc)} '
    '${utc.hour.toString().padLeft(2, '0')}:'
    '${utc.minute.toString().padLeft(2, '0')}';

String _formatAuditTimestamp(AppLocalizations l10n, DateTime? when) {
  if (when == null) return l10n.auditValueUnavailable;
  final utc = when.toUtc();
  return l10n.auditTimestampUtc(_formatDatePart(utc), _formatTimePart(utc));
}

String _formatAuditDuration(AppLocalizations l10n, int milliseconds) {
  if (milliseconds < 1000) return l10n.auditDurationMs(milliseconds);
  final seconds = milliseconds / 1000;
  if (seconds < 10) return l10n.auditDurationSeconds(seconds.toStringAsFixed(1));
  if (seconds < 60) return l10n.auditDurationSeconds('${seconds.round()}');
  final minutes = seconds / 60;
  return l10n.auditDurationMinutes(minutes.toStringAsFixed(1));
}

/// Read-only viewer for the backend's redacted `AuditService` trail.
class AuditPage extends StatefulWidget {
  const AuditPage({
    super.key,
    required this.apiClient,
    this.clock,
    this.initialCorrelationId,
  });

  final TuringApi apiClient;

  /// Injectable clock for relative time-window presets (`Last 24h`, `Last 7d`,
  /// `Last 30d`). Defaults to [DateTime.now].
  final DateTime Function()? clock;

  /// Optional AUD-001 correlation ID (e.g. a delegation's parent run ID) to
  /// pre-filter the audit trail when opened from a task card or transcript.
  final String? initialCorrelationId;

  @override
  State<AuditPage> createState() => _AuditPageState();
}

class _AuditPageState extends State<AuditPage> {
  static const int _pageSize = 50;

  final TextEditingController _actionController = TextEditingController();
  final TextEditingController _correlationController = TextEditingController();
  final TextEditingController _startController = TextEditingController();
  final TextEditingController _endController = TextEditingController();

  final GlobalKey _validationKey = GlobalKey();
  _AuditTimePreset _timePreset = _AuditTimePreset.all;
  _AuditTimePreset _appliedTimePreset = _AuditTimePreset.all;
  AuditOrder _order = AuditOrder.descending;
  String? _actorFilter;

  /// Exact query frozen when page 1 was issued, reused verbatim on every
  /// `Load more` call so server-side cursor MAC fingerprints stay valid even
  /// under relative time presets.
  _FrozenAuditQuery _activeQuery = const _FrozenAuditQuery(
    order: AuditOrder.descending,
  );

  List<AuditEntry> _entries = const [];
  String? _nextCursor;
  bool _loading = true;
  bool _loadingMore = false;
  bool _unsupported = false;
  Object? _error;
  Object? _loadMoreError;
  _AuditValidationError? _validationError;
  final Set<String> _expandedKeys = {};

  /// Guards against stale in-flight responses overwriting or appending after
  /// filters change or Refresh runs.
  int _generation = 0;

  DateTime _nowUtc() => (widget.clock?.call() ?? DateTime.now()).toUtc();

  @override
  void initState() {
    super.initState();
    final initial = widget.initialCorrelationId?.trim();
    if (initial != null && initial.isNotEmpty) {
      _correlationController.text = initial;
      _activeQuery = _FrozenAuditQuery(
        correlationId: initial,
        order: _order,
      );
    }
    _loadFirstPage();
  }

  @override
  void didUpdateWidget(covariant AuditPage oldWidget) {
    super.didUpdateWidget(oldWidget);
    final next = widget.initialCorrelationId?.trim();
    final prev = oldWidget.initialCorrelationId?.trim();
    if (next != null && next.isNotEmpty && next != prev) {
      _filterByCorrelation(next);
    }
  }

  @override
  void dispose() {
    _actionController.dispose();
    _correlationController.dispose();
    _startController.dispose();
    _endController.dispose();
    super.dispose();
  }

  bool get _hasAnyFilter =>
      _actionController.text.trim().isNotEmpty ||
      _correlationController.text.trim().isNotEmpty ||
      _timePreset != _AuditTimePreset.all ||
      _order != AuditOrder.descending ||
      _actorFilter != null;

  void _reportValidationError(_AuditValidationError error) {
    setState(() => _validationError = error);
    WidgetsBinding.instance.addPostFrameCallback((_) {
      final ctx = _validationKey.currentContext;
      if (ctx != null && mounted) {
        Scrollable.ensureVisible(
          ctx,
          duration: const Duration(milliseconds: 180),
          alignment: 0.2,
        );
      }
    });
  }

  _FrozenAuditQuery? _buildQuery({
    String? actionOverride,
    String? correlationOverride,
    AuditOrder? orderOverride,
    _AuditTimePreset? presetOverride,
  }) {
    final actionText = (actionOverride ?? _actionController.text).trim();
    final correlationText =
        (correlationOverride ?? _correlationController.text).trim();
    final preset = presetOverride ?? _timePreset;
    final order = orderOverride ?? _order;
    DateTime? start;
    DateTime? end;

    switch (preset) {
      case _AuditTimePreset.all:
        break;
      case _AuditTimePreset.last24h:
        start = _nowUtc().subtract(const Duration(hours: 24));
      case _AuditTimePreset.last7d:
        start = _nowUtc().subtract(const Duration(days: 7));
      case _AuditTimePreset.last30d:
        start = _nowUtc().subtract(const Duration(days: 30));
      case _AuditTimePreset.custom:
        final rawStart = _startController.text.trim();
        final rawEnd = _endController.text.trim();
        if (rawStart.isNotEmpty) {
          start = parseAuditUtcBound(rawStart);
          if (start == null) {
            _reportValidationError(_AuditValidationError.format);
            return null;
          }
        }
        if (rawEnd.isNotEmpty) {
          end = parseAuditUtcBound(rawEnd);
          if (end == null) {
            _reportValidationError(_AuditValidationError.format);
            return null;
          }
        }
        if (start != null && end != null && !start.isBefore(end)) {
          _reportValidationError(_AuditValidationError.range);
          return null;
        }
    }

    return _FrozenAuditQuery(
      correlationId: correlationText.isEmpty ? null : correlationText,
      action: actionText.isEmpty ? null : actionText,
      createdAtStart: start,
      createdAtEnd: end,
      order: order,
    );
  }

  Future<void> _executeFirstPage(
    _FrozenAuditQuery query, {
    required _AuditTimePreset appliedPreset,
  }) async {
    final generation = ++_generation;
    setState(() {
      _activeQuery = query;
      _appliedTimePreset = appliedPreset;
      _loading = true;
      _loadingMore = false;
      _unsupported = false;
      _error = null;
      _loadMoreError = null;
      _validationError = null;
      _expandedKeys.clear();
    });

    try {
      final page = await widget.apiClient.listAuditEntries(
        correlationId: query.correlationId,
        action: query.action,
        createdAtStart: query.createdAtStart,
        createdAtEnd: query.createdAtEnd,
        order: query.order,
        limit: _pageSize,
      );
      if (!mounted || generation != _generation) return;
      setState(() {
        _entries = page.entries;
        _nextCursor = page.nextCursor;
        _loading = false;
      });
    } catch (error) {
      if (!mounted || generation != _generation) return;
      final isUnsupported =
          error is TuringApiException &&
          (error.code == 'audit_unsupported' || error.code == 'unimplemented');
      setState(() {
        _entries = const [];
        _nextCursor = null;
        _loading = false;
        _unsupported = isUnsupported;
        _error = isUnsupported ? null : error;
      });
    }
  }

  Future<void> _loadFirstPage() async {
    final query = _buildQuery();
    if (query == null) return;
    await _executeFirstPage(query, appliedPreset: _timePreset);
  }

  /// Refreshes the currently applied query without adopting unsubmitted draft
  /// text in the filter fields. Relative time presets slide forward to now.
  Future<void> _refreshCurrentQuery() async {
    final start = switch (_appliedTimePreset) {
      _AuditTimePreset.last24h => _nowUtc().subtract(const Duration(hours: 24)),
      _AuditTimePreset.last7d => _nowUtc().subtract(const Duration(days: 7)),
      _AuditTimePreset.last30d => _nowUtc().subtract(const Duration(days: 30)),
      _AuditTimePreset.all ||
      _AuditTimePreset.custom => _activeQuery.createdAtStart,
    };
    final refreshed = _FrozenAuditQuery(
      correlationId: _activeQuery.correlationId,
      action: _activeQuery.action,
      createdAtStart: start,
      createdAtEnd: _activeQuery.createdAtEnd,
      order: _activeQuery.order,
    );
    await _executeFirstPage(refreshed, appliedPreset: _appliedTimePreset);
  }

  Future<void> _loadMore() async {
    final cursor = _nextCursor;
    if (cursor == null || _loading || _loadingMore) return;
    final generation = _generation;
    final query = _activeQuery;
    setState(() {
      _loadingMore = true;
      _loadMoreError = null;
    });

    try {
      final page = await widget.apiClient.listAuditEntries(
        correlationId: query.correlationId,
        action: query.action,
        createdAtStart: query.createdAtStart,
        createdAtEnd: query.createdAtEnd,
        order: query.order,
        cursor: cursor,
        limit: _pageSize,
      );
      if (!mounted || generation != _generation) return;
      setState(() {
        _entries = [..._entries, ...page.entries];
        _nextCursor = page.nextCursor;
        _loadingMore = false;
      });
    } catch (error) {
      if (!mounted || generation != _generation) return;
      setState(() {
        _loadingMore = false;
        _loadMoreError = error;
      });
    }
  }

  void _selectTimePreset(_AuditTimePreset preset) {
    if (preset == _timePreset) return;
    setState(() {
      _timePreset = preset;
      _validationError = null;
    });
    if (preset != _AuditTimePreset.custom) {
      _loadFirstPage();
    }
  }

  void _selectOrder(AuditOrder order) {
    if (order == _order) return;
    final query = _buildQuery(orderOverride: order);
    if (query == null) return;
    setState(() => _order = order);
    _executeFirstPage(query, appliedPreset: _timePreset);
  }

  void _filterByCorrelation(String correlationId) {
    final query = _buildQuery(correlationOverride: correlationId);
    if (query == null) return;
    _correlationController.text = correlationId;
    _executeFirstPage(query, appliedPreset: _timePreset);
  }

  void _filterByAction(String action) {
    final query = _buildQuery(actionOverride: action);
    if (query == null) return;
    _actionController.text = action;
    _executeFirstPage(query, appliedPreset: _timePreset);
  }

  void _clearAllFilters() {
    _actionController.clear();
    _correlationController.clear();
    _startController.clear();
    _endController.clear();
    setState(() {
      _timePreset = _AuditTimePreset.all;
      _order = AuditOrder.descending;
      _actorFilter = null;
      _validationError = null;
    });
    _loadFirstPage();
  }

  Future<void> _pickUtcBound(TextEditingController controller) async {
    final firstDate = DateTime(2020);
    final lastDate = DateTime(2100);
    final existing = parseAuditUtcBound(controller.text) ?? _nowUtc();
    var initialDate = DateTime(existing.year, existing.month, existing.day);
    if (initialDate.isBefore(firstDate)) {
      initialDate = firstDate;
    } else if (initialDate.isAfter(lastDate)) {
      initialDate = lastDate;
    }
    final date = await showDatePicker(
      context: context,
      initialDate: initialDate,
      firstDate: firstDate,
      lastDate: lastDate,
    );
    if (date == null || !mounted) return;
    final time = await showTimePicker(
      context: context,
      initialTime: TimeOfDay(hour: existing.hour, minute: existing.minute),
    );
    if (time == null || !mounted) return;
    final selected = DateTime.utc(
      date.year,
      date.month,
      date.day,
      time.hour,
      time.minute,
    );
    setState(() {
      controller.text = _formatPickerBound(selected);
      _validationError = null;
    });
  }

  List<String> _availableActorTypes() {
    final actors = <String>[..._baseActorTypes];
    for (final entry in _entries) {
      if (entry.actorType.isNotEmpty && !actors.contains(entry.actorType)) {
        actors.add(entry.actorType);
      }
    }
    if (_actorFilter != null && !actors.contains(_actorFilter)) {
      actors.add(_actorFilter!);
    }
    return actors;
  }

  void _toggleExpanded(String key) {
    setState(() {
      if (!_expandedKeys.remove(key)) {
        _expandedKeys.add(key);
      }
    });
  }

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context);
    final palette = AppColors.of(context);
    final validationMessage = switch (_validationError) {
      _AuditValidationError.format => l10n.auditTimeFormatInvalid,
      _AuditValidationError.range => l10n.auditTimeRangeInvalid,
      null => null,
    };

    return WorkspacePage(
      title: l10n.auditPageTitle,
      subtitle: l10n.auditPageSubtitle,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Align(
            alignment: Alignment.centerLeft,
            child: OutlinedButton.icon(
              key: const Key('audit-open-learning-journey'),
              onPressed: () => openLearningJourneyScreen(
                context,
                apiClient: widget.apiClient,
                initialFilter: LearningJourneyFilter.audit,
              ),
              icon: const Icon(Icons.timeline_outlined, size: 16),
              label: const Text('Learning & provenance'),
            ),
          ),
          const SizedBox(height: 12),
          _AuditFilterPanel(
            palette: palette,
            l10n: l10n,
            actionController: _actionController,
            correlationController: _correlationController,
            startController: _startController,
            endController: _endController,
            timePreset: _timePreset,
            order: _order,
            actorFilter: _actorFilter,
            actorChoices: _availableActorTypes(),
            hasAnyFilter: _hasAnyFilter,
            loading: _loading,
            validationKey: _validationKey,
            validationMessage: validationMessage,
            onApply: _loadFirstPage,
            onRefresh: _refreshCurrentQuery,
            onClear: _clearAllFilters,
            onSelectKnownAction: _filterByAction,
            onSelectTimePreset: _selectTimePreset,
            onSelectOrder: _selectOrder,
            onSelectActor: (actor) => setState(() => _actorFilter = actor),
            onPickStart: () => _pickUtcBound(_startController),
            onPickEnd: () => _pickUtcBound(_endController),
          ),
          const SizedBox(height: 18),
          _buildContent(context, l10n, palette),
        ],
      ),
    );
  }

  Widget _buildContent(
    BuildContext context,
    AppLocalizations l10n,
    AppPalette palette,
  ) {
    if (_loading) {
      return const WorkspaceLoading();
    }
    if (_unsupported) {
      return WorkspaceNotice(
        icon: Icons.info_outline,
        title: l10n.auditUnsupportedTitle,
        body: l10n.auditUnsupportedBody,
      );
    }
    if (_error != null) {
      return WorkspaceNotice(
        icon: Icons.error_outline,
        title: l10n.auditErrorTitle,
        body: _errorMessage(_error!),
        onRetry: _loadFirstPage,
        tone: AppColors.danger,
      );
    }
    if (_entries.isEmpty) {
      if (_activeQuery.hasServerFilters) {
        return Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            WorkspaceNotice(
              icon: Icons.filter_alt_off_outlined,
              title: l10n.auditEmptyFilteredTitle,
              body: l10n.auditEmptyFilteredBody,
            ),
            const SizedBox(height: 12),
            Align(
              alignment: Alignment.centerLeft,
              child: OutlinedButton(
                onPressed: _clearAllFilters,
                child: Text(l10n.auditFilterClear),
              ),
            ),
          ],
        );
      }
      return WorkspaceNotice(
        icon: Icons.receipt_long_outlined,
        title: l10n.auditEmptyTitle,
        body: l10n.auditEmptyBody,
      );
    }

    final indexedEntries = [
      for (var i = 0; i < _entries.length; i++) (index: i, entry: _entries[i]),
    ];
    final visible = _actorFilter == null
        ? indexedEntries
        : indexedEntries
              .where((item) => item.entry.actorType == _actorFilter)
              .toList(growable: false);

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        _AuditSummaryStrip(
          l10n: l10n,
          palette: palette,
          visibleCount: visible.length,
          loadedCount: _entries.length,
          hasMore: _nextCursor != null,
          actorFiltered: _actorFilter != null,
        ),
        const SizedBox(height: 10),
        if (visible.isEmpty && _actorFilter != null) ...[
          WorkspaceNotice(
            icon: Icons.person_search_outlined,
            title: l10n.auditEmptyActorFilteredTitle(
              localizedAuditActorLabel(l10n, _actorFilter!),
            ),
            body: _nextCursor != null
                ? l10n.auditEmptyActorFilteredBodyWithMore
                : l10n.auditEmptyActorFilteredBody,
          ),
          const SizedBox(height: 12),
          Align(
            alignment: Alignment.centerLeft,
            child: OutlinedButton(
              onPressed: () => setState(() => _actorFilter = null),
              child: Text(l10n.auditClearActorFilter),
            ),
          ),
        ] else
          for (final item in visible) ...[
            _AuditEntryCard(
              key: ValueKey('audit-row-${item.index}-${item.entry.auditId}'),
              entry: item.entry,
              expanded: _expandedKeys.contains(
                '${item.index}:${item.entry.auditId}',
              ),
              palette: palette,
              l10n: l10n,
              onToggle: () =>
                  _toggleExpanded('${item.index}:${item.entry.auditId}'),
              onFilterCorrelation:
                  item.entry.correlationId != null &&
                      item.entry.correlationId!.isNotEmpty
                  ? () => _filterByCorrelation(item.entry.correlationId!)
                  : null,
              onFilterAction:
                  item.entry.action.isNotEmpty &&
                      item.entry.action != '[redacted]'
                  ? () => _filterByAction(item.entry.action)
                  : null,
            ),
            const SizedBox(height: 10),
          ],
        if (_loadMoreError != null) ...[
          const SizedBox(height: 4),
          WorkspaceNotice(
            icon: Icons.error_outline,
            title: l10n.auditLoadMoreErrorTitle,
            body: _errorMessage(_loadMoreError!),
            onRetry: _loadMore,
            tone: AppColors.danger,
            compact: true,
          ),
        ] else if (_nextCursor != null) ...[
          const SizedBox(height: 6),
          Align(
            alignment: Alignment.centerLeft,
            child: OutlinedButton.icon(
              onPressed: _loadingMore ? null : _loadMore,
              icon: _loadingMore
                  ? SizedBox.square(
                      dimension: 14,
                      child: CircularProgressIndicator(
                        strokeWidth: 2,
                        color: palette.textMuted,
                      ),
                    )
                  : const Icon(Icons.expand_more, size: 17),
              label: Text(
                _loadingMore ? l10n.auditLoadingMore : l10n.auditLoadMore,
              ),
            ),
          ),
        ],
      ],
    );
  }

  static String _errorMessage(Object error) {
    if (error is TuringApiException) return error.message;
    return '$error';
  }
}

class _AuditFilterPanel extends StatelessWidget {
  const _AuditFilterPanel({
    required this.palette,
    required this.l10n,
    required this.actionController,
    required this.correlationController,
    required this.startController,
    required this.endController,
    required this.timePreset,
    required this.order,
    required this.actorFilter,
    required this.actorChoices,
    required this.hasAnyFilter,
    required this.loading,
    required this.validationKey,
    required this.validationMessage,
    required this.onApply,
    required this.onRefresh,
    required this.onClear,
    required this.onSelectKnownAction,
    required this.onSelectTimePreset,
    required this.onSelectOrder,
    required this.onSelectActor,
    required this.onPickStart,
    required this.onPickEnd,
  });

  final AppPalette palette;
  final AppLocalizations l10n;
  final TextEditingController actionController;
  final TextEditingController correlationController;
  final TextEditingController startController;
  final TextEditingController endController;
  final _AuditTimePreset timePreset;
  final AuditOrder order;
  final String? actorFilter;
  final List<String> actorChoices;
  final bool hasAnyFilter;
  final bool loading;
  final GlobalKey validationKey;
  final String? validationMessage;
  final VoidCallback onApply;
  final VoidCallback onRefresh;
  final VoidCallback onClear;
  final ValueChanged<String> onSelectKnownAction;
  final ValueChanged<_AuditTimePreset> onSelectTimePreset;
  final ValueChanged<AuditOrder> onSelectOrder;
  final ValueChanged<String?> onSelectActor;
  final VoidCallback onPickStart;
  final VoidCallback onPickEnd;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.all(16),
      decoration: BoxDecoration(
        color: palette.surface,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: palette.border, width: 1.25),
      ),
      child: LayoutBuilder(
        builder: (context, constraints) {
          final wide = constraints.maxWidth >= 500;
          final actionField = TextField(
            key: const ValueKey('audit-filter-action'),
            controller: actionController,
            style: _monoStyle.copyWith(color: palette.text),
            textInputAction: TextInputAction.search,
            onSubmitted: (_) => onApply(),
            decoration: InputDecoration(
              labelText: l10n.auditFilterActionLabel,
              hintText: l10n.auditFilterActionHint,
              isDense: true,
              suffixIcon: PopupMenuButton<String>(
                key: const ValueKey('audit-action-picker'),
                tooltip: l10n.auditFilterActionPickTooltip,
                icon: Icon(
                  Icons.arrow_drop_down,
                  color: palette.textMuted,
                  size: 20,
                ),
                onSelected: onSelectKnownAction,
                itemBuilder: (context) => [
                  PopupMenuItem<String>(
                    value: '',
                    child: Text(l10n.auditFilterActionAll),
                  ),
                  const PopupMenuDivider(),
                  for (final action in _knownAuditActions)
                    PopupMenuItem<String>(
                      value: action,
                      child: Builder(
                        builder: (_) {
                          final label = localizedAuditActionLabel(l10n, action);
                          if (label == null) {
                            return Text(action, style: _monoStyle);
                          }
                          return Column(
                            mainAxisSize: MainAxisSize.min,
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              Text(
                                label,
                                style: TextStyle(
                                  fontSize: 13,
                                  fontWeight: FontWeight.w500,
                                  color: palette.text,
                                ),
                              ),
                              Text(
                                action,
                                style: _monoStyle.copyWith(
                                  fontSize: 11.5,
                                  color: palette.textMuted,
                                ),
                              ),
                            ],
                          );
                        },
                      ),
                    ),
                ],
              ),
            ),
          );

          final correlationField = TextField(
            key: const ValueKey('audit-filter-correlation'),
            controller: correlationController,
            style: _monoStyle.copyWith(color: palette.text),
            textInputAction: TextInputAction.search,
            onSubmitted: (_) => onApply(),
            decoration: InputDecoration(
              labelText: l10n.auditFilterCorrelationLabel,
              hintText: l10n.auditFilterCorrelationHint,
              isDense: true,
            ),
          );

          return Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              if (wide)
                Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Expanded(child: actionField),
                    const SizedBox(width: 12),
                    Expanded(child: correlationField),
                  ],
                )
              else ...[
                actionField,
                const SizedBox(height: 10),
                correlationField,
              ],
              const SizedBox(height: 12),
              Wrap(
                spacing: 6,
                runSpacing: 6,
                crossAxisAlignment: WrapCrossAlignment.center,
                children: [
                  WorkspaceChoicePill(
                    label: l10n.auditTimeRangeAll,
                    selected: timePreset == _AuditTimePreset.all,
                    palette: palette,
                    onTap: () => onSelectTimePreset(_AuditTimePreset.all),
                  ),
                  WorkspaceChoicePill(
                    label: l10n.auditTimeRange24h,
                    selected: timePreset == _AuditTimePreset.last24h,
                    palette: palette,
                    onTap: () => onSelectTimePreset(_AuditTimePreset.last24h),
                  ),
                  WorkspaceChoicePill(
                    label: l10n.auditTimeRange7d,
                    selected: timePreset == _AuditTimePreset.last7d,
                    palette: palette,
                    onTap: () => onSelectTimePreset(_AuditTimePreset.last7d),
                  ),
                  WorkspaceChoicePill(
                    label: l10n.auditTimeRange30d,
                    selected: timePreset == _AuditTimePreset.last30d,
                    palette: palette,
                    onTap: () => onSelectTimePreset(_AuditTimePreset.last30d),
                  ),
                  WorkspaceChoicePill(
                    label: l10n.auditTimeRangeCustom,
                    selected: timePreset == _AuditTimePreset.custom,
                    palette: palette,
                    onTap: () => onSelectTimePreset(_AuditTimePreset.custom),
                  ),
                ],
              ),
              if (timePreset == _AuditTimePreset.custom) ...[
                const SizedBox(height: 10),
                _CustomTimeBounds(
                  wide: wide,
                  palette: palette,
                  l10n: l10n,
                  startController: startController,
                  endController: endController,
                  onSubmitted: onApply,
                  onPickStart: onPickStart,
                  onPickEnd: onPickEnd,
                ),
              ],
              if (validationMessage != null) ...[
                const SizedBox(height: 8),
                Text(
                  validationMessage!,
                  key: validationKey,
                  style: TextStyle(fontSize: 12.5, color: palette.danger),
                ),
              ],
              const SizedBox(height: 12),
              Wrap(
                spacing: 6,
                runSpacing: 6,
                crossAxisAlignment: WrapCrossAlignment.center,
                children: [
                  for (final candidate in AuditOrder.values)
                    WorkspaceChoicePill(
                      label: localizedAuditOrderLabel(l10n, candidate),
                      selected: order == candidate,
                      palette: palette,
                      onTap: () => onSelectOrder(candidate),
                    ),
                ],
              ),
              const SizedBox(height: 10),
              Wrap(
                spacing: 6,
                runSpacing: 6,
                crossAxisAlignment: WrapCrossAlignment.center,
                children: [
                  WorkspaceChoicePill(
                    key: const ValueKey('audit-actor-all'),
                    label: l10n.auditActorAll,
                    selected: actorFilter == null,
                    palette: palette,
                    onTap: () => onSelectActor(null),
                  ),
                  for (final actor in actorChoices)
                    WorkspaceChoicePill(
                      key: ValueKey('audit-actor-$actor'),
                      label: localizedAuditActorLabel(l10n, actor),
                      selected: actorFilter == actor,
                      palette: palette,
                      onTap: () => onSelectActor(actor),
                    ),
                ],
              ),
              const SizedBox(height: 14),
              Wrap(
                spacing: 8,
                runSpacing: 8,
                crossAxisAlignment: WrapCrossAlignment.center,
                children: [
                  FilledButton(
                    onPressed: loading ? null : onApply,
                    child: Text(l10n.auditFilterApply),
                  ),
                  OutlinedButton.icon(
                    onPressed: loading ? null : onRefresh,
                    icon: const Icon(Icons.refresh, size: 16),
                    label: Text(l10n.auditRefreshAction),
                  ),
                  if (hasAnyFilter)
                    TextButton(
                      onPressed: loading ? null : onClear,
                      child: Text(l10n.auditFilterClear),
                    ),
                ],
              ),
            ],
          );
        },
      ),
    );
  }
}

class _CustomTimeBounds extends StatelessWidget {
  const _CustomTimeBounds({
    required this.wide,
    required this.palette,
    required this.l10n,
    required this.startController,
    required this.endController,
    required this.onSubmitted,
    required this.onPickStart,
    required this.onPickEnd,
  });

  final bool wide;
  final AppPalette palette;
  final AppLocalizations l10n;
  final TextEditingController startController;
  final TextEditingController endController;
  final VoidCallback onSubmitted;
  final VoidCallback onPickStart;
  final VoidCallback onPickEnd;

  @override
  Widget build(BuildContext context) {
    final startField = TextField(
      key: const ValueKey('audit-time-start'),
      controller: startController,
      style: _monoStyle.copyWith(
        color: palette.text,
        fontFeatures: _tabularFigures,
      ),
      onSubmitted: (_) => onSubmitted(),
      decoration: InputDecoration(
        labelText: l10n.auditTimeStartLabel,
        hintText: l10n.auditTimeInputHint,
        isDense: true,
        suffixIcon: IconButton(
          tooltip: l10n.auditTimePickTooltip,
          icon: Icon(
            Icons.calendar_today_outlined,
            size: 16,
            color: palette.textMuted,
          ),
          onPressed: onPickStart,
        ),
      ),
    );

    final endField = TextField(
      key: const ValueKey('audit-time-end'),
      controller: endController,
      style: _monoStyle.copyWith(
        color: palette.text,
        fontFeatures: _tabularFigures,
      ),
      onSubmitted: (_) => onSubmitted(),
      decoration: InputDecoration(
        labelText: l10n.auditTimeEndLabel,
        hintText: l10n.auditTimeInputHint,
        isDense: true,
        suffixIcon: IconButton(
          tooltip: l10n.auditTimePickTooltip,
          icon: Icon(
            Icons.calendar_today_outlined,
            size: 16,
            color: palette.textMuted,
          ),
          onPressed: onPickEnd,
        ),
      ),
    );

    if (wide) {
      return Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Expanded(child: startField),
          const SizedBox(width: 12),
          Expanded(child: endField),
        ],
      );
    }
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [startField, const SizedBox(height: 10), endField],
    );
  }
}

class _AuditSummaryStrip extends StatelessWidget {
  const _AuditSummaryStrip({
    required this.l10n,
    required this.palette,
    required this.visibleCount,
    required this.loadedCount,
    required this.hasMore,
    required this.actorFiltered,
  });

  final AppLocalizations l10n;
  final AppPalette palette;
  final int visibleCount;
  final int loadedCount;
  final bool hasMore;
  final bool actorFiltered;

  @override
  Widget build(BuildContext context) {
    final countText = actorFiltered
        ? l10n.auditCountShowingFiltered(visibleCount, loadedCount)
        : hasMore
        ? l10n.auditCountShowingMore(loadedCount)
        : l10n.auditCountShowing(loadedCount);

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          countText,
          style: TextStyle(
            fontSize: 12.5,
            color: palette.textMuted,
            fontFeatures: _tabularFigures,
          ),
        ),
        if (actorFiltered && hasMore) ...[
          const SizedBox(height: 4),
          Text(
            l10n.auditActorFilterScopeNote,
            style: TextStyle(fontSize: 12, color: palette.textMuted),
          ),
        ],
      ],
    );
  }
}

class _AuditEntryCard extends StatelessWidget {
  const _AuditEntryCard({
    super.key,
    required this.entry,
    required this.expanded,
    required this.palette,
    required this.l10n,
    required this.onToggle,
    this.onFilterCorrelation,
    this.onFilterAction,
  });

  final AuditEntry entry;
  final bool expanded;
  final AppPalette palette;
  final AppLocalizations l10n;
  final VoidCallback onToggle;
  final VoidCallback? onFilterCorrelation;
  final VoidCallback? onFilterAction;

  Color _actionAccent() {
    final action = entry.action;
    if (entry.payload.errorCode != null && entry.payload.errorCode!.isNotEmpty) {
      return palette.danger;
    }
    final status = entry.payload.status;
    final failedStatus =
        status == 'failed' || status == 'denied' || status == 'error';
    if (_dangerAuditActions.contains(action) ||
        (action == 'mcp.operation.finished' &&
            (status == 'failed' || status == 'unknown_outcome')) ||
        (action == 'xtool.executed' &&
            (status == 'error' ||
                status == 'nonzero_exit' ||
                status == 'timed_out' ||
                status == 'output_limit_exceeded')) ||
        (action == 'inbound_mcp.tool.called' && status != 'ok') ||
        ((action == 'tool.call.after' || action == 'webhook.triggered') &&
            failedStatus)) {
      return palette.danger;
    }
    if (action.startsWith('approval.') ||
        action.startsWith('memory.sensitivity.') ||
        _warningAuditActions.contains(action) ||
        (isAgentHarnessAuditAction(action) &&
            status != null &&
            status.isNotEmpty &&
            status != 'turing_mcp_only') ||
        (action == 'mcp.operation.finished' && status == 'cancelled') ||
        (action == 'xtool.executed' && status == 'cancelled')) {
      return palette.warning;
    }
    if (_successAuditActions.contains(action)) {
      return palette.success;
    }
    return palette.textMuted;
  }

  IconData _actionIcon() {
    final action = entry.action;
    if (action.startsWith('approval.')) return Icons.gavel_outlined;
    if (action.startsWith('inbound_mcp.oauth.')) return Icons.vpn_key_outlined;
    if (action.startsWith('inbound_mcp.')) return Icons.cable_outlined;
    if (action.startsWith('inbound_a2a.')) return Icons.swap_horiz_outlined;
    if (action.startsWith('blind_relay.')) return Icons.vpn_lock_outlined;
    if (action.startsWith('channel.')) return Icons.chat_bubble_outline;
    if (action.startsWith('webhook.')) return Icons.webhook_outlined;
    if (action.startsWith('a2a.peer.') || action.startsWith('a2a.')) {
      return Icons.device_hub_outlined;
    }
    if (action.startsWith('team.') ||
        (action.startsWith('tool.call.') && entry.payload.serverName == 'team')) {
      return Icons.groups_outlined;
    }
    if (action.startsWith('skill.')) return Icons.auto_awesome_outlined;
    if (action.startsWith('server.settings.')) return Icons.tune_outlined;
    if (action.startsWith('tool.call.') && entry.payload.serverName == 'web') {
      return Icons.language_outlined;
    }
    if (action.startsWith('tool.call.')) return Icons.build_outlined;
    if (action == 'egress.consent.recorded') return Icons.public_outlined;
    if (action == 'auth.failed') return Icons.lock_outline;
    if (action.startsWith('device.')) return Icons.devices_outlined;
    if (action.startsWith('memory.sensitivity.') ||
        action == 'memory.session_settings.changed') {
      return Icons.shield_outlined;
    }
    if (action.startsWith('memory.')) return Icons.psychology_outlined;
    if (isAgentHarnessAuditAction(action)) {
      return Icons.terminal_outlined;
    }
    if (action.startsWith('session.local_engine.')) {
      return Icons.memory_outlined;
    }
    if (action.startsWith('session.summary.')) return Icons.summarize_outlined;
    if (action.startsWith('message.') || action.startsWith('session.')) {
      return Icons.forum_outlined;
    }
    if (action.startsWith('integration.') || action.startsWith('connector.')) {
      return Icons.extension_outlined;
    }
    if (action.startsWith('xtool.')) return Icons.terminal_outlined;
    if (action.startsWith('retention.')) return Icons.auto_delete_outlined;
    if (action.startsWith('database.')) {
      return Icons.enhanced_encryption_outlined;
    }
    if (action.startsWith('voice.')) return Icons.graphic_eq_outlined;
    if (action.startsWith('attachment.')) return Icons.attach_file_outlined;
    if (action.startsWith('reminder.')) return Icons.notifications_outlined;
    if (action.startsWith('local_import.')) return Icons.upload_file_outlined;
    if (action.startsWith('mcp.elicitation.')) return Icons.assignment_outlined;
    if (action.startsWith('mcp.operation.')) return Icons.sync_alt_outlined;
    if (action.startsWith('mcp.server.oauth_') ||
        action.startsWith('mcp.server.headers_')) {
      return Icons.vpn_key_outlined;
    }
    if (action.startsWith('mcp.')) return Icons.hub_outlined;
    if (action.startsWith('watch.')) return Icons.visibility_outlined;
    if (action.startsWith('automation.') ||
        action == 'unattended.quiet.changed') {
      return Icons.schedule_outlined;
    }
    return Icons.receipt_long_outlined;
  }

  String? _summaryHint() {
    final payload = entry.payload;
    if (payload.state == AuditPayloadState.present) {
      if (payload.toolName != null) return payload.toolName;
      if (payload.serverName != null) return payload.serverName;
      if (payload.displayName != null) return payload.displayName;
      if (payload.endpointHost != null) return payload.endpointHost;
      if (payload.provider != null) return payload.provider;
      if (payload.deviceId != null) return payload.deviceId;
      if (payload.method != null) return payload.method;
      if (payload.reason != null) return payload.reason;
    }
    if (entry.target != null && entry.target!.isNotEmpty) {
      return entry.target;
    }
    return null;
  }

  @override
  Widget build(BuildContext context) {
    final accent = _actionAccent();
    final isScrubbed = entry.payload.state == AuditPayloadState.scrubbed;
    final stateLabel = localizedAuditPayloadStateLabel(
      l10n,
      entry.payload.state,
      hasDisclosedFields: entry.payload.hasDisclosedFields,
    );
    final stateColor = switch (entry.payload.state) {
      AuditPayloadState.scrubbed => palette.warning,
      AuditPayloadState.unspecified => palette.warning,
      AuditPayloadState.absent || AuditPayloadState.present => palette.textMuted,
    };
    final hint = _summaryHint();
    final displayAction = entry.action.isEmpty
        ? l10n.auditValueUnavailable
        : entry.action;
    final actionLabel = localizedAuditActionLabel(l10n, entry.action);
    final familyLabel = localizedAuditActionFamilyLabel(
      l10n,
      entry.action,
      serverName: entry.payload.serverName,
    );
    final displayActor = localizedAuditActorLabel(l10n, entry.actorType);

    return Container(
      decoration: BoxDecoration(
        color: palette.surface,
        borderRadius: BorderRadius.circular(10),
        border: Border.all(
          color: isScrubbed
              ? palette.warning.withValues(alpha: palette.isDark ? 0.42 : 0.36)
              : palette.border,
          width: 1.25,
        ),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Material(
            color: Colors.transparent,
            borderRadius: expanded
                ? const BorderRadius.vertical(top: Radius.circular(9))
                : BorderRadius.circular(9),
            child: InkWell(
              onTap: onToggle,
              borderRadius: expanded
                  ? const BorderRadius.vertical(top: Radius.circular(9))
                  : BorderRadius.circular(9),
              child: Padding(
                padding: const EdgeInsets.all(14),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Row(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Container(
                          width: 28,
                          height: 28,
                          decoration: BoxDecoration(
                            color: Color.alphaBlend(
                              accent.withValues(alpha: 0.13),
                              palette.surface,
                            ),
                            borderRadius: BorderRadius.circular(7),
                          ),
                          child: Icon(_actionIcon(), size: 15, color: accent),
                        ),
                        const SizedBox(width: 10),
                        Expanded(
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              if (actionLabel != null) ...[
                                Text(
                                  actionLabel,
                                  style: TextStyle(
                                    fontSize: 13.5,
                                    fontWeight: FontWeight.w600,
                                    color: palette.text,
                                  ),
                                ),
                                const SizedBox(height: 2),
                                Text(
                                  displayAction,
                                  style: _monoStyle.copyWith(
                                    fontSize: 11.5,
                                    color: palette.textMuted,
                                  ),
                                ),
                              ] else
                                Text(
                                  displayAction,
                                  style: _monoStyle.copyWith(
                                    fontWeight: FontWeight.w600,
                                    color: palette.text,
                                  ),
                                ),
                              const SizedBox(height: 4),
                              Wrap(
                                spacing: 8,
                                runSpacing: 4,
                                crossAxisAlignment: WrapCrossAlignment.center,
                                children: [
                                  Text(
                                    _formatAuditTimestamp(
                                      l10n,
                                      entry.createdAt,
                                    ),
                                    style: TextStyle(
                                      fontSize: 12,
                                      color: palette.textMuted,
                                      fontFeatures: _tabularFigures,
                                    ),
                                  ),
                                  if (familyLabel != null)
                                    _StatusChip(
                                      label: familyLabel,
                                      color: accent,
                                      palette: palette,
                                    ),
                                  _StatusChip(
                                    label: displayActor,
                                    color: palette.textMuted,
                                    palette: palette,
                                  ),
                                  _StatusChip(
                                    label: stateLabel,
                                    color: stateColor,
                                    palette: palette,
                                    icon: isScrubbed
                                        ? Icons.delete_sweep_outlined
                                        : null,
                                  ),
                                  if (hint != null)
                                    Text(
                                      hint,
                                      style: _monoStyle.copyWith(
                                        fontSize: 11.5,
                                        color: palette.textMuted,
                                      ),
                                    ),
                                ],
                              ),
                            ],
                          ),
                        ),
                        const SizedBox(width: 6),
                        Tooltip(
                          message: expanded
                              ? l10n.auditCollapseTooltip
                              : l10n.auditExpandTooltip,
                          child: Icon(
                            expanded ? Icons.expand_less : Icons.expand_more,
                            size: 19,
                            color: palette.textMuted,
                          ),
                        ),
                      ],
                    ),
                  ],
                ),
              ),
            ),
          ),
          if (expanded) ...[
            Divider(height: 1, color: palette.border),
            _AuditEntryDetails(
              entry: entry,
              palette: palette,
              l10n: l10n,
              onFilterCorrelation: onFilterCorrelation,
              onFilterAction: onFilterAction,
            ),
          ],
        ],
      ),
    );
  }
}

class _AuditEntryDetails extends StatelessWidget {
  const _AuditEntryDetails({
    required this.entry,
    required this.palette,
    required this.l10n,
    this.onFilterCorrelation,
    this.onFilterAction,
  });

  final AuditEntry entry;
  final AppPalette palette;
  final AppLocalizations l10n;
  final VoidCallback? onFilterCorrelation;
  final VoidCallback? onFilterAction;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.fromLTRB(14, 12, 14, 14),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(
            l10n.auditMetadataHeading,
            style: TextStyle(
              fontSize: 13,
              fontWeight: FontWeight.w600,
              color: palette.text,
            ),
          ),
          const SizedBox(height: 8),
          Container(
            padding: const EdgeInsets.all(12),
            decoration: BoxDecoration(
              color: palette.raised,
              borderRadius: BorderRadius.circular(8),
              border: Border.all(color: palette.border),
            ),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                _DetailRow(
                  label: l10n.auditFieldAuditId,
                  value: entry.auditId.isEmpty
                      ? l10n.auditValueUnavailable
                      : entry.auditId,
                  palette: palette,
                  monospace: entry.auditId.isNotEmpty,
                ),
                _DetailRow(
                  label: l10n.auditFieldTimestamp,
                  value: entry.createdAt == null
                      ? l10n.auditValueUnavailable
                      : entry.createdAt!.toUtc().toIso8601String(),
                  palette: palette,
                  monospace: entry.createdAt != null,
                ),
                _DetailRow(
                  label: l10n.auditFieldActorType,
                  value: entry.actorType.isEmpty
                      ? l10n.auditValueUnavailable
                      : entry.actorType,
                  palette: palette,
                  monospace: entry.actorType.isNotEmpty,
                ),
                if (entry.actorId != null)
                  _DetailRow(
                    label: l10n.auditFieldActorId,
                    value: entry.actorId!.isEmpty
                        ? l10n.auditValueEmpty
                        : entry.actorId!,
                    palette: palette,
                    monospace: entry.actorId!.isNotEmpty,
                  ),
                if (entry.correlationId != null)
                  _DetailRow(
                    label: l10n.auditFieldCorrelationId,
                    value: entry.correlationId!.isEmpty
                        ? l10n.auditValueEmpty
                        : entry.correlationId!,
                    palette: palette,
                    monospace: entry.correlationId!.isNotEmpty,
                  ),
                if (entry.target != null)
                  _DetailRow(
                    label: l10n.auditFieldTarget,
                    value: entry.target!.isEmpty
                        ? l10n.auditValueEmpty
                        : entry.target!,
                    palette: palette,
                    monospace: entry.target!.isNotEmpty,
                  ),
              ],
            ),
          ),
          if (onFilterCorrelation != null || onFilterAction != null) ...[
            const SizedBox(height: 8),
            Wrap(
              spacing: 8,
              runSpacing: 6,
              children: [
                if (onFilterCorrelation != null)
                  TextButton.icon(
                    onPressed: onFilterCorrelation,
                    icon: const Icon(Icons.filter_alt_outlined, size: 15),
                    label: Text(l10n.auditFilterByCorrelationAction),
                  ),
                if (onFilterAction != null)
                  TextButton.icon(
                    onPressed: onFilterAction,
                    icon: const Icon(Icons.filter_list, size: 15),
                    label: Text(l10n.auditFilterByActionAction),
                  ),
              ],
            ),
          ],
          const SizedBox(height: 12),
          Text(
            l10n.auditPayloadHeading,
            style: TextStyle(
              fontSize: 13,
              fontWeight: FontWeight.w600,
              color: palette.text,
            ),
          ),
          const SizedBox(height: 8),
          _AuditPayloadSection(
            action: entry.action,
            payload: entry.payload,
            palette: palette,
            l10n: l10n,
          ),
        ],
      ),
    );
  }
}

class _AuditPayloadSection extends StatelessWidget {
  const _AuditPayloadSection({
    required this.action,
    required this.payload,
    required this.palette,
    required this.l10n,
  });

  final String action;
  final AuditPayload payload;
  final AppPalette palette;
  final AppLocalizations l10n;

  String _boolText(bool value) => value ? l10n.auditBoolYes : l10n.auditBoolNo;

  String get _phaseLabel {
    if (action.startsWith('mcp.elicitation.')) {
      return l10n.auditFieldElicitationRound;
    }
    if (action == 'watch.created' || action == 'watch.updated') {
      return l10n.auditFieldWatchActorScope;
    }
    if (action == 'watch.auto.enabled') {
      return l10n.auditFieldWatchConsent;
    }
    if (action.startsWith('memory.sensitivity.')) {
      return l10n.auditFieldMemoryTarget;
    }
    if (action == 'memory.candidate.extracted' ||
        action == 'memory.candidate.expired') {
      return l10n.auditFieldCandidateKind;
    }
    if (action == 'memory.note.superseded' ||
        action == 'memory.note.reverted') {
      return l10n.auditFieldRevision;
    }
    if (action == 'server.settings.updated') {
      return l10n.auditFieldSettingsGroup;
    }
    if (action.startsWith('skill.proposal.')) {
      return l10n.auditFieldProposalKind;
    }
    if (action == 'database.backup.created') {
      return l10n.auditFieldBackupId;
    }
    if (action.startsWith('database.')) {
      return l10n.auditFieldOperationStage;
    }
    if (action.startsWith('attachment.')) {
      return l10n.auditFieldAttachmentKind;
    }
    if (action.startsWith('reminder.')) {
      return l10n.auditFieldTimezone;
    }
    return l10n.auditFieldPhase;
  }

  String get _serverNameLabel {
    if (isAgentHarnessAuditAction(action)) {
      return l10n.auditFieldHostProfile;
    }
    return l10n.auditFieldServerName;
  }

  String get _statusLabel {
    if (isAgentHarnessAuditAction(action)) {
      return l10n.auditFieldGovernanceMode;
    }
    if (action == 'attachment.uploaded' || action == 'attachment.expired') {
      return l10n.auditFieldRetention;
    }
    return l10n.auditFieldStatus;
  }

  String get _providerLabel {
    if (isAgentHarnessAuditAction(action)) {
      return l10n.auditFieldHarnessVendor;
    }
    if (action.startsWith('session.local_engine.')) {
      return l10n.auditFieldLocalEngine;
    }
    if (action == 'session.summary.saved') {
      return l10n.auditFieldSummaryProvider;
    }
    if (action.startsWith('xtool.')) {
      return l10n.auditFieldToolRuntime;
    }
    if (action.startsWith('memory.sensitivity.')) {
      return l10n.auditFieldDestinationType;
    }
    if (action.startsWith('channel.')) {
      return l10n.auditFieldPlatform;
    }
    if (action == 'inbound_mcp.oauth.client_registered') {
      return l10n.auditFieldHostProfile;
    }
    return l10n.auditFieldProvider;
  }

  String get _methodLabel {
    if (action == 'blind_relay.envelope.rejected') {
      return l10n.auditFieldRelayStageOrTarget;
    }
    if (action.startsWith('voice.') || action.startsWith('attachment.')) {
      return l10n.auditFieldMimeType;
    }
    if (action.startsWith('local_import.')) {
      return l10n.auditFieldImportFormat;
    }
    if (action.startsWith('mcp.elicitation.')) {
      return l10n.auditFieldElicitationMode;
    }
    if (action.startsWith('inbound_mcp.subscription.') ||
        action.startsWith('inbound_mcp.event.')) {
      return l10n.auditFieldEventName;
    }
    if (action == 'inbound_mcp.oauth.client_registered') {
      return l10n.auditFieldAuthMode;
    }
    if (action.startsWith('inbound_mcp.oauth.')) {
      return l10n.auditFieldOAuthGrant;
    }
    return l10n.auditFieldMethod;
  }

  String get _reasonLabel {
    if (action == 'watch.suspended') return l10n.auditFieldSuspensionCause;
    if (action.startsWith('retention.')) {
      return l10n.auditFieldRetentionSummary;
    }
    if (action.startsWith('inbound_mcp.') ||
        action.startsWith('inbound_a2a.') ||
        action.startsWith('blind_relay.') ||
        action.startsWith('session.summary.') ||
        action.startsWith('channel.') ||
        action.startsWith('device.') ||
        action.startsWith('mcp.elicitation.') ||
        action.startsWith('watch.') ||
        action.startsWith('database.') ||
        action == 'automation.blocked.database_locked' ||
        action == 'auth.failed') {
      return l10n.auditFieldDetailReason;
    }
    return l10n.auditFieldReason;
  }

  String get _displayNameLabel {
    if (action.startsWith('watch.')) return l10n.auditFieldWatchId;
    if (action.startsWith('team.')) return l10n.auditFieldSpecialist;
    if (action.startsWith('skill.')) return l10n.auditFieldSkillId;
    if (action == 'mcp.catalog.imported') return l10n.auditFieldCatalogEntryId;
    return l10n.auditFieldDisplayName;
  }

  String get _requestIdLabel {
    if (action == 'session.summary.saved') {
      return l10n.auditFieldSummaryId;
    }
    if (action.startsWith('mcp.elicitation.')) {
      return l10n.auditFieldOperationId;
    }
    if (action == 'watch.enabled' || action == 'watch.disabled') {
      return l10n.auditFieldConnectionId;
    }
    if (action == 'watch.proposal.accepted') {
      return l10n.auditFieldWatchEventId;
    }
    if (action == 'watch.thread.detached') {
      return l10n.auditFieldWatchThreadId;
    }
    if (action == 'memory.note.superseded' ||
        action == 'memory.note.reverted') {
      return l10n.auditFieldRevisionRef;
    }
    if (action.startsWith('skill.proposal.')) {
      return l10n.auditFieldProposalId;
    }
    if (action.startsWith('skill.')) return l10n.auditFieldImportOrRollbackId;
    if (action == 'integration.oauth.auth_started') {
      return l10n.auditFieldOAuthRegistrationId;
    }
    if (action.startsWith('local_import.')) {
      return l10n.auditFieldImportId;
    }
    return l10n.auditFieldRequestId;
  }

  String get _endpointHostLabel {
    if (action.startsWith('blind_relay.')) {
      return l10n.auditFieldRelayHost;
    }
    if (action == 'watch.enabled' || action == 'watch.disabled') {
      return l10n.auditFieldWatchDestination;
    }
    if (action.startsWith('inbound_mcp.oauth.')) {
      return l10n.auditFieldRedirectHost;
    }
    return l10n.auditFieldEndpointHost;
  }

  String get _tokenIdLabel => action.startsWith('inbound_mcp.oauth.')
      ? l10n.auditFieldTokenFamily
      : l10n.auditFieldTokenId;

  String get _scopesLabel {
    if (action == 'mcp.elicitation.requested') {
      return l10n.auditFieldRequestedFields;
    }
    if (action == 'mcp.elicitation.submitted') {
      return l10n.auditFieldAnsweredFields;
    }
    if (action == 'server.settings.updated') {
      return l10n.auditFieldChangedFields;
    }
    if (action == 'inbound_a2a.denied') {
      return l10n.auditFieldRequiredScope;
    }
    return l10n.auditFieldScopes;
  }

  @override
  Widget build(BuildContext context) {
    if (payload.state == AuditPayloadState.scrubbed) {
      return Container(
        key: const ValueKey('audit-scrubbed-callout'),
        padding: const EdgeInsets.all(12),
        decoration: BoxDecoration(
          color: Color.alphaBlend(
            palette.warning.withValues(alpha: palette.isDark ? 0.08 : 0.06),
            palette.raised,
          ),
          borderRadius: BorderRadius.circular(8),
          border: Border.all(
            color: palette.warning.withValues(
              alpha: palette.isDark ? 0.42 : 0.36,
            ),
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
                Icon(
                  Icons.delete_sweep_outlined,
                  size: 16,
                  color: palette.warning,
                ),
                Text(
                  l10n.auditPayloadStateScrubbedTitle,
                  style: TextStyle(
                    fontSize: 13,
                    fontWeight: FontWeight.w600,
                    color: palette.text,
                  ),
                ),
                Container(
                  padding: const EdgeInsets.symmetric(
                    horizontal: 8,
                    vertical: 2,
                  ),
                  decoration: BoxDecoration(
                    color: palette.surface,
                    borderRadius: BorderRadius.circular(6),
                    border: Border.all(color: palette.border),
                  ),
                  child: SelectableText(
                    auditScrubbedTombstone,
                    style: _monoStyle.copyWith(
                      fontSize: 12,
                      color: palette.warning,
                    ),
                  ),
                ),
              ],
            ),
            const SizedBox(height: 8),
            Text(
              localizedAuditPayloadStateDetail(l10n, payload.state),
              style: TextStyle(
                fontSize: 12.5,
                height: 1.5,
                color: palette.textMuted,
              ),
            ),
          ],
        ),
      );
    }

    if (payload.state != AuditPayloadState.present ||
        !payload.hasDisclosedFields) {
      return Container(
        padding: const EdgeInsets.all(12),
        decoration: BoxDecoration(
          color: palette.raised,
          borderRadius: BorderRadius.circular(8),
          border: Border.all(color: palette.border),
        ),
        child: Text(
          localizedAuditPayloadStateDetail(l10n, payload.state),
          style: TextStyle(
            fontSize: 12.5,
            height: 1.5,
            color: palette.textMuted,
          ),
        ),
      );
    }

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Container(
          padding: const EdgeInsets.all(12),
          decoration: BoxDecoration(
            color: palette.raised,
            borderRadius: BorderRadius.circular(8),
            border: Border.all(color: palette.border),
          ),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              if (payload.toolName != null)
                _DetailRow(
                  label: l10n.auditFieldToolName,
                  value: payload.toolName!,
                  palette: palette,
                  monospace: true,
                ),
              if (payload.serverName != null)
                _DetailRow(
                  label: _serverNameLabel,
                  value: payload.serverName!,
                  palette: palette,
                  monospace: true,
                ),
              if (payload.phase != null)
                _DetailRow(
                  label: _phaseLabel,
                  value: payload.phase!,
                  palette: palette,
                  monospace: true,
                ),
              if (payload.status != null)
                _DetailRow(
                  label: _statusLabel,
                  value: payload.status!,
                  palette: palette,
                  monospace: true,
                ),
              if (payload.reason != null)
                _DetailRow(
                  label: _reasonLabel,
                  value: payload.reason!,
                  palette: palette,
                ),
              if (payload.durationMs != null)
                _DetailRow(
                  label: l10n.auditFieldDuration,
                  value: _formatAuditDuration(l10n, payload.durationMs!),
                  palette: palette,
                ),
              if (payload.errorCode != null)
                _DetailRow(
                  label: l10n.auditFieldErrorCode,
                  value: payload.errorCode!,
                  palette: palette,
                  monospace: true,
                  valueColor: palette.danger,
                ),
              if (payload.provider != null)
                _DetailRow(
                  label: _providerLabel,
                  value: payload.provider!,
                  palette: palette,
                  monospace: true,
                ),
              if (payload.displayName != null)
                _DetailRow(
                  label: _displayNameLabel,
                  value: payload.displayName!,
                  palette: palette,
                  monospace:
                      action.startsWith('watch.') ||
                      action == 'mcp.catalog.imported',
                ),
              if (payload.unattended != null)
                _DetailRow(
                  label: l10n.auditFieldUnattended,
                  value: _boolText(payload.unattended!),
                  palette: palette,
                ),
              if (payload.automationName != null)
                _DetailRow(
                  label: l10n.auditFieldAutomationName,
                  value: payload.automationName!,
                  palette: palette,
                ),
              if (payload.automationId != null)
                _DetailRow(
                  label: l10n.auditFieldAutomationId,
                  value: payload.automationId!,
                  palette: palette,
                  monospace: true,
                ),
              if (payload.method != null)
                _DetailRow(
                  label: _methodLabel,
                  value: payload.method!,
                  palette: palette,
                  monospace: true,
                ),
              if (payload.requestId != null)
                _DetailRow(
                  label: _requestIdLabel,
                  value: payload.requestId!,
                  palette: palette,
                  monospace: true,
                ),
              if (payload.deletedRuns != null)
                _DetailRow(
                  label: l10n.auditFieldDeletedRuns,
                  value: '${payload.deletedRuns}',
                  palette: palette,
                ),
              if (payload.deletedMessages != null)
                _DetailRow(
                  label: l10n.auditFieldDeletedMessages,
                  value: '${payload.deletedMessages}',
                  palette: palette,
                ),
              if (payload.decisionComment != null)
                _RationaleRow(
                  label: l10n.auditFieldDecisionComment,
                  text: payload.decisionComment!,
                  emptyCopy: l10n.auditRationaleEmpty,
                  truncated: payload.decisionCommentTruncated == true,
                  truncatedCopy: l10n.auditRationaleTruncated,
                  palette: palette,
                ),
              if (payload.denialReason != null)
                _RationaleRow(
                  label: l10n.auditFieldDenialReason,
                  text: payload.denialReason!,
                  emptyCopy: l10n.auditDenialReasonEmpty,
                  truncated: payload.denialReasonTruncated == true,
                  truncatedCopy: l10n.auditRationaleTruncated,
                  palette: palette,
                ),
              if (payload.endpointHost != null)
                _DetailRow(
                  label: _endpointHostLabel,
                  value: payload.endpointHost!,
                  palette: palette,
                  monospace: true,
                ),
              if (payload.egressDataCategories.isNotEmpty ||
                  payload.hasUnknownEgressDataCategories)
                _CategoriesRow(
                  label: l10n.auditFieldEgressCategories,
                  labels: [
                    for (final category in payload.egressDataCategories)
                      localizedEgressCategoryCopy(l10n, category),
                    if (payload.hasUnknownEgressDataCategories)
                      l10n.auditFieldEgressCategoryUnknown,
                  ],
                  palette: palette,
                ),
              if (payload.egressDecisionVersion != null)
                _DetailRow(
                  label: l10n.auditFieldEgressDecisionVersion,
                  value: '${payload.egressDecisionVersion}',
                  palette: palette,
                ),
              if (payload.egressConsentGrantedAt != null)
                _DetailRow(
                  label: l10n.auditFieldEgressConsentGrantedAt,
                  value: _formatAuditTimestamp(
                    l10n,
                    payload.egressConsentGrantedAt,
                  ),
                  palette: palette,
                ),
              if (payload.mcpServerTier != null)
                _DetailRow(
                  label: l10n.auditFieldMcpServerTier,
                  value: payload.mcpServerTier!,
                  palette: palette,
                  monospace: true,
                ),
              if (payload.mcpServerUrl != null)
                _DetailRow(
                  label: l10n.auditFieldMcpServerUrl,
                  value: payload.mcpServerUrl!,
                  palette: palette,
                  monospace: true,
                ),
              if (payload.adopted != null)
                _DetailRow(
                  label: l10n.auditFieldAdopted,
                  value: _boolText(payload.adopted!),
                  palette: palette,
                ),
              if (payload.tokenConfigured != null)
                _DetailRow(
                  label: l10n.auditFieldTokenConfigured,
                  value: _boolText(payload.tokenConfigured!),
                  palette: palette,
                ),
              if (payload.remoteDiscoveryAttempted != null)
                _DetailRow(
                  label: l10n.auditFieldRemoteDiscoveryAttempted,
                  value: _boolText(payload.remoteDiscoveryAttempted!),
                  palette: palette,
                ),
              if (payload.discoverySucceeded != null)
                _DetailRow(
                  label: l10n.auditFieldDiscoverySucceeded,
                  value: _boolText(payload.discoverySucceeded!),
                  palette: palette,
                ),
              if (payload.importedServers != null)
                _DetailRow(
                  label: l10n.auditFieldImportedServers,
                  value: '${payload.importedServers}',
                  palette: palette,
                ),
              if (payload.skippedServers != null)
                _DetailRow(
                  label: l10n.auditFieldSkippedServers,
                  value: '${payload.skippedServers}',
                  palette: palette,
                ),
              if (payload.refusedServers != null)
                _DetailRow(
                  label: l10n.auditFieldRefusedServers,
                  value: '${payload.refusedServers}',
                  palette: palette,
                ),
              if (payload.toolPolicy != null)
                _DetailRow(
                  label: l10n.auditFieldToolPolicy,
                  value: payload.toolPolicy!,
                  palette: palette,
                  monospace: true,
                ),
              if (payload.deviceId != null)
                _DetailRow(
                  label: l10n.auditFieldDeviceId,
                  value: payload.deviceId!,
                  palette: palette,
                  monospace: true,
                ),
              if (payload.publicKeyFingerprint != null)
                _DetailRow(
                  label: l10n.auditFieldPublicKeyFingerprint,
                  value: payload.publicKeyFingerprint!,
                  palette: palette,
                  monospace: true,
                ),
              if (payload.tokenId != null)
                _DetailRow(
                  label: _tokenIdLabel,
                  value: payload.tokenId!,
                  palette: palette,
                  monospace: true,
                ),
              if (payload.scopes.isNotEmpty)
                _CategoriesRow(
                  label: _scopesLabel,
                  labels: payload.scopes,
                  palette: palette,
                  color: palette.textMuted,
                  monospace: true,
                ),
            ],
          ),
        ),
        const SizedBox(height: 8),
        Text(
          l10n.auditPayloadFooterNote,
          style: TextStyle(fontSize: 12, color: palette.textMuted),
        ),
      ],
    );
  }
}

class _DetailRow extends StatelessWidget {
  const _DetailRow({
    required this.label,
    required this.value,
    required this.palette,
    this.monospace = false,
    this.valueColor,
  });

  final String label;
  final String value;
  final AppPalette palette;
  final bool monospace;
  final Color? valueColor;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 3),
      child: LayoutBuilder(
        builder: (context, constraints) {
          final labelWidget = Text(
            label,
            style: TextStyle(
              fontSize: 12,
              fontWeight: FontWeight.w500,
              color: palette.textMuted,
            ),
          );
          final valueWidget = SelectableText(
            value,
            style: (monospace ? _monoStyle : const TextStyle(fontSize: 12.5))
                .copyWith(
                  color: valueColor ?? palette.text,
                  fontFeatures: _tabularFigures,
                ),
          );
          if (constraints.maxWidth < 360) {
            return Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [labelWidget, const SizedBox(height: 2), valueWidget],
            );
          }
          return Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              SizedBox(width: 150, child: labelWidget),
              const SizedBox(width: 10),
              Expanded(child: valueWidget),
            ],
          );
        },
      ),
    );
  }
}

class _RationaleRow extends StatelessWidget {
  const _RationaleRow({
    required this.label,
    required this.text,
    required this.emptyCopy,
    required this.truncated,
    required this.truncatedCopy,
    required this.palette,
  });

  final String label;
  final String text;
  final String emptyCopy;
  final bool truncated;
  final String truncatedCopy;
  final AppPalette palette;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 4),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Wrap(
            spacing: 8,
            runSpacing: 4,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              Text(
                label,
                style: TextStyle(
                  fontSize: 12,
                  fontWeight: FontWeight.w500,
                  color: palette.textMuted,
                ),
              ),
              if (truncated)
                _StatusChip(
                  label: truncatedCopy,
                  color: palette.warning,
                  palette: palette,
                ),
            ],
          ),
          const SizedBox(height: 4),
          if (text.isEmpty)
            Text(
              emptyCopy,
              style: TextStyle(
                fontSize: 12.5,
                fontStyle: FontStyle.italic,
                color: palette.textMuted,
              ),
            )
          else
            SelectableText(
              text,
              style: TextStyle(fontSize: 13, height: 1.5, color: palette.text),
            ),
        ],
      ),
    );
  }
}

class _CategoriesRow extends StatelessWidget {
  const _CategoriesRow({
    required this.label,
    required this.labels,
    required this.palette,
    this.color,
    this.monospace = false,
  });

  final String label;
  final List<String> labels;
  final AppPalette palette;
  final Color? color;
  final bool monospace;

  @override
  Widget build(BuildContext context) {
    final chipColor = color ?? palette.warning;
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 4),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            label,
            style: TextStyle(
              fontSize: 12,
              fontWeight: FontWeight.w500,
              color: palette.textMuted,
            ),
          ),
          const SizedBox(height: 6),
          Wrap(
            spacing: 6,
            runSpacing: 6,
            children: [
              for (final item in labels)
                _StatusChip(
                  label: item,
                  color: chipColor,
                  palette: palette,
                  monospace: monospace,
                ),
            ],
          ),
        ],
      ),
    );
  }
}

class _StatusChip extends StatelessWidget {
  const _StatusChip({
    required this.label,
    required this.color,
    required this.palette,
    this.monospace = false,
    this.icon,
  });

  final String label;
  final Color color;
  final AppPalette palette;
  final bool monospace;
  final IconData? icon;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 2),
      decoration: BoxDecoration(
        color: Color.alphaBlend(
          color.withValues(alpha: 0.13),
          palette.surface,
        ),
        borderRadius: BorderRadius.circular(999),
        border: Border.all(
          color: color.withValues(alpha: palette.isDark ? 0.35 : 0.3),
        ),
      ),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          if (icon != null) ...[
            Icon(icon, size: 12, color: color),
            const SizedBox(width: 4),
          ],
          Flexible(
            child: Text(
              label,
              style:
                  (monospace
                          ? _monoStyle.copyWith(fontSize: 11.5)
                          : const TextStyle(fontSize: 11.5))
                      .copyWith(fontWeight: FontWeight.w600, color: color),
            ),
          ),
        ],
      ),
    );
  }
}
