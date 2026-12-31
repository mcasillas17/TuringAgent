import 'dart:convert';

import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../l10n/bridge_localizations.dart';
import '../../l10n/generated/app_localizations.dart';
import '../../models/inbound_a2a.dart';
import '../../networking/api_client.dart';
import 'workspace_bridge_widgets.dart';
import 'workspace_pages.dart';

const String _localAgentCardPath = '/.well-known/agent-card.json';
const int _maxPeerNameRunes = 120;
const int _maxAllowedSkills = 64;
const int _maxAllowedSkillBytes = 256;
const int _defaultRateLimitRpm = 30;
const int _minRateLimitRpm = 1;
const int _maxRateLimitRpm = 600;
const int _defaultMaxResponseBytes = 4096;
const int _minMaxResponseBytes = 1024;
const int _maxMaxResponseBytes = 16384;

({List<String>? sessionIds, String? error}) _parseAllowedSessionIds(
  String raw,
  AppLocalizations l10n,
) => parseInboundAllowedSessionIds(
  raw,
  tooLongError: l10n.inboundA2aAllowedSessionIdTooLongError,
  tooManyError: l10n.inboundA2aAllowedSessionsTooManyError,
);

/// Splits skill IDs by newline only because skill folder names may legally
/// contain interior spaces or commas (matching `skillfiles/loader.go` and
/// `normalizeInboundA2AAllowedSkills`).
({List<String>? skills, String? error}) _parseAllowedSkills(
  String raw,
  AppLocalizations l10n,
) {
  final seen = <String>{};
  final parsed = <String>[];
  for (final line in raw.split(RegExp(r'\r?\n'))) {
    final trimmed = line.trim();
    if (trimmed.isEmpty) continue;
    if (utf8.encode(trimmed).length > _maxAllowedSkillBytes ||
        trimmed.startsWith('/') ||
        trimmed.contains('..') ||
        trimmed.contains(r'\') ||
        hasForbiddenControlRune(trimmed)) {
      return (skills: null, error: l10n.inboundA2aAllowedSkillInvalidError);
    }
    if (seen.add(trimmed)) {
      parsed.add(trimmed);
    }
  }
  if (parsed.length > _maxAllowedSkills) {
    return (skills: null, error: l10n.inboundA2aAllowedSkillsTooManyError);
  }
  return (skills: parsed, error: null);
}

({int? rpm, String? error}) _parseRateLimitRpm(
  String raw,
  AppLocalizations l10n,
) {
  final parsed = parseBoundedIntField(
    raw,
    min: _minRateLimitRpm,
    max: _maxRateLimitRpm,
    invalidError: l10n.inboundA2aRateLimitInvalidError,
  );
  return (rpm: parsed.value, error: parsed.error);
}

({int? bytes, String? error}) _parseMaxResponseBytes(
  String raw,
  AppLocalizations l10n,
) {
  final parsed = parseBoundedIntField(
    raw,
    min: _minMaxResponseBytes,
    max: _maxMaxResponseBytes,
    invalidError: l10n.inboundA2aMaxResponseBytesInvalidError,
  );
  return (bytes: parsed.value, error: parsed.error);
}

/// Registered inbound Agent2Agent (A2A) v1.0 peers (A2A-002), mounted on
/// [AgentsPage] beside [A2aPeersSection].
///
/// Loads independently so a failure or mutation here never disturbs local
/// agents, external agents, Turing's team, or outbound A2A peers. Older
/// backends or test fakes that do not implement `InboundA2aService` return
/// `inbound_a2a_unsupported`/`unimplemented` and leave this section hidden.
class InboundA2aSection extends StatefulWidget {
  const InboundA2aSection({super.key, required this.apiClient});

  final TuringApi apiClient;

  @override
  State<InboundA2aSection> createState() => _InboundA2aSectionState();
}

class _InboundA2aSectionState extends State<InboundA2aSection> {
  List<InboundA2aPeer>? _peers;
  Object? _error;
  bool _loading = true;
  bool _unsupported = false;
  bool _changing = false;

  bool get _locked => _loading || _changing;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
      _unsupported = false;
    });
    try {
      final peers = await widget.apiClient.listInboundA2aPeers();
      if (!mounted) return;
      setState(() {
        _peers = peers;
        _loading = false;
      });
    } on TuringApiException catch (error) {
      if (!mounted) return;
      if (error.code == 'inbound_a2a_unsupported' ||
          error.code == 'unimplemented') {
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
    } catch (error) {
      if (!mounted) return;
      setState(() {
        _error = error;
        _loading = false;
      });
    }
  }

  void _requestReload() {
    if (!mounted) return;
    _load();
  }

  Future<void> _openCreateDialog() async {
    if (_locked) return;
    final created = await showDialog<InboundA2aPeerSecret>(
      context: context,
      barrierDismissible: false,
      builder: (_) => CreateInboundA2aPeerDialog(
        apiClient: widget.apiClient,
        onReloadRequested: _requestReload,
      ),
    );
    if (created == null || !mounted) return;
    // Show the one-time bearer token immediately before reloading so a slow
    // reload or navigation away never discards it.
    await showDialog<void>(
      context: context,
      barrierDismissible: false,
      builder: (_) => OneTimeInboundA2aTokenDialog(
        peerName: created.peer.name,
        bearerToken: created.bearerToken,
        isRotation: false,
      ),
    );
    if (mounted) await _load();
  }

  Future<void> _openEditPolicyDialog(InboundA2aPeer peer) async {
    if (_locked || !peer.isActive) return;
    final updated = await showDialog<InboundA2aPeer>(
      context: context,
      barrierDismissible: false,
      builder: (_) => UpdateInboundA2aPeerPolicyDialog(
        apiClient: widget.apiClient,
        peer: peer,
        onReloadRequested: _requestReload,
      ),
    );
    if (updated != null && mounted) {
      await _load();
    }
  }

  Future<void> _confirmAndRotateToken(InboundA2aPeer peer) async {
    if (_locked || !peer.isActive) return;
    final rotated = await showDialog<InboundA2aPeerSecret>(
      context: context,
      barrierDismissible: false,
      builder: (_) => _RotateInboundA2aTokenDialog(
        apiClient: widget.apiClient,
        peer: peer,
        onReloadRequested: _requestReload,
      ),
    );
    if (rotated == null || !mounted) return;
    await showDialog<void>(
      context: context,
      barrierDismissible: false,
      builder: (_) => OneTimeInboundA2aTokenDialog(
        peerName: rotated.peer.name,
        bearerToken: rotated.bearerToken,
        isRotation: true,
      ),
    );
    if (mounted) await _load();
  }

  Future<void> _confirmAndRevokePeer(InboundA2aPeer peer) async {
    if (_locked || !peer.isActive) return;
    final l10n = AppLocalizations.of(context);
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (dialogContext) => AlertDialog(
        title: Text(l10n.inboundA2aRevokeConfirmTitle(peer.name)),
        content: Text(l10n.inboundA2aRevokeConfirmBody),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(dialogContext).pop(false),
            child: Text(l10n.inboundA2aCancelAction),
          ),
          TextButton(
            key: const Key('inboundA2aConfirmRevoke'),
            onPressed: () => Navigator.of(dialogContext).pop(true),
            child: Text(l10n.inboundA2aRevokeAction),
          ),
        ],
      ),
    );
    if (confirmed != true || !mounted) return;
    await _runPeerAction(
      peer,
      () => widget.apiClient.revokeInboundA2aPeer(peerId: peer.peerId),
    );
  }

  Future<void> _confirmAndDeletePeer(InboundA2aPeer peer) async {
    if (_locked) return;
    final l10n = AppLocalizations.of(context);
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (dialogContext) => AlertDialog(
        title: Text(l10n.inboundA2aDeleteConfirmTitle(peer.name)),
        content: Text(l10n.inboundA2aDeleteConfirmBody),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(dialogContext).pop(false),
            child: Text(l10n.inboundA2aCancelAction),
          ),
          TextButton(
            key: const Key('inboundA2aConfirmDelete'),
            onPressed: () => Navigator.of(dialogContext).pop(true),
            child: Text(l10n.inboundA2aDeleteAction),
          ),
        ],
      ),
    );
    if (confirmed != true || !mounted) return;
    await _runPeerAction(
      peer,
      () => widget.apiClient.deleteInboundA2aPeer(peerId: peer.peerId),
    );
  }

  Future<void> _runPeerAction(
    InboundA2aPeer peer,
    Future<void> Function() action,
  ) async {
    final l10n = AppLocalizations.of(context);
    setState(() => _changing = true);
    try {
      await action();
    } catch (error) {
      if (!mounted) return;
      final detail = error is TuringApiException ? error.message : '$error';
      ScaffoldMessenger.of(context)
        ..hideCurrentSnackBar()
        ..showSnackBar(
          SnackBar(
            content: Text(l10n.inboundA2aMutationError(peer.name, detail)),
          ),
        );
    } finally {
      if (mounted) setState(() => _changing = false);
    }
    if (mounted) await _load();
  }

  @override
  Widget build(BuildContext context) {
    if (_unsupported) return const SizedBox.shrink();
    final palette = AppColors.of(context);
    final l10n = AppLocalizations.of(context);
    return Padding(
      padding: const EdgeInsets.only(top: 28),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Row(
            children: [
              Expanded(
                child: Text(
                  l10n.inboundA2aSectionTitle,
                  style: TextStyle(
                    fontSize: 16,
                    fontWeight: FontWeight.w700,
                    color: palette.text,
                  ),
                ),
              ),
              IconButton(
                key: const Key('inboundA2aRefreshButton'),
                icon: const Icon(Icons.refresh, size: 18),
                tooltip: l10n.inboundA2aRefreshTooltip,
                color: palette.textMuted,
                visualDensity: VisualDensity.compact,
                onPressed: _locked ? null : _load,
              ),
            ],
          ),
          const SizedBox(height: 4),
          Text(
            l10n.inboundA2aSectionSubtitle,
            style: TextStyle(
              fontSize: 13,
              height: 1.55,
              color: palette.textMuted,
            ),
          ),
          const SizedBox(height: 12),
          ..._body(palette, l10n),
        ],
      ),
    );
  }

  List<Widget> _body(AppPalette palette, AppLocalizations l10n) {
    final peers = _peers;
    if (_loading && peers == null) {
      return const [WorkspaceLoading()];
    }
    final error = _error;
    if (error != null) {
      return [
        WorkspaceNotice(
          icon: Icons.error_outline,
          title: l10n.inboundA2aLoadErrorTitle,
          body: error is TuringApiException ? error.message : '$error',
          onRetry: _load,
          tone: AppColors.danger,
        ),
      ];
    }
    if (peers == null) return const [];

    return [
      _AgentCardPathBanner(palette: palette, l10n: l10n),
      const SizedBox(height: 12),
      Align(
        alignment: Alignment.centerLeft,
        child: FilledButton.icon(
          key: const Key('inboundA2aAddPeerButton'),
          onPressed: _locked ? null : _openCreateDialog,
          icon: const Icon(Icons.add, size: 18),
          label: Text(l10n.inboundA2aAddPeerAction),
        ),
      ),
      const SizedBox(height: 12),
      if (peers.isEmpty)
        WorkspaceNotice(
          icon: Icons.badge_outlined,
          title: l10n.inboundA2aEmptyTitle,
          body: l10n.inboundA2aEmptyBody,
        )
      else
        for (final peer in peers)
          Padding(
            padding: const EdgeInsets.only(bottom: 10),
            child: _InboundA2aPeerCard(
              peer: peer,
              palette: palette,
              l10n: l10n,
              busy: _locked,
              onEditPolicy: () => _openEditPolicyDialog(peer),
              onRotateToken: () => _confirmAndRotateToken(peer),
              onRevoke: () => _confirmAndRevokePeer(peer),
              onDelete: () => _confirmAndDeletePeer(peer),
            ),
          ),
    ];
  }
}

