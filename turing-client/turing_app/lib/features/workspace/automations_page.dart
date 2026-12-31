import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../models/automation.dart';
import '../../models/skill.dart';
import '../../models/tool_descriptor.dart';
import '../../networking/api_client.dart';
import 'reminders_section.dart';
import 'unattended_quiet_switch.dart';
import 'watches_section.dart';
import 'workspace_pages.dart';

/// Renders a schedule as a sentence, in the reader's own time zone.
///
/// Daily times are stored as a fixed minute of the UTC day, so the local time
/// they land at can shift by an hour across daylight saving. The editor says
/// so; here the job is only to state what it currently is.
String describeSchedule(AutomationSchedule schedule) {
  switch (schedule.kind) {
    case AutomationScheduleKind.interval:
      // A backend that cannot read a stored schedule sends nothing rather
      // than a guess, and "Every 0 minutes" would be a schedule that reads as
      // real. The backend switches such an automation off when it meets it.
      if (schedule.intervalMinutes < 1) return 'Schedule cannot be read';
      return 'Every ${describeMinutes(schedule.intervalMinutes)}';
    case AutomationScheduleKind.daily:
      return 'Every day at ${formatLocalDaily(schedule.dailyMinuteUtc)}';
    case AutomationScheduleKind.event:
      return 'Triggered by GitHub watch';
  }
}

String describeMinutes(int minutes) {
  if (minutes < 60) {
    return minutes == 1 ? 'minute' : '$minutes minutes';
  }
  if (minutes % (60 * 24) == 0) {
    final days = minutes ~/ (60 * 24);
    return days == 1 ? 'day' : '$days days';
  }
  if (minutes % 60 == 0) {
    final hours = minutes ~/ 60;
    return hours == 1 ? 'hour' : '$hours hours';
  }
  final hours = minutes ~/ 60;
  return '${hours}h ${minutes % 60}m';
}

/// The local clock's offset from UTC on the day [reference] falls in.
///
/// Both conversions below take their offset from this one anchor. Anchoring
/// them separately — one on UTC midnight, one on local midnight — makes them
/// disagree by an hour on a daylight-saving transition day, and a schedule
/// that shifts every time the editor is opened and saved is worse than one
/// that is simply an hour off.
int _localOffsetMinutes(DateTime? reference) {
  final day = (reference ?? DateTime.now()).toUtc();
  return DateTime.utc(
    day.year,
    day.month,
    day.day,
  ).toLocal().timeZoneOffset.inMinutes;
}

int _wrapMinuteOfDay(int minutes) => ((minutes % 1440) + 1440) % 1440;

/// Converts a minute of the UTC day into the local wall clock. [reference]
/// exists so a test can pin the day rather than depending on when it runs.
TimeOfDay localTimeFromUtcMinute(int minuteUtc, {DateTime? reference}) {
  final local = _wrapMinuteOfDay(minuteUtc + _localOffsetMinutes(reference));
  return TimeOfDay(hour: local ~/ 60, minute: local % 60);
}

int utcMinuteFromLocalTime(TimeOfDay time, {DateTime? reference}) {
  return _wrapMinuteOfDay(
    time.hour * 60 + time.minute - _localOffsetMinutes(reference),
  );
}

String formatLocalDaily(int minuteUtc, {DateTime? reference}) {
  final time = localTimeFromUtcMinute(minuteUtc, reference: reference);
  final hour = time.hour.toString().padLeft(2, '0');
  final minute = time.minute.toString().padLeft(2, '0');
  return '$hour:$minute';
}

/// The sentence that IS the consent: exactly what this automation may use,
/// all of it without stopping to ask you.
String describeAllowlist(List<AutomationTool> tools) {
  const exceptions =
      ' Skill loaders you have marked safe still run, and memory.remember and '
      'team tools are refused without stopping it.';
  if (tools.isEmpty) {
    return 'This automation may not use any tool. If it tries, the run stops '
        'and says which tool it wanted.$exceptions';
  }
  final names = tools.map(describeTool).join(', ');
  return 'Without asking you, this automation may run: $names. Nothing else — '
      'any other tool stops the run.$exceptions';
}

/// What is enforced is the (server, tool) pair, so the sentence has to name
/// both. Tool names are server-prefixed by convention, and repeating the
/// server for `files.update` would read as noise — so it is only spelled out
/// when the name does not already carry it.
String describeTool(AutomationTool tool) {
  if (tool.toolName.startsWith('${tool.serverName}.')) return tool.toolName;
  return '${tool.toolName} (from ${tool.serverName})';
}

String formatWhen(DateTime? when) {
  if (when == null) return 'never';
  final date =
      '${when.year}-${when.month.toString().padLeft(2, '0')}-'
      '${when.day.toString().padLeft(2, '0')}';
  final time =
      '${when.hour.toString().padLeft(2, '0')}:'
      '${when.minute.toString().padLeft(2, '0')}';
  return '$date $time';
}

/// Whether the backend could not read a stored interval schedule.
bool isScheduleInvalid(AutomationSchedule schedule) =>
    schedule.kind == AutomationScheduleKind.interval &&
    schedule.intervalMinutes < 1;

/// A short relative cue (with icon and semantic tone) for when an enabled
/// automation is next due as of [at], or null when the date is far enough out
/// that the exact timestamp is clearer.
({String label, IconData icon, Color? tone})? describeRelativeDue(
  DateTime nextRunAt,
  DateTime at,
) {
  final diff = nextRunAt.difference(at);
  if (diff.inSeconds <= -60) {
    return (
      label: 'Overdue',
      icon: Icons.notifications_active_outlined,
      tone: AppColors.warning,
    );
  }
  if (diff.inSeconds <= 0) {
    return (
      label: 'Due now',
      icon: Icons.notifications_active_outlined,
      tone: AppColors.warning,
    );
  }
  if (diff.inMinutes < 1) {
    return (
      label: 'In < 1m',
      icon: Icons.timelapse,
      tone: AppColors.running,
    );
  }
  if (diff.inMinutes < 60) {
    return (
      label: 'In ${diff.inMinutes}m',
      icon: Icons.timelapse,
      tone: AppColors.running,
    );
  }
  if (diff.inHours < 24) {
    final remMinutes = diff.inMinutes % 60;
    return (
      label: remMinutes == 0
          ? 'In ${diff.inHours}h'
          : 'In ${diff.inHours}h ${remMinutes}m',
      icon: Icons.timelapse,
      tone: AppColors.running,
    );
  }
  if (diff.inDays < 7) {
    return (label: 'In ${diff.inDays}d', icon: Icons.timelapse, tone: null);
  }
  return null;
}

