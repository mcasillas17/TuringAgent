import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../models/server_settings.dart';
import '../../networking/api_client.dart';

/// Orchestrator-owned live server settings panel (OPS-002 / F22).
///
/// Each group carries its own compare-and-set revision. On a stale conflict the
/// user's unsaved draft is preserved untouched beside a warning banner so the
/// owner can explicitly reload or review the newer values. Host-owned secrets,
/// ports, API keys, and local engine selection stay on the host in `.env`.
class ServerSettingsSection extends StatefulWidget {
  const ServerSettingsSection({super.key, required this.apiClient});

  final TuringApi apiClient;

  @override
  State<ServerSettingsSection> createState() => _ServerSettingsSectionState();
}

class _ServerSettingsSectionState extends State<ServerSettingsSection> {
  ServerSettingsSnapshot? _snapshot;
  Object? _error;
  bool _loading = true;
  bool _unsupported = false;
  final Set<ServerSettingsGroup> _saving = {};
  final Map<ServerSettingsGroup, int> _draftRevisions = {};
  final Map<ServerSettingsGroup, String> _conflictMessages = {};
  final Map<ServerSettingsGroup, String> _statusMessages = {};
  final Map<ServerSettingsGroup, bool> _statusAppliedLive = {};

  // Delegation draft
  bool _agentTeamEnabled = false;
  final _maxDelegationsCtrl = TextEditingController();
  final _delegationMaxBytesCtrl = TextEditingController();

  // Approvals draft
  final _approvalTimeoutCtrl = TextEditingController();

  // Streaming draft
  final _deltaIntervalCtrl = TextEditingController();
  final _deltaMaxBytesCtrl = TextEditingController();

