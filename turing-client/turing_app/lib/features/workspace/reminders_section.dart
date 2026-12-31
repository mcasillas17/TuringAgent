import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../models/reminder.dart';
import '../../networking/api_client.dart';

/// Structured prospective-memory reminders section (PRS-001) mounted inside
/// the Automations workspace page. Follows the Beyond the Spider-Verse
/// Chromatic Ink Workbench tokens from DESIGN.md via [AppColors.of].
class RemindersSection extends StatefulWidget {
  const RemindersSection({super.key, required this.apiClient});

  final TuringApi apiClient;

  @override
  State<RemindersSection> createState() => _RemindersSectionState();
}

class _RemindersSectionState extends State<RemindersSection> {
  List<Reminder>? _reminders;
  bool _loading = true;
  bool _unsupported = false;
  bool _includeTerminal = false;
  Object? _error;
  final Set<String> _busy = <String>{};

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void didUpdateWidget(covariant RemindersSection oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.apiClient != widget.apiClient) {
      _load();
    }
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final list = await widget.apiClient.listReminders(
        includeTerminal: _includeTerminal,
      );
      if (!mounted) return;
      setState(() {
        _reminders = list;
        _unsupported = false;
        _loading = false;
      });
    } catch (error) {
      if (!mounted) return;
      if (error is TuringApiException &&
          (error.code == 'reminders_unsupported' ||
              error.code == 'unimplemented')) {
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
    }
  }

  void _report(String message) {
    if (!mounted) return;
    ScaffoldMessenger.maybeOf(
      context,
    )?.showSnackBar(SnackBar(content: Text(message)));
  }

  Future<void> _runFor(
    String reminderId,
    Future<void> Function() op,
    String failLead,
  ) async {
    if (!_busy.add(reminderId)) return;
    setState(() {});
    try {
      await op();
      await _load();
    } catch (error) {
      final detail = error is TuringApiException ? error.message : '$error';
      _report('$failLead: $detail');
      await _load();
    } finally {
      _busy.remove(reminderId);
      if (mounted) setState(() {});
    }
  }

  Future<void> _openEditor({Reminder? existing}) async {
    final saved = await showDialog<bool>(
      context: context,
      builder: (_) => _ReminderEditorDialog(
        apiClient: widget.apiClient,
        existing: existing,
      ),
    );
    if (saved == true && mounted) {
      await _load();
    }
  }

  Future<void> _confirmDelete(Reminder reminder) async {
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (dialogContext) => AlertDialog(
        title: Text('Delete "${reminder.title}"?'),
        content: const Text(
          'Removes this reminder permanently and withdraws any unsent channel '
          'delivery for it.',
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
    await _runFor(
      reminder.reminderId,
      () => widget.apiClient.deleteReminder(reminderId: reminder.reminderId),
      'Could not delete reminder',
    );
  }

  @override
  Widget build(BuildContext context) {
    if (_unsupported) return const SizedBox.shrink();
    final palette = AppColors.of(context);
    return Padding(
      padding: const EdgeInsets.only(top: 28),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Wrap(
            spacing: 8,
            runSpacing: 8,
            alignment: WrapAlignment.spaceBetween,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  Icon(Icons.alarm_outlined, size: 20, color: palette.cyan),
                  const SizedBox(width: 8),
                  Text(
                    'Reminders',
                    style: TextStyle(
                      fontSize: 16,
                      fontWeight: FontWeight.w600,
                      letterSpacing: -0.1,
                      color: palette.text,
                    ),
                  ),
                ],
              ),
              Wrap(
                spacing: 8,
                runSpacing: 6,
                crossAxisAlignment: WrapCrossAlignment.center,
                children: [
                  FilterChip(
                    label: const Text('Show completed'),
                    selected: _includeTerminal,
                    onSelected: (selected) {
                      setState(() => _includeTerminal = selected);
                      _load();
                    },
                  ),
                  IconButton(
                    tooltip: 'Refresh reminders',
                    onPressed: _loading ? null : _load,
                    icon: const Icon(Icons.refresh, size: 18),
                  ),
                  FilledButton.tonalIcon(
                    key: const ValueKey('new-reminder-button'),
                    onPressed: () => _openEditor(),
                    icon: const Icon(Icons.add_alarm, size: 17),
                    label: const Text('New reminder'),
                  ),
                ],
              ),
            ],
          ),
          const SizedBox(height: 6),
          Text(
            'Structured prospective memory with explicit IANA timezones. '
            'Reminders deliver at most once per state version, surface missed '
            'deliveries in Needs you, and never trigger unattended tools.',
            style: TextStyle(
              fontSize: 12.5,
              height: 1.45,
              color: palette.textMuted,
            ),
          ),
          const SizedBox(height: 12),
          _buildBody(palette),
        ],
      ),
    );
  }

  Widget _buildBody(AppPalette palette) {
    if (_error != null) {
      return Container(
        padding: const EdgeInsets.all(14),
        decoration: BoxDecoration(
          color: palette.errorContainer,
          borderRadius: BorderRadius.circular(10),
        ),
        child: Row(
          children: [
            Icon(Icons.error_outline, size: 18, color: palette.danger),
            const SizedBox(width: 10),
            Expanded(
              child: Text(
                'Could not load reminders: $_error',
                style: TextStyle(
                  fontSize: 13,
                  color: palette.onErrorContainer,
                ),
              ),
            ),
            TextButton(onPressed: _load, child: const Text('Retry')),
          ],
        ),
      );
    }
    if (_loading && _reminders == null) {
      return Padding(
        padding: const EdgeInsets.symmetric(vertical: 18),
        child: Center(
          child: SizedBox.square(
            dimension: 20,
            child: CircularProgressIndicator(
              strokeWidth: 2,
              color: palette.cyan,
            ),
          ),
        ),
      );
    }
    final items = _reminders ?? const <Reminder>[];
    if (items.isEmpty) {
      return Container(
        padding: const EdgeInsets.all(16),
        decoration: BoxDecoration(
          color: palette.surface,
          borderRadius: BorderRadius.circular(12),
          border: Border.all(color: palette.border),
        ),
        child: Text(
          _includeTerminal
              ? 'No reminders yet.'
              : 'No active reminders. Create one to track an intended action '
                    'outside your memory beliefs.',
          style: TextStyle(fontSize: 13, color: palette.textMuted),
        ),
      );
    }
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (final reminder in items)
          Padding(
            padding: const EdgeInsets.only(bottom: 10),
            child: _ReminderCard(
              reminder: reminder,
              busy: _busy.contains(reminder.reminderId),
              onComplete: () => _runFor(
                reminder.reminderId,
                () => widget.apiClient.completeReminder(
                  reminderId: reminder.reminderId,
                ),
                'Could not complete reminder',
              ),
              onSnoozeMinutes: (minutes) => _runFor(
                reminder.reminderId,
                () => widget.apiClient.snoozeReminder(
                  reminderId: reminder.reminderId,
                  durationMinutes: minutes,
                ),
                'Could not snooze reminder',
              ),
              onEdit: () => _openEditor(existing: reminder),
              onCancel: () => _runFor(
                reminder.reminderId,
                () => widget.apiClient.cancelReminder(
                  reminderId: reminder.reminderId,
                ),
                'Could not cancel reminder',
              ),
              onDelete: () => _confirmDelete(reminder),
            ),
          ),
      ],
    );
  }
}