/// Safe, closed-vocabulary status metadata for an automation's last run.
/// Unknown non-empty backend strings never pass through verbatim.
({String label, IconData icon, Color? tone})? describeLastRunStatus(
  String status,
) {
  switch (status) {
    case '':
      return null;
    case 'completed':
      return (
        label: 'Last run succeeded',
        icon: Icons.check_circle_outline,
        tone: AppColors.success,
      );
    case 'running':
      return (
        label: 'Running now',
        icon: Icons.sync,
        tone: AppColors.running,
      );
    case 'recovering':
      return (
        label: 'Recovering',
        icon: Icons.sync,
        tone: AppColors.running,
      );
    case 'queued':
      return (
        label: 'Queued',
        icon: Icons.hourglass_top,
        tone: AppColors.running,
      );
    case 'waiting_approval':
      return (
        label: 'Waiting for approval',
        icon: Icons.pending_actions,
        tone: AppColors.warning,
      );
    case 'cancelled':
      return (
        label: 'Last run cancelled',
        icon: Icons.cancel_outlined,
        tone: null,
      );
    case 'failed':
      return (
        label: 'Last run failed',
        icon: Icons.error_outline,
        tone: AppColors.danger,
      );
    default:
      return (
        label: 'Last run status unknown',
        icon: Icons.help_outline,
        tone: null,
      );
  }
}

/// Concise count summary for the Automations toolbar.
String describeAutomationsSummary(List<Automation> automations) {
  final active = automations.where((a) => a.enabled).length;
  final paused = automations.length - active;
  final attention = automations
      .where(
        (a) =>
            a.lastRunFailed ||
            a.lastOccurrenceFailureCode.isNotEmpty ||
            isScheduleInvalid(a.schedule),
      )
      .length;
  final parts = <String>[
    '$active active',
    if (paused > 0) '$paused paused',
    if (attention > 0) '$attention needing attention',
  ];
  return parts.join(' · ');
}

String describeOccurrenceFailure(String code) {
  switch (code) {
    case 'remote_egress_requires_interactive_consent':
      return 'Remote runs require interactive consent.';
    case 'remote_egress_configuration_invalid':
      return 'The remote destination configuration is invalid.';
    default:
      return 'This scheduled attempt was blocked.';
  }
}

String _formatError(Object error) =>
    error is TuringApiException ? error.message : '$error';

/// Work that runs without you starting it.
class AutomationsPage extends StatefulWidget {
  const AutomationsPage({
    super.key,
    required this.apiClient,
    required this.onOpenSession,
    this.clock,
  });

  final TuringApi apiClient;

  /// Reaching the conversation an automation produced is the whole point of
  /// the "Open conversation" affordance, so the shell hands the page a way to
  /// get there rather than the page pushing a route the user has to unwind.
  final void Function(String sessionId) onOpenSession;

  /// Optional clock override for deterministic relative due cues in tests.
  final DateTime Function()? clock;

  @override
  State<AutomationsPage> createState() => _AutomationsPageState();
}

class _AutomationsPageState extends State<AutomationsPage> {
  List<Automation>? _loaded;

  /// Captured when [_loaded] was fetched so parent rebuilds never compare an
  /// old snapshot's `nextRunAt` against a later wall clock and falsely mark an
  /// automation that ran on time as overdue.
  DateTime? _loadedAt;
  Object? _error;
  bool _loading = true;
  int _loadEpoch = 0;
  final Set<String> _busyIds = <String>{};