  // Queue draft
  final _queueMaxWaitCtrl = TextEditingController();
  final _queueNoWorkerCtrl = TextEditingController();
  final _jobMaxAttemptsCtrl = TextEditingController();
  String _queueTimeoutPolicy = 'fail';

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void dispose() {
    _maxDelegationsCtrl.dispose();
    _delegationMaxBytesCtrl.dispose();
    _approvalTimeoutCtrl.dispose();
    _deltaIntervalCtrl.dispose();
    _deltaMaxBytesCtrl.dispose();
    _queueMaxWaitCtrl.dispose();
    _queueNoWorkerCtrl.dispose();
    _jobMaxAttemptsCtrl.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
      _unsupported = false;
    });
    try {
      final snap = await widget.apiClient.getServerSettings();
      if (!mounted) return;
      setState(() {
        _applySnapshotToDrafts(snap);
        _snapshot = snap;
        _conflictMessages.clear();
        _loading = false;
      });
    } on TuringApiException catch (err) {
      if (!mounted) return;
      if (err.code == 'server_settings_unsupported' ||
          err.code == 'unimplemented') {
        setState(() {
          _unsupported = true;
          _loading = false;
        });
        return;
      }
      setState(() {
        _error = err;
        _loading = false;
      });
    } catch (err) {
      if (!mounted) return;
      setState(() {
        _error = err;
        _loading = false;
      });
    }
  }

  void _applySnapshotToDrafts(ServerSettingsSnapshot snap) {
    _applyGroupDraft(ServerSettingsGroup.delegation, snap);
    _applyGroupDraft(ServerSettingsGroup.approvals, snap);
    _applyGroupDraft(ServerSettingsGroup.streaming, snap);
    _applyGroupDraft(ServerSettingsGroup.queue, snap);
  }

  void _applyGroupDraft(
    ServerSettingsGroup group,
    ServerSettingsSnapshot snap,
  ) {
    switch (group) {
      case ServerSettingsGroup.delegation:
        _draftRevisions[group] = snap.delegation.revision;
        _agentTeamEnabled = snap.delegation.agentTeamEnabled;
        _maxDelegationsCtrl.text = '${snap.delegation.maxDelegationsPerRun}';
        _delegationMaxBytesCtrl.text =
            '${snap.delegation.delegationResultMaxBytes}';
      case ServerSettingsGroup.approvals:
        _draftRevisions[group] = snap.approvals.revision;
        _approvalTimeoutCtrl.text = '${snap.approvals.approvalTimeoutMs}';
      case ServerSettingsGroup.streaming:
        _draftRevisions[group] = snap.streaming.revision;
        _deltaIntervalCtrl.text = '${snap.streaming.deltaFlushIntervalMs}';
        _deltaMaxBytesCtrl.text = '${snap.streaming.deltaFlushMaxBytes}';
      case ServerSettingsGroup.queue:
        _draftRevisions[group] = snap.queue.revision;
        _queueMaxWaitCtrl.text = '${snap.queue.queueMaxWaitMs}';
        _queueNoWorkerCtrl.text = '${snap.queue.queueNoWorkerTimeoutMs}';
        _jobMaxAttemptsCtrl.text = '${snap.queue.jobMaxAttempts}';
        _queueTimeoutPolicy = snap.queue.queueTimeoutPolicy == 'cancel'
            ? 'cancel'
            : 'fail';
    }
  }

  int? _parseIntField(TextEditingController ctrl, String label) {
    final value = int.tryParse(ctrl.text.trim());
    if (value == null) {
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text('$label must be a whole number.')),
      );
      return null;
    }
    return value;
  }

  Future<void> _saveGroup(ServerSettingsGroup group) async {
    final snap = _snapshot;
    if (snap == null ||
        _saving.contains(group) ||
        _conflictMessages.containsKey(group)) {
      return;
    }

    DelegationServerSettings? delegation;
    ApprovalsServerSettings? approvals;
    StreamingServerSettings? streaming;
    QueueServerSettings? queue;
    // Issue 2 (F22): Always send the revision THIS group's draft was composed
    // against, never a newer server revision learned from another group's save.
    final expectedRev = _draftRevisions[group] ?? 0;
    final deps = <String, int>{};

    switch (group) {
      case ServerSettingsGroup.delegation:
        final maxDel = _parseIntField(
          _maxDelegationsCtrl,
          'Max delegations per run',
        );
        final maxBytes = _parseIntField(
          _delegationMaxBytesCtrl,
          'Max result bytes per delegation',
        );
        if (maxDel == null || maxBytes == null) return;
        if (_agentTeamEnabled) {
          deps['queue'] =
              _draftRevisions[ServerSettingsGroup.queue] ?? snap.queue.revision;
        }
        delegation = DelegationServerSettings(
          agentTeamEnabled: _agentTeamEnabled,
          maxDelegationsPerRun: maxDel,
          delegationResultMaxBytes: maxBytes,
          revision: expectedRev,
        );
      case ServerSettingsGroup.approvals:
        final ttl = _parseIntField(_approvalTimeoutCtrl, 'Approval timeout');
        if (ttl == null) return;
        approvals = ApprovalsServerSettings(
          approvalTimeoutMs: ttl,
          revision: expectedRev,
        );
      case ServerSettingsGroup.streaming:
        final interval = _parseIntField(
          _deltaIntervalCtrl,
          'Delta flush interval',
        );
        final maxBytes = _parseIntField(
          _deltaMaxBytesCtrl,
          'Delta flush max bytes',
        );
        if (interval == null || maxBytes == null) return;
        streaming = StreamingServerSettings(
          deltaFlushIntervalMs: interval,
          deltaFlushMaxBytes: maxBytes,
          revision: expectedRev,
        );
      case ServerSettingsGroup.queue:
        final maxWait = _parseIntField(_queueMaxWaitCtrl, 'Max queue wait');
        final noWorker = _parseIntField(
          _queueNoWorkerCtrl,
          'No-worker timeout',
        );
        final attempts = _parseIntField(_jobMaxAttemptsCtrl, 'Max attempts');
        if (maxWait == null || noWorker == null || attempts == null) return;
        if (maxWait == 0) {
          deps['delegation'] =
              _draftRevisions[ServerSettingsGroup.delegation] ??
              snap.delegation.revision;
        }
        queue = QueueServerSettings(
          queueMaxWaitMs: maxWait,
          queueNoWorkerTimeoutMs: noWorker,
          queueTimeoutPolicy: _queueTimeoutPolicy,
          jobMaxAttempts: attempts,
          revision: expectedRev,
        );
    }

    setState(() {
      _saving.add(group);
      _conflictMessages.remove(group);
      _statusMessages.remove(group);
      _statusAppliedLive.remove(group);
    });

    try {
      final result = await widget.apiClient.updateServerSettingsGroup(
        group: group,
        expectedRevision: expectedRev,
        dependencyRevisions: deps,
        delegation: delegation,
        approvals: approvals,
        streaming: streaming,
        queue: queue,
      );
      if (!mounted) return;
      if (result.stale) {
        // Keep the user's unsaved draft AND its base revision intact so Save
        // stays blocked until the owner explicitly reloads server values (F22).
        setState(() {
          _snapshot = result.snapshot;
          _conflictMessages[group] = result.applyMessage.isNotEmpty
              ? result.applyMessage
              : 'Changed elsewhere since loaded. Reload server values before saving.';
        });
        return;
      }
      setState(() {
        _snapshot = result.snapshot;
        _applyGroupDraft(group, result.snapshot);
        _statusAppliedLive[group] = result.appliedLive;
        _statusMessages[group] = result.applyMessage.isNotEmpty
            ? result.applyMessage
            : (result.changed
                  ? 'Saved and applied live.'
                  : 'No changes to save.');
      });
    } on TuringApiException catch (err) {
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text('Could not save settings: ${err.message}')),
      );
    } catch (err) {
      if (!mounted) return;
      ScaffoldMessenger.of(
        context,
      ).showSnackBar(SnackBar(content: Text('Could not save settings: $err')));
    } finally {
      if (mounted) {
        setState(() => _saving.remove(group));
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    if (_unsupported) return const SizedBox.shrink();
    final palette = AppColors.of(context);
    return Container(
      key: const Key('server-settings-section'),
      padding: const EdgeInsets.all(18),
      decoration: BoxDecoration(
        color: palette.surface,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: palette.border, width: 1.25),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Row(
            children: [
              Icon(Icons.tune_outlined, size: 16, color: palette.violet),
              const SizedBox(width: 8),
              Expanded(
                child: Text(
                  'Server settings',
                  style: TextStyle(
                    fontSize: 14.5,
                    fontWeight: FontWeight.w600,
                    color: palette.text,
                  ),
                ),
              ),
              IconButton(
                key: const Key('server-settings-refresh'),
                tooltip: 'Reload server settings',
                icon: const Icon(Icons.refresh, size: 18),
                onPressed: _loading ? null : _load,
              ),
            ],
          ),
          const SizedBox(height: 4),
          Text(
            'Orchestrator-owned settings applied live without restarting. '
            'Each group uses compare-and-set revisions so a stale client '
            'never overwrites a newer change. Secrets, ports, API keys, and '
            'local engine settings stay on the host in .env (./turing config).',
            style: TextStyle(
              fontSize: 12.5,
              height: 1.45,
              color: palette.textMuted,
            ),
          ),
          const SizedBox(height: 14),
          if (_loading && _snapshot == null)
            const Padding(
              padding: EdgeInsets.symmetric(vertical: 16),
              child: Center(
                child: SizedBox.square(
                  dimension: 20,
                  child: CircularProgressIndicator(strokeWidth: 2),
                ),
              ),
            )
          else if (_error != null && _snapshot == null)
            _InlineBanner(
              palette: palette,
              tone: palette.danger,
              icon: Icons.error_outline,
              message: 'Could not load server settings: $_error',
              actionLabel: 'Retry',
              onAction: _load,
            )
          else if (_snapshot != null) ...[
            _buildGroupCard(
              palette: palette,
              group: ServerSettingsGroup.delegation,
              title: 'Specialist delegation',
              revision: _snapshot!.delegation.revision,
              unavailable: _snapshot!.delegation.unavailable,
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  SwitchListTile(
                    key: const Key('server-settings-team-enabled'),
                    contentPadding: EdgeInsets.zero,
                    dense: true,
                    title: const Text('Enable specialist delegation'),
                    subtitle: Text(
                      _snapshot!.jobReaperEnabled
                          ? 'Offers active specialists to local Turing turns.'
                          : 'Requires TURING_JOB_REAPER_INTERVAL_MS > 0 on host.',
                    ),
                    value: _agentTeamEnabled,
                    onChanged: _saving.contains(ServerSettingsGroup.delegation)
                        ? null
                        : (v) => setState(() => _agentTeamEnabled = v),
                  ),
                  const SizedBox(height: 8),
                  Row(
                    children: [
                      Expanded(
                        child: TextField(
                          key: const Key('server-settings-max-delegations'),
                          controller: _maxDelegationsCtrl,
                          keyboardType: TextInputType.number,
                          decoration: const InputDecoration(
                            labelText: 'Max delegations / run',
                          ),
                        ),
                      ),
                      const SizedBox(width: 10),
                      Expanded(
                        child: TextField(
                          key: const Key('server-settings-delegation-bytes'),
                          controller: _delegationMaxBytesCtrl,
                          keyboardType: TextInputType.number,
                          decoration: const InputDecoration(
                            labelText: 'Result max bytes',
                          ),
                        ),
                      ),
                    ],
                  ),
                ],
              ),
            ),
            const SizedBox(height: 12),
            _buildGroupCard(
              palette: palette,
              group: ServerSettingsGroup.approvals,
              title: 'Approvals',
              revision: _snapshot!.approvals.revision,
              unavailable: _snapshot!.approvals.unavailable,
              child: TextField(
                key: const Key('server-settings-approval-timeout'),
                controller: _approvalTimeoutCtrl,
                keyboardType: TextInputType.number,
                decoration: const InputDecoration(
                  labelText: 'Approval timeout (ms)',
                  helperText: 'Applies live to newly requested tool approvals.',
                ),
              ),
            ),
            const SizedBox(height: 12),
            _buildGroupCard(
              palette: palette,
              group: ServerSettingsGroup.streaming,
              title: 'Streaming delta coalescing',
              revision: _snapshot!.streaming.revision,
              unavailable: _snapshot!.streaming.unavailable,
              child: Row(
                children: [
                  Expanded(
                    child: TextField(
                      key: const Key('server-settings-delta-interval'),
                      controller: _deltaIntervalCtrl,
                      keyboardType: TextInputType.number,
                      decoration: const InputDecoration(
                        labelText: 'Flush interval (ms)',
                        helperText: '0 disables batching',
                      ),
                    ),
                  ),
                  const SizedBox(width: 10),
                  Expanded(
                    child: TextField(
                      key: const Key('server-settings-delta-bytes'),
                      controller: _deltaMaxBytesCtrl,
                      keyboardType: TextInputType.number,
                      decoration: const InputDecoration(
                        labelText: 'Flush max bytes',
                        helperText: '0 disables batching',
                      ),
                    ),
                  ),
                ],
              ),
            ),
            const SizedBox(height: 12),
            _buildGroupCard(
              palette: palette,
              group: ServerSettingsGroup.queue,
              title: 'Queue bounds & retries',
              revision: _snapshot!.queue.revision,
              unavailable: _snapshot!.queue.unavailable,
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  Row(
                    children: [
                      Expanded(
                        child: TextField(
                          key: const Key('server-settings-queue-max-wait'),
                          controller: _queueMaxWaitCtrl,
                          keyboardType: TextInputType.number,
                          decoration: const InputDecoration(
                            labelText: 'Max queue wait (ms)',
                          ),
                        ),
                      ),
                      const SizedBox(width: 10),
                      Expanded(
                        child: TextField(
                          key: const Key('server-settings-queue-no-worker'),
                          controller: _queueNoWorkerCtrl,
                          keyboardType: TextInputType.number,
                          decoration: const InputDecoration(
                            labelText: 'No-worker timeout (ms)',
                          ),
                        ),
                      ),
                    ],
                  ),
                  const SizedBox(height: 10),
                  Row(
                    children: [
                      Expanded(
                        child: TextField(
                          key: const Key('server-settings-job-max-attempts'),
                          controller: _jobMaxAttemptsCtrl,
                          keyboardType: TextInputType.number,
                          decoration: const InputDecoration(
                            labelText: 'Job max attempts',
                          ),
                        ),
                      ),
                      const SizedBox(width: 10),
                      Expanded(
                        child: DropdownButtonFormField<String>(
                          key: const Key('server-settings-queue-policy'),
                          initialValue: _queueTimeoutPolicy,
                          decoration: const InputDecoration(
                            labelText: 'Queue timeout policy',
                          ),
                          items: const [
                            DropdownMenuItem(
                              value: 'fail',
                              child: Text('fail'),
                            ),
                            DropdownMenuItem(
                              value: 'cancel',
                              child: Text('cancel'),
                            ),
                          ],
                          onChanged: _saving.contains(ServerSettingsGroup.queue)
                              ? null
                              : (v) {
                                  if (v != null) {
                                    setState(() => _queueTimeoutPolicy = v);
                                  }
                                },
                        ),
                      ),
                    ],
                  ),
                ],
              ),
            ),
            if (_snapshot!.hostOwnedCategories.isNotEmpty) ...[
              const SizedBox(height: 12),
              Container(
                padding: const EdgeInsets.all(12),
                decoration: BoxDecoration(
                  color: palette.raised,
                  borderRadius: BorderRadius.circular(10),
                  border: Border.all(color: palette.border),
                ),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      'Host-owned settings (edited only via ./turing config)',
                      style: TextStyle(
                        fontSize: 12,
                        fontWeight: FontWeight.w600,
                        color: palette.text,
                      ),
                    ),
                    const SizedBox(height: 4),
                    for (final item in _snapshot!.hostOwnedCategories)
                      Padding(
                        padding: const EdgeInsets.only(top: 2),
                        child: Text(
                          '• $item',
                          style: TextStyle(
                            fontSize: 11.5,
                            color: palette.textMuted,
                          ),
                        ),
                      ),
                  ],
                ),
              ),
            ],
          ],
        ],
      ),
    );
  }

  Widget _buildGroupCard({
    required AppPalette palette,
    required ServerSettingsGroup group,
    required String title,
    required int revision,
    required bool unavailable,
    required Widget child,
  }) {
    final saving = _saving.contains(group);
    final conflict = _conflictMessages[group];
    final statusMsg = _statusMessages[group];
    final appliedLive = _statusAppliedLive[group] ?? true;
    final draftRev = _draftRevisions[group] ?? revision;
    return Material(
      key: Key('server-settings-group-${group.wireName}'),
      color: palette.raised,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(10),
        side: BorderSide(
          color: conflict != null
              ? palette.warning.withValues(alpha: 0.7)
              : palette.border,
        ),
      ),
      child: Padding(
        padding: const EdgeInsets.all(14),
        child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Row(
            children: [
              Expanded(
                child: Text(
                  title,
                  style: TextStyle(
                    fontSize: 13.5,
                    fontWeight: FontWeight.w600,
                    color: palette.text,
                  ),
                ),
              ),
              Container(
                padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 2),
                decoration: BoxDecoration(
                  color: palette.surface,
                  borderRadius: BorderRadius.circular(9999),
                  border: Border.all(color: palette.border),
                ),
                child: Text(
                  'rev $draftRev',
                  style: TextStyle(
                    fontSize: 11,
                    fontFamily: 'Menlo',
                    fontFamilyFallback: const ['monospace'],
                    color: palette.cyan,
                  ),
                ),
              ),
            ],
          ),
          if (unavailable) ...[
            const SizedBox(height: 8),
            _InlineBanner(
              palette: palette,
              tone: palette.warning,
              icon: Icons.warning_amber_rounded,
              message:
                  'Stored values were unreadable and fell back to startup defaults. Save to repair.',
            ),
          ],
          if (conflict != null) ...[
            const SizedBox(height: 8),
            _InlineBanner(
              palette: palette,
              tone: palette.warning,
              icon: Icons.sync_problem_outlined,
              message: '$conflict Your draft was preserved.',
              actionLabel: 'Reload server values',
              onAction: () {
                final snap = _snapshot;
                if (snap == null) return;
                setState(() {
                  _applyGroupDraft(group, snap);
                  _conflictMessages.remove(group);
                });
              },
            ),
          ],
          const SizedBox(height: 10),
          child,
          const SizedBox(height: 10),
          Row(
            children: [
              FilledButton.tonalIcon(
                key: Key('server-settings-save-${group.wireName}'),
                onPressed: (saving || conflict != null)
                    ? null
                    : () => _saveGroup(group),
                icon: saving
                    ? const SizedBox.square(
                        dimension: 14,
                        child: CircularProgressIndicator(strokeWidth: 2),
                      )
                    : const Icon(Icons.check_outlined, size: 16),
                label: Text(saving ? 'Saving...' : 'Save group'),
              ),
              if (statusMsg != null) ...[
                const SizedBox(width: 10),
                Expanded(
                  child: Text(
                    statusMsg,
                    style: TextStyle(
                      fontSize: 12,
                      color: appliedLive ? palette.success : palette.warning,
                    ),
                  ),
                ),
              ],
            ],
          ),
        ],
        ),
      ),
    );
  }
}

class _InlineBanner extends StatelessWidget {
  const _InlineBanner({
    required this.palette,
    required this.tone,
    required this.icon,
    required this.message,
    this.actionLabel,
    this.onAction,
  });

  final AppPalette palette;
  final Color tone;
  final IconData icon;
  final String message;
  final String? actionLabel;
  final VoidCallback? onAction;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.all(10),
      decoration: BoxDecoration(
        color: palette.surface,
        borderRadius: BorderRadius.circular(8),
        border: Border.all(color: tone.withValues(alpha: 0.55)),
      ),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Icon(icon, size: 16, color: tone),
          const SizedBox(width: 8),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  message,
                  style: TextStyle(
                    fontSize: 12,
                    height: 1.4,
                    color: palette.text,
                  ),
                ),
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
          ),
        ],
      ),
    );
  }
}