class _AgentCardPathBanner extends StatelessWidget {
  const _AgentCardPathBanner({required this.palette, required this.l10n});

  final AppPalette palette;
  final AppLocalizations l10n;

  @override
  Widget build(BuildContext context) {
    return Container(
      key: const Key('inboundA2aAgentCardBanner'),
      padding: const EdgeInsets.all(14),
      decoration: BoxDecoration(
        color: palette.raised,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: palette.border),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Wrap(
            spacing: 8,
            runSpacing: 6,
            alignment: WrapAlignment.spaceBetween,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  Icon(Icons.badge_outlined, size: 16, color: palette.violet),
                  const SizedBox(width: 8),
                  Flexible(
                    child: Text(
                      l10n.inboundA2aAgentCardLabel,
                      style: TextStyle(
                        fontSize: 13,
                        fontWeight: FontWeight.w600,
                        color: palette.text,
                      ),
                    ),
                  ),
                ],
              ),
              TextButton.icon(
                key: const Key('inboundA2aCopyCardPath'),
                onPressed: () async {
                  await Clipboard.setData(
                    const ClipboardData(text: _localAgentCardPath),
                  );
                  if (!context.mounted) return;
                  ScaffoldMessenger.of(context)
                    ..hideCurrentSnackBar()
                    ..showSnackBar(
                      SnackBar(
                        content: Text(l10n.inboundA2aCardPathCopiedMessage),
                      ),
                    );
                },
                icon: const Icon(Icons.copy_outlined, size: 15),
                label: Text(l10n.inboundA2aCopyCardPathAction),
              ),
            ],
          ),
          const SizedBox(height: 6),
          SelectionArea(
            child: Text(
              _localAgentCardPath,
              style: workspaceMonoStyle.copyWith(
                fontSize: 12.5,
                color: palette.cyan,
              ),
            ),
          ),
          const SizedBox(height: 6),
          Text(
            l10n.inboundA2aAgentCardHelper,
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
}

