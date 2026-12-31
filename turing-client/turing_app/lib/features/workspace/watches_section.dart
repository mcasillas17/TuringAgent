import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../models/integration.dart';
import '../../models/watch.dart';
import '../../networking/api_client.dart';

/// Proactive GitHub watches management section (PRO-001) rendered inside the
/// Automations page beneath the owner's quiet switch.
class WatchesSection extends StatefulWidget {
  const WatchesSection({super.key, required this.apiClient});

  final TuringApi apiClient;

  @override
  State<WatchesSection> createState() => _WatchesSectionState();
}

class _WatchesSectionState extends State<WatchesSection> {
  WatchListSnapshot? _snapshot;
  bool _loading = true;
  bool _unsupported = false;
  Object? _error;
  final Set<String> _busy = <String>{};

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void didUpdateWidget(covariant WatchesSection oldWidget) {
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
      final snap = await widget.apiClient.listWatches();
      if (!mounted) return;
      setState(() {
        _snapshot = snap;
        _unsupported = false;
        _loading = false;
      });
    } catch (error) {
      if (!mounted) return;
      if (error is TuringApiException &&
          (error.code == 'watches_unsupported' ||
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
    String watchId,
    Future<void> Function() op,
    String failLead,
  ) async {
    if (!_busy.add(watchId)) return;
    setState(() {});
    try {
      await op();
      await _load();
    } catch (error) {
      final detail = error is TuringApiException ? error.message : '$error';
      _report('$failLead: $detail');
      await _load();
    } finally {
      _busy.remove(watchId);
      if (mounted) setState(() {});
    }
  }

  Future<void> _openEditor({GitHubWatch? existing}) async {
    List<IntegrationConnection> githubConns = const [];
    if (existing == null) {
      try {
        final conns = await widget.apiClient.listConnections();
        githubConns = conns
            .where(
              (c) =>
                  c.provider == IntegrationProviderKind.github &&
                  c.state == IntegrationConnectionState.connected,
            )
            .toList(growable: false);
      } catch (error) {
        _report('Could not read GitHub connections: $error');
        return;
      }
      if (!mounted) return;
      if (githubConns.isEmpty) {
        _report(
          'Connect a GitHub account in Integrations before adding a watch.',
        );
        return;
      }
    }
    if (!mounted) return;
    final saved = await showDialog<bool>(
      context: context,
      builder: (_) => _WatchEditorDialog(
        apiClient: widget.apiClient,
        existing: existing,
        githubConnections: githubConns,
      ),
    );
    if (saved == true && mounted) {
      await _load();
    }
  }

  Future<void> _openModeDialog(GitHubWatch watch, bool autoAvailable) async {
    final changed = await showDialog<bool>(
      context: context,
      builder: (_) => _WatchModeDialog(
        apiClient: widget.apiClient,
        watch: watch,
        autoModeAvailable: autoAvailable,
      ),
    );
    if (changed == true && mounted) {
      await _load();
    }
  }

  Future<void> _openThreadsDialog(GitHubWatch watch) async {
    await showDialog<void>(
      context: context,
      builder: (_) => _WatchThreadsDialog(
        apiClient: widget.apiClient,
        watch: watch,
      ),
    );
  }

  Future<void> _confirmDelete(GitHubWatch watch) async {
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (dialogContext) => AlertDialog(
        title: Text('Delete "${watch.name}"?'),
        content: const Text(
          'Polling stops immediately and held third-party excerpts are '
          'cleared by the retention sweep.',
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
      watch.watchId,
      () => widget.apiClient.deleteWatch(watchId: watch.watchId),
      'Could not delete watch',
    );
  }

  @override
  Widget build(BuildContext context) {
    if (_unsupported) return const SizedBox.shrink();
    final palette = AppColors.of(context);
    final snapshot = _snapshot;
    return Padding(
      padding: const EdgeInsets.only(top: 24),
      child: Container(
        key: const ValueKey('watches-section'),
        padding: const EdgeInsets.all(16),
      decoration: BoxDecoration(
        color: palette.surface,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: palette.border),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Row(
            children: [
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      'GitHub watches',
                      style: TextStyle(
                        fontSize: 16,
                        fontWeight: FontWeight.w600,
                        color: palette.text,
                      ),
                    ),
                    const SizedBox(height: 4),
                    Text(
                      'Observe-first repository intake. Watches start disabled '
                      'and propose matching issues and comments in Needs you.',
                      style: TextStyle(
                        fontSize: 12.5,
                        height: 1.45,
                        color: palette.textMuted,
                      ),
                    ),
                  ],
                ),
              ),
              const SizedBox(width: 12),
              FilledButton.tonalIcon(
                key: const ValueKey('add-watch-button'),
                onPressed: () => _openEditor(),
                icon: const Icon(Icons.add, size: 16),
                label: const Text('Add watch'),
              ),
            ],
          ),
          const SizedBox(height: 12),
          if (_loading && snapshot == null)
            const Padding(
              padding: EdgeInsets.symmetric(vertical: 12),
              child: Center(
                child: SizedBox.square(
                  dimension: 20,
                  child: CircularProgressIndicator(strokeWidth: 2),
                ),
              ),
            )
          else if (_error != null)
            Row(
              children: [
                Expanded(
                  child: Text(
                    'Could not load watches: $_error',
                    style: TextStyle(fontSize: 13, color: palette.danger),
                  ),
                ),
                TextButton(onPressed: _load, child: const Text('Retry')),
              ],
            )
          else if (snapshot == null || snapshot.watches.isEmpty)
            Text(
              'No GitHub watches configured yet. Nothing polls until you add '
              'and enable one.',
              style: TextStyle(fontSize: 13, color: palette.textMuted),
            )
          else ...[
            if (snapshot.quietActive)
              Padding(
                padding: const EdgeInsets.only(bottom: 10),
                child: Text(
                  'Quiet mode is on — watch polling and automatic watch runs '
                  'are paused.',
                  style: TextStyle(
                    fontSize: 12.5,
                    fontWeight: FontWeight.w600,
                    color: palette.warning,
                  ),
                ),
              ),
            for (final watch in snapshot.watches)
              Padding(
                padding: const EdgeInsets.only(bottom: 10),
                child: _WatchCard(
                  watch: watch,
                  busy: _busy.contains(watch.watchId),
                  autoModeAvailable: snapshot.autoModeAvailable,
                  onToggle: (enabled) => _runFor(
                    watch.watchId,
                    () => widget.apiClient.setWatchEnabled(
                      watchId: watch.watchId,
                      enabled: enabled,
                    ),
                    'Could not toggle watch',
                  ),
                  onResume: () => _runFor(
                    watch.watchId,
                    () => widget.apiClient.resumeWatch(watchId: watch.watchId),
                    'Could not resume watch',
                  ),
                  onChangeMode: () =>
                      _openModeDialog(watch, snapshot.autoModeAvailable),
                  onManageThreads: () => _openThreadsDialog(watch),
                  onEdit: () => _openEditor(existing: watch),
                  onDelete: () => _confirmDelete(watch),
                ),
              ),
            ],
          ],
        ),
      ),
    );
  }
}