class _ReminderCard extends StatelessWidget {
  const _ReminderCard({
    required this.reminder,
    required this.busy,
    required this.onComplete,
    required this.onSnoozeMinutes,
    required this.onEdit,
    required this.onCancel,
    required this.onDelete,
  });

  final Reminder reminder;
  final bool busy;
  final VoidCallback onComplete;
  final ValueChanged<int> onSnoozeMinutes;
  final VoidCallback onEdit;
  final VoidCallback onCancel;
  final VoidCallback onDelete;

  Color _statusTone(AppPalette palette) => switch (reminder.status) {
    ReminderStatus.due =>
      reminder.deliveryStatus.isMissedOrHeld ? palette.danger : palette.warning,
    ReminderStatus.pending || ReminderStatus.snoozed => palette.cyan,
    ReminderStatus.delivered || ReminderStatus.completed => palette.success,
    ReminderStatus.cancelled || ReminderStatus.unknown => palette.textMuted,
  };

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    final tone = _statusTone(palette);
    final dueLabel = reminder.localDueWall.isNotEmpty
        ? '${reminder.localDueWall.replaceFirst('T', ' ')} (${reminder.timezone})'
        : '${reminder.dueAt?.toLocal() ?? 'Unscheduled'} (${reminder.timezone})';

    return Container(
      key: ValueKey('reminder-card-${reminder.reminderId}'),
      padding: const EdgeInsets.fromLTRB(16, 14, 16, 12),
      decoration: BoxDecoration(
        color: palette.surface,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(
          color: reminder.status == ReminderStatus.due
              ? tone.withValues(alpha: palette.isDark ? 0.45 : 0.35)
              : palette.border,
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
              _ReminderChip(label: reminder.status.label, color: tone),
              if (reminder.deliveryStatus != ReminderDeliveryStatus.none)
                _ReminderChip(
                  label: reminder.deliveryStatus.label,
                  color: reminder.deliveryStatus.isMissedOrHeld
                      ? palette.danger
                      : palette.textMuted,
                ),
              _ReminderChip(
                label: 'v${reminder.stateVersion}',
                color: palette.textMuted,
              ),
              if (reminder.channelBindingId.isNotEmpty)
                _ReminderChip(
                  label: 'Channel target',
                  color: palette.violet,
                ),
              if (reminder.automationId.isNotEmpty)
                _ReminderChip(
                  label: 'Linked automation',
                  color: palette.textMuted,
                ),
            ],
          ),
          const SizedBox(height: 8),
          Text(
            reminder.title,
            style: TextStyle(
              fontSize: 14.5,
              fontWeight: FontWeight.w600,
              color: palette.text,
            ),
          ),
          if (reminder.body.isNotEmpty) ...[
            const SizedBox(height: 4),
            Text(
              reminder.body,
              style: TextStyle(
                fontSize: 13,
                height: 1.45,
                color: palette.textMuted,
              ),
            ),
          ],
          const SizedBox(height: 6),
          Text(
            'Due: $dueLabel'
            '${reminder.deliveryReasonCode.isNotEmpty ? ' · ${reminder.deliveryReasonCode}' : ''}',
            style: TextStyle(
              fontSize: 12,
              color: palette.textMuted,
              fontFeatures: const [FontFeature.tabularFigures()],
            ),
          ),
          const SizedBox(height: 10),
          Wrap(
            spacing: 8,
            runSpacing: 6,
            children: [
              if (!reminder.status.isTerminal) ...[
                FilledButton.tonal(
                  onPressed: busy ? null : onComplete,
                  child: const Text('Complete'),
                ),
                OutlinedButton(
                  onPressed: busy ? null : () => onSnoozeMinutes(15),
                  child: const Text('Snooze 15m'),
                ),
                OutlinedButton(
                  onPressed: busy ? null : () => onSnoozeMinutes(60),
                  child: const Text('Snooze 1h'),
                ),
                TextButton(
                  onPressed: busy ? null : onEdit,
                  child: const Text('Edit'),
                ),
                TextButton(
                  onPressed: busy ? null : onCancel,
                  child: const Text('Cancel'),
                ),
              ],
              TextButton(
                onPressed: busy ? null : onDelete,
                child: const Text('Delete'),
              ),
            ],
          ),
        ],
      ),
    );
  }
}

