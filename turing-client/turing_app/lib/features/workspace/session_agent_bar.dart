import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../models/agent_harness.dart';
import '../../models/external_agent.dart';
import '../../models/memory.dart';
import '../../models/model_provider.dart';
import '../../networking/api_client.dart';

/// Current conversation destination summary surfaced by [SessionAgentBar].
class SessionRoutingInfo {
  const SessionRoutingInfo({
    required this.isExternalAgent,
    this.isAgentHarness = false,
    required this.pinnedLocalEngineId,
    required this.effectiveLocalEngineId,
    this.localEngineKnown = true,
  });

  final bool isExternalAgent;
  final bool isAgentHarness;
  final String pinnedLocalEngineId;
  final String effectiveLocalEngineId;

  /// False when reading the session's local engine failed with a transient
  /// error, meaning the shell must not forward a global preference that could
  /// override an unread per-session pin.
  final bool localEngineKnown;

  /// True when the conversation is routed to either a cloud model provider
  /// (`ExternalAgent`) or an external agent harness (`AgentHarness`).
  bool get isNonLocal => isExternalAgent || isAgentHarness;
}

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
    this.globalModelProvider = localModelProvider,
    this.preferredLocalEngineId,
    this.onRoutingChanged,
  });

  final TuringApi apiClient;
  final String sessionId;

  /// The user's Settings provider choice (`localModelProvider` or
  /// `cloudOpenAiCompatibleProvider`), so unpinned sessions accurately report
  /// whether they stay local or use the global cloud fallback.
  final String globalModelProvider;

  /// The user's Settings preferred local engine ID (such as `'ds4'`), when
  /// [globalModelProvider] is [localModelProvider].
  final String? preferredLocalEngineId;

  /// Called with the latest authoritative routing state, or `null` when a load
  /// fails so callers drop stale cached state.
  final ValueChanged<SessionRoutingInfo?>? onRoutingChanged;

  @override
  State<SessionAgentBar> createState() => _SessionAgentBarState();
}

class _SessionAgentBarState extends State<SessionAgentBar> {
  ExternalAgent? _agent;
  AgentHarness? _harness;
  SessionLocalEngine _localEngine = const SessionLocalEngine();
  bool _localEngineKnown = true;
  bool _loading = true;
  bool _failed = false;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<(SessionLocalEngine, bool)> _loadLocalEngineSafely() async {
    try {
      final result = await widget.apiClient.getSessionLocalEngine(
        sessionId: widget.sessionId,
      );
      return (result, true);
    } catch (error) {
      if (isUnsupportedRpcError(error, clientCode: 'local_engine_unsupported')) {
        return (const SessionLocalEngine(), true);
      }
      return (const SessionLocalEngine(), false);
    }
  }

  Future<(AgentHarness?, Object?)> _loadAgentHarnessSafely() async {
    try {
      final result = await widget.apiClient.getSessionAgentHarness(
        sessionId: widget.sessionId,
      );
      return (result, null);
    } catch (error) {
      if (isUnsupportedRpcError(
        error,
        clientCode: 'agent_harness_unsupported',
      )) {
        return (null, null);
      }
      return (null, error);
    }
  }

  Future<void> _load() async {
    try {
      final agentFuture = widget.apiClient.getSessionAgent(
        sessionId: widget.sessionId,
      );
      final harnessFuture = _loadAgentHarnessSafely();
      final localEngineFuture = _loadLocalEngineSafely();
      final agent = await agentFuture;
      final (harness, harnessError) = await harnessFuture;
      final (localEngine, localEngineKnown) = await localEngineFuture;
      if (harnessError != null) {
        if (harnessError is Exception) throw harnessError;
        throw TuringApiException(
          code: 'agent_harness_load_failed',
          message: '$harnessError',
        );
      }
      if (!mounted) return;
      final isNonLocal = agent != null || harness != null;
      setState(() {
        _agent = agent;
        _harness = harness;
        _localEngine = localEngine;
        _localEngineKnown = localEngineKnown;
        _loading = false;
        _failed = false;
      });
      widget.onRoutingChanged?.call(
        SessionRoutingInfo(
          isExternalAgent: agent != null,
          isAgentHarness: harness != null,
          pinnedLocalEngineId: isNonLocal ? '' : localEngine.localEngineId,
          effectiveLocalEngineId: isNonLocal
              ? ''
              : localEngine.effectiveLocalEngineId,
          localEngineKnown: isNonLocal || localEngineKnown,
        ),
      );
    } on Exception {
      if (!mounted) return;
      // Never "stays on this machine" — that is the reassuring answer, and
      // giving it after failing to read the state would be the one lie this
      // bar exists to prevent. It says it does not know, and offers a retry.
      setState(() {
        _loading = false;
        _failed = true;
      });
      widget.onRoutingChanged?.call(null);
    }
  }