class _InboundA2aPeerCard extends StatelessWidget {
  const _InboundA2aPeerCard({
    required this.peer,
    required this.palette,
    required this.l10n,
    required this.busy,
    required this.onEditPolicy,
    required this.onRotateToken,
    required this.onRevoke,
    required this.onDelete,
  });

  final InboundA2aPeer peer;
  final AppPalette palette;
  final AppLocalizations l10n;
  final bool busy;
  final VoidCallback onEditPolicy;
  final VoidCallback onRotateToken;
  final VoidCallback onRevoke;
  final VoidCallback onDelete;

  @override
  Widget build(BuildContext context) {
    final statusColor = switch (peer.status) {
      InboundA2aPeerStatus.active => AppColors.success,
      InboundA2aPeerStatus.revoked => AppColors.danger,
      InboundA2aPeerStatus.unknown => AppColors.warning,
    };

    return Container(
      key: ValueKey('inbound-a2a-peer-${peer.peerId}'),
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
              Icon(Icons.hub_outlined, size: 17, color: palette.violet),
              const SizedBox(width: 10),
              Expanded(
                child: Text(
                  peer.name,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: TextStyle(
                    fontSize: 14.5,
                    fontWeight: FontWeight.w600,
                    color: palette.text,
                  ),
                ),
              ),
              const SizedBox(width: 8),
              WorkspaceTagChip(
                label: localizedInboundA2aPeerStatusLabel(l10n, peer.status),
                color: statusColor,
              ),
            ],
          ),
          const SizedBox(height: 8),
          Wrap(
            spacing: 6,
            runSpacing: 6,
            children: [
              if (peer.tokenHint.isNotEmpty)
                WorkspaceTagChip(
                  label: l10n.inboundA2aTokenHintLabel(peer.tokenHint),
                  color: palette.textMuted,
                  monospace: true,
                ),
              if (peer.maxRequestsPerMinute > 0)
                WorkspaceTagChip(
                  label: l10n.inboundA2aRateLimitChip(
                    peer.maxRequestsPerMinute,
                  ),
                  color: palette.textMuted,
                  monospace: true,
                ),
              if (peer.maxResponseBytes > 0)
                WorkspaceTagChip(
                  label: l10n.inboundA2aMaxResponseBytesChip(
                    formatWorkspaceInt(peer.maxResponseBytes),
                  ),
                  color: palette.textMuted,
                  monospace: true,
                ),
            ],
          ),
          const SizedBox(height: 8),
          Wrap(
            spacing: 6,
            runSpacing: 6,
            children: [
              if (peer.scopes.isEmpty)
                WorkspaceTagChip(
                  label: l10n.inboundA2aNoScopesChip,
                  color: palette.textMuted,
                )
              else
                for (final scope in peer.scopes)
                  Tooltip(
                    message: scope.wireName,
                    child: WorkspaceTagChip(
                      label: localizedInboundA2aScopeLabel(l10n, scope),
                      color: scope == InboundA2aScope.unknown
                          ? AppColors.warning
                          : palette.brand,
                    ),
                  ),
            ],
          ),
          if (peer.allowedSessionIds.isNotEmpty) ...[
            const SizedBox(height: 8),
            Text(
              l10n.inboundA2aAllowedSessionsLabel(
                peer.allowedSessionIds.join(', '),
              ),
              style: workspaceMonoStyle.copyWith(color: palette.textMuted),
            ),
          ],
          if (peer.allowedTools.isNotEmpty) ...[
            const SizedBox(height: 4),
            Text(
              l10n.inboundA2aAllowedToolsLabel(peer.allowedTools.join(', ')),
              style: workspaceMonoStyle.copyWith(color: palette.textMuted),
            ),
          ],
          if (peer.allowedSkills.isNotEmpty) ...[
            const SizedBox(height: 4),
            Text(
              l10n.inboundA2aAllowedSkillsLabel(peer.allowedSkills.join(', ')),
              style: workspaceMonoStyle.copyWith(color: palette.textMuted),
            ),
          ],
          const SizedBox(height: 8),
          Text(
            peer.lastUsedAt == null
                ? l10n.inboundA2aLastUsedNever
                : l10n.inboundA2aLastUsedLabel(
                    formatWorkspaceUtc(l10n, peer.lastUsedAt!),
                  ),
            style: TextStyle(
              fontSize: 12,
              color: palette.textMuted,
              fontFeatures: workspaceTabularFigures,
            ),
          ),
          if (peer.isRevoked && peer.revokedAt != null) ...[
            const SizedBox(height: 4),
            Text(
              l10n.inboundA2aRevokedAtLabel(
                formatWorkspaceUtc(l10n, peer.revokedAt!),
              ),
              style: TextStyle(
                fontSize: 12,
                color: palette.danger,
                fontFeatures: workspaceTabularFigures,
              ),
            ),
          ],
          const SizedBox(height: 8),
          Wrap(
            spacing: 4,
            runSpacing: 4,
            children: [
              if (peer.isActive) ...[
                TextButton.icon(
                  key: Key('inboundA2aEditPolicy-${peer.peerId}'),
                  onPressed: busy ? null : onEditPolicy,
                  icon: const Icon(Icons.tune_outlined, size: 16),
                  label: Text(l10n.inboundA2aEditPolicyAction),
                ),
                TextButton.icon(
                  key: Key('inboundA2aRotateToken-${peer.peerId}'),
                  onPressed: busy ? null : onRotateToken,
                  icon: const Icon(Icons.key_outlined, size: 16),
                  label: Text(l10n.inboundA2aRotateTokenAction),
                ),
                TextButton.icon(
                  key: Key('inboundA2aRevokePeer-${peer.peerId}'),
                  onPressed: busy ? null : onRevoke,
                  icon: const Icon(Icons.block_outlined, size: 16),
                  label: Text(l10n.inboundA2aRevokeAction),
                ),
              ],
              TextButton.icon(
                key: Key('inboundA2aDeletePeer-${peer.peerId}'),
                onPressed: busy ? null : onDelete,
                icon: const Icon(Icons.delete_outline, size: 16),
                label: Text(l10n.inboundA2aDeleteAction),
              ),
            ],
          ),
        ],
      ),
    );
  }
}