  DateTime _now() => (widget.clock ?? DateTime.now)();

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void didUpdateWidget(covariant AutomationsPage oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.apiClient != widget.apiClient) {
      _loaded = null;
      _loadedAt = null;
      _error = null;
      _busyIds.clear();
      _load();
    }
  }

  Future<void> _load() async {
    final epoch = ++_loadEpoch;
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final automations = await widget.apiClient.listAutomations();
      if (!mounted || epoch != _loadEpoch) return;
      setState(() {
        _loaded = automations;
        _loadedAt = _now();
        _loading = false;
      });
    } catch (error) {
      if (!mounted || epoch != _loadEpoch) return;
      // Clear any previous snapshot on error: showing a stale list after a
      // failed refresh would misrepresent backend state.
      setState(() {
        _loaded = null;
        _loadedAt = null;
        _error = error;
        _loading = false;
      });
    }
  }

  void _reload() {
    _load();
  }

  Future<void> _edit({Automation? existing}) async {
    final saved = await showDialog<bool>(
      context: context,
      builder: (_) =>
          _AutomationEditor(apiClient: widget.apiClient, existing: existing),
    );
    if (saved == true && mounted) _reload();
  }

  Future<void> _toggle(Automation automation, bool enabled) async {
    if (_busyIds.contains(automation.automationId)) return;
    final epoch = _loadEpoch;
    setState(() => _busyIds.add(automation.automationId));
    try {
      await widget.apiClient.setAutomationEnabled(
        automationId: automation.automationId,
        enabled: enabled,
      );
      if (!mounted || epoch != _loadEpoch) return;
      await _load();
    } catch (error) {
      if (!mounted || epoch != _loadEpoch) return;
      // Reloaded as well as reported: the switch has already moved, and
      // leaving it where the user put it would show a state the backend does
      // not hold.
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text('Could not change it: ${_formatError(error)}')),
      );
      await _load();
    } finally {
      if (mounted) {
        setState(() => _busyIds.remove(automation.automationId));
      }
    }
  }

  Future<void> _delete(Automation automation) async {
    if (_busyIds.contains(automation.automationId)) return;
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (dialogContext) => AlertDialog(
        title: Text('Delete "${automation.name}"?'),
        content: const Text(
          'It stops running from now on. The conversation it produced stays '
          'where it is. A run already underway loses its permission: it '
          'stops the next time it tries to use a tool.',
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(dialogContext).pop(false),
            child: const Text('Cancel'),
          ),
          TextButton(
            onPressed: () => Navigator.of(dialogContext).pop(true),
            child: const Text('Delete'),
          ),
        ],
      ),
    );
    if (confirmed != true || !mounted) return;
    final epoch = _loadEpoch;
    setState(() => _busyIds.add(automation.automationId));
    try {
      await widget.apiClient.deleteAutomation(
        automationId: automation.automationId,
      );
      if (!mounted || epoch != _loadEpoch) return;
      await _load();
    } catch (error) {
      if (!mounted || epoch != _loadEpoch) return;
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text('Could not delete it: ${_formatError(error)}')),
      );
      await _load();
    } finally {
      if (mounted) {
        setState(() => _busyIds.remove(automation.automationId));
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    return WorkspacePage(
      title: 'Automations',
      subtitle:
          'Work that runs without you starting it. Each one sends a prompt of '
          'yours on a schedule, into its own conversation. Because nobody is '
          'watching when it runs, an automation can only use the tools you '
          'name for it — anything else stops the run and says so.',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          // Outside the list's load state: the one control that stops every
          // automation and proactive watch has to be there while lists load.
          UnattendedQuietSwitch(apiClient: widget.apiClient),
          const SizedBox(height: 18),
          _automationList(palette),
          RemindersSection(apiClient: widget.apiClient),
          WatchesSection(apiClient: widget.apiClient),
        ],
      ),
    );
  }

  Widget _automationList(AppPalette palette) {
    final error = _error;
    if (error != null) {
      return WorkspaceNotice(
        icon: Icons.error_outline,
        title: 'Could not reach the backend',
        body: _formatError(error),
        onRetry: _reload,
        tone: AppColors.danger,
      );
    }
    final automations = _loaded;
    if (_loading && automations == null) {
      return Semantics(
        liveRegion: true,
        child: Padding(
          padding: const EdgeInsets.symmetric(vertical: 32),
          child: Center(
            child: Column(
              mainAxisSize: MainAxisSize.min,
              children: [
                const SizedBox.square(
                  dimension: 22,
                  child: CircularProgressIndicator(strokeWidth: 2),
                ),
                const SizedBox(height: 10),
                Text(
                  'Loading automations…',
                  style: TextStyle(fontSize: 13, color: palette.textMuted),
                ),
              ],
            ),
          ),
        ),
      );
    }
    final list = automations ?? const <Automation>[];
    final fetchedAt = _loadedAt ?? _now();
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Wrap(
          spacing: 12,
          runSpacing: 8,
          alignment: WrapAlignment.spaceBetween,
          crossAxisAlignment: WrapCrossAlignment.center,
          children: [
            FilledButton.icon(
              onPressed: () => _edit(),
              icon: const Icon(Icons.add, size: 18),
              label: const Text('New automation'),
            ),
            Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                if (list.isNotEmpty)
                  Flexible(
                    child: Text(
                      describeAutomationsSummary(list),
                      style: TextStyle(
                        fontSize: 12.5,
                        color: palette.textMuted,
                        fontFeatures: const [FontFeature.tabularFigures()],
                      ),
                    ),
                  ),
                if (_loading) ...[
                  const SizedBox(width: 8),
                  const SizedBox.square(
                    dimension: 14,
                    child: CircularProgressIndicator(strokeWidth: 2),
                  ),
                ],
                const SizedBox(width: 4),
                IconButton(
                  key: const Key('automations-refresh-button'),
                  icon: const Icon(Icons.refresh, size: 18),
                  tooltip: 'Refresh automations',
                  color: palette.textMuted,
                  visualDensity: VisualDensity.compact,
                  onPressed: _loading ? null : _reload,
                ),
              ],
            ),
          ],
        ),
        const SizedBox(height: 18),
        if (list.isEmpty)
          const WorkspaceNotice(
            icon: Icons.schedule_outlined,
            title: 'No automations yet',
            body:
                'An automation is a prompt you save once and let run on '
                'its own: a morning summary of what changed in the '
                'sandbox, an hourly check of something you care about. '
                'You choose what it may do unattended before it ever '
                'runs.',
          )
        else
          for (final automation in list)
            Padding(
              padding: const EdgeInsets.only(bottom: 10),
              child: _AutomationCard(
                automation: automation,
                fetchedAt: fetchedAt,
                busy: _busyIds.contains(automation.automationId),
                palette: palette,
                onEdit: () => _edit(existing: automation),
                onDelete: () => _delete(automation),
                onToggle: (enabled) => _toggle(automation, enabled),
                onOpenSession: widget.onOpenSession,
              ),
            ),
      ],
    );
  }
}

class _AutomationCard extends StatelessWidget {
  const _AutomationCard({
    required this.automation,
    required this.fetchedAt,
    required this.busy,
    required this.palette,
    required this.onEdit,
    required this.onDelete,
    required this.onToggle,
    required this.onOpenSession,
  });

  final Automation automation;
  final DateTime fetchedAt;
  final bool busy;
  final AppPalette palette;
  final VoidCallback onEdit;
  final VoidCallback onDelete;
  final void Function(bool enabled) onToggle;
  final void Function(String sessionId) onOpenSession;

