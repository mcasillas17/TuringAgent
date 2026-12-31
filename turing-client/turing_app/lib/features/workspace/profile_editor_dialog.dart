import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../models/agent_profile.dart';
import '../../networking/api_client.dart';
import '../../ui/widgets/unified_diff_view.dart';

/// In-app specialist profile (`team/<id>/AGENT.md`) editor (OPS-003 / F8).
///
/// Supports compare-and-set saves, diff & authority-change previews, F8
/// "Default updated" template preview for seeded profiles without overwriting
/// unasked, and graceful read-only inspection when Compose mounts `/team:ro`.
class ProfileEditorDialog extends StatefulWidget {
  const ProfileEditorDialog({
    super.key,
    required this.apiClient,
    this.existingDocument,
    this.writable = true,
  });

  final TuringApi apiClient;
  final AgentProfileDocument? existingDocument;
  final bool writable;

  @override
  State<ProfileEditorDialog> createState() => _ProfileEditorDialogState();
}

class _ProfileEditorDialogState extends State<ProfileEditorDialog> {
  late bool _createNew;
  late final TextEditingController _profileIdCtrl;
  late final TextEditingController _contentCtrl;
  late String _expectedHash;
  late bool _writable;
  late AgentProfileDefaultStatus _defaultStatus;
  late String _shippedDefaultContent;

  PreviewAgentProfileEditResult? _preview;
  AgentProfileDocument? _conflictDoc;
  bool _busy = false;
  String? _error;

  @override
  void initState() {
    super.initState();
    final doc = widget.existingDocument;
    _createNew = doc == null;
    _profileIdCtrl = TextEditingController(text: doc?.profile?.profileId ?? '');
    _contentCtrl = TextEditingController(
      text:
          doc?.rawContent ??
          '---\n'
              'name: Specialist\n'
              'emoji: "🧭"\n'
              'description: Focused specialist working for Turing.\n'
              'version: 1\n'
              'model: ""\n'
              'tools:\n'
              '  - system.time\n'
              'skills: []\n'
              'memory: none\n'
              'requires: []\n'
              '---\n'
              'You receive a brief, not a conversation. Work only on the brief and return a concise result.\n',
    );
    _expectedHash = doc?.contentHash ?? '';
    _writable = doc?.writable ?? widget.writable;
    _defaultStatus = doc?.defaultStatus ?? AgentProfileDefaultStatus.custom;
    _shippedDefaultContent = doc?.shippedDefaultContent ?? '';
  }

  @override
  void dispose() {
    _profileIdCtrl.dispose();
    _contentCtrl.dispose();
    super.dispose();
  }