class _InboundA2aPolicyForm extends StatelessWidget {
  const _InboundA2aPolicyForm({
    required this.scopes,
    required this.allowedSessionsController,
    required this.allowedToolsController,
    required this.allowedSkillsController,
    required this.rateLimitController,
    required this.maxResponseBytesController,
    required this.keyPrefix,
    required this.enabled,
    required this.palette,
    required this.l10n,
    required this.onToggleScope,
    this.error,
  });

  final Set<InboundA2aScope> scopes;
  final TextEditingController allowedSessionsController;
  final TextEditingController allowedToolsController;
  final TextEditingController allowedSkillsController;
  final TextEditingController rateLimitController;
  final TextEditingController maxResponseBytesController;
  final String keyPrefix;
  final bool enabled;
  final AppPalette palette;
  final AppLocalizations l10n;
  final void Function(InboundA2aScope scope, bool checked) onToggleScope;
  final String? error;

  @override
  Widget build(BuildContext context) {
    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        for (final scope in InboundA2aScope.selectable)
          CheckboxListTile(
            key: Key('${keyPrefix}Scope-${scope.wireName}'),
            value: scopes.contains(scope),
            onChanged: enabled
                ? (checked) => onToggleScope(scope, checked ?? false)
                : null,
            controlAffinity: ListTileControlAffinity.leading,
            contentPadding: EdgeInsets.zero,
            dense: true,
            title: Text(
              localizedInboundA2aScopeLabel(l10n, scope),
              style: TextStyle(fontSize: 13, color: palette.text),
            ),
            subtitle: Text(
              localizedInboundA2aScopeHint(l10n, scope),
              style: TextStyle(fontSize: 12, color: palette.textMuted),
            ),
          ),
        const SizedBox(height: 12),
        TextField(
          key: Key('${keyPrefix}AllowedSessions'),
          controller: allowedSessionsController,
          enabled: enabled,
          minLines: 1,
          maxLines: 3,
          style: workspaceMonoStyle.copyWith(color: palette.text),
          decoration: InputDecoration(
            labelText: l10n.inboundA2aAllowedSessionsFieldLabel,
            helperText: l10n.inboundA2aAllowedSessionsFieldHelper,
          ),
        ),
        const SizedBox(height: 12),
        TextField(
          key: Key('${keyPrefix}AllowedTools'),
          controller: allowedToolsController,
          enabled: enabled,
          minLines: 1,
          maxLines: 3,
          style: workspaceMonoStyle.copyWith(color: palette.text),
          decoration: InputDecoration(
            labelText: l10n.inboundA2aAllowedToolsFieldLabel,
            helperText: l10n.inboundA2aAllowedToolsFieldHelper,
            helperMaxLines: 3,
          ),
        ),
        const SizedBox(height: 12),
        TextField(
          key: Key('${keyPrefix}AllowedSkills'),
          controller: allowedSkillsController,
          enabled: enabled,
          minLines: 1,
          maxLines: 3,
          style: workspaceMonoStyle.copyWith(color: palette.text),
          decoration: InputDecoration(
            labelText: l10n.inboundA2aAllowedSkillsFieldLabel,
            helperText: l10n.inboundA2aAllowedSkillsFieldHelper,
          ),
        ),
        const SizedBox(height: 12),
        TextField(
          key: Key('${keyPrefix}RateLimit'),
          controller: rateLimitController,
          enabled: enabled,
          keyboardType: TextInputType.number,
          style: workspaceMonoStyle.copyWith(
            color: palette.text,
            fontFeatures: workspaceTabularFigures,
          ),
          decoration: InputDecoration(
            labelText: l10n.inboundA2aRateLimitFieldLabel,
            helperText: l10n.inboundA2aRateLimitFieldHelper,
          ),
        ),
        const SizedBox(height: 12),
        TextField(
          key: Key('${keyPrefix}MaxResponseBytes'),
          controller: maxResponseBytesController,
          enabled: enabled,
          keyboardType: TextInputType.number,
          style: workspaceMonoStyle.copyWith(
            color: palette.text,
            fontFeatures: workspaceTabularFigures,
          ),
          decoration: InputDecoration(
            labelText: l10n.inboundA2aMaxResponseBytesFieldLabel,
            helperText: l10n.inboundA2aMaxResponseBytesFieldHelper,
          ),
        ),
        if (error != null) ...[
          const SizedBox(height: 10),
          Semantics(
            liveRegion: true,
            child: Text(
              error!,
              style: TextStyle(fontSize: 12.5, color: palette.danger),
            ),
          ),
        ],
      ],
    );
  }
}