  /// The name and the controls, side by side when there is room and stacked
  /// when there is not.
  ///
  /// A switch plus two icon buttons is about 130 logical pixels, which leaves
  /// nothing for a name inside a card on a 320px phone. Ellipsising the name
  /// instead would hide the one thing that says which automation the delete
  /// button belongs to.
  Widget _header(BuildContext context) {
    final name = Text(
      automation.name,
      style: TextStyle(
        fontSize: 14.5,
        fontWeight: FontWeight.w600,
        color: palette.text,
      ),
    );
    final controls = Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        Semantics(
          label: 'Enable ${automation.name}',
          child: Switch(
            value: automation.enabled,
            onChanged: busy ? null : onToggle,
            thumbIcon: WidgetStateProperty.all(
              Icon(
                automation.enabled ? Icons.play_arrow : Icons.pause,
                size: 14,
                color: automation.enabled ? palette.brandFill : palette.surface,
              ),
            ),
          ),
        ),
        if (!automation.isEventRule)
          IconButton(
            icon: const Icon(Icons.edit_outlined, size: 17),
            tooltip: 'Edit automation',
            color: palette.textMuted,
            visualDensity: VisualDensity.compact,
            onPressed: busy ? null : onEdit,
          ),
        IconButton(
          icon: const Icon(Icons.delete_outline, size: 17),
          tooltip: 'Delete automation',
          color: palette.textMuted,
          visualDensity: VisualDensity.compact,
          onPressed: busy ? null : onDelete,
        ),
      ],
    );
    return LayoutBuilder(
      builder: (context, constraints) {
        if (constraints.maxWidth < 280) {
          return Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [name, controls],
          );
        }
        return Row(
          children: [
            Expanded(child: name),
            controls,
          ],
        );
      },
    );
  }

  @override
  Widget build(BuildContext context) {
    final scheduleInvalid = isScheduleInvalid(automation.schedule);
    final lastRunMeta = describeLastRunStatus(automation.lastRunStatus);
    final nextRunAt = automation.nextRunAt;
    final relativeDue = automation.enabled && nextRunAt != null
        ? describeRelativeDue(nextRunAt, fetchedAt)
        : null;
    final isDaily = automation.schedule.kind == AutomationScheduleKind.daily;

    Widget scheduleFact = _Pill(
      icon: scheduleInvalid
          ? Icons.error_outline
          : (isDaily ? Icons.schedule : Icons.repeat),
      label: describeSchedule(automation.schedule),
      palette: palette,
      tone: scheduleInvalid ? AppColors.danger : null,
      tabular: true,
    );
    if (isDaily) {
      scheduleFact = Tooltip(
        message:
            'Anchored to UTC; local time can shift by an hour across daylight saving.',
        child: scheduleFact,
      );
    }

    return Container(
      key: ValueKey('automation-card-${automation.automationId}'),
      padding: const EdgeInsets.all(16),
      decoration: BoxDecoration(
        color: palette.surface,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: palette.border),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          _header(context),
          const SizedBox(height: 6),
          Wrap(
            spacing: 6,
            runSpacing: 6,
            children: [
              _Pill(
                icon: scheduleInvalid
                    ? Icons.error_outline
                    : (automation.enabled
                          ? Icons.play_circle_outline
                          : Icons.pause_circle_outline),
                label: scheduleInvalid
                    ? 'Invalid schedule'
                    : (automation.enabled ? 'Active' : 'Paused'),
                tone: scheduleInvalid
                    ? AppColors.danger
                    : (automation.enabled ? AppColors.success : null),
                palette: palette,
                bold: true,
              ),
              if (lastRunMeta != null)
                _Pill(
                  icon: lastRunMeta.icon,
                  label: lastRunMeta.label,
                  tone: lastRunMeta.tone,
                  palette: palette,
                  bold: true,
                ),
              if (automation.lastOccurrenceFailureCode.isNotEmpty)
                _Pill(
                  icon: Icons.block_outlined,
                  label: 'Attempt blocked',
                  tone: AppColors.danger,
                  palette: palette,
                  bold: true,
                ),
            ],
          ),
          const SizedBox(height: 10),
          Text(
            automation.prompt,
            maxLines: 3,
            overflow: TextOverflow.ellipsis,
            style: TextStyle(
              fontSize: 13.5,
              height: 1.55,
              color: palette.textMuted,
            ),
          ),
          const SizedBox(height: 12),
          Wrap(
            spacing: 8,
            runSpacing: 8,
            children: [
              scheduleFact,
              _Pill(
                icon: lastRunMeta?.icon ?? Icons.history,
                label: 'Last run ${formatWhen(automation.lastRunAt)}',
                palette: palette,
                tone: lastRunMeta?.tone,
                tabular: true,
              ),
              if (!automation.isEventRule)
                _Pill(
                  icon: automation.enabled
                      ? Icons.event_outlined
                      : Icons.pause_circle_outline,
                  // A disabled automation is not "next: never", it is paused —
                  // and saying "never" would read as broken.
                  label: !automation.enabled
                      ? 'Paused, no next run'
                      : (nextRunAt != null
                            ? 'Next ${formatWhen(nextRunAt)}'
                            : 'Next schedule pending'),
                  palette: palette,
                  tone: !automation.enabled
                      ? null
                      : (nextRunAt != null
                            ? AppColors.running
                            : AppColors.warning),
                  tabular: true,
                ),
              if (relativeDue != null)
                _Pill(
                  icon: relativeDue.icon,
                  label: relativeDue.label,
                  palette: palette,
                  tone: relativeDue.tone,
                  tabular: true,
                ),
            ],
          ),
          const SizedBox(height: 12),
          Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Padding(
                padding: const EdgeInsets.only(top: 2),
                child: Icon(
                  automation.allowedTools.isEmpty
                      ? Icons.shield_outlined
                      : Icons.verified_user_outlined,
                  size: 14,
                  color: palette.textMuted,
                ),
              ),
              const SizedBox(width: 7),
              Expanded(
                child: Text(
                  describeAllowlist(automation.allowedTools),
                  style: TextStyle(
                    fontSize: 12.5,
                    height: 1.5,
                    color: palette.textMuted,
                  ),
                ),
              ),
            ],
          ),
          if (automation.lastRunFailed)
            _AlertWell(
              palette: palette,
              icon: Icons.error_outline,
              message: 'The last run failed.',
              boldMessage: true,
              detail: automation.sessionId.isNotEmpty
                  ? 'Open the conversation below to inspect what happened.'
                  : null,
            ),
          if (automation.lastOccurrenceFailureCode.isNotEmpty)
            _AlertWell(
              palette: palette,
              icon: Icons.block_outlined,
              message:
                  'Scheduled attempt blocked ${formatWhen(automation.lastOccurrenceFailedAt)}. '
                  '${describeOccurrenceFailure(automation.lastOccurrenceFailureCode)}',
            ),
          if (automation.sessionId.isNotEmpty) ...[
            const SizedBox(height: 6),
            Align(
              alignment: Alignment.centerLeft,
              child: TextButton.icon(
                onPressed: () => onOpenSession(automation.sessionId),
                icon: const Icon(Icons.forum_outlined, size: 16),
                label: const Text('Open conversation'),
              ),
            ),
          ],
        ],
      ),
    );
  }
}