class _ReminderChip extends StatelessWidget {
  const _ReminderChip({required this.label, required this.color});

  final String label;
  final Color color;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 3),
      decoration: BoxDecoration(
        color: color.withValues(alpha: 0.14),
        borderRadius: BorderRadius.circular(20),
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

class _ReminderEditorDialog extends StatefulWidget {
  const _ReminderEditorDialog({required this.apiClient, this.existing});

  final TuringApi apiClient;
  final Reminder? existing;

  @override
  State<_ReminderEditorDialog> createState() => _ReminderEditorDialogState();
}

class _ReminderEditorDialogState extends State<_ReminderEditorDialog> {
  static const _commonTimezones = <String>[
    'UTC',
    'America/New_York',
    'America/Chicago',
    'America/Denver',
    'America/Los_Angeles',
    'Europe/London',
    'Europe/Berlin',
    'Asia/Tokyo',
    'Australia/Sydney',
  ];

  late final TextEditingController _title = TextEditingController(
    text: widget.existing?.title ?? '',
  );
  late final TextEditingController _body = TextEditingController(
    text: widget.existing?.body ?? '',
  );
  late final TextEditingController _wall = TextEditingController(
    text: widget.existing?.localDueWall.isNotEmpty == true
        ? widget.existing!.localDueWall
        : _defaultWallTime(),
  );
  late final TextEditingController _timezone = TextEditingController(
    text: widget.existing?.timezone ?? 'UTC',
  );
  late final TextEditingController _channelBindingId = TextEditingController(
    text: widget.existing?.channelBindingId ?? '',
  );
  bool _preserveWallTime = true;
  bool _saving = false;
  String? _error;

  static String _defaultWallTime() {
    final target = DateTime.now().toUtc().add(const Duration(hours: 1));
    final y = target.year.toString().padLeft(4, '0');
    final m = target.month.toString().padLeft(2, '0');
    final d = target.day.toString().padLeft(2, '0');
    final hh = target.hour.toString().padLeft(2, '0');
    final mm = target.minute.toString().padLeft(2, '0');
    return '$y-$m-${d}T$hh:$mm:00';
  }

  @override
  void dispose() {
    _title.dispose();
    _body.dispose();
    _wall.dispose();
    _timezone.dispose();
    _channelBindingId.dispose();
    super.dispose();
  }

  Future<void> _save() async {
    final title = _title.text.trim();
    final timezone = _timezone.text.trim();
    final wall = _wall.text.trim();
    if (title.isEmpty) {
      setState(() => _error = 'Title is required.');
      return;
    }
    if (timezone.isEmpty) {
      setState(() => _error = 'IANA timezone is required (e.g. UTC).');
      return;
    }
    if (wall.isEmpty) {
      setState(
        () => _error =
            'Due local time is required in YYYY-MM-DDTHH:MM:SS format.',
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
        await widget.apiClient.createReminder(
          title: title,
          body: _body.text.trim(),
          timezone: timezone,
          localDueWall: wall,
          channelBindingId: _channelBindingId.text.trim(),
        );
      } else {
        final bindingText = _channelBindingId.text.trim();
        await widget.apiClient.updateReminder(
          reminderId: existing.reminderId,
          title: title,
          body: _body.text.trim(),
          timezone: timezone,
          localDueWall: wall == existing.localDueWall ? '' : wall,
          preserveWallTime: _preserveWallTime,
          channelBindingId: bindingText,
          clearChannelBindingId:
              bindingText.isEmpty && existing.channelBindingId.isNotEmpty,
        );
      }
      if (!mounted) return;
      Navigator.of(context).pop(true);
    } catch (error) {
      if (!mounted) return;
      setState(() {
        _saving = false;
        _error = error is TuringApiException ? error.message : '$error';
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    final isEdit = widget.existing != null;
    return AlertDialog(
      title: Text(isEdit ? 'Edit reminder' : 'New reminder'),
      content: SizedBox(
        width: 440,
        child: SingleChildScrollView(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              TextField(
                key: const ValueKey('reminder-title-field'),
                controller: _title,
                decoration: const InputDecoration(
                  labelText: 'Title',
                  hintText: 'Follow up on release checklist',
                ),
              ),
              const SizedBox(height: 12),
              TextField(
                key: const ValueKey('reminder-body-field'),
                controller: _body,
                minLines: 2,
                maxLines: 4,
                decoration: const InputDecoration(
                  labelText: 'Notes (optional)',
                  hintText: 'Stored as structured reminder text, not a belief.',
                ),
              ),
              const SizedBox(height: 12),
              TextField(
                key: const ValueKey('reminder-wall-field'),
                controller: _wall,
                decoration: const InputDecoration(
                  labelText: 'Due local date/time (YYYY-MM-DDTHH:MM:SS)',
                  hintText: '2026-12-31T09:00:00',
                ),
              ),
              const SizedBox(height: 12),
              TextField(
                key: const ValueKey('reminder-tz-field'),
                controller: _timezone,
                decoration: const InputDecoration(
                  labelText: 'IANA timezone',
                  hintText: 'America/New_York',
                ),
              ),
              const SizedBox(height: 8),
              Wrap(
                spacing: 6,
                runSpacing: 6,
                children: [
                  for (final tz in _commonTimezones)
                    ActionChip(
                      label: Text(tz, style: const TextStyle(fontSize: 11)),
                      onPressed: () => _timezone.text = tz,
                    ),
                ],
              ),
              if (isEdit) ...[
                const SizedBox(height: 8),
                CheckboxListTile(
                  contentPadding: EdgeInsets.zero,
                  value: _preserveWallTime,
                  onChanged: (v) =>
                      setState(() => _preserveWallTime = v ?? true),
                  title: const Text(
                    'Keep local wall time when changing timezone',
                    style: TextStyle(fontSize: 12.5),
                  ),
                ),
              ],
              const SizedBox(height: 12),
              TextField(
                key: const ValueKey('reminder-channel-field'),
                controller: _channelBindingId,
                decoration: const InputDecoration(
                  labelText: 'Channel binding ID (optional)',
                  hintText: 'Leave empty for in-app Needs you only',
                ),
              ),
              if (_error != null) ...[
                const SizedBox(height: 10),
                Text(
                  _error!,
                  style: TextStyle(fontSize: 12.5, color: palette.danger),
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
          key: const ValueKey('reminder-save-button'),
          onPressed: _saving ? null : _save,
          child: Text(_saving ? 'Saving…' : 'Save'),
        ),
      ],
    );
  }
}