/// Dialog creating a new inbound A2A v1.0 peer credential with zero-default
/// scopes and explicit tools/skills/rate/byte ceilings.
class CreateInboundA2aPeerDialog extends StatefulWidget {
  const CreateInboundA2aPeerDialog({
    super.key,
    required this.apiClient,
    this.onReloadRequested,
  });

  final TuringApi apiClient;
  final VoidCallback? onReloadRequested;

  @override
  State<CreateInboundA2aPeerDialog> createState() =>
      _CreateInboundA2aPeerDialogState();
}

class _CreateInboundA2aPeerDialogState
    extends State<CreateInboundA2aPeerDialog> {
  final TextEditingController _name = TextEditingController();
  final TextEditingController _allowedSessions = TextEditingController();
  final TextEditingController _allowedTools = TextEditingController();
  final TextEditingController _allowedSkills = TextEditingController();
  final TextEditingController _rateLimit = TextEditingController(
    text: '$_defaultRateLimitRpm',
  );
  final TextEditingController _maxResponseBytes = TextEditingController(
    text: '$_defaultMaxResponseBytes',
  );
  final Set<InboundA2aScope> _scopes = {};
  bool _saving = false;
  String? _error;

  @override
  void dispose() {
    _name.dispose();
    _allowedSessions.dispose();
    _allowedTools.dispose();
    _allowedSkills.dispose();
    _rateLimit.dispose();
    _maxResponseBytes.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    if (_saving) return;
    final l10n = AppLocalizations.of(context);
    final name = _name.text.trim();
    if (name.isEmpty) {
      setState(() => _error = l10n.inboundA2aNameRequiredError);
      return;
    }
    if (name.runes.length > _maxPeerNameRunes) {
      setState(() => _error = l10n.inboundA2aNameTooLongError);
      return;
    }
    final parsedSessions = _parseAllowedSessionIds(_allowedSessions.text, l10n);
    if (parsedSessions.error != null) {
      setState(() => _error = parsedSessions.error);
      return;
    }
    final parsedTools = parseInboundAllowedTools(_allowedTools.text, l10n);
    if (parsedTools.error != null) {
      setState(() => _error = parsedTools.error);
      return;
    }
    final parsedSkills = _parseAllowedSkills(_allowedSkills.text, l10n);
    if (parsedSkills.error != null) {
      setState(() => _error = parsedSkills.error);
      return;
    }
    final parsedRate = _parseRateLimitRpm(_rateLimit.text, l10n);
    if (parsedRate.error != null) {
      setState(() => _error = parsedRate.error);
      return;
    }
    final parsedBytes = _parseMaxResponseBytes(_maxResponseBytes.text, l10n);
    if (parsedBytes.error != null) {
      setState(() => _error = parsedBytes.error);
      return;
    }
    setState(() {
      _saving = true;
      _error = null;
    });
    try {
      final created = await widget.apiClient.createInboundA2aPeer(
        name: name,
        scopes: [
          for (final scope in InboundA2aScope.selectable)
            if (_scopes.contains(scope)) scope,
        ],
        allowedSessionIds: parsedSessions.sessionIds!,
        allowedTools: parsedTools.tools!,
        allowedSkills: parsedSkills.skills!,
        maxRequestsPerMinute: parsedRate.rpm!,
        maxResponseBytes: parsedBytes.bytes!,
      );
      if (!mounted) return;
      Navigator.of(context).pop(created);
    } catch (error) {
      widget.onReloadRequested?.call();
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
    final l10n = AppLocalizations.of(context);
    return PopScope(
      canPop: !_saving,
      child: AlertDialog(
        title: Text(l10n.inboundA2aCreateDialogTitle),
        content: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 500),
          child: SingleChildScrollView(
            child: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                TextField(
                  key: const Key('inboundA2aCreateName'),
                  controller: _name,
                  autofocus: true,
                  enabled: !_saving,
                  decoration: InputDecoration(
                    labelText: l10n.inboundA2aNameLabel,
                    helperText: l10n.inboundA2aNameHelper,
                  ),
                ),
                const SizedBox(height: 14),
                Text(
                  l10n.inboundA2aScopesHeading,
                  style: TextStyle(
                    fontSize: 13,
                    fontWeight: FontWeight.w600,
                    color: palette.text,
                  ),
                ),
                const SizedBox(height: 6),
                _InboundA2aPolicyForm(
                  scopes: _scopes,
                  allowedSessionsController: _allowedSessions,
                  allowedToolsController: _allowedTools,
                  allowedSkillsController: _allowedSkills,
                  rateLimitController: _rateLimit,
                  maxResponseBytesController: _maxResponseBytes,
                  keyPrefix: 'inboundA2aCreate',
                  enabled: !_saving,
                  palette: palette,
                  l10n: l10n,
                  error: _error,
                  onToggleScope: (scope, checked) {
                    setState(() {
                      if (checked) {
                        _scopes.add(scope);
                      } else {
                        _scopes.remove(scope);
                      }
                    });
                  },
                ),
              ],
            ),
          ),
        ),
        actions: [
          TextButton(
            onPressed: _saving ? null : () => Navigator.of(context).pop(),
            child: Text(l10n.inboundA2aCancelAction),
          ),
          FilledButton(
            key: const Key('inboundA2aCreateSubmit'),
            onPressed: _saving ? null : _submit,
            child: Text(
              _saving
                  ? l10n.inboundA2aCreatingSubmit
                  : l10n.inboundA2aCreateSubmit,
            ),
          ),
        ],
      ),
    );
  }
}