/// Borderless semantic error well inside an automation card (obeys DESIGN.md's
/// Zero-Nesting Rule while preserving WCAG AA >= 4.5:1 via errorContainer /
/// onErrorContainer).
class _AlertWell extends StatelessWidget {
  const _AlertWell({
    required this.palette,
    required this.icon,
    required this.message,
    this.boldMessage = false,
    this.detail,
  });

  final AppPalette palette;
  final IconData icon;
  final String message;
  final bool boldMessage;
  final String? detail;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.only(top: 12),
      child: Container(
        padding: const EdgeInsets.all(12),
        decoration: BoxDecoration(
          color: palette.errorContainer,
          borderRadius: BorderRadius.circular(9),
        ),
        child: Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Padding(
              padding: const EdgeInsets.only(top: 2),
              child: Icon(icon, size: 15, color: palette.danger),
            ),
            const SizedBox(width: 9),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    message,
                    style: TextStyle(
                      fontSize: 12.5,
                      fontWeight: boldMessage
                          ? FontWeight.w600
                          : FontWeight.normal,
                      height: 1.5,
                      color: palette.onErrorContainer,
                    ),
                  ),
                  if (detail != null) ...[
                    const SizedBox(height: 2),
                    Text(
                      detail!,
                      style: TextStyle(
                        fontSize: 12,
                        height: 1.45,
                        color: palette.onErrorContainer,
                      ),
                    ),
                  ],
                ],
              ),
            ),
          ],
        ),
      ),
    );
  }
}

class _Pill extends StatelessWidget {
  const _Pill({
    required this.icon,
    required this.label,
    required this.palette,
    this.tone,
    this.bold = false,
    this.tabular = false,
  });

  final IconData icon;
  final String label;
  final AppPalette palette;
  final Color? tone;
  final bool bold;
  final bool tabular;

  @override
  Widget build(BuildContext context) {
    final color = tone == null
        ? palette.textMuted
        : palette.resolveSemantic(tone!);
    final bg = tone == null ? palette.raised : color.withValues(alpha: 0.13);
    return Container(
      padding: EdgeInsets.symmetric(
        horizontal: bold ? 8 : 9,
        vertical: bold ? 3.5 : 5,
      ),
      decoration: BoxDecoration(
        color: bg,
        borderRadius: BorderRadius.circular(20),
      ),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          Icon(icon, size: bold ? 12.5 : 13, color: color),
          SizedBox(width: bold ? 5 : 6),
          // Flexible, because a Wrap hands its children the full line width
          // and these labels carry timestamps: on a phone a single one is
          // wider than the card, and a fixed Text would overflow rather than
          // wrap.
          Flexible(
            child: Text(
              label,
              style: TextStyle(
                fontSize: 11.5,
                fontWeight: bold ? FontWeight.w600 : FontWeight.normal,
                color: color,
                fontFeatures: tabular
                    ? const [FontFeature.tabularFigures()]
                    : null,
              ),
            ),
          ),
        ],
      ),
    );
  }
}

class _AutomationEditor extends StatefulWidget {
  const _AutomationEditor({required this.apiClient, this.existing});

  final TuringApi apiClient;
  final Automation? existing;

  @override
  State<_AutomationEditor> createState() => _AutomationEditorState();
}

class _AutomationEditorState extends State<_AutomationEditor> {
  late final TextEditingController _name = TextEditingController(
    text: widget.existing?.name ?? '',
  );
  late final TextEditingController _prompt = TextEditingController(
    text: widget.existing?.prompt ?? '',
  );
  late final TextEditingController _interval = TextEditingController(
    text:
        (widget.existing?.schedule.kind == AutomationScheduleKind.interval
                ? widget.existing!.schedule.intervalMinutes
                : 60)
            .toString(),
  );
  late AutomationScheduleKind _kind =
      widget.existing?.schedule.kind ?? AutomationScheduleKind.interval;
  late TimeOfDay _dailyTime = localTimeFromUtcMinute(
    widget.existing?.schedule.kind == AutomationScheduleKind.daily
        ? widget.existing!.schedule.dailyMinuteUtc
        : 9 * 60,
  );
  late final Set<AutomationTool> _allowed = {...?widget.existing?.allowedTools};
  late AutomationResultPushPolicy _resultPushPolicy =
      widget.existing?.resultPushPolicy ??
      AutomationResultPushPolicy.failuresOnly;
  late final TextEditingController _resultChannelBindingId =
      TextEditingController(
        text: widget.existing?.resultChannelBindingId ?? '',
      );
  late Future<List<ToolDescriptor>> _tools;
  late Future<List<Skill>> _skills;
  bool _saving = false;
  String? _error;