class _WatchCard extends StatelessWidget {
  const _WatchCard({
    required this.watch,
    required this.busy,
    required this.autoModeAvailable,
    required this.onToggle,
    required this.onResume,
    required this.onChangeMode,
    required this.onManageThreads,
    required this.onEdit,
    required this.onDelete,
  });

  final GitHubWatch watch;
  final bool busy;
  final bool autoModeAvailable;
  final ValueChanged<bool> onToggle;
  final VoidCallback onResume;
  final VoidCallback onChangeMode;
  final VoidCallback onManageThreads;
  final VoidCallback onEdit;
  final VoidCallback onDelete;

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    final (statusLabel, statusTone) = switch (watch.status) {
      WatchStatus.suspended => ('Suspended', palette.danger),
      WatchStatus.error => ('Error', palette.danger),
      WatchStatus.backlog => ('Backlog', palette.warning),
      WatchStatus.healthy => ('Healthy', palette.success),
      WatchStatus.paused =>
        watch.quietHeld
            ? ('Quiet', palette.warning)
            : ('Paused', palette.textMuted),
      WatchStatus.unknown => ('Unknown', palette.textMuted),
    };
    final reposLabel = watch.repositories
        .map((r) => '${r.displayName} (last seen)')
        .join(', ');
    final scopeLabel = watch.actorScope == WatchActorScope.anyone
        ? 'Anyone (observe-only)'
        : 'Listed actors (${watch.listedActors.length})';
    return Container(
      key: ValueKey('watch-card-${watch.watchId}'),
      padding: const EdgeInsets.all(14),
      decoration: BoxDecoration(
        color: palette.raised,
        borderRadius: BorderRadius.circular(10),
        border: Border.all(
          color: watch.suspended
              ? palette.danger.withValues(alpha: 0.45)
              : palette.border,
        ),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Row(
                      children: [
                        Flexible(
                          child: Text(
                            watch.name,
                            style: TextStyle(
                              fontSize: 14.5,
                              fontWeight: FontWeight.w600,
                              color: palette.text,
                            ),
                          ),
                        ),
                        const SizedBox(width: 8),
                        _StatusChip(label: statusLabel, color: statusTone),
                        const SizedBox(width: 6),
                        _StatusChip(
                          label: watch.effectiveMode == WatchMode.auto
                              ? 'Auto'
                              : 'Observe',
                          color: watch.effectiveMode == WatchMode.auto
                              ? palette.brand
                              : palette.textMuted,
                        ),
                      ],
                    ),
                    const SizedBox(height: 4),
                    Text(
                      reposLabel,
                      style: TextStyle(fontSize: 12.5, color: palette.textMuted),
                    ),
                    const SizedBox(height: 2),
                    Text(
                      '${watch.eventKinds.join(', ')} · $scopeLabel · every ${watch.pollIntervalSeconds}s',
                      style: TextStyle(fontSize: 12, color: palette.textMuted),
                    ),
                    if (watch.suspended && watch.suspendedCause.isNotEmpty) ...[
                      const SizedBox(height: 4),
                      Text(
                        'Suspended cause: ${watch.suspendedCause}',
                        style: TextStyle(
                          fontSize: 12,
                          fontWeight: FontWeight.w600,
                          color: palette.danger,
                        ),
                      ),
                    ],
                  ],
                ),
              ),
              Switch(
                key: ValueKey('watch-toggle-${watch.watchId}'),
                value: watch.enabled,
                onChanged: busy ? null : onToggle,
              ),
            ],
          ),
          const SizedBox(height: 8),
          Wrap(
            spacing: 8,
            runSpacing: 4,
            children: [
              if (watch.suspended)
                FilledButton.tonal(
                  onPressed: busy ? null : onResume,
                  child: const Text('Resume'),
                ),
              if (autoModeAvailable || watch.mode == WatchMode.auto)
                OutlinedButton(
                  onPressed: busy ? null : onChangeMode,
                  child: const Text('Mode'),
                ),
              TextButton(
                onPressed: busy ? null : onManageThreads,
                child: const Text('Threads'),
              ),
              TextButton(
                onPressed: busy ? null : onEdit,
                child: const Text('Edit'),
              ),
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

class _StatusChip extends StatelessWidget {
  const _StatusChip({required this.label, required this.color});

  final String label;
  final Color color;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 2),
      decoration: BoxDecoration(
        color: color.withValues(alpha: 0.14),
        borderRadius: BorderRadius.circular(999),
        border: Border.all(color: color.withValues(alpha: 0.35)),
      ),
      child: Text(
        label,
        style: TextStyle(
          fontSize: 11,
          fontWeight: FontWeight.w600,
          color: color,
        ),
      ),
    );
  }
}

