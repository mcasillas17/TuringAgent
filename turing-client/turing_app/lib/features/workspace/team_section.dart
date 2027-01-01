import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../models/agent_profile.dart';
import '../../models/tool_descriptor.dart';
import '../../networking/api_client.dart';
import 'profile_editor_dialog.dart';
import 'workspace_pages.dart';

const String _teamPseudoServerName = 'team';
const String _delegateToolName = 'team.delegate';

/// The specialists Turing can hand work to, read from `team/<id>/AGENT.md`,
/// alongside the `team.delegate` pseudo-server policy control when the API
/// client supports [PseudoServerPolicyApi].
///
/// It loads on its own, so a team the backend cannot read never hides the
/// agents listed beside it, and the reverse.
class TeamSection extends StatefulWidget {
  const TeamSection({super.key, required this.apiClient});

  final TuringApi apiClient;

  @override
  State<TeamSection> createState() => _TeamSectionState();
}

class _TeamSectionState extends State<TeamSection> {
  List<AgentProfile>? _profiles;
  bool _teamRootWritable = false;
  Object? _error;
  bool _loading = true;
  int _profilesEpoch = 0;

  /// A profile change is in flight. The section runs one profile request at a
  /// time: a list read before a change lands after it would put the old state
  /// back on screen, and two changes could each overwrite the other's result.
  bool _changing = false;

  // Delegation tool policy (`team/team.delegate`) loads and updates on its own
  // track so a policy failure never hides specialist profiles (and vice versa).
  ToolDescriptor? _delegateTool;
  Object? _policyError;
  bool _policyLoaded = false;
  bool _policyLoading = false;
  bool _policyUpdating = false;
  bool _policyUnsupported = false;
  int _policyEpoch = 0;

  bool get _locked => _loading || _changing;

  bool get _refreshLocked => _locked || _policyLoading || _policyUpdating;

  PseudoServerPolicyApi? get _policyApi =>
      widget.apiClient is PseudoServerPolicyApi
      ? widget.apiClient as PseudoServerPolicyApi
      : null;

  @override
  void initState() {
    super.initState();
    _load();
    if (_policyApi != null) {
      _loadPolicy();
    }
  }