  @override
  void initState() {
    super.initState();
    _tools = widget.apiClient.listTools();
    _skills = widget.apiClient.listSkills();
  }

  @override
  void dispose() {
    _name.dispose();
    _prompt.dispose();
    _interval.dispose();
    _resultChannelBindingId.dispose();
    super.dispose();
  }

  AutomationSchedule? _schedule() {
    switch (_kind) {
      case AutomationScheduleKind.interval:
        final minutes = int.tryParse(_interval.text.trim());
        // Bounded here as well as on the server so the reason appears next to
        // the field rather than as a failed round trip.
        if (minutes == null || minutes < 1 || minutes > 7 * 24 * 60) {
          return null;
        }
        return AutomationSchedule.interval(minutes);
      case AutomationScheduleKind.daily:
        return AutomationSchedule.daily(utcMinuteFromLocalTime(_dailyTime));
      case AutomationScheduleKind.event:
        return const AutomationSchedule.event();
    }
  }

  Future<void> _save() async {
    if (_saving) return;
    final name = _name.text.trim();
    final prompt = _prompt.text.trim();
    if (name.isEmpty || prompt.isEmpty) {
      setState(() => _error = 'An automation needs both a name and a prompt.');
      return;
    }
    final schedule = _schedule();
    if (schedule == null) {
      setState(
        () => _error =
            'An interval must be a whole number of minutes, at least 1 and at '
            'most 10080 (a week).',
      );
      return;
    }
    setState(() {
      _saving = true;
      _error = null;
    });
    try {
      final existing = widget.existing;
      if (existing == null) {
        await widget.apiClient.createAutomation(
          name: name,
          prompt: prompt,
          schedule: schedule,
          // New automations start enabled: saving one you then have to switch
          // on reads as a bug the first time it does not run.
          enabled: true,
          allowedTools: _allowed.toList(growable: false),
          resultPushPolicy: _resultPushPolicy,
          resultChannelBindingId: _resultChannelBindingId.text.trim(),
        );
      } else {
        await widget.apiClient.updateAutomation(
          automationId: existing.automationId,
          name: name,
          prompt: prompt,
          schedule: schedule,
          allowedTools: _allowed.toList(growable: false),
          resultPushPolicy: _resultPushPolicy,
          resultChannelBindingId: _resultChannelBindingId.text.trim(),
        );
      }
      if (!mounted) return;
      Navigator.of(context).pop(true);
    } catch (error) {
      if (!mounted) return;
      setState(() {
        _saving = false;
        _error = _formatError(error);
      });
    }
  }

  static const _intervalPresets = <(String, int)>[
    ('15m', 15),
    ('1h', 60),
    ('6h', 360),
    ('1d', 1440),
  ];