/// Dialog editing an active inbound A2A peer's policy.
class UpdateInboundA2aPeerPolicyDialog extends StatefulWidget {
  const UpdateInboundA2aPeerPolicyDialog({
    super.key,
    required this.apiClient,
    required this.peer,
    this.onReloadRequested,
  });

  final TuringApi apiClient;
  final InboundA2aPeer peer;
  final VoidCallback? onReloadRequested;

  @override
  State<UpdateInboundA2aPeerPolicyDialog> createState() =>
      _UpdateInboundA2aPeerPolicyDialogState();
}

class _UpdateInboundA2aPeerPolicyDialogState
    extends State<UpdateInboundA2aPeerPolicyDialog> {
  late final Set<InboundA2aScope> _scopes = {
    for (final scope in widget.peer.scopes)
      if (scope != InboundA2aScope.unknown) scope,
  };
  late final TextEditingController _allowedSessions = TextEditingController(
    text: widget.peer.allowedSessionIds.join(', '),
  );
  late final TextEditingController _allowedTools = TextEditingController(
    text: widget.peer.allowedTools.join('\n'),
  );
  late final TextEditingController _allowedSkills = TextEditingController(
    text: widget.peer.allowedSkills.join('\n'),
  );
  late final TextEditingController _rateLimit = TextEditingController(
    text:
        '${widget.peer.maxRequestsPerMinute > 0 ? widget.peer.maxRequestsPerMinute : _defaultRateLimitRpm}',
  );
  late final TextEditingController _maxResponseBytes = TextEditingController(
    text:
        '${widget.peer.maxResponseBytes > 0 ? widget.peer.maxResponseBytes : _defaultMaxResponseBytes}',
  );
  bool _saving = false;
  String? _error;

  bool get _hasUnknownScopes =>
      widget.peer.scopes.contains(InboundA2aScope.unknown);

  @override
  void dispose() {
    _allowedSessions.dispose();
    _allowedTools.dispose();
    _allowedSkills.dispose();
    _rateLimit.dispose();
    _maxResponseBytes.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    if (_saving) return;
    final l10n = AppLocalizations.of(context);
    final parsedSessions = _parseAllowedSessionIds(_allowedSessions.text, l10n);
    if (parsedSessions.error != null) {
      setState(() => _error = parsedSessions.error);
      return;
    }
    final parsedTools = parseInboundAllowedTools(_allowedTools.text, l10n);
    if (parsedTools.error != null) {
      setState(() => _error = parsedTools.error);
      return;
    }
    final parsedSkills = _parseAllowedSkills(_allowedSkills.text, l10n);
    if (parsedSkills.error != null) {
      setState(() => _error = parsedSkills.error);
      return;
    }
    final parsedRate = _parseRateLimitRpm(_rateLimit.text, l10n);
    if (parsedRate.error != null) {
      setState(() => _error = parsedRate.error);
      return;
    }
    final parsedBytes = _parseMaxResponseBytes(_maxResponseBytes.text, l10n);
    if (parsedBytes.error != null) {
      setState(() => _error = parsedBytes.error);
      return;
    }
    setState(() {
      _saving = true;
      _error = null;
    });
    try {
      final updated = await widget.apiClient.updateInboundA2aPeerPolicy(
        peerId: widget.peer.peerId,
        scopes: [
          for (final scope in InboundA2aScope.selectable)
            if (_scopes.contains(scope)) scope,
        ],
        allowedSessionIds: parsedSessions.sessionIds!,
        allowedTools: parsedTools.tools!,
        allowedSkills: parsedSkills.skills!,
        maxRequestsPerMinute: parsedRate.rpm!,
        maxResponseBytes: parsedBytes.bytes!,
      );
      if (!mounted) return;
      Navigator.of(context).pop(updated);
    } catch (error) {
      widget.onReloadRequested?.call();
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
    final l10n = AppLocalizations.of(context);
    return PopScope(
      canPop: !_saving,
      child: AlertDialog(
        title: Text(l10n.inboundA2aUpdatePolicyTitle(widget.peer.name)),
        content: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 500),
          child: SingleChildScrollView(
            child: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                if (_hasUnknownScopes) ...[
                  WorkspaceWarningCallout(
                    key: const Key('inboundA2aEditUnknownScopesNotice'),
                    message: l10n.inboundA2aEditUnknownScopesWarning,
                    compact: true,
                  ),
                  const SizedBox(height: 12),
                ],
                _InboundA2aPolicyForm(
                  scopes: _scopes,
                  allowedSessionsController: _allowedSessions,
                  allowedToolsController: _allowedTools,
                  allowedSkillsController: _allowedSkills,
                  rateLimitController: _rateLimit,
                  maxResponseBytesController: _maxResponseBytes,
                  keyPrefix: 'inboundA2aEdit',
                  enabled: !_saving,
                  palette: palette,
                  l10n: l10n,
                  error: _error,
                  onToggleScope: (scope, checked) {
                    setState(() {
                      if (checked) {
                        _scopes.add(scope);
                      } else {
                        _scopes.remove(scope);
                      }
                    });
                  },
                ),
              ],
            ),
          ),
        ),
        actions: [
          TextButton(
            onPressed: _saving ? null : () => Navigator.of(context).pop(),
            child: Text(l10n.inboundA2aCancelAction),
          ),
          FilledButton(
            key: const Key('inboundA2aEditPolicySubmit'),
            onPressed: _saving ? null : _submit,
            child: Text(
              _saving
                  ? l10n.inboundA2aSavingSubmit
                  : l10n.inboundA2aSavePolicySubmit,
            ),
          ),
        ],
      ),
    );
  }
}

