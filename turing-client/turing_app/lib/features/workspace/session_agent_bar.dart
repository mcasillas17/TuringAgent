import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../models/external_agent.dart';
import '../../models/memory.dart';
import '../../networking/api_client.dart';

/// A strip above the conversation naming where its messages go.
///
/// This is the point of use. Sending a transcript to Anthropic or OpenAI is a
/// materially different act from running a model on this machine, and the
/// difference has to be legible while you are typing — not filed away in a
/// settings screen you visited once. So the bar is always present, states the
/// destination in plain words, and changes colour when that destination is off
/// the machine.
class SessionAgentBar extends StatefulWidget {
  const SessionAgentBar({
    super.key,
    required this.apiClient,
    required this.sessionId,
  });

  final TuringApi apiClient;
  final String sessionId;

  @override
  State<SessionAgentBar> createState() => _SessionAgentBarState();
}

class _SessionAgentBarState extends State<SessionAgentBar> {
  ExternalAgent? _agent;
  bool _loading = true;
  bool _failed = false;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final agent = await widget.apiClient.getSessionAgent(
        sessionId: widget.sessionId,
      );
      if (!mounted) return;
      setState(() {
        _agent = agent;
        _loading = false;
        _failed = false;
      });
    } on Exception {
      if (!mounted) return;
      // Never "stays on this machine" — that is the reassuring answer, and
      // giving it after failing to read the state would be the one lie this
      // bar exists to prevent. It says it does not know, and offers a retry.
      setState(() {
        _loading = false;
        _failed = true;
      });
    }
  }

  Future<void> _openPicker() async {
    final changed = await showModalBottomSheet<bool>(
      context: context,
      isScrollControlled: true,
      builder: (_) => _DestinationPicker(
        apiClient: widget.apiClient,
        sessionId: widget.sessionId,
        current: _agent,
      ),
    );
    // Any outcome except an explicit "nothing changed" reloads: dismissing the
    // sheet by swiping returns null, and the choice already reached the server
    // before that happened.
    if (changed != false) await _load();
  }

  Future<void> _openMemoryControls() async {
    await showModalBottomSheet<void>(
      context: context,
      isScrollControlled: true,
      builder: (_) => _SessionMemorySheet(
        apiClient: widget.apiClient,
        sessionId: widget.sessionId,
        isExternalAgent: _agent != null,
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    // Not SizedBox.shrink(). The composer is usable while this loads, and a
    // missing strip during that window reads exactly like "nothing to say
    // here" — which is the reassurance-by-omission the failure branch below
    // refuses to give. It occupies its own height and says what it is doing.
    if (_loading) {
      return _BarShell(
        palette: palette,
        onTap: _load,
        icon: Icons.more_horiz,
        iconColor: palette.textMuted,
        label: 'Checking where this conversation goes',
        labelColor: palette.textMuted,
        action: '',
      );
    }
    if (_failed) {
      return _BarShell(
        palette: palette,
        onTap: _load,
        icon: Icons.sync_problem_outlined,
        iconColor: palette.textMuted,
        label: 'Could not tell where this conversation goes',
        labelColor: palette.textMuted,
        action: 'Retry',
      );
    }
    final agent = _agent;
    if (agent == null) {
      return _BarShell(
        palette: palette,
        onTap: _openPicker,
        onMemoryTap: _openMemoryControls,
        icon: Icons.computer_outlined,
        iconColor: palette.success,
        label: 'Turing — this conversation stays on your machine',
        labelColor: palette.textMuted,
        action: 'Change',
      );
    }
    return _BarShell(
      palette: palette,
      onTap: _openPicker,
      onMemoryTap: _openMemoryControls,
      background: palette.warning.withValues(
        alpha: palette.isDark ? 0.14 : 0.10,
      ),
      icon: Icons.cloud_upload_outlined,
      iconColor: palette.warning,
      label: 'Goes to ${agent.displayName} — messages leave your machine',
      labelColor: palette.text,
      action: 'Change',
    );
  }
}

class _BarShell extends StatelessWidget {
  const _BarShell({
    required this.palette,
    required this.onTap,
    this.onMemoryTap,
    required this.icon,
    required this.iconColor,
    required this.label,
    required this.labelColor,
    required this.action,
    this.background,
  });

  final AppPalette palette;
  final VoidCallback onTap;
  final VoidCallback? onMemoryTap;
  final IconData icon;
  final Color iconColor;
  final String label;
  final Color labelColor;
  final String action;
  final Color? background;

  @override
  Widget build(BuildContext context) {
    return Material(
      color: background ?? palette.surface,
      child: InkWell(
        onTap: onTap,
        child: Container(
          decoration: BoxDecoration(
            border: Border(bottom: BorderSide(color: palette.border)),
          ),
          padding: const EdgeInsets.symmetric(horizontal: 28, vertical: 9),
          child: Center(
            child: ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 820),
              child: Row(
                children: [
                  Icon(icon, size: 15, color: iconColor),
                  const SizedBox(width: 9),
                  Expanded(
                    child: Text(
                      label,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: TextStyle(fontSize: 12.5, color: labelColor),
                    ),
                  ),
                  if (onMemoryTap != null) ...[
                    const SizedBox(width: 8),
                    InkWell(
                      key: const Key('session-memory-controls-button'),
                      onTap: onMemoryTap,
                      borderRadius: BorderRadius.circular(4),
                      child: Padding(
                        padding: const EdgeInsets.symmetric(
                          horizontal: 6,
                          vertical: 2,
                        ),
                        child: Text(
                          'Memory',
                          style: TextStyle(
                            fontSize: 12.5,
                            fontWeight: FontWeight.w600,
                            color: palette.textMuted,
                          ),
                        ),
                      ),
                    ),
                  ],
                  if (action.isNotEmpty) ...[
                    const SizedBox(width: 8),
                    Text(
                      action,
                      style: TextStyle(
                        fontSize: 12.5,
                        fontWeight: FontWeight.w600,
                        color: palette.cyan,
                      ),
                    ),
                  ],
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }
}

class _DestinationPicker extends StatefulWidget {
  const _DestinationPicker({
    required this.apiClient,
    required this.sessionId,
    required this.current,
  });

  final TuringApi apiClient;
  final String sessionId;
  final ExternalAgent? current;

  @override
  State<_DestinationPicker> createState() => _DestinationPickerState();
}

class _DestinationPickerState extends State<_DestinationPicker> {
  List<ExternalAgent> _agents = const [];
  String? _selectedId;
  bool _loading = true;
  bool _failed = false;
  bool _changed = false;
  bool _busy = false;
  String? _error;

  @override
  void initState() {
    super.initState();
    _selectedId = widget.current?.agentId;
    _load();
  }

  Future<void> _load() async {
    try {
      final agents = await widget.apiClient.listExternalAgents();
      if (!mounted) return;
      setState(() {
        _agents = agents;
        _loading = false;
      });
    } on Exception {
      if (!mounted) return;
      // Distinguished from an empty list: telling someone they have configured
      // no agents when the read failed sends them to configure one they
      // already have.
      setState(() {
        _loading = false;
        _failed = true;
      });
    }
  }

  Future<void> _select(String? agentId) async {
    if (_busy || agentId == _selectedId) return;
    setState(() => _busy = true);
    try {
      final result = agentId == null
          ? await widget.apiClient.clearSessionAgent(
              sessionId: widget.sessionId,
            )
          : await widget.apiClient.setSessionAgent(
              sessionId: widget.sessionId,
              agentId: agentId,
            );
      if (!mounted) return;
      setState(() {
        // The server returns the destination it now believes in, so the
        // selection follows that rather than what this sheet assumed.
        _selectedId = result?.agentId;
        _changed = true;
        _error = null;
      });
    } on Exception catch (error) {
      if (!mounted) return;
      // Shown inside the sheet, not via ScaffoldMessenger: a snackbar renders
      // in the Scaffold underneath this modal, so the user would see the
      // selection fail to move and be told nothing.
      setState(() => _error = 'Could not change that: $error');
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    return SafeArea(
      child: ConstrainedBox(
        constraints: BoxConstraints(
          maxHeight: MediaQuery.of(context).size.height * 0.7,
        ),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            // The heading and its explanation scroll WITH the options rather
            // than sitting above them at a fixed height. On a landscape phone
            // the sheet gets ~220px total, and four lines of standing text
            // plus two option rows do not fit — a fixed header there pushes
            // the choices off the bottom, which is worse than making the
            // explanation scroll.
            if (_loading)
              const Padding(
                padding: EdgeInsets.symmetric(vertical: 30),
                child: Center(
                  child: SizedBox.square(
                    dimension: 20,
                    child: CircularProgressIndicator(strokeWidth: 2),
                  ),
                ),
              )
            else
              Flexible(
                child: ListView(
                  shrinkWrap: true,
                  children: [
                    Padding(
                      padding: const EdgeInsets.fromLTRB(20, 18, 20, 6),
                      child: Text(
                        'Where this conversation goes',
                        style: TextStyle(
                          fontSize: 16,
                          fontWeight: FontWeight.w600,
                          color: palette.text,
                        ),
                      ),
                    ),
                    Padding(
                      padding: const EdgeInsets.fromLTRB(20, 0, 20, 10),
                      child: Text(
                        'Choosing an agent below sends every message in this '
                        'conversation, and the results of any tool it runs, '
                        'to that company. Enabled skill metadata and any '
                        'skill text the agent loads are sent too. Material '
                        'recalled from your other conversations and local '
                        'specialist delegation stay off by default unless you '
                        'opt in under Memory.',
                        style: TextStyle(
                          fontSize: 12.5,
                          color: palette.textMuted,
                        ),
                      ),
                    ),
                    _DestinationTile(
                      selected: _selectedId == null,
                      onTap: () => _select(null),
                      title: 'Turing, on this machine',
                      subtitle: 'The default. Nothing leaves your computer.',
                    ),
                    if (_failed)
                      Padding(
                        padding: const EdgeInsets.fromLTRB(20, 10, 20, 10),
                        child: Text(
                          'Could not load your agents. The backend may not be '
                          'running, so anything you added is not listed here.',
                          style: TextStyle(
                            fontSize: 13.5,
                            height: 1.55,
                            color: palette.danger,
                          ),
                        ),
                      )
                    else if (_agents.isEmpty)
                      Padding(
                        padding: const EdgeInsets.fromLTRB(20, 10, 20, 10),
                        child: Text(
                          'You have not added any other agents. The Agents '
                          'section in the sidebar is where they live.',
                          style: TextStyle(
                            fontSize: 13.5,
                            height: 1.55,
                            color: palette.textMuted,
                          ),
                        ),
                      )
                    else
                      for (final agent in _agents)
                        _DestinationTile(
                          selected: _selectedId == agent.agentId,
                          onTap: () => _select(agent.agentId),
                          title: agent.displayName,
                          subtitle: agent.credentialAvailable
                              ? 'Leaves your machine · ${agent.model} · '
                                    '${agent.endpointHost}'
                              : 'Leaves your machine · no API key named '
                                    '"${agent.credentialRef}" — this will '
                                    'fail until one is configured',
                        ),
                  ],
                ),
              ),
            if (_error != null)
              Padding(
                padding: const EdgeInsets.fromLTRB(20, 4, 20, 0),
                child: Text(
                  _error!,
                  style: TextStyle(fontSize: 12.5, color: palette.danger),
                ),
              ),
            Padding(
              padding: const EdgeInsets.fromLTRB(12, 4, 12, 12),
              child: Align(
                alignment: Alignment.centerRight,
                child: TextButton(
                  onPressed: () => Navigator.of(context).pop(_changed),
                  child: const Text('Done'),
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}

/// One choice in the destination sheet.
///
/// A [ListTile] rather than a radio: the two options differ in more than which
/// one is ticked — one keeps the conversation here and the other does not — so
/// each row carries a sentence, and the tick is only the reminder of which was
/// chosen.
class _DestinationTile extends StatelessWidget {
  const _DestinationTile({
    required this.selected,
    required this.onTap,
    required this.title,
    required this.subtitle,
  });

  final bool selected;
  final VoidCallback onTap;
  final String title;
  final String subtitle;

  @override
  Widget build(BuildContext context) {
    return ListTile(
      onTap: onTap,
      selected: selected,
      leading: Icon(
        selected ? Icons.radio_button_checked : Icons.radio_button_unchecked,
        size: 20,
      ),
      title: Text(title),
      subtitle: Text(subtitle),
    );
  }
}

class _SessionMemorySheet extends StatefulWidget {
  const _SessionMemorySheet({
    required this.apiClient,
    required this.sessionId,
    this.isExternalAgent = false,
  });

  final TuringApi apiClient;
  final String sessionId;
  final bool isExternalAgent;

  @override
  State<_SessionMemorySheet> createState() => _SessionMemorySheetState();
}

class _SessionMemorySheetState extends State<_SessionMemorySheet> {
  bool _loading = true;
  bool _loadFailed = false;
  bool _saving = false;
  String? _error;
  bool _memoryEnabled = true;
  bool _personaEnabled = true;
  bool _profileEnabled = true;
  bool _beliefEnabled = true;
  bool _recallEnabled = true;
  bool _externalRecallEnabled = false;
  bool _externalDelegationEnabled = false;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _loadFailed = false;
      _error = null;
    });
    try {
      final settings = await widget.apiClient.getSessionMemorySettings(
        sessionId: widget.sessionId,
      );
      if (!mounted) return;
      final control = settings.control;
      setState(() {
        _memoryEnabled = control.enabled ?? true;
        // Unset channels inherit "enabled" so re-enabling the conversation
        // master switch restores normal defaults instead of saving all
        // individual channels as disabled.
        _personaEnabled = control.personaEnabled ?? true;
        _profileEnabled = control.profileEnabled ?? true;
        _beliefEnabled = control.beliefEnabled ?? true;
        _recallEnabled = control.recallEnabled ?? true;
        _externalRecallEnabled = control.externalRecallEnabled ?? false;
        _externalDelegationEnabled = control.externalDelegationEnabled ?? false;
        _loading = false;
        _loadFailed = false;
        _error = null;
      });
    } on Exception catch (error) {
      if (!mounted) return;
      setState(() {
        _loading = false;
        _loadFailed = true;
        _error = error is TuringApiException ? error.message : '$error';
      });
    }
  }

  Future<void> _save() async {
    setState(() {
      _saving = true;
      _error = null;
    });
    final control = !_memoryEnabled
        ? MemoryControl(
            enabled: false,
            externalDelegationEnabled: _externalDelegationEnabled ? true : null,
          )
        : MemoryControl(
            personaEnabled: _personaEnabled ? null : false,
            profileEnabled: _profileEnabled ? null : false,
            beliefEnabled: _beliefEnabled ? null : false,
            recallEnabled: _recallEnabled ? null : false,
            externalRecallEnabled: _externalRecallEnabled ? true : null,
            externalDelegationEnabled: _externalDelegationEnabled ? true : null,
          );
    try {
      await widget.apiClient.setSessionMemorySettings(
        sessionId: widget.sessionId,
        control: control,
      );
      if (!mounted) return;
      Navigator.of(context).pop();
    } on Exception catch (error) {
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
    return SafeArea(
      child: ConstrainedBox(
        constraints: BoxConstraints(
          maxHeight: MediaQuery.of(context).size.height * 0.8,
        ),
        child: SingleChildScrollView(
          padding: const EdgeInsets.fromLTRB(20, 18, 20, 16),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
            Text(
              'Conversation memory',
              style: TextStyle(
                fontSize: 16,
                fontWeight: FontWeight.w700,
                color: palette.text,
              ),
            ),
            const SizedBox(height: 6),
            Text(
              'Narrow which memory channels this conversation may use. Global '
              'off switches still apply.',
              style: TextStyle(fontSize: 12.5, color: palette.textMuted),
            ),
            const SizedBox(height: 12),
            if (_loading)
              const Padding(
                padding: EdgeInsets.symmetric(vertical: 16),
                child: Center(
                  child: SizedBox.square(
                    dimension: 20,
                    child: CircularProgressIndicator(strokeWidth: 2),
                  ),
                ),
              )
            else if (_loadFailed)
              Padding(
                padding: const EdgeInsets.symmetric(vertical: 8),
                child: Row(
                  children: [
                    Expanded(
                      child: Text(
                        _error ?? 'Could not load conversation memory settings.',
                        style: TextStyle(fontSize: 12.5, color: palette.danger),
                      ),
                    ),
                    const SizedBox(width: 8),
                    OutlinedButton(
                      key: const Key('session-memory-retry-button'),
                      onPressed: _load,
                      child: const Text('Retry'),
                    ),
                  ],
                ),
              )
            else ...[
              SwitchListTile(
                key: const Key('session-memory-enabled-toggle'),
                dense: true,
                contentPadding: EdgeInsets.zero,
                title: const Text('Use memory in this conversation'),
                value: _memoryEnabled,
                onChanged: _saving
                    ? null
                    : (v) => setState(() => _memoryEnabled = v),
              ),
              SwitchListTile(
                key: const Key('session-memory-persona-toggle'),
                dense: true,
                contentPadding: EdgeInsets.zero,
                title: const Text('Persona'),
                value: _memoryEnabled && _personaEnabled,
                onChanged: _saving || !_memoryEnabled
                    ? null
                    : (v) => setState(() => _personaEnabled = v),
              ),
              SwitchListTile(
                key: const Key('session-memory-profile-toggle'),
                dense: true,
                contentPadding: EdgeInsets.zero,
                title: const Text('Profile'),
                value: _memoryEnabled && _profileEnabled,
                onChanged: _saving || !_memoryEnabled
                    ? null
                    : (v) => setState(() => _profileEnabled = v),
              ),
              SwitchListTile(
                key: const Key('session-memory-belief-toggle'),
                dense: true,
                contentPadding: EdgeInsets.zero,
                title: const Text('Beliefs (memory tools)'),
                value: _memoryEnabled && _beliefEnabled,
                onChanged: _saving || !_memoryEnabled
                    ? null
                    : (v) => setState(() => _beliefEnabled = v),
              ),
              SwitchListTile(
                key: const Key('session-memory-recall-toggle'),
                dense: true,
                contentPadding: EdgeInsets.zero,
                title: const Text('Cross-session recall'),
                value: _memoryEnabled && _recallEnabled,
                onChanged: _saving || !_memoryEnabled
                    ? null
                    : (v) => setState(() => _recallEnabled = v),
              ),
              if (widget.isExternalAgent ||
                  _externalRecallEnabled ||
                  _externalDelegationEnabled) ...[
                const Divider(height: 20),
                Text(
                  'External agent opt-ins',
                  style: TextStyle(
                    fontSize: 13,
                    fontWeight: FontWeight.w600,
                    color: palette.text,
                  ),
                ),
                const SizedBox(height: 4),
                Text(
                  'Off by default. Both require explicit confirmation before '
                  'each send.',
                  style: TextStyle(fontSize: 12, color: palette.textMuted),
                ),
                SwitchListTile(
                  key: const Key('session-external-recall-toggle'),
                  dense: true,
                  contentPadding: EdgeInsets.zero,
                  title: const Text(
                    'Allow cross-session recall on external agent',
                  ),
                  subtitle: const Text(
                    'Includes relevant snippets from other conversations after '
                    'your confirmation.',
                  ),
                  value:
                      _memoryEnabled &&
                      _recallEnabled &&
                      _externalRecallEnabled,
                  onChanged: _saving || !_memoryEnabled || !_recallEnabled
                      ? null
                      : (v) => setState(() => _externalRecallEnabled = v),
                ),
                SwitchListTile(
                  key: const Key('session-external-delegation-toggle'),
                  dense: true,
                  contentPadding: EdgeInsets.zero,
                  title: const Text(
                    'Allow local-only specialist delegation',
                  ),
                  subtitle: const Text(
                    'Lets this agent delegate to local-only specialists; '
                    'specialist work and results stay on this machine.',
                  ),
                  value: _externalDelegationEnabled,
                  onChanged: _saving
                      ? null
                      : (v) => setState(() => _externalDelegationEnabled = v),
                ),
              ],
            ],
            if (!_loadFailed && _error != null) ...[
              const SizedBox(height: 8),
              Text(
                _error!,
                style: TextStyle(fontSize: 12.5, color: palette.danger),
              ),
            ],
            const SizedBox(height: 12),
            Row(
              mainAxisAlignment: MainAxisAlignment.end,
              children: [
                TextButton(
                  onPressed: _saving ? null : () => Navigator.of(context).pop(),
                  child: const Text('Cancel'),
                ),
                const SizedBox(width: 8),
                FilledButton(
                  key: const Key('session-memory-save-button'),
                  onPressed: _loading || _loadFailed || _saving ? null : _save,
                  child: const Text('Save'),
                ),
              ],
            ),
          ],
          ),
        ),
      ),
    );
  }
}