class _WatchEditorDialog extends StatefulWidget {
  const _WatchEditorDialog({
    required this.apiClient,
    required this.githubConnections,
    this.existing,
  });

  final TuringApi apiClient;
  final List<IntegrationConnection> githubConnections;
  final GitHubWatch? existing;

  @override
  State<_WatchEditorDialog> createState() => _WatchEditorDialogState();
}

class _WatchEditorDialogState extends State<_WatchEditorDialog> {
  late final TextEditingController _nameController;
  late final TextEditingController _reposController;
  late final TextEditingController _actorsController;
  late final TextEditingController _botsController;
  late final TextEditingController _intervalController;
  late String _connectionId;
  late WatchActorScope _actorScope;
  late Set<String> _kinds;
  bool _saving = false;
  String? _error;

  @override
  void initState() {
    super.initState();
    final e = widget.existing;
    _nameController = TextEditingController(text: e?.name ?? '');
    _reposController = TextEditingController(
      text: e?.repositories.map((r) => r.displayName).join(', ') ?? '',
    );
    _actorsController = TextEditingController(
      text:
          e?.listedActors
              .where((a) => !a.isBot)
              .map((a) => a.login)
              .join(', ') ??
          '',
    );
    _botsController = TextEditingController(
      text:
          e?.listedActors
              .where((a) => a.isBot)
              .map((a) => a.login)
              .join(', ') ??
          '',
    );
    _intervalController = TextEditingController(
      text: '${e?.pollIntervalSeconds ?? 300}',
    );
    _connectionId =
        e?.connectionId ??
        (widget.githubConnections.isNotEmpty
            ? widget.githubConnections.first.connectionId
            : '');
    _actorScope = e?.actorScope ?? WatchActorScope.listed;
    _kinds = Set<String>.from(
      e?.eventKinds ?? const ['issue', 'pull_request', 'comment'],
    );
  }