  Future<void> _runPreview() async {
    final profileId = _profileIdCtrl.text.trim();
    if (profileId.isEmpty) {
      setState(() => _error = 'Profile ID (lowercase letters/digits/hyphens) is required.');
      return;
    }
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      final result = await widget.apiClient.previewAgentProfileEdit(
        profileId: profileId,
        rawContent: _contentCtrl.text,
        expectedContentHash: _expectedHash,
      );
      if (!mounted) return;
      setState(() {
        _preview = result;
        _writable = result.writable;
        _busy = false;
      });
    } on TuringApiException catch (err) {
      if (!mounted) return;
      setState(() {
        _error = err.message;
        _busy = false;
      });
    } catch (err) {
      if (!mounted) return;
      setState(() {
        _error = '$err';
        _busy = false;
      });
    }
  }

  Future<void> _save() async {
    final profileId = _profileIdCtrl.text.trim();
    if (profileId.isEmpty) {
      setState(() => _error = 'Profile ID is required.');
      return;
    }
    setState(() {
      _busy = true;
      _error = null;
      _conflictDoc = null;
    });
    try {
      final result = await widget.apiClient.saveAgentProfileDocument(
        profileId: profileId,
        rawContent: _contentCtrl.text,
        expectedContentHash: _expectedHash,
        createNew: _createNew,
      );
      if (!mounted) return;
      if (result.stale) {
        setState(() {
          _conflictDoc = result.document;
          _busy = false;
        });
        return;
      }
      Navigator.of(context).pop(true);
    } on TuringApiException catch (err) {
      if (!mounted) return;
      setState(() {
        _error = err.message;
        _busy = false;
      });
    } catch (err) {
      if (!mounted) return;
      setState(() {
        _error = '$err';
        _busy = false;
      });
    }
  }

  void _loadShippedDefaultIntoEditor() {
    if (_shippedDefaultContent.isEmpty) return;
    setState(() {
      _contentCtrl.text = _shippedDefaultContent;
      _preview = null;
    });
    _runPreview();
  }

  void _reloadFromConflict() {
    final doc = _conflictDoc;
    if (doc == null) return;
    setState(() {
      if (doc.contentHash.isNotEmpty) {
        _createNew = false;
      }
      _contentCtrl.text = doc.rawContent;
      _expectedHash = doc.contentHash;
      _conflictDoc = null;
      _preview = null;
    });
  }

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    return AlertDialog(
      backgroundColor: palette.surface,
      title: Row(
        children: [
          Icon(
            _writable ? Icons.badge_outlined : Icons.visibility_outlined,
            size: 18,
            color: palette.violet,
          ),
          const SizedBox(width: 8),
          Expanded(
            child: Text(
              _createNew
                  ? 'New specialist profile'
                  : (_writable
                        ? 'Edit team/${_profileIdCtrl.text}/AGENT.md'
                        : 'Inspect team/${_profileIdCtrl.text}/AGENT.md'),
              style: TextStyle(fontSize: 16, color: palette.text),
            ),
          ),
        ],
      ),
      content: SizedBox(
        width: 660,
        child: SingleChildScrollView(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            mainAxisSize: MainAxisSize.min,
            children: [
              if (!_writable) ...[
                _ProfileBanner(
                  palette: palette,
                  tone: palette.warning,
                  icon: Icons.lock_outline,
                  text:
                      'team/ is mounted read-only (default Compose /team:ro). '
                      'You can inspect and preview diffs here; edit on the host '
                      'or mount TEAM_ROOT read-write to save from the app.',
                ),
                const SizedBox(height: 10),
              ],
              if (_defaultStatus ==
                      AgentProfileDefaultStatus.unchangedOldDefault &&
                  _shippedDefaultContent.isNotEmpty) ...[
                _ProfileBanner(
                  palette: palette,
                  tone: palette.cyan,
                  icon: Icons.upgrade_outlined,
                  text:
                      'This seeded profile matches an older shipped default. '
                      'Turing never overwrites it automatically; preview the '
                      'updated default below if you want to adopt it.',
                  actionLabel: 'Load updated default & preview diff',
                  onAction: _busy ? null : _loadShippedDefaultIntoEditor,
                ),
                const SizedBox(height: 10),
              ],
              if (_conflictDoc != null) ...[
                _ProfileBanner(
                  palette: palette,
                  tone: palette.warning,
                  icon: Icons.sync_problem_outlined,
                  text:
                      'AGENT.md changed on disk since you opened it. Your '
                      'draft was preserved; reload the latest bytes before saving.',
                  actionLabel: 'Reload latest',
                  onAction: _reloadFromConflict,
                ),
                const SizedBox(height: 10),
              ],
              if (_error != null) ...[
                _ProfileBanner(
                  palette: palette,
                  tone: palette.danger,
                  icon: Icons.error_outline,
                  text: _error!,
                ),
                const SizedBox(height: 10),
              ],
              TextField(
                key: const Key('profile-editor-id-field'),
                controller: _profileIdCtrl,
                readOnly: !_createNew,
                decoration: const InputDecoration(
                  labelText: 'Profile ID (^[a-z][a-z0-9-]{1,31}\$)',
                  hintText: 'planner',
                ),
              ),
              const SizedBox(height: 10),
              TextField(
                key: const Key('profile-editor-content-field'),
                controller: _contentCtrl,
                readOnly: !_writable,
                maxLines: 15,
                style: const TextStyle(
                  fontSize: 12.5,
                  fontFamily: 'Menlo',
                  fontFamilyFallback: ['monospace'],
                ),
                decoration: const InputDecoration(
                  labelText: 'AGENT.md (YAML frontmatter + specialist brief)',
                  alignLabelWithHint: true,
                ),
              ),
              if (_preview != null) ...[
                const SizedBox(height: 12),
                if (_preview!.authorityChanged) ...[
                  _ProfileBanner(
                    palette: palette,
                    tone: palette.warning,
                    icon: Icons.verified_user_outlined,
                    text:
                        'Authority fields changed (model, external_agent, '
                        'tools, skills, memory, requires, or limits). Saving '
                        'invalidates the prior grant and moves this profile to '
                        'Needs grant until you review and re-grant it.',
                  ),
                  const SizedBox(height: 10),
                ],
                Text(
                  'Diff preview',
                  style: TextStyle(
                    fontSize: 12.5,
                    fontWeight: FontWeight.w600,
                    color: palette.text,
                  ),
                ),
                const SizedBox(height: 6),
                UnifiedDiffView(diff: _preview!.diff),
              ],
              const SizedBox(height: 8),
              Text(
                'Saves are compare-and-set on the content hash. Editing only '
                'instructions or display fields preserves an existing grant; '
                'changing authority fields always requires a fresh grant.',
                style: TextStyle(fontSize: 11.5, color: palette.textMuted),
              ),
            ],
          ),
        ),
      ),
      actions: [
        TextButton(
          onPressed: _busy ? null : () => Navigator.of(context).pop(),
          child: const Text('Close'),
        ),
        OutlinedButton.icon(
          key: const Key('profile-editor-preview-button'),
          onPressed: _busy ? null : _runPreview,
          icon: const Icon(Icons.difference_outlined, size: 16),
          label: const Text('Preview diff'),
        ),
        FilledButton.icon(
          key: const Key('profile-editor-save-button'),
          onPressed: (_busy || !_writable) ? null : _save,
          icon: _busy
              ? const SizedBox.square(
                  dimension: 14,
                  child: CircularProgressIndicator(strokeWidth: 2),
                )
              : const Icon(Icons.save_outlined, size: 16),
          label: Text(_busy ? 'Saving...' : 'Save profile'),
        ),
      ],
    );
  }
}

class _ProfileBanner extends StatelessWidget {
  const _ProfileBanner({
    required this.palette,
    required this.tone,
    required this.icon,
    required this.text,
    this.actionLabel,
    this.onAction,
  });

  final AppPalette palette;
  final Color tone;
  final IconData icon;
  final String text;
  final String? actionLabel;
  final VoidCallback? onAction;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.all(10),
      decoration: BoxDecoration(
        color: palette.raised,
        borderRadius: BorderRadius.circular(8),
        border: Border.all(color: tone.withValues(alpha: 0.6)),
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
                Text(text, style: TextStyle(fontSize: 12, color: palette.text)),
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