class _RotateInboundA2aTokenDialog extends StatefulWidget {
  const _RotateInboundA2aTokenDialog({
    required this.apiClient,
    required this.peer,
    this.onReloadRequested,
  });

  final TuringApi apiClient;
  final InboundA2aPeer peer;
  final VoidCallback? onReloadRequested;

  @override
  State<_RotateInboundA2aTokenDialog> createState() =>
      _RotateInboundA2aTokenDialogState();
}

class _RotateInboundA2aTokenDialogState
    extends State<_RotateInboundA2aTokenDialog> {
  bool _rotating = false;
  String? _error;

  Future<void> _rotate() async {
    if (_rotating) return;
    setState(() {
      _rotating = true;
      _error = null;
    });
    try {
      final rotated = await widget.apiClient.rotateInboundA2aPeerToken(
        peerId: widget.peer.peerId,
      );
      if (!mounted) return;
      Navigator.of(context).pop(rotated);
    } catch (error) {
      widget.onReloadRequested?.call();
      if (!mounted) return;
      setState(() {
        _rotating = false;
        _error = error is TuringApiException ? error.message : '$error';
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    final l10n = AppLocalizations.of(context);
    return PopScope(
      canPop: !_rotating,
      child: AlertDialog(
        title: Text(l10n.inboundA2aRotateConfirmTitle(widget.peer.name)),
        content: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 440),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(l10n.inboundA2aRotateConfirmBody),
              if (_error != null) ...[
                const SizedBox(height: 10),
                Semantics(
                  liveRegion: true,
                  child: Text(
                    _error!,
                    style: TextStyle(fontSize: 12.5, color: palette.danger),
                  ),
                ),
              ],
            ],
          ),
        ),
        actions: [
          TextButton(
            onPressed: _rotating ? null : () => Navigator.of(context).pop(),
            child: Text(l10n.inboundA2aCancelAction),
          ),
          FilledButton(
            key: const Key('inboundA2aConfirmRotate'),
            onPressed: _rotating ? null : _rotate,
            child: Text(
              _rotating
                  ? l10n.inboundA2aRotatingSubmit
                  : l10n.inboundA2aRotateTokenAction,
            ),
          ),
        ],
      ),
    );
  }
}