  @override
  void dispose() {
    _nameController.dispose();
    _reposController.dispose();
    _actorsController.dispose();
    _botsController.dispose();
    _intervalController.dispose();
    super.dispose();
  }

  List<String> _splitCsv(String raw) => raw
      .split(RegExp(r'[,\n]'))
      .map((s) => s.trim())
      .where((s) => s.isNotEmpty)
      .toList(growable: false);

  Future<void> _save() async {
    setState(() {
      _saving = true;
      _error = null;
    });
    final repos = _splitCsv(_reposController.text);
    final actors = _splitCsv(_actorsController.text);
    final bots = _splitCsv(_botsController.text);
    final interval = int.tryParse(_intervalController.text.trim()) ?? 300;
    try {
      if (widget.existing == null) {
        await widget.apiClient.createWatch(
          name: _nameController.text.trim(),
          connectionId: _connectionId,
          repositories: repos,
          eventKinds: _kinds.toList(growable: false),
          actorScope: _actorScope,
          listedActorLogins: actors,
          listedBotLogins: bots,
          pollIntervalSeconds: interval,
        );
      } else {
        await widget.apiClient.updateWatch(
          watchId: widget.existing!.watchId,
          name: _nameController.text.trim(),
          repositories: repos,
          eventKinds: _kinds.toList(growable: false),
          actorScope: _actorScope,
          listedActorLogins: actors,
          listedBotLogins: bots,
          pollIntervalSeconds: interval,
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
    return AlertDialog(
      title: Text(
        widget.existing == null ? 'New GitHub watch' : 'Edit GitHub watch',
      ),
      content: SizedBox(
        width: 460,
        child: SingleChildScrollView(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              TextField(
                controller: _nameController,
                decoration: const InputDecoration(labelText: 'Watch name'),
              ),
              const SizedBox(height: 10),
              if (widget.existing == null) ...[
                DropdownButtonFormField<String>(
                  initialValue: _connectionId.isEmpty ? null : _connectionId,
                  decoration: const InputDecoration(
                    labelText: 'GitHub connection',
                  ),
                  items: [
                    for (final c in widget.githubConnections)
                      DropdownMenuItem(
                        value: c.connectionId,
                        child: Text(c.displayName),
                      ),
                  ],
                  onChanged: (v) {
                    if (v != null) setState(() => _connectionId = v);
                  },
                ),
                const SizedBox(height: 10),
              ],
              TextField(
                controller: _reposController,
                decoration: const InputDecoration(
                  labelText: 'Repositories (owner/repo, comma-separated)',
                  helperText:
                      'Resolved to immutable numeric GitHub repository IDs at save.',
                ),
              ),
              const SizedBox(height: 10),
              Wrap(
                spacing: 8,
                children: [
                  for (final kind in const ['issue', 'pull_request', 'comment'])
                    FilterChip(
                      label: Text(kind),
                      selected: _kinds.contains(kind),
                      onSelected: (selected) => setState(() {
                        if (selected) {
                          _kinds.add(kind);
                        } else {
                          _kinds.remove(kind);
                        }
                      }),
                    ),
                ],
              ),
              const SizedBox(height: 10),
              SegmentedButton<WatchActorScope>(
                segments: const [
                  ButtonSegment(
                    value: WatchActorScope.listed,
                    label: Text('Listed actors'),
                  ),
                  ButtonSegment(
                    value: WatchActorScope.anyone,
                    label: Text('Anyone (observe)'),
                  ),
                ],
                selected: {_actorScope},
                onSelectionChanged: (s) =>
                    setState(() => _actorScope = s.first),
              ),
              const SizedBox(height: 10),
              TextField(
                controller: _actorsController,
                decoration: const InputDecoration(
                  labelText: 'Listed actor logins (comma-separated)',
                  helperText: 'Bound to numeric GitHub user IDs at save.',
                ),
              ),
              const SizedBox(height: 10),
              TextField(
                controller: _botsController,
                decoration: const InputDecoration(
                  labelText: 'Listed bot logins (comma-separated, optional)',
                ),
              ),
              const SizedBox(height: 10),
              TextField(
                controller: _intervalController,
                keyboardType: TextInputType.number,
                decoration: const InputDecoration(
                  labelText: 'Poll interval (seconds, min 60)',
                ),
              ),
              if (_error != null) ...[
                const SizedBox(height: 10),
                Text(
                  _error!,
                  style: TextStyle(
                    fontSize: 12.5,
                    color: AppColors.of(context).danger,
                  ),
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
          child: Text(_saving ? 'Saving…' : 'Save'),
        ),
      ],
    );
  }
}

class _WatchModeDialog extends StatefulWidget {
  const _WatchModeDialog({
    required this.apiClient,
    required this.watch,
    required this.autoModeAvailable,
  });

  final TuringApi apiClient;
  final GitHubWatch watch;
  final bool autoModeAvailable;

  @override
  State<_WatchModeDialog> createState() => _WatchModeDialogState();
}

class _WatchModeDialogState extends State<_WatchModeDialog> {
  late WatchMode _mode;
  bool _acknowledged = false;
  bool _saving = false;
  String? _error;

  @override
  void initState() {
    super.initState();
    _mode = widget.watch.mode;
  }

  Future<void> _save() async {
    setState(() {
      _saving = true;
      _error = null;
    });
    try {
      await widget.apiClient.setWatchMode(
        watchId: widget.watch.watchId,
        mode: _mode,
        autoAcknowledged: _mode == WatchMode.auto && _acknowledged,
      );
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
    final canAuto =
        widget.autoModeAvailable &&
        widget.watch.actorScope == WatchActorScope.listed;
    return AlertDialog(
      title: Text('Mode for "${widget.watch.name}"'),
      content: SizedBox(
        width: 440,
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            SegmentedButton<WatchMode>(
              segments: [
                const ButtonSegment(
                  value: WatchMode.observe,
                  label: Text('Observe (propose)'),
                ),
                ButtonSegment(
                  value: WatchMode.auto,
                  label: const Text('Auto (read-only)'),
                  enabled: canAuto,
                ),
              ],
              selected: {_mode},
              onSelectionChanged: (s) => setState(() => _mode = s.first),
            ),
            if (_mode == WatchMode.auto) ...[
              const SizedBox(height: 12),
              const Text(
                'Anyone with write access to a watched repository can edit an '
                'issue or comment in the same second it was created before '
                'Turing first reads it. Items edited later before first read '
                'only propose, and rules naming a label never fire '
                'automatically. Auto runs fire matching event automation rules '
                'attached to this watch and are confined to local read-only '
                'tools only.',
                style: TextStyle(fontSize: 12.5, height: 1.45),
              ),
              const SizedBox(height: 8),
              CheckboxListTile(
                contentPadding: EdgeInsets.zero,
                value: _acknowledged,
                onChanged: (v) => setState(() => _acknowledged = v ?? false),
                title: const Text(
                  'I understand these limits and want automatic read-only runs',
                  style: TextStyle(fontSize: 13),
                ),
              ),
            ],
            if (_error != null) ...[
              const SizedBox(height: 8),
              Text(
                _error!,
                style: TextStyle(
                  fontSize: 12.5,
                  color: AppColors.of(context).danger,
                ),
              ),
            ],
          ],
        ),
      ),
      actions: [
        TextButton(
          onPressed: _saving ? null : () => Navigator.of(context).pop(false),
          child: const Text('Cancel'),
        ),
        FilledButton(
          onPressed:
              (_saving || (_mode == WatchMode.auto && !_acknowledged))
              ? null
              : _save,
          child: Text(_saving ? 'Saving…' : 'Apply'),
        ),
      ],
    );
  }
}

class _WatchThreadsDialog extends StatefulWidget {
  const _WatchThreadsDialog({required this.apiClient, required this.watch});

  final TuringApi apiClient;
  final GitHubWatch watch;

  @override
  State<_WatchThreadsDialog> createState() => _WatchThreadsDialogState();
}

class _WatchThreadsDialogState extends State<_WatchThreadsDialog> {
  List<WatchThread>? _threads;
  Object? _error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() => _error = null);
    try {
      final list = await widget.apiClient.listWatchThreads(
        watchId: widget.watch.watchId,
      );
      if (!mounted) return;
      setState(() => _threads = list);
    } catch (e) {
      if (!mounted) return;
      setState(() => _error = e);
    }
  }

  Future<void> _rewatch(String threadId) async {
    try {
      await widget.apiClient.rewatchThread(threadId: threadId);
      await _load();
    } catch (e) {
      if (!mounted) return;
      setState(() => _error = e);
    }
  }

  Future<void> _detachSession(WatchThread thread) async {
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (dialogContext) => AlertDialog(
        title: const Text('Treat as normal conversation?'),
        content: const Text(
          'This conversation becomes an ordinary chat that Turing keeps '
          'without 30-day automatic withdrawal. Its messages become searchable '
          'and recallable, and later turns carry your persona, profile, and '
          'skills. Only existing third-party watch excerpts are still cut 30 '
          'days after each event. Later events on this GitHub thread will '
          'open a new confined thread session.',
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(dialogContext).pop(false),
            child: const Text('Cancel'),
          ),
          FilledButton(
            onPressed: () => Navigator.of(dialogContext).pop(true),
            child: const Text('Treat as normal conversation'),
          ),
        ],
      ),
    );
    if (confirmed != true || !mounted) return;
    try {
      await widget.apiClient.detachWatchThreadSession(
        sessionId: thread.sessionId,
      );
      await _load();
    } catch (e) {
      if (!mounted) return;
      setState(() => _error = e);
    }
  }