  Widget _schedulePreview(AppPalette palette) {
    final schedule = _schedule();
    if (schedule == null) {
      return Text(
        'Enter a whole number between 1 and 10080 minutes (a week).',
        key: const Key('automation-schedule-preview'),
        style: TextStyle(fontSize: 12, color: palette.warning),
      );
    }
    return Container(
      key: const Key('automation-schedule-preview'),
      padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 7),
      decoration: BoxDecoration(
        color: palette.raised,
        borderRadius: BorderRadius.circular(8),
        border: Border.all(color: palette.border),
      ),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          Icon(Icons.schedule_outlined, size: 14, color: palette.cyan),
          const SizedBox(width: 7),
          Flexible(
            child: Text(
              'Runs: ${describeSchedule(schedule)}',
              style: TextStyle(
                fontSize: 12.5,
                color: palette.text,
                fontFeatures: const [FontFeature.tabularFigures()],
              ),
            ),
          ),
        ],
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    // The dialog has to fit a phone as well as a desktop window; a fixed width
    // would overflow below about 540px.
    final width = MediaQuery.sizeOf(context).width;
    final parsedInterval = int.tryParse(_interval.text.trim());
    return AlertDialog(
      title: Text(
        widget.existing == null ? 'New automation' : 'Edit automation',
      ),
      content: SizedBox(
        width: width < 540 ? width - 80 : 460,
        child: SingleChildScrollView(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              TextField(
                controller: _name,
                autofocus: true,
                decoration: const InputDecoration(
                  labelText: 'Name',
                  helperText: 'How you will recognise it in a list',
                ),
              ),
              const SizedBox(height: 16),
              TextField(
                controller: _prompt,
                minLines: 3,
                maxLines: 8,
                decoration: const InputDecoration(
                  labelText: 'Prompt',
                  alignLabelWithHint: true,
                  helperText: 'Sent as if you had typed it, every time it runs',
                ),
              ),
              const SizedBox(height: 20),
              Text(
                'When it runs',
                style: TextStyle(
                  fontSize: 13,
                  fontWeight: FontWeight.w600,
                  color: palette.text,
                ),
              ),
              const SizedBox(height: 8),
              SegmentedButton<AutomationScheduleKind>(
                segments: const [
                  ButtonSegment(
                    value: AutomationScheduleKind.interval,
                    label: Text('Every'),
                  ),
                  ButtonSegment(
                    value: AutomationScheduleKind.daily,
                    label: Text('Daily'),
                  ),
                ],
                selected: {_kind},
                onSelectionChanged: (selection) =>
                    setState(() => _kind = selection.first),
              ),
              const SizedBox(height: 12),
              if (_kind == AutomationScheduleKind.interval) ...[
                TextField(
                  controller: _interval,
                  keyboardType: TextInputType.number,
                  onChanged: (_) => setState(() {}),
                  decoration: const InputDecoration(
                    labelText: 'Minutes between runs',
                    helperText: 'At least 1, at most 10080 (a week)',
                  ),
                ),
                const SizedBox(height: 8),
                Wrap(
                  spacing: 6,
                  runSpacing: 6,
                  children: [
                    for (final (label, minutes) in _intervalPresets)
                      ChoiceChip(
                        label: Text(label),
                        selected: parsedInterval == minutes,
                        onSelected: (_) => setState(() {
                          _interval.text = '$minutes';
                        }),
                      ),
                  ],
                ),
              ] else
                Row(
                  children: [
                    Expanded(
                      child: Text(
                        'At ${_dailyTime.hour.toString().padLeft(2, '0')}:'
                        '${_dailyTime.minute.toString().padLeft(2, '0')} '
                        'your time',
                        style: TextStyle(fontSize: 13.5, color: palette.text),
                      ),
                    ),
                    TextButton(
                      onPressed: () async {
                        final picked = await showTimePicker(
                          context: context,
                          initialTime: _dailyTime,
                        );
                        if (picked != null) {
                          setState(() => _dailyTime = picked);
                        }
                      },
                      child: const Text('Change'),
                    ),
                  ],
                ),
              const SizedBox(height: 10),
              _schedulePreview(palette),
              if (_kind == AutomationScheduleKind.daily) ...[
                const SizedBox(height: 6),
                Text(
                  'Kept as a fixed time in UTC, so daylight saving can shift '
                  'what that is locally by an hour.',
                  style: TextStyle(fontSize: 12, color: palette.textMuted),
                ),
              ],
              const SizedBox(height: 20),
              Text(
                'Outward result push (optional)',
                style: TextStyle(
                  fontSize: 13,
                  fontWeight: FontWeight.w600,
                  color: palette.text,
                ),
              ),
              const SizedBox(height: 6),
              Text(
                'Decides whether run outcomes are pushed to a single channel '
                'binding. Defaults to failures only so quiet daily runs send '
                'nothing.',
                style: TextStyle(
                  fontSize: 12.5,
                  height: 1.5,
                  color: palette.textMuted,
                ),
              ),
              const SizedBox(height: 8),
              DropdownButtonFormField<AutomationResultPushPolicy>(
                key: const ValueKey('automation-result-push-policy'),
                initialValue: _resultPushPolicy,
                isExpanded: true,
                decoration: const InputDecoration(
                  labelText: 'Result push policy',
                ),
                items: [
                  for (final p in AutomationResultPushPolicy.values)
                    DropdownMenuItem(
                      value: p,
                      child: Text(p.label, overflow: TextOverflow.ellipsis),
                    ),
                ],
                onChanged: _saving
                    ? null
                    : (value) {
                        if (value != null) {
                          setState(() => _resultPushPolicy = value);
                        }
                      },
              ),
              const SizedBox(height: 8),
              TextField(
                key: const ValueKey('automation-result-channel-field'),
                controller: _resultChannelBindingId,
                enabled: !_saving,
                decoration: const InputDecoration(
                  labelText: 'Channel binding ID (optional)',
                  hintText: 'Leave empty to keep results in Turing only',
                ),
              ),
              const SizedBox(height: 20),
              Text(
                'Skills available while it runs',
                style: TextStyle(
                  fontSize: 13,
                  fontWeight: FontWeight.w600,
                  color: palette.text,
                ),
              ),
              const SizedBox(height: 6),
              Text(
                'An unattended run can select any enabled skill whose '
                'capabilities you have granted. A skill can guide how the '
                'agent uses this automation\'s allowed tools; it does not '
                'grant those tools. The ready set is frozen when each run '
                'is queued.',
                style: TextStyle(
                  fontSize: 12.5,
                  height: 1.5,
                  color: palette.textMuted,
                ),
              ),
              const SizedBox(height: 8),
              _AutomationSkills(skills: _skills),
              const SizedBox(height: 20),
              Text(
                'What it may use, without asking',
                style: TextStyle(
                  fontSize: 13,
                  fontWeight: FontWeight.w600,
                  color: palette.text,
                ),
              ),
              const SizedBox(height: 6),
              Text(
                'These are the only tools this automation may use, reads '
                'included, and it uses them without asking, even ones that '
                'would normally stop and ask you. Nobody is there to answer '
                'when an automation runs, so tick only the ones you are '
                'willing to have run on their own. Ticking one here does not '
                'affect any conversation you drive by hand.',
                style: TextStyle(
                  fontSize: 12.5,
                  height: 1.5,
                  color: palette.textMuted,
                ),
              ),
              const SizedBox(height: 10),
              _AllowlistPicker(
                tools: _tools,
                selected: _allowed,
                onChanged: (tool, checked) => setState(() {
                  if (checked) {
                    _allowed.add(tool);
                  } else {
                    _allowed.remove(tool);
                  }
                }),
              ),
              const SizedBox(height: 14),
              // The whole consent, restated as one sentence, right above Save.
              Container(
                padding: const EdgeInsets.all(12),
                decoration: BoxDecoration(
                  color: palette.raised,
                  borderRadius: BorderRadius.circular(9),
                  border: Border.all(color: palette.border),
                ),
                child: Text(
                  describeAllowlist(_allowed.toList(growable: false)),
                  style: TextStyle(
                    fontSize: 12.5,
                    height: 1.5,
                    color: palette.text,
                  ),
                ),
              ),
              if (_error != null) ...[
                const SizedBox(height: 14),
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
          onPressed: _saving ? null : () => Navigator.of(context).pop(false),
          child: const Text('Cancel'),
        ),
        FilledButton(
          onPressed: _saving ? null : _save,
          child: Text(_saving ? 'Saving...' : 'Save'),
        ),
      ],
    );
  }
}

class _AutomationSkills extends StatelessWidget {
  const _AutomationSkills({required this.skills});