  @override
  void didUpdateWidget(covariant TeamSection oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.apiClient != widget.apiClient) {
      _profilesEpoch++;
      _profiles = null;
      _error = null;
      _changing = false;
      _policyEpoch++;
      _delegateTool = null;
      _policyError = null;
      _policyLoaded = false;
      _policyLoading = false;
      _policyUpdating = false;
      _policyUnsupported = false;
      _load();
      if (_policyApi != null) {
        _loadPolicy();
      }
    }
  }

  void _refreshAll() {
    if (_refreshLocked) return;
    _load();
    if (_policyApi != null) {
      _loadPolicy();
    }
  }

  Future<void> _load() async {
    final epoch = ++_profilesEpoch;
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final library = await widget.apiClient.listAgentProfileLibrary();
      if (!mounted || epoch != _profilesEpoch) return;
      setState(() {
        _profiles = library.profiles;
        _teamRootWritable = library.teamRootWritable;
        _loading = false;
      });
    } catch (error) {
      if (!mounted || epoch != _profilesEpoch) return;
      setState(() {
        _error = error;
        _loading = false;
      });
    }
  }

  Future<void> _loadPolicy() async {
    final policyApi = _policyApi;
    if (policyApi == null) return;
    final epoch = ++_policyEpoch;
    setState(() {
      _policyLoading = true;
      _policyError = null;
      _policyUnsupported = false;
    });
    try {
      final tools = await policyApi.listPseudoServerTools(
        serverName: _teamPseudoServerName,
      );
      if (!mounted || epoch != _policyEpoch) return;
      ToolDescriptor? delegate;
      for (final tool in tools) {
        if (tool.toolName == _delegateToolName) {
          delegate = tool;
          break;
        }
      }
      setState(() {
        _delegateTool = delegate;
        _policyLoaded = true;
        _policyLoading = false;
      });
    } on TuringApiException catch (error) {
      if (!mounted || epoch != _policyEpoch) return;
      if (error.code == 'unimplemented') {
        setState(() {
          _policyUnsupported = true;
          _policyLoading = false;
        });
        return;
      }
      setState(() {
        _policyError = error;
        _policyLoading = false;
      });
    } catch (error) {
      if (!mounted || epoch != _policyEpoch) return;
      setState(() {
        _policyError = error;
        _policyLoading = false;
      });
    }
  }

  Future<void> _updatePolicy(ToolPolicy policy) async {
    final policyApi = _policyApi;
    if (policyApi == null || _policyUpdating || _policyLoading) return;
    final current = _delegateTool;
    if (current != null && current.policy == policy) return;
    final epoch = ++_policyEpoch;
    setState(() {
      _policyUpdating = true;
      _policyError = null;
    });
    try {
      final updated = await policyApi.updateToolPolicyByName(
        serverName: _teamPseudoServerName,
        toolName: _delegateToolName,
        policy: policy,
      );
      if (!mounted || epoch != _policyEpoch) return;
      setState(() {
        _delegateTool = updated;
        _policyLoaded = true;
        _policyUpdating = false;
      });
    } catch (error) {
      if (!mounted || epoch != _policyEpoch) return;
      setState(() => _policyUpdating = false);
      ScaffoldMessenger.of(
        context,
      ).showSnackBar(SnackBar(content: Text(_policyFailureText(error))));
      // Re-read backend truth: the mutation may have committed before the RPC
      // returned an error.
      await _loadPolicy();
    }
  }

  static String _policyFailureText(Object error) {
    if (error is TuringApiException) {
      return 'Could not update delegation policy: ${error.message}';
    }
    return 'Could not update delegation policy: $error';
  }

  void _replace(AgentProfile updated) {
    final profiles = _profiles;
    if (profiles == null) return;
    setState(() {
      _profiles = [
        for (final profile in profiles)
          profile.profileId == updated.profileId ? updated : profile,
      ];
    });
  }

  Future<void> _onToggle(AgentProfile profile, bool enabled) async {
    if (!enabled) {
      await _run(
        profile,
        () => widget.apiClient.setAgentProfileEnabled(
          profileId: profile.profileId,
          enabled: false,
        ),
      );
      return;
    }
    if (profile.grantsCurrentRevision) {
      await _run(
        profile,
        () => widget.apiClient.setAgentProfileEnabled(
          profileId: profile.profileId,
          enabled: true,
        ),
      );
      return;
    }
    await _review(profile);
  }

  Future<void> _openNewProfileEditor() async {
    if (_locked) return;
    final changed = await showDialog<bool>(
      context: context,
      barrierDismissible: false,
      builder: (_) => ProfileEditorDialog(
        apiClient: widget.apiClient,
        writable: _teamRootWritable,
      ),
    );
    if (changed == true && mounted) {
      await _load();
    }
  }

  Future<void> _openProfileEditor(AgentProfile profile) async {
    if (_locked) return;
    final epoch = _profilesEpoch;
    setState(() => _changing = true);
    try {
      final doc = await widget.apiClient.getAgentProfileDocument(
        profileId: profile.profileId,
      );
      if (!mounted || epoch != _profilesEpoch) return;
      setState(() => _changing = false);
      final changed = await showDialog<bool>(
        context: context,
        barrierDismissible: false,
        builder: (_) => ProfileEditorDialog(
          apiClient: widget.apiClient,
          existingDocument: doc,
          writable: doc.writable,
        ),
      );
      if (changed == true && mounted) {
        await _load();
      }
    } catch (error) {
      if (!mounted || epoch != _profilesEpoch) return;
      setState(() => _changing = false);
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(
          content: Text('Could not open ${profile.label} document: $error'),
        ),
      );
    }
  }

  /// Shows what the current revision asks for and grants exactly that
  /// revision. Turning the profile on comes second, so a grant the backend
  /// refuses leaves it off.
  Future<void> _review(AgentProfile profile) async {
    if (_locked) return;
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (_) => AgentProfileGrantSheet(profile: profile),
    );
    if (confirmed != true || !mounted) return;
    await _run(profile, () async {
      final AgentProfile granted;
      try {
        granted = await widget.apiClient.grantAgentProfile(
          profileId: profile.profileId,
          revision: profile.revision,
        );
      } on TuringApiException catch (error) {
        if (error.code == 'failed_precondition') {
          throw _GrantRefused(error.message);
        }
        rethrow;
      }
      if (granted.enabled) return granted;
      return widget.apiClient.setAgentProfileEnabled(
        profileId: profile.profileId,
        enabled: true,
      );
    });
  }

  Future<void> _run(
    AgentProfile profile,
    Future<AgentProfile> Function() request,
  ) async {
    if (_locked) return;
    final epoch = _profilesEpoch;
    setState(() => _changing = true);
    try {
      final updated = await request();
      if (!mounted || epoch != _profilesEpoch) return;
      _replace(updated);
    } catch (error) {
      if (!mounted || epoch != _profilesEpoch) return;
      ScaffoldMessenger.of(
        context,
      ).showSnackBar(SnackBar(content: Text(_failureText(profile, error))));
      // Whatever the backend now holds is the truth, including a grant that
      // landed before the enable failed.
      await _load();
    } finally {
      if (mounted && epoch == _profilesEpoch) {
        setState(() => _changing = false);
      }
    }
  }

  static String _failureText(AgentProfile profile, Object error) {
    final path = 'team/${profile.profileId}/AGENT.md';
    if (error is _GrantRefused) {
      return '$path changed while you were reviewing it, or cannot be used. '
          'Nothing was granted; review the new version.';
    }
    if (error is TuringApiException) {
      switch (error.code) {
        case 'failed_precondition':
          return '${profile.label} cannot be turned on: ${error.message}';
        case 'not_found':
          return '$path is gone. The list has been refreshed.';
      }
      return 'Could not update ${profile.label}: ${error.message}';
    }
    return 'Could not update ${profile.label}: $error';
  }

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Row(
          children: [
            Expanded(
              child: Text(
                'Turing\'s team',
                style: TextStyle(
                  fontSize: 16,
                  fontWeight: FontWeight.w700,
                  color: palette.text,
                ),
              ),
            ),
            if (_teamRootWritable)
              OutlinedButton.icon(
                key: const Key('team-new-profile-button'),
                onPressed: _locked ? null : _openNewProfileEditor,
                icon: const Icon(Icons.add, size: 16),
                label: const Text('New specialist'),
              ),
            IconButton(
              icon: const Icon(Icons.refresh, size: 18),
              tooltip: 'Read the team folder again',
              color: palette.textMuted,
              visualDensity: VisualDensity.compact,
              onPressed: _refreshLocked ? null : _refreshAll,
            ),
          ],
        ),
        const SizedBox(height: 4),
        Text(
          'Specialists Turing can hand work to. Each one is a file, '
          'team/<id>/AGENT.md, beside your backend. Turning one on asks you '
          'to grant the tools, skills, memory and model that file lists, '
          'unless you already granted them; turning it off keeps the grant, '
          'and changing any of those asks again. Delegation is not switched on '
          'by default (experimental; enable it live in Settings → Server '
          'settings or set TURING_AGENT_TEAM_ENABLED=true in .env to let '
          'Turing delegate tasks in conversations).',
          style: TextStyle(
            fontSize: 13,
            height: 1.55,
            color: palette.textMuted,
          ),
        ),
        if (!_loading && _error == null && !_teamRootWritable) ...[
          const SizedBox(height: 8),
          Container(
            key: const Key('team-readonly-notice'),
            padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
            decoration: BoxDecoration(
              color: palette.raised,
              borderRadius: BorderRadius.circular(8),
              border: Border.all(color: palette.border),
            ),
            child: Row(
              children: [
                Icon(Icons.lock_outline, size: 15, color: palette.textMuted),
                const SizedBox(width: 8),
                Expanded(
                  child: Text(
                    'team/ is mounted read-only (default Compose /team:ro). '
                    'Profiles can be inspected here; edit on the host or mount '
                    'TEAM_ROOT read-write to save from the app.',
                    style: TextStyle(fontSize: 12, color: palette.textMuted),
                  ),
                ),
              ],
            ),
          ),
        ],
        const SizedBox(height: 12),
        ..._policyBody(palette),
        ..._body(palette),
      ],
    );
  }

  List<Widget> _policyBody(AppPalette palette) {
    if (_policyApi == null || _policyUnsupported) {
      return const [];
    }
    final error = _policyError;
    if (error != null) {
      return [
        WorkspaceNotice(
          key: const Key('team-delegate-policy-error'),
          icon: Icons.error_outline,
          title: 'Could not load delegation policy',
          body: error is TuringApiException ? error.message : '$error',
          onRetry: _policyLoading ? null : _loadPolicy,
          tone: AppColors.warning,
          compact: true,
        ),
        const SizedBox(height: 12),
      ];
    }
    return [
      _DelegatePolicyCard(
        palette: palette,
        tool: _delegateTool,
        loading: _policyLoading && !_policyLoaded,
        busy: _policyLoading || _policyUpdating,
        onPolicyChanged: _updatePolicy,
      ),
      const SizedBox(height: 12),
    ];
  }

  List<Widget> _body(AppPalette palette) {
    final profiles = _profiles;
    if (_loading && profiles == null) {
      return const [WorkspaceLoading()];
    }
    final error = _error;
    if (error != null) {
      return [
        WorkspaceNotice(
          icon: Icons.error_outline,
          title: 'Could not load your team',
          body: error is TuringApiException ? error.message : '$error',
          onRetry: _load,
          tone: AppColors.danger,
        ),
      ];
    }
    if (profiles == null || profiles.isEmpty) {
      return const [
        WorkspaceNotice(
          icon: Icons.groups_outlined,
          title: 'No specialists yet',
          body:
              'Add a folder under team/ with an AGENT.md in it, then read the '
              'folder again. To bring back Dev, Inbox or Research, copy its '
              'folder from scripts/team-templates/ into team/. It returns '
              'with the setting and grant it had when you removed it.',
        ),
      ];
    }
    return [
      for (final profile in profiles)
        Padding(
          padding: const EdgeInsets.only(bottom: 10),
          child: _ProfileCard(
            profile: profile,
            palette: palette,
            busy: _locked,
            writable: _teamRootWritable,
            onToggle: (enabled) => _onToggle(profile, enabled),
            onReview: () => _review(profile),
            onEdit: () => _openProfileEditor(profile),
          ),
        ),
    ];
  }
}