  @override
  Widget build(BuildContext context) {
    final threads = _threads;
    return AlertDialog(
      title: Text('Threads for "${widget.watch.name}"'),
      content: SizedBox(
        width: 520,
        child: _error != null
            ? Text('Could not load threads: $_error')
            : threads == null
            ? const Center(child: CircularProgressIndicator(strokeWidth: 2))
            : threads.isEmpty
            ? const Text('No watched threads recorded yet.')
            : ListView.separated(
                shrinkWrap: true,
                itemCount: threads.length,
                separatorBuilder: (_, _) => const Divider(height: 1),
                itemBuilder: (_, index) {
                  final t = threads[index];
                  final dismissed = t.dismissedAt != null;
                  final theme = Theme.of(context);
                  return Padding(
                    padding: const EdgeInsets.symmetric(vertical: 8),
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(
                          '${t.repository}#${t.issueNumber}',
                          style: theme.textTheme.titleSmall,
                        ),
                        const SizedBox(height: 2),
                        Text(
                          dismissed
                              ? 'Dismissed (sticky until you watch again)'
                              : 'Status: ${t.proposalStatus}',
                          style: theme.textTheme.bodySmall?.copyWith(
                            color: theme.colorScheme.onSurfaceVariant,
                          ),
                        ),
                        if (t.sessionId.isNotEmpty || dismissed) ...[
                          const SizedBox(height: 6),
                          Wrap(
                            spacing: 6,
                            runSpacing: 4,
                            children: [
                              if (t.sessionId.isNotEmpty)
                                TextButton(
                                  onPressed: () => _detachSession(t),
                                  child: const Text(
                                    'Treat as normal conversation',
                                  ),
                                ),
                              if (dismissed)
                                TextButton(
                                  onPressed: () => _rewatch(t.threadId),
                                  child: const Text('Watch this thread again'),
                                ),
                            ],
                          ),
                        ],
                      ],
                    ),
                  );
                },
              ),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.of(context).pop(),
          child: const Text('Close'),
        ),
      ],
    );
  }
}