  Future<void> _openPicker() async {
    final changed = await showModalBottomSheet<bool>(
      context: context,
      isScrollControlled: true,
      builder: (_) => _DestinationPicker(
        apiClient: widget.apiClient,
        sessionId: widget.sessionId,
        currentExternalAgent: _agent,
        currentAgentHarness: _harness,
        currentLocalEngine: _localEngine,
        currentLocalEngineKnown: _localEngineKnown,
        globalModelProvider: widget.globalModelProvider,
        preferredLocalEngineId: widget.preferredLocalEngineId,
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
        isAgentHarness: _harness != null,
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
    final harness = _harness;
    if (harness != null) {
      final qualifiers = <String>[
        harness.vendor.label,
        if (harness.governanceMode ==
            AgentHarnessGovernanceMode.harnessManagedDisclosed)
          'harness-managed'
        else if (harness.governanceMode == AgentHarnessGovernanceMode.unknown)
          'unrecognised governance',
        if (!harness.enabled) 'disabled',
      ].join(', ');
      return _BarShell(
        palette: palette,
        onTap: _openPicker,
        onMemoryTap: _openMemoryControls,
        background: palette.warning.withValues(
          alpha: palette.isDark ? 0.14 : 0.10,
        ),
        icon: Icons.terminal_outlined,
        iconColor: palette.warning,
        label:
            'Agent provider: ${harness.displayName} ($qualifiers) — '
            'messages leave your machine',
        labelColor: palette.text,
        action: 'Change',
      );
    }
    final agent = _agent;
    if (agent == null) {
      if (!_localEngine.isPinned &&
          widget.globalModelProvider == cloudOpenAiCompatibleProvider) {
        return _BarShell(
          palette: palette,
          onTap: _openPicker,
          onMemoryTap: _openMemoryControls,
          background: palette.warning.withValues(
            alpha: palette.isDark ? 0.14 : 0.10,
          ),
          icon: Icons.cloud_upload_outlined,
          iconColor: palette.warning,
          label:
              'Using OpenAI-compatible fallback — messages leave your machine',
          labelColor: palette.text,
          action: 'Change',
        );
      }
      final preferred = widget.preferredLocalEngineId?.trim() ?? '';
      final String engineLabel;
      if (_localEngine.isPinned) {
        engineLabel = _localEngine.effectiveDisplayLabel;
      } else if (_localEngineKnown && preferred.isNotEmpty) {
        engineLabel = localEngineDisplayLabel(preferred);
      } else {
        engineLabel = _localEngine.effectiveDisplayLabel;
      }
      final label = engineLabel.isEmpty
          ? 'Turing — this conversation stays on your machine'
          : 'Turing ($engineLabel) — this conversation stays on your machine';
      return _BarShell(
        palette: palette,
        onTap: _openPicker,
        onMemoryTap: _openMemoryControls,
        icon: Icons.computer_outlined,
        iconColor: palette.success,
        label: label,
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
                      maxLines: background != null ? 2 : 1,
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
    required this.currentExternalAgent,
    this.currentAgentHarness,
    required this.currentLocalEngine,
    required this.currentLocalEngineKnown,
    this.globalModelProvider = localModelProvider,
    this.preferredLocalEngineId,
  });

  final TuringApi apiClient;
  final String sessionId;
  final ExternalAgent? currentExternalAgent;
  final AgentHarness? currentAgentHarness;
  final SessionLocalEngine currentLocalEngine;
  final bool currentLocalEngineKnown;
  final String globalModelProvider;
  final String? preferredLocalEngineId;

  @override
  State<_DestinationPicker> createState() => _DestinationPickerState();
}

class _DestinationPickerState extends State<_DestinationPicker> {
  List<ExternalAgent> _agents = const [];
  List<AgentHarness> _harnesses = const [];
  bool _harnessesFeatureEnabled = false;
  bool _harnessesFailed = false;
  LocalEnginesConfig _localConfig = const LocalEnginesConfig();
  String? _selectedExternalId;
  String? _selectedHarnessId;
  String _selectedLocalEngineId = '';
  bool _localEngineKnown = true;
  bool _loading = true;
  bool _externalFailed = false;
  bool _changed = false;
  bool _busy = false;
  String? _error;

  @override
  void initState() {
    super.initState();
    _selectedExternalId = widget.currentExternalAgent?.agentId;
    _selectedHarnessId = widget.currentAgentHarness?.harnessId;
    _selectedLocalEngineId =
        widget.currentExternalAgent == null &&
            widget.currentAgentHarness == null
        ? widget.currentLocalEngine.localEngineId
        : '';
    _localEngineKnown = widget.currentLocalEngineKnown;
    _load();
  }

  Future<void> _load() async {
    LocalEnginesConfig localConfig = const LocalEnginesConfig();
    List<ExternalAgent> agents = const [];
    var externalFailed = false;
    var harnesses = const <AgentHarness>[];
    var harnessesFeatureEnabled = false;
    var harnessesFailed = false;

    Future<void> loadExternal() async {
      try {
        agents = await widget.apiClient.listExternalAgents();
      } catch (_) {
        externalFailed = true;
      }
    }

    Future<void> loadHarnesses() async {
      try {
        final result = await widget.apiClient.listAgentHarnesses();
        harnesses = result.harnesses;
        harnessesFeatureEnabled = result.featureEnabled;
      } catch (error) {
        if (!isUnsupportedRpcError(
          error,
          clientCode: 'agent_harness_unsupported',
        )) {
          harnessesFailed = true;
        }
      }
    }

    Future<void> loadLocal() async {
      try {
        localConfig = await widget.apiClient.getLocalEnginesConfig();
      } catch (_) {
        localConfig = const LocalEnginesConfig();
      }
    }

    await Future.wait([loadExternal(), loadHarnesses(), loadLocal()]);
    if (!mounted) return;
    setState(() {
      _agents = agents;
      _harnesses = harnesses;
      _harnessesFeatureEnabled = harnessesFeatureEnabled;
      _harnessesFailed = harnessesFailed;
      _localConfig = localConfig;
      _externalFailed = externalFailed;
      _loading = false;
    });
  }

  Future<void> _selectDefaultLocal() async {
    if (_busy) return;
    if (_selectedExternalId == null &&
        _selectedHarnessId == null &&
        _selectedLocalEngineId.isEmpty &&
        _localEngineKnown) {
      return;
    }
    setState(() => _busy = true);
    try {
      if (_selectedHarnessId != null) {
        final result = await widget.apiClient.clearSessionAgentHarness(
          sessionId: widget.sessionId,
        );
        if (!mounted) return;
        setState(() {
          _selectedHarnessId = result?.harnessId;
          _selectedExternalId = null;
          _selectedLocalEngineId = '';
          _localEngineKnown = true;
          _changed = true;
          _error = null;
        });
      } else if (_selectedExternalId != null) {
        final result = await widget.apiClient.clearSessionAgent(
          sessionId: widget.sessionId,
        );
        if (!mounted) return;
        setState(() {
          _selectedExternalId = result?.agentId;
          _selectedHarnessId = null;
          _selectedLocalEngineId = '';
          _localEngineKnown = true;
          _changed = true;
          _error = null;
        });
      } else {
        final result = await widget.apiClient.clearSessionLocalEngine(
          sessionId: widget.sessionId,
        );
        if (!mounted) return;
        setState(() {
          _selectedExternalId = null;
          _selectedHarnessId = null;
          _selectedLocalEngineId = result.localEngineId;
          _localEngineKnown = true;
          _changed = true;
          _error = null;
        });
      }
    } on Exception catch (error) {
      if (!mounted) return;
      setState(() => _error = 'Could not change that: $error');
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _selectLocalEngine(String engineId) async {
    if (_busy) return;
    if (_selectedExternalId == null &&
        _selectedHarnessId == null &&
        _localEngineKnown &&
        _selectedLocalEngineId == engineId) {
      return;
    }
    setState(() => _busy = true);
    try {
      final result = await widget.apiClient.setSessionLocalEngine(
        sessionId: widget.sessionId,
        localEngineId: engineId,
      );
      if (!mounted) return;
      setState(() {
        _selectedExternalId = null;
        _selectedHarnessId = null;
        _selectedLocalEngineId = result.localEngineId.isNotEmpty
            ? result.localEngineId
            : engineId;
        _localEngineKnown = true;
        _changed = true;
        _error = null;
      });
    } on Exception catch (error) {
      if (!mounted) return;
      setState(() => _error = 'Could not change that: $error');
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _selectExternalAgent(String agentId) async {
    if (_busy || agentId == _selectedExternalId) return;
    setState(() => _busy = true);
    try {
      final result = await widget.apiClient.setSessionAgent(
        sessionId: widget.sessionId,
        agentId: agentId,
      );
      if (!mounted) return;
      setState(() {
        _selectedExternalId = result?.agentId;
        _selectedHarnessId = null;
        _selectedLocalEngineId = '';
        _localEngineKnown = true;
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

  Future<void> _selectAgentHarness(String harnessId) async {
    if (_busy || harnessId == _selectedHarnessId) return;
    setState(() => _busy = true);
    try {
      final result = await widget.apiClient.setSessionAgentHarness(
        sessionId: widget.sessionId,
        harnessId: harnessId,
      );
      if (!mounted) return;
      setState(() {
        _selectedHarnessId = result?.harnessId ?? harnessId;
        _selectedExternalId = null;
        _selectedLocalEngineId = '';
        _localEngineKnown = true;
        _changed = true;
        _error = null;
      });
    } on Exception catch (error) {
      if (!mounted) return;
      setState(() => _error = 'Could not change that: $error');
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  String _defaultLocalSubtitle() {
    if (widget.globalModelProvider == cloudOpenAiCompatibleProvider) {
      return 'Follows your Settings default (OpenAI-compatible cloud fallback). '
          'Pin a specific local engine below to keep this chat on your machine.';
    }
    final preferredId = widget.preferredLocalEngineId?.trim() ?? '';
    if (preferredId.isNotEmpty) {
      final matched = _localConfig.engineById(preferredId);
      final label = matched?.effectiveLabel ?? localEngineDisplayLabel(preferredId);
      final model = matched != null && matched.model.isNotEmpty
          ? ' · ${matched.model}'
          : '';
      return 'Settings default ($label$model). Nothing leaves your computer.';
    }
    final defaultEngine = _localConfig.defaultEngine;
    if (defaultEngine != null && defaultEngine.available) {
      return 'Host default (${defaultEngine.effectiveLabel}'
          '${defaultEngine.model.isNotEmpty ? ' · ${defaultEngine.model}' : ''}'
          '). Nothing leaves your computer.';
    }
    return 'The default. Nothing leaves your computer.';
  }

  List<Widget> _buildHarnessTiles(AppPalette palette) {
    final visible = _harnesses
        .where((h) => h.enabled || h.harnessId == _selectedHarnessId)
        .toList(growable: false);
    if (visible.isEmpty) {
      return [
        Padding(
          padding: const EdgeInsets.fromLTRB(20, 8, 20, 10),
          child: Text(
            _harnessesFeatureEnabled
                ? 'No enabled cloud agent providers configured. Add Claude, '
                      'Codex, Copilot, Antigravity, or custom ACP on the '
                      'Providers page.'
                : 'No cloud agent providers enabled (external harnesses are '
                      'opt-in on the host; manage them on the Providers page).',
            style: TextStyle(
              fontSize: 13.5,
              height: 1.55,
              color: palette.textMuted,
            ),
          ),
        ),
      ];
    }
    return [
      if (!_harnessesFeatureEnabled)
        Padding(
          padding: const EdgeInsets.fromLTRB(20, 6, 20, 4),
          child: Text(
            'External agent harnesses are off on this host '
            '(set TURING_AGENT_HARNESS_ENABLED=true to route chats here).',
            style: TextStyle(
              fontSize: 12.5,
              height: 1.45,
              color: palette.warning,
            ),
          ),
        ),
      for (final harness in visible)
        _DestinationTile(
          key: Key('destination-harness-${harness.harnessId}'),
          selected: _selectedHarnessId == harness.harnessId,
          enabled: _harnessesFeatureEnabled && harness.enabled,
          onTap: (_harnessesFeatureEnabled && harness.enabled)
              ? () => _selectAgentHarness(harness.harnessId)
              : null,
          title: harness.displayName,
          subtitle: _harnessSubtitle(harness),
        ),
    ];
  }

  String _harnessSubtitle(AgentHarness harness) {
    final base =
        '${harness.vendor.label} · ${harness.profileId} · '
        '${harness.governanceMode.label}';
    if (!_harnessesFeatureEnabled) {
      return '$base · feature disabled on host';
    }
    if (!harness.enabled) {
      return '$base · disabled';
    }
    if (!harness.profileAvailable) {
      return 'Leaves your machine · $base · profile unavailable or '
          'incompatible on host — runs will fail until resolved';
    }
    return 'Leaves your machine · $base · profile available';
  }

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    final localEngines = LocalEnginesConfig.withFirstClassEngines(
      _localConfig.engines,
    );
    final defaultSubtitle = _defaultLocalSubtitle();

    return SafeArea(
      child: ConstrainedBox(
        constraints: BoxConstraints(
          maxHeight: MediaQuery.of(context).size.height * 0.75,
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
                        'Local engines keep messages on this machine. Choosing '
                        'a cloud model provider sends every message in this '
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
                    _PickerGroupHeader(
                      icon: Icons.computer_outlined,
                      color: palette.success,
                      label: 'LOCAL · STAYS ON THIS MACHINE',
                    ),
                    _DestinationTile(
                      key: const Key('destination-local-default'),
                      selected:
                          _selectedExternalId == null &&
                          _selectedHarnessId == null &&
                          _localEngineKnown &&
                          _selectedLocalEngineId.isEmpty,
                      onTap: _selectDefaultLocal,
                      title: 'Turing, on this machine',
                      subtitle: defaultSubtitle,
                    ),
                    for (final engine in localEngines)
                      if (engine.available)
                        _DestinationTile(
                          key: Key('destination-local-${engine.engineId}'),
                          selected:
                              _selectedExternalId == null &&
                              _selectedHarnessId == null &&
                              _localEngineKnown &&
                              _selectedLocalEngineId == engine.engineId,
                          onTap: () => _selectLocalEngine(engine.engineId),
                          title: engine.effectiveLabel,
                          subtitle: engine.model.isNotEmpty
                              ? 'Stays on this machine · ${engine.model}'
                                    '${_localConfig.isDefaultEngine(engine) ? ' · host default' : ''}'
                              : 'Stays on this machine'
                                    '${_localConfig.isDefaultEngine(engine) ? ' · host default' : ''}',
                        )
                      else
                        _DestinationTile(
                          key: Key('destination-local-${engine.engineId}'),
                          selected: false,
                          enabled: false,
                          onTap: null,
                          title: engine.effectiveLabel,
                          subtitle:
                              'Not available on host — see Providers for setup',
                        ),
                    const SizedBox(height: 6),
                    _PickerGroupHeader(
                      icon: Icons.cloud_outlined,
                      color: palette.warning,
                      label: 'CLOUD MODEL PROVIDERS · MESSAGES LEAVE YOUR MACHINE',
                    ),
                    if (_externalFailed)
                      Padding(
                        padding: const EdgeInsets.fromLTRB(20, 8, 20, 10),
                        child: Text(
                          'Could not load your cloud model providers. The '
                          'backend may not be running, so anything you added '
                          'is not listed here.',
                          style: TextStyle(
                            fontSize: 13.5,
                            height: 1.55,
                            color: palette.danger,
                          ),
                        ),
                      )
                    else if (_agents.isEmpty)
                      Padding(
                        padding: const EdgeInsets.fromLTRB(20, 8, 20, 10),
                        child: Text(
                          'You have not added any cloud model providers. The '
                          'Providers section in the sidebar is where they live.',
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
                          selected: _selectedExternalId == agent.agentId,
                          onTap: () => _selectExternalAgent(agent.agentId),
                          title: agent.displayName,
                          subtitle: agent.credentialAvailable
                              ? 'Leaves your machine · ${agent.model} · '
                                    '${agent.endpointHost}'
                              : 'Leaves your machine · no API key named '
                                    '"${agent.credentialRef}" — this will '
                                    'fail until one is configured',
                        ),
                    const SizedBox(height: 6),
                    _PickerGroupHeader(
                      icon: Icons.terminal_outlined,
                      color: palette.warning,
                      label:
                          'CLOUD AGENT PROVIDERS (HARNESSES) · VENDOR AGENT RUNS THIS CHAT',
                    ),
                    if (_harnessesFailed)
                      Padding(
                        padding: const EdgeInsets.fromLTRB(20, 8, 20, 10),
                        child: Text(
                          'Could not load your cloud agent providers. The '
                          'backend may not be running, so configured harnesses '
                          'are not listed here.',
                          style: TextStyle(
                            fontSize: 13.5,
                            height: 1.55,
                            color: palette.danger,
                          ),
                        ),
                      )
                    else
                      ..._buildHarnessTiles(palette),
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

class _PickerGroupHeader extends StatelessWidget {
  const _PickerGroupHeader({
    required this.icon,
    required this.color,
    required this.label,
  });

  final IconData icon;
  final Color color;
  final String label;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.fromLTRB(20, 8, 20, 2),
      child: Row(
        children: [
          Icon(icon, size: 14, color: color),
          const SizedBox(width: 6),
          Expanded(
            child: Text(
              label,
              maxLines: 2,
              overflow: TextOverflow.ellipsis,
              style: TextStyle(
                fontSize: 11,
                fontWeight: FontWeight.w700,
                letterSpacing: 0.5,
                color: color,
              ),
            ),
          ),
        ],
      ),
    );
  }
}

/// One choice in the destination sheet.
///
/// A [ListTile] rather than a radio: the options differ in more than which one
/// is ticked — local engines keep the conversation here and cloud providers do
/// not — so each row carries a sentence, and the tick is only the reminder of
/// which was chosen.
class _DestinationTile extends StatelessWidget {
  const _DestinationTile({
    super.key,
    required this.selected,
    required this.onTap,
    required this.title,
    required this.subtitle,
    this.enabled = true,
  });

  final bool selected;
  final VoidCallback? onTap;
  final String title;
  final String subtitle;
  final bool enabled;

  @override
  Widget build(BuildContext context) {
    return ListTile(
      enabled: enabled,
      onTap: enabled ? onTap : null,
      selected: selected,
      leading: Icon(
        !enabled
            ? Icons.block_outlined
            : (selected
                  ? Icons.radio_button_checked
                  : Icons.radio_button_unchecked),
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
    this.isAgentHarness = false,
  });

  final TuringApi apiClient;
  final String sessionId;
  final bool isExternalAgent;
  final bool isAgentHarness;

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
                  widget.isAgentHarness ||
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
                  widget.isAgentHarness
                      ? 'Off by default. Cross-session recall requires '
                            'explicit confirmation before each send; local '
                            'specialist delegation is omitted on agent '
                            'harness runs.'
                      : 'Off by default. Both require explicit confirmation '
                            'before each send.',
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
                if (!widget.isAgentHarness || _externalDelegationEnabled)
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