  final Future<List<Skill>> skills;

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    return FutureBuilder<List<Skill>>(
      future: skills,
      builder: (context, snapshot) {
        if (snapshot.connectionState != ConnectionState.done) {
          return const SizedBox.square(
            dimension: 18,
            child: CircularProgressIndicator(strokeWidth: 2),
          );
        }
        if (snapshot.hasError) {
          return Text(
            'The skill library could not be read, so this cannot say which '
            'skills will be available.',
            style: TextStyle(fontSize: 12.5, color: palette.danger),
          );
        }
        final ready =
            (snapshot.data ?? const <Skill>[])
                .where(
                  (skill) =>
                      skill.enabled &&
                      skill.parseError.isEmpty &&
                      skill.missingCapabilities.isEmpty,
                )
                .toList()
              ..sort((a, b) => a.skillId.compareTo(b.skillId));
        if (ready.isEmpty) {
          return Text(
            'No skill is enabled and fully granted right now.',
            style: TextStyle(fontSize: 12.5, color: palette.textMuted),
          );
        }
        return Wrap(
          spacing: 8,
          runSpacing: 8,
          children: [
            for (final skill in ready)
              Chip(label: Text('${skill.name} (${skill.skillId})')),
          ],
        );
      },
    );
  }
}

/// Read-only memory tools that automations may explicitly allowlist.
const _automationReadOnlyMemoryTools = {'memory.search', 'memory.read'};

/// Whether the orchestrator refuses this tool to automations unconditionally:
/// connected-account integrations, A2A peers, web tools, team delegation, and
/// any non-read-only memory tool (such as memory.remember).
bool _isToolUnavailableToAutomations(String serverName, String toolName) {
  if (serverName == 'integrations' ||
      serverName == 'team' ||
      serverName == 'web' ||
      serverName == 'a2a') {
    return true;
  }
  if (serverName == 'memory') {
    return !_automationReadOnlyMemoryTools.contains(toolName);
  }
  if (serverName == 'skills') {
    return toolName.toLowerCase().startsWith('skills.');
  }
  return false;
}

/// Every tool an automation may be allowed, with a tick against each.
///
/// Safe tools appear beside approval-gated ones: the allowlist bounds every
/// tool an automation's run calls, so a safe read it was never given fails
/// the run. A disabled tool does not appear, since nothing may run it.
class _AllowlistPicker extends StatelessWidget {
  const _AllowlistPicker({
    required this.tools,
    required this.selected,
    required this.onChanged,
  });

  final Future<List<ToolDescriptor>> tools;
  final Set<AutomationTool> selected;
  final void Function(AutomationTool tool, bool checked) onChanged;

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(
          'Connected-account integrations, A2A peers, memory.remember, web '
          'tools and team delegation are not available to automations. '
          'Read-only memory tools (memory.search and memory.read) can be '
          'allowed below.',
          style: TextStyle(fontSize: 12.5, color: palette.textMuted),
        ),
        const SizedBox(height: 8),
        FutureBuilder<List<ToolDescriptor>>(
          future: tools,
          builder: (context, snapshot) {
            if (snapshot.connectionState != ConnectionState.done) {
              return const Padding(
                padding: EdgeInsets.symmetric(vertical: 12),
                child: SizedBox.square(
                  dimension: 18,
                  child: CircularProgressIndicator(strokeWidth: 2),
                ),
              );
            }
            if (snapshot.hasError) {
              // Not "no tools": claiming an empty list here would invite someone
              // to save an allowlist they never got to see.
              return Text(
                'The list of tools could not be read, so this cannot say what is '
                'available to allow. Existing ticks are unchanged.',
                style: TextStyle(fontSize: 12.5, color: palette.danger),
              );
            }
            // Integration, team and write-memory tools are refused to
            // automations unconditionally on the server, so offering one here
            // would be a tick that can only fail at Save. Read-only memory
            // tools (memory.search and memory.read) are opt-in and offered.
            final offered = (snapshot.data ?? const <ToolDescriptor>[])
                .where(
                  (tool) =>
                      (tool.policy == ToolPolicy.safe ||
                          tool.policy == ToolPolicy.approvalRequired) &&
                      !_isToolUnavailableToAutomations(
                        tool.serverName,
                        tool.toolName,
                      ),
                )
                .map(
                  (tool) => AutomationTool(
                    serverName: tool.serverName,
                    toolName: tool.toolName,
                  ),
                )
                .toList();
            // An entry for a tool no server currently offers is still enforced if
            // that tool comes back, and is still sent on every save. Hiding it
            // would make it un-untickable — a permission the user cannot withdraw
            // because they cannot see it.
            final stale = selected
                .where((tool) => !offered.contains(tool))
                .toList();
            final rows = [...offered, ...stale]
              ..sort((a, b) => a.toolName.compareTo(b.toolName));
            if (rows.isEmpty) {
              return Text(
                'No tool is available to allow right now.',
                style: TextStyle(fontSize: 12.5, color: palette.textMuted),
              );
            }
            return Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                for (final tool in rows)
                  CheckboxListTile(
                    dense: true,
                    contentPadding: EdgeInsets.zero,
                    controlAffinity: ListTileControlAffinity.leading,
                    value: selected.contains(tool),
                    onChanged: (checked) => onChanged(tool, checked ?? false),
                    title: Text(
                      tool.toolName,
                      style: TextStyle(
                        fontSize: 13,
                        fontFamily: 'monospace',
                        color: palette.text,
                      ),
                    ),
                    subtitle: Text(
                      // A stale entry from a server automations may never use
                      // is not coming back: while it stays ticked, every save
                      // of this automation is refused, so the copy has to say
                      // what unticking is for rather than promise a return.
                      stale.contains(tool)
                          ? (_isToolUnavailableToAutomations(
                                  tool.serverName,
                                  tool.toolName,
                                )
                                ? 'from ${tool.serverName} — not available to '
                                      'automations; untick it to save this '
                                      'automation'
                                : 'from ${tool.serverName} — not offered right '
                                      'now, but still allowed if it comes back')
                          : 'from ${tool.serverName}',
                      style: TextStyle(
                        fontSize: 11.5,
                        color: palette.textMuted,
                      ),
                    ),
                  ),
              ],
            );
          },
        ),
      ],
    );
  }
}