/// The backend refused the grant itself: the reviewed revision is no longer
/// the file's, or the file no longer parses. Nothing was recorded.
class _GrantRefused implements Exception {
  const _GrantRefused(this.message);

  final String message;

  @override
  String toString() => message;
}

class _DelegatePolicyCard extends StatelessWidget {
  const _DelegatePolicyCard({
    required this.palette,
    required this.tool,
    required this.loading,
    required this.busy,
    required this.onPolicyChanged,
  });

  final AppPalette palette;
  final ToolDescriptor? tool;
  final bool loading;
  final bool busy;
  final ValueChanged<ToolPolicy> onPolicyChanged;

  @override
  Widget build(BuildContext context) {
    final current = tool;
    return Container(
      key: const Key('team-delegate-policy-card'),
      padding: const EdgeInsets.all(16),
      decoration: BoxDecoration(
        color: palette.surface,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: palette.border),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Wrap(
            spacing: 12,
            runSpacing: 8,
            alignment: WrapAlignment.spaceBetween,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              Wrap(
                spacing: 8,
                runSpacing: 4,
                crossAxisAlignment: WrapCrossAlignment.center,
                children: [
                  Text(
                    'Delegation policy',
                    style: TextStyle(
                      fontSize: 14.5,
                      fontWeight: FontWeight.w600,
                      color: palette.text,
                    ),
                  ),
                  Container(
                    padding: const EdgeInsets.symmetric(
                      horizontal: 7,
                      vertical: 2,
                    ),
                    decoration: BoxDecoration(
                      color: palette.raised,
                      borderRadius: BorderRadius.circular(6),
                      border: Border.all(color: palette.border),
                    ),
                    child: Text(
                      _delegateToolName,
                      style: TextStyle(
                        fontSize: 11.5,
                        fontFamily: 'Menlo',
                        fontFamilyFallback: const ['monospace'],
                        color: palette.textMuted,
                      ),
                    ),
                  ),
                ],
              ),
              if (loading)
                const SizedBox.square(
                  dimension: 18,
                  child: CircularProgressIndicator(strokeWidth: 2),
                )
              else if (current != null)
                ToolPolicyPicker(
                  dropdownKey: const Key('team-delegate-policy-dropdown'),
                  semanticLabel: 'Delegation policy for $_delegateToolName',
                  policy: current.policy,
                  present: current.present,
                  busy: busy,
                  onChanged: (policy) {
                    if (policy != null) onPolicyChanged(policy);
                  },
                ),
            ],
          ),
          const SizedBox(height: 8),
          Text(
            _explanation(current, loading: loading),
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

  static String _explanation(ToolDescriptor? tool, {required bool loading}) {
    if (loading) {
      return 'Reading the current delegation policy from the backend.';
    }
    if (tool == null) {
      return 'The backend has not registered $_delegateToolName yet. Connect a '
          'team-protocol worker and make sure no MCP server uses the reserved '
          'team name.';
    }
    if (!tool.present) {
      return '$_delegateToolName is currently unavailable on this backend '
          '(for example, while a third-party server collides with the reserved '
          'team namespace).';
    }
    return switch (tool.policy) {
      ToolPolicy.safe =>
        'Runs freely — Turing can delegate tasks to active specialists without '
            'stopping to ask first. Each specialist\'s own mutating tools and '
            'remote destinations still ask separately.',
      ToolPolicy.approvalRequired =>
        'Asks first — Turing pauses and asks your approval before delegating '
            'each task to a specialist.',
      ToolPolicy.disabled =>
        'Disabled — Turing cannot delegate tasks, even when specialists are '
            'enabled and granted.',
      ToolPolicy.unspecified =>
        'The backend reported a policy this app does not recognise. Choose a '
            'policy above to replace it.',
    };
  }
}

class _ProfileCard extends StatelessWidget {
  const _ProfileCard({
    required this.profile,
    required this.palette,
    required this.busy,
    required this.writable,
    required this.onToggle,
    required this.onReview,
    required this.onEdit,
  });

  final AgentProfile profile;
  final AppPalette palette;
  final bool busy;
  final bool writable;
  final ValueChanged<bool> onToggle;
  final VoidCallback onReview;
  final VoidCallback onEdit;

  @override
  Widget build(BuildContext context) {
    final state = _stateLabel(profile);
    final limitsSummary = _limitsSummary(profile);
    // A file that does not parse cannot be turned on, but one that was on
    // before it broke can still be turned off.
    final canToggle =
        !busy &&
        !(profile.state == AgentProfileState.parseError && !profile.enabled);
    return Container(
      key: ValueKey('team-profile-${profile.profileId}'),
      padding: const EdgeInsets.all(16),
      decoration: BoxDecoration(
        color: palette.surface,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: palette.border),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              if (profile.emoji.isNotEmpty)
                // The loader allows up to 16 characters; clip rather than let
                // them push the switch off the card.
                ConstrainedBox(
                  constraints: const BoxConstraints(maxWidth: 48),
                  child: Text(
                    profile.emoji,
                    maxLines: 1,
                    softWrap: false,
                    overflow: TextOverflow.clip,
                    style: const TextStyle(fontSize: 18),
                  ),
                )
              else
                Icon(Icons.person_outline, size: 18, color: palette.textMuted),
              const SizedBox(width: 10),
              Expanded(
                child: Text(
                  profile.label,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: TextStyle(
                    fontSize: 14.5,
                    fontWeight: FontWeight.w600,
                    color: palette.text,
                  ),
                ),
              ),
              const SizedBox(width: 4),
              IconButton(
                key: ValueKey('team-profile-edit-${profile.profileId}'),
                tooltip: writable ? 'Edit AGENT.md' : 'Inspect AGENT.md',
                icon: Icon(
                  writable ? Icons.edit_outlined : Icons.visibility_outlined,
                  size: 18,
                ),
                onPressed: busy ? null : onEdit,
              ),
              const SizedBox(width: 4),
              Semantics(
                label: 'Use ${profile.label}',
                child: Switch(
                  value: profile.enabled,
                  onChanged: canToggle ? onToggle : null,
                ),
              ),
            ],
          ),
          // On its own line: the longest status is wider than a phone leaves
          // beside the name and the switch.
          const SizedBox(height: 4),
          Wrap(
            spacing: 8,
            runSpacing: 4,
            children: [
              _StateChip(label: state.$1, color: state.$2 ?? palette.textMuted),
              if (profile.hasUpdatedDefault)
                _StateChip(
                  label: 'Default updated',
                  color: palette.cyan,
                ),
            ],
          ),
          if (profile.description.isNotEmpty) ...[
            const SizedBox(height: 4),
            Text(
              profile.description,
              style: TextStyle(fontSize: 12.5, color: palette.textMuted),
            ),
          ],
          if (profile.state == AgentProfileState.parseError) ...[
            const SizedBox(height: 8),
            Text(
              'team/${profile.profileId}/AGENT.md could not be read: '
              '${profile.parseError}',
              style: TextStyle(
                fontSize: 12.5,
                height: 1.5,
                color: palette.danger,
              ),
            ),
          ] else ...[
            const SizedBox(height: 8),
            if (profile.usesExternalAgent) ...[
              Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Padding(
                    padding: const EdgeInsets.only(top: 2),
                    child: Icon(
                      Icons.cloud_upload_outlined,
                      size: 14,
                      color: palette.warning,
                    ),
                  ),
                  const SizedBox(width: 6),
                  Expanded(
                    child: Text(
                      _remoteModelCardText(profile),
                      style: TextStyle(
                        fontSize: 12.5,
                        height: 1.5,
                        color: palette.warning,
                      ),
                    ),
                  ),
                ],
              ),
              const SizedBox(height: 4),
            ],
            Text(
              profile.resolvedTools.isEmpty
                  ? 'No tools resolve for it right now.'
                  : 'Tools: ${profile.resolvedTools.join(', ')}',
              style: TextStyle(
                fontSize: 12.5,
                height: 1.5,
                color: palette.textMuted,
              ),
            ),
            if (profile.consentTools.isNotEmpty)
              Text(
                'Asks you before each task: '
                '${profile.consentTools.join(', ')}',
                style: TextStyle(
                  fontSize: 12.5,
                  height: 1.5,
                  color: palette.textMuted,
                ),
              ),
            // Still listed once granted: the sheet that showed them is not
            // shown again until the declaration changes.
            if (profile.excludedTools.isNotEmpty)
              Text(
                'Withheld: '
                '${profile.excludedTools.map((e) => '${e.tool} (${e.reason})').join(', ')}',
                style: TextStyle(
                  fontSize: 12.5,
                  height: 1.5,
                  color: palette.textMuted,
                ),
              ),
            if (limitsSummary != null)
              Text(
                limitsSummary,
                style: TextStyle(
                  fontSize: 12.5,
                  height: 1.5,
                  color: palette.textMuted,
                ),
              ),
            if (profile.isToolCallsClamped)
              Padding(
                padding: const EdgeInsets.only(top: 4),
                child: Text(
                  'Tool calls capped at ${profile.effectiveMaxToolCalls} by '
                  'the worker (profile asks for ${profile.maxToolCalls}).',
                  style: TextStyle(
                    fontSize: 12.5,
                    height: 1.5,
                    color: palette.warning,
                  ),
                ),
              ),
            if (profile.isToolIterationsClamped)
              Padding(
                padding: const EdgeInsets.only(top: 4),
                child: Text(
                  'Tool turns capped at ${profile.effectiveMaxToolIterations} '
                  'by the worker (profile asks for '
                  '${profile.maxToolIterations}).',
                  style: TextStyle(
                    fontSize: 12.5,
                    height: 1.5,
                    color: palette.warning,
                  ),
                ),
              ),
          ],
          for (final reason in profile.unavailableReasons)
            Padding(
              padding: const EdgeInsets.only(top: 4),
              child: Text(
                '• $reason',
                style: TextStyle(
                  fontSize: 12.5,
                  height: 1.5,
                  color: palette.warning,
                ),
              ),
            ),
          if (profile.state == AgentProfileState.needsGrant) ...[
            const SizedBox(height: 8),
            TextButton.icon(
              onPressed: busy ? null : onReview,
              icon: const Icon(Icons.fact_check_outlined, size: 16),
              label: const Text('Review and grant'),
            ),
          ],
        ],
      ),
    );
  }

  static String? _limitsSummary(AgentProfile profile) {
    final effectiveParts = <String>[];
    final declaredParts = <String>[];
    if (!profile.isToolCallsClamped) {
      if (profile.effectiveMaxToolCalls > 0) {
        effectiveParts.add(
          _count(profile.effectiveMaxToolCalls, 'tool call', 'tool calls'),
        );
      } else if (profile.maxToolCalls > 0) {
        declaredParts.add(
          _count(profile.maxToolCalls, 'tool call', 'tool calls'),
        );
      }
    }
    if (!profile.isToolIterationsClamped) {
      if (profile.effectiveMaxToolIterations > 0) {
        effectiveParts.add(
          _count(profile.effectiveMaxToolIterations, 'tool turn', 'tool turns'),
        );
      } else if (profile.maxToolIterations > 0) {
        declaredParts.add(
          _count(profile.maxToolIterations, 'tool turn', 'tool turns'),
        );
      }
    }
    final segments = <String>[
      if (effectiveParts.isNotEmpty) 'up to ${effectiveParts.join(', ')}',
      if (declaredParts.isNotEmpty)
        'asks for up to ${declaredParts.join(', ')}',
    ];
    if (segments.isEmpty) return null;
    return 'Limits: ${segments.join('; ')}';
  }

  static String _count(int value, String singular, String plural) =>
      '$value ${value == 1 ? singular : plural}';

  static String _remoteModelCardText(AgentProfile profile) {
    final destination = _remoteDestinationLabel(profile);
    return 'Remote model: $destination · asks for consent before each task';
  }

  static String _remoteDestinationLabel(AgentProfile profile) {
    if (profile.resolvedExternalAgentName.isNotEmpty) {
      if (profile.resolvedExternalAgentEndpointHost.isNotEmpty) {
        return '${profile.resolvedExternalAgentName} '
            '(${profile.resolvedExternalAgentEndpointHost})';
      }
      return profile.resolvedExternalAgentName;
    }
    return '${profile.externalAgent} (not resolved)';
  }

  static (String, Color?) _stateLabel(AgentProfile profile) {
    switch (profile.state) {
      case AgentProfileState.active:
        return ('Active', AppColors.success);
      case AgentProfileState.disabled:
        return ('Off', null);
      case AgentProfileState.needsGrant:
        return (
          profile.grantedRevision.isEmpty
              ? 'Needs your grant'
              : 'Changed since you granted it',
          AppColors.warning,
        );
      case AgentProfileState.unavailable:
        return ('Unavailable', AppColors.warning);
      case AgentProfileState.parseError:
        return ('Cannot be read', AppColors.danger);
      case AgentProfileState.unknown:
        return ('Unknown state', null);
    }
  }
}