/// Displays a freshly minted inbound A2A bearer token exactly once for copying.
/// Never stores or re-shows the token after dismissal.
class OneTimeInboundA2aTokenDialog extends StatelessWidget {
  const OneTimeInboundA2aTokenDialog({
    super.key,
    required this.peerName,
    required this.bearerToken,
    required this.isRotation,
  });

  final String peerName;
  final String bearerToken;
  final bool isRotation;

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    final l10n = AppLocalizations.of(context);
    return AlertDialog(
      title: Text(
        isRotation
            ? l10n.inboundA2aOneTimeTokenRotatedTitle(peerName)
            : l10n.inboundA2aOneTimeTokenCreatedTitle(peerName),
      ),
      content: ConstrainedBox(
        constraints: const BoxConstraints(maxWidth: 480),
        child: SingleChildScrollView(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              WorkspaceWarningCallout(
                message: l10n.inboundA2aOneTimeTokenWarning,
              ),
              const SizedBox(height: 12),
              Container(
                padding: const EdgeInsets.all(12),
                decoration: BoxDecoration(
                  color: palette.raised,
                  borderRadius: BorderRadius.circular(8),
                  border: Border.all(color: palette.border),
                ),
                child: SelectableText(
                  bearerToken,
                  key: const Key('inboundA2aOneTimeTokenValue'),
                  style: workspaceMonoStyle.copyWith(
                    fontSize: 12.5,
                    color: palette.text,
                  ),
                ),
              ),
            ],
          ),
        ),
      ),
      actions: [
        OutlinedButton.icon(
          key: const Key('inboundA2aCopyTokenButton'),
          onPressed: () async {
            await Clipboard.setData(ClipboardData(text: bearerToken));
            if (!context.mounted) return;
            ScaffoldMessenger.of(context).showSnackBar(
              SnackBar(content: Text(l10n.inboundA2aTokenCopiedMessage)),
            );
          },
          icon: const Icon(Icons.copy_outlined, size: 16),
          label: Text(l10n.inboundA2aCopyTokenAction),
        ),
        FilledButton(
          key: const Key('inboundA2aOneTimeTokenDone'),
          onPressed: () => Navigator.of(context).pop(),
          child: Text(l10n.inboundA2aDoneAction),
        ),
      ],
    );
  }
}