class _StateChip extends StatelessWidget {
  const _StateChip({required this.label, required this.color});

  final String label;
  final Color color;

  @override
  Widget build(BuildContext context) {
    final resolved = AppColors.of(context).resolveSemantic(color);
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 9, vertical: 4),
      decoration: BoxDecoration(
        color: resolved.withValues(alpha: 0.13),
        borderRadius: BorderRadius.circular(20),
      ),
      child: Text(
        label,
        style: TextStyle(
          fontSize: 11.5,
          fontWeight: FontWeight.w600,
          color: resolved,
        ),
      ),
    );
  }
}

/// What granting a profile's current revision would allow, shown before the
/// grant is sent. Public so the widget test can pump it directly.
class AgentProfileGrantSheet extends StatelessWidget {
  const AgentProfileGrantSheet({super.key, required this.profile});

  final AgentProfile profile;

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    final heading = profile.emoji.isEmpty
        ? profile.label
        : '${profile.emoji} ${profile.label}';
    // Title and content scroll together: a valid name can be many lines
    // tall, and the buttons must stay in reach.
    return AlertDialog(
      scrollable: true,
      title: Text('Grant $heading?'),
      content: SizedBox(
        width: 520,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          mainAxisSize: MainAxisSize.min,
          children: [
            Text(
              'This grants revision ${_shortRevision(profile.revision)} of '
              'team/${profile.profileId}/AGENT.md. If what it asks for '
              'changes, the grant stops applying until you review it again. '
              'Delegation is not switched on by default (experimental; enable '
              'TURING_AGENT_TEAM_ENABLED=true in .env), so this changes no '
              'conversation until enabled.',
              style: TextStyle(
                fontSize: 13,
                height: 1.55,
                color: palette.textMuted,
              ),
            ),
            _GrantRow(label: 'Model', value: _modelText(profile)),
            if (profile.usesExternalAgent)
              _GrantRow(
                label: 'Remote destination',
                value: _remoteDisclosureText(profile),
              ),
            _GrantRow(label: 'Memory', value: _memoryText(profile)),
            _GrantRow(
              label: 'Tools it asks for',
              value: _listOrNone(profile.tools),
            ),
            _GrantRow(
              label: 'Tools it requires',
              value: _formatRequires(profile.requires),
            ),
            _GrantRow(
              label: 'Tools it would get now',
              value: _listOrNone(profile.resolvedTools),
            ),
            if (profile.consentTools.isNotEmpty)
              _GrantRow(
                label: 'Tools it asks you about for each task',
                value: _listOrNone(profile.consentTools),
              ),
            if (profile.excludedTools.isNotEmpty)
              _GrantRow(
                label: 'Tools it would not get',
                value: profile.excludedTools
                    .map(
                      (exclusion) => '${exclusion.tool} (${exclusion.reason})',
                    )
                    .join('\n'),
              ),
            _GrantRow(label: 'Skills', value: _listOrNone(profile.skills)),
            _GrantRow(
              label: 'Tool calls per task',
              value: _limitText(
                declared: profile.maxToolCalls,
                effective: profile.effectiveMaxToolCalls,
                worker: profile.workerMaxToolCalls,
                clamped: profile.isToolCallsClamped,
              ),
              warning: profile.isToolCallsClamped,
            ),
            _GrantRow(
              label: 'Tool turns per task',
              value: _limitText(
                declared: profile.maxToolIterations,
                effective: profile.effectiveMaxToolIterations,
                worker: profile.workerMaxToolIterations,
                clamped: profile.isToolIterationsClamped,
              ),
              warning: profile.isToolIterationsClamped,
            ),
            if (profile.unavailableReasons.isNotEmpty)
              _GrantRow(
                label: 'Not available yet',
                value: profile.unavailableReasons.join('\n'),
              ),
          ],
        ),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.of(context).pop(false),
          child: const Text('Cancel'),
        ),
        FilledButton(
          onPressed: () => Navigator.of(context).pop(true),
          child: Text(profile.enabled ? 'Grant' : 'Grant and turn on'),
        ),
      ],
    );
  }

  static String _shortRevision(String revision) =>
      revision.length > 12 ? revision.substring(0, 12) : revision;

  static String _listOrNone(List<String> values) =>
      values.isEmpty ? 'None' : values.join(', ');

  static String _formatRequires(List<String> values) {
    if (values.isEmpty) return 'None';
    return values
        .map((entry) {
          if (!entry.contains('|')) return entry;
          return 'any of ${entry.split('|').join(', ')}';
        })
        .join('; ');
  }

  static String _limitText({
    required int declared,
    required int effective,
    required int worker,
    required bool clamped,
  }) {
    if (clamped) {
      return worker > 0
          ? 'Up to $effective right now (profile asks for $declared, '
                'capped by the worker\'s limit of $worker)'
          : 'Up to $effective right now (profile asks for $declared, '
                'capped by the worker\'s limit)';
    }
    if (declared > 0 && effective > 0) {
      return worker > 0
          ? 'Up to $effective (worker\'s limit is $worker)'
          : 'Up to $effective';
    }
    if (declared > 0) {
      return 'Asks for up to $declared; the worker\'s own limit still applies';
    }
    if (effective > 0) {
      return 'Up to $effective (the worker\'s own limit)';
    }
    return 'The worker\'s own limit';
  }

  static String _modelText(AgentProfile profile) {
    if (profile.usesExternalAgent) {
      final modelName = profile.resolvedModel.isNotEmpty
          ? profile.resolvedModel
          : profile.model;
      final modelPart = modelName.isEmpty ? '' : ' · $modelName';
      if (profile.resolvedExternalAgentName.isNotEmpty) {
        final hostPart = profile.resolvedExternalAgentEndpointHost.isEmpty
            ? ''
            : ' (${profile.resolvedExternalAgentEndpointHost})';
        return 'Remote model via ${profile.resolvedExternalAgentName}'
            '$hostPart$modelPart';
      }
      return 'Remote model via ${profile.externalAgent} '
          '(not configured right now)$modelPart';
    }
    if (profile.model.isEmpty) {
      return profile.resolvedModel.isEmpty
          ? 'Turing\'s default (no worker serves one right now)'
          : 'Turing\'s default (${profile.resolvedModel} right now)';
    }
    return profile.resolvedModel.isEmpty
        ? '${profile.model} (no worker serves it right now)'
        : profile.model;
  }

  static String _remoteDisclosureText(AgentProfile profile) {
    final destination = profile.resolvedExternalAgentName.isNotEmpty
        ? profile.resolvedExternalAgentEndpointHost.isEmpty
              ? profile.resolvedExternalAgentName
              : '${profile.resolvedExternalAgentName} '
                    '(${profile.resolvedExternalAgentEndpointHost})'
        : profile.externalAgent;
    return 'Tasks delegated to this specialist leave this machine for '
        '$destination. Turing still asks for per-task egress consent before '
        'each delegated run sends data off-machine.';
  }

  /// The level only caps the memory tools the profile lists and grants none
  /// by itself, so it reads as a ceiling. The tools a run would get say what
  /// it can actually do.
  static String _memoryText(AgentProfile profile) {
    final reaches = profile.resolvedTools.any(
      (tool) => tool.startsWith('memory/'),
    );
    final String ceiling;
    switch (profile.memory) {
      case AgentProfileMemoryAccess.none:
        return 'None';
      case AgentProfileMemoryAccess.read:
        ceiling = 'Up to search and read';
      case AgentProfileMemoryAccess.propose:
        ceiling =
            'Up to reading and proposing notes (each proposal still asks you)';
      case AgentProfileMemoryAccess.unknown:
        return 'A level this app does not recognise';
    }
    return reaches
        ? '$ceiling; what it gets is under Tools it would get now'
        : '$ceiling, but none of its tools reach your memory now';
  }
}

class _GrantRow extends StatelessWidget {
  const _GrantRow({
    required this.label,
    required this.value,
    this.warning = false,
  });

  final String label;
  final String value;
  final bool warning;

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    return Padding(
      padding: const EdgeInsets.only(top: 12),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            label,
            style: TextStyle(
              fontSize: 12,
              fontWeight: FontWeight.w600,
              color: palette.text,
            ),
          ),
          const SizedBox(height: 3),
          SelectableText(
            value,
            style: TextStyle(
              fontSize: 12.5,
              height: 1.5,
              color: warning ? palette.warning : palette.textMuted,
            ),
          ),
        ],
      ),
    );
  }
}
