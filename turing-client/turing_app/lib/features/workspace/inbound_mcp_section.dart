import 'dart:convert';

import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../l10n/bridge_localizations.dart';
import '../../l10n/generated/app_localizations.dart';
import '../../models/inbound_mcp.dart';
import '../../networking/api_client.dart';
import 'workspace_bridge_widgets.dart';
import 'workspace_pages.dart';

const int _maxClientNameRunes = 120;
const int _maxAllowedSessions = 64;
const int _maxAllowedSessionIdBytes = 256;

({List<String>? sessionIds, String? error}) _parseAllowedSessionIds(
  String raw,
  AppLocalizations l10n,
) {
  final seen = <String>{};
  final parsed = <String>[];
  for (final token in raw.split(RegExp(r'[\s,]+'))) {
    final trimmed = token.trim();
    if (trimmed.isEmpty) continue;
    if (utf8.encode(trimmed).length > _maxAllowedSessionIdBytes) {
      return (
        sessionIds: null,
        error: l10n.inboundMcpAllowedSessionIdTooLongError,
      );
    }
    if (seen.add(trimmed)) {
      parsed.add(trimmed);
    }
  }
  if (parsed.length > _maxAllowedSessions) {
    return (sessionIds: null, error: l10n.inboundMcpAllowedSessionsTooManyError);
  }
  return (sessionIds: parsed, error: null);
}

/// Inbound Turing MCP clients (MCPX-001) and persisted OpenAI MCP Events
/// webhook subscriptions, mounted on [McpsPage].
///
/// Loads independently so a failure or mutation here never disturbs the
/// outbound MCP server registry. Older backends or test fakes that do not
/// implement `InboundMcpService` return `inbound_mcp_unsupported`/`unimplemented`
/// and leave this section hidden.
class InboundMcpSection extends StatefulWidget {
  const InboundMcpSection({super.key, required this.apiClient});

  final TuringApi apiClient;

  @override
  State<InboundMcpSection> createState() => _InboundMcpSectionState();
}

class _InboundMcpSectionState extends State<InboundMcpSection> {
  List<InboundMcpClient>? _clients;
  List<InboundMcpEventSubscription>? _subscriptions;
  Object? _error;
  Object? _subscriptionsError;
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
      _subscriptionsError = null;
      _unsupported = false;
    });
    try {
      final clients = await widget.apiClient.listInboundMcpClients();
      if (!mounted) return;
      List<InboundMcpEventSubscription>? subs;
      Object? subsError;
      try {
        subs = await widget.apiClient.listInboundMcpEventSubscriptions();
      } catch (error) {
        subsError = error;
      }
      if (!mounted) return;
      setState(() {
        _clients = clients;
        _subscriptions = subs;
        _subscriptionsError = subsError;
        _loading = false;
      });
    } on TuringApiException catch (error) {
      if (!mounted) return;
      if (error.code == 'inbound_mcp_unsupported' ||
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
    final created = await showDialog<InboundMcpClientSecret>(
      context: context,
      barrierDismissible: false,
      builder: (_) => CreateInboundMcpClientDialog(
        apiClient: widget.apiClient,
        onReloadRequested: _requestReload,
      ),
    );
    if (created == null || !mounted) return;
    // Show the one-time bearer token immediately before awaiting a list
    // reload so navigating away during a slow reload can never discard it.
    await showDialog<void>(
      context: context,
      barrierDismissible: false,
      builder: (_) => OneTimeBearerTokenDialog(
        clientName: created.client.name,
        bearerToken: created.bearerToken,
        isRotation: false,
      ),
    );
    if (mounted) await _load();
  }

  Future<void> _openEditScopesDialog(InboundMcpClient client) async {
    if (_locked || !client.isActive) return;
    final updated = await showDialog<InboundMcpClient>(
      context: context,
      barrierDismissible: false,
      builder: (_) => UpdateInboundMcpClientScopesDialog(
        apiClient: widget.apiClient,
        client: client,
        onReloadRequested: _requestReload,
      ),
    );
    if (updated != null && mounted) {
      await _load();
    }
  }

  Future<void> _confirmAndRotateToken(InboundMcpClient client) async {
    if (_locked || !client.isActive) return;
    final rotated = await showDialog<InboundMcpClientSecret>(
      context: context,
      barrierDismissible: false,
      builder: (_) => _RotateInboundMcpTokenDialog(
        apiClient: widget.apiClient,
        client: client,
        onReloadRequested: _requestReload,
      ),
    );
    if (rotated == null || !mounted) return;
    // Display the replacement one-time token before reloading the list so the
    // external client is never locked out by a slow reload or navigation away.
    await showDialog<void>(
      context: context,
      barrierDismissible: false,
      builder: (_) => OneTimeBearerTokenDialog(
        clientName: rotated.client.name,
        bearerToken: rotated.bearerToken,
        isRotation: true,
      ),
    );
    if (mounted) await _load();
  }

  Future<void> _confirmAndRevokeClient(InboundMcpClient client) async {
    if (_locked || !client.isActive) return;
    final l10n = AppLocalizations.of(context);
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (dialogContext) => AlertDialog(
        title: Text(l10n.inboundMcpRevokeConfirmTitle(client.name)),
        content: Text(l10n.inboundMcpRevokeConfirmBody),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(dialogContext).pop(false),
            child: Text(l10n.inboundMcpCancelAction),
          ),
          TextButton(
            key: const Key('inboundMcpConfirmRevoke'),
            onPressed: () => Navigator.of(dialogContext).pop(true),
            child: Text(l10n.inboundMcpRevokeAction),
          ),
        ],
      ),
    );
    if (confirmed != true || !mounted) return;
    await _runClientAction(
      client,
      () => widget.apiClient.revokeInboundMcpClient(clientId: client.clientId),
    );
  }

  Future<void> _confirmAndDeleteClient(InboundMcpClient client) async {
    if (_locked) return;
    final l10n = AppLocalizations.of(context);
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (dialogContext) => AlertDialog(
        title: Text(l10n.inboundMcpDeleteConfirmTitle(client.name)),
        content: Text(l10n.inboundMcpDeleteConfirmBody),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(dialogContext).pop(false),
            child: Text(l10n.inboundMcpCancelAction),
          ),
          TextButton(
            key: const Key('inboundMcpConfirmDelete'),
            onPressed: () => Navigator.of(dialogContext).pop(true),
            child: Text(l10n.inboundMcpDeleteAction),
          ),
        ],
      ),
    );
    if (confirmed != true || !mounted) return;
    await _runClientAction(
      client,
      () => widget.apiClient.deleteInboundMcpClient(clientId: client.clientId),
    );
  }

  Future<void> _runClientAction(
    InboundMcpClient client,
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
            content: Text(l10n.inboundMcpMutationError(client.name, detail)),
          ),
        );
    } finally {
      if (mounted) setState(() => _changing = false);
    }
    if (mounted) await _load();
  }

  Future<void> _confirmAndRevokeSubscription(
    InboundMcpEventSubscription sub,
  ) async {
    if (_locked || !sub.isActive) return;
    final l10n = AppLocalizations.of(context);
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (dialogContext) => AlertDialog(
        title: Text(l10n.inboundMcpSubscriptionRevokeTitle(sub.eventName)),
        content: Text(
          l10n.inboundMcpSubscriptionRevokeBody(sub.eventName, sub.callbackUrl),
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(dialogContext).pop(false),
            child: Text(l10n.inboundMcpCancelAction),
          ),
          TextButton(
            key: const Key('inboundMcpConfirmRevokeSub'),
            onPressed: () => Navigator.of(dialogContext).pop(true),
            child: Text(l10n.inboundMcpRevokeAction),
          ),
        ],
      ),
    );
    if (confirmed != true || !mounted) return;
    setState(() => _changing = true);
    try {
      await widget.apiClient.revokeInboundMcpEventSubscription(
        subscriptionId: sub.subscriptionId,
      );
    } catch (error) {
      if (!mounted) return;
      final detail = error is TuringApiException ? error.message : '$error';
      ScaffoldMessenger.of(context)
        ..hideCurrentSnackBar()
        ..showSnackBar(
          SnackBar(
            content: Text(l10n.inboundMcpSubscriptionRevokeError(detail)),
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
                  l10n.inboundMcpSectionTitle,
                  style: TextStyle(
                    fontSize: 16,
                    fontWeight: FontWeight.w700,
                    color: palette.text,
                  ),
                ),
              ),
              IconButton(
                key: const Key('inboundMcpRefreshButton'),
                icon: const Icon(Icons.refresh, size: 18),
                tooltip: l10n.inboundMcpRefreshTooltip,
                color: palette.textMuted,
                visualDensity: VisualDensity.compact,
                onPressed: _locked ? null : _load,
              ),
            ],
          ),
          const SizedBox(height: 4),
          Text(
            l10n.inboundMcpSectionSubtitle,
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
    final clients = _clients;
    if (_loading && clients == null) {
      return const [WorkspaceLoading()];
    }
    final error = _error;
    if (error != null) {
      return [
        WorkspaceNotice(
          icon: Icons.error_outline,
          title: l10n.inboundMcpLoadErrorTitle,
          body: error is TuringApiException ? error.message : '$error',
          onRetry: _load,
          tone: AppColors.danger,
        ),
      ];
    }
    if (clients == null) return const [];

    final clientNames = <String, String>{
      for (final client in clients) client.clientId: client.name,
    };

    return [
      Align(
        alignment: Alignment.centerLeft,
        child: FilledButton.icon(
          key: const Key('inboundMcpAddClientButton'),
          onPressed: _locked ? null : _openCreateDialog,
          icon: const Icon(Icons.add, size: 18),
          label: Text(l10n.inboundMcpAddClientAction),
        ),
      ),
      const SizedBox(height: 12),
      if (clients.isEmpty)
        WorkspaceNotice(
          icon: Icons.cable_outlined,
          title: l10n.inboundMcpEmptyTitle,
          body: l10n.inboundMcpEmptyBody,
        )
      else
        for (final client in clients)
          Padding(
            padding: const EdgeInsets.only(bottom: 10),
            child: _InboundMcpClientCard(
              client: client,
              palette: palette,
              l10n: l10n,
              busy: _locked,
              onEditScopes: () => _openEditScopesDialog(client),
              onRotateToken: () => _confirmAndRotateToken(client),
              onRevoke: () => _confirmAndRevokeClient(client),
              onDelete: () => _confirmAndDeleteClient(client),
            ),
          ),
      const SizedBox(height: 16),
      Text(
        l10n.inboundMcpSubscriptionsHeading,
        style: TextStyle(
          fontSize: 14.5,
          fontWeight: FontWeight.w600,
          color: palette.text,
        ),
      ),
      const SizedBox(height: 8),
      if (_subscriptionsError != null)
        WorkspaceNotice(
          icon: Icons.error_outline,
          title: l10n.inboundMcpSubscriptionsLoadErrorTitle,
          body: _subscriptionsError is TuringApiException
              ? (_subscriptionsError as TuringApiException).message
              : '$_subscriptionsError',
          onRetry: _load,
          tone: AppColors.warning,
          compact: true,
        )
      else if (_subscriptions == null || _subscriptions!.isEmpty)
        Text(
          l10n.inboundMcpSubscriptionsEmptyBody,
          style: TextStyle(fontSize: 12.5, color: palette.textMuted),
        )
      else
        for (final sub in _subscriptions!)
          Padding(
            padding: const EdgeInsets.only(bottom: 8),
            child: _InboundMcpSubscriptionCard(
              subscription: sub,
              clientLabel: clientNames[sub.clientId] ?? sub.clientId,
              palette: palette,
              l10n: l10n,
              busy: _locked,
              onRevoke: () => _confirmAndRevokeSubscription(sub),
            ),
          ),
    ];
  }
}

class _InboundMcpClientCard extends StatelessWidget {
  const _InboundMcpClientCard({
    required this.client,
    required this.palette,
    required this.l10n,
    required this.busy,
    required this.onEditScopes,
    required this.onRotateToken,
    required this.onRevoke,
    required this.onDelete,
  });

  final InboundMcpClient client;
  final AppPalette palette;
  final AppLocalizations l10n;
  final bool busy;
  final VoidCallback onEditScopes;
  final VoidCallback onRotateToken;
  final VoidCallback onRevoke;
  final VoidCallback onDelete;

  @override
  Widget build(BuildContext context) {
    final statusColor = switch (client.status) {
      InboundMcpClientStatus.active => AppColors.success,
      InboundMcpClientStatus.revoked => AppColors.danger,
      InboundMcpClientStatus.unknown => AppColors.warning,
    };

    return Container(
      key: ValueKey('inbound-mcp-client-${client.clientId}'),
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
              Icon(Icons.cable_outlined, size: 17, color: palette.brand),
              const SizedBox(width: 10),
              Expanded(
                child: Text(
                  client.name,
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
                label: localizedInboundMcpClientStatusLabel(
                  l10n,
                  client.status,
                ),
                color: statusColor,
              ),
            ],
          ),
          const SizedBox(height: 8),
          Wrap(
            spacing: 6,
            runSpacing: 6,
            children: [
              if (client.tokenHint.isNotEmpty)
                WorkspaceTagChip(
                  label: l10n.inboundMcpTokenHintLabel(client.tokenHint),
                  color: palette.textMuted,
                  monospace: true,
                ),
              if (client.activeSubscriptionCount > 0)
                WorkspaceTagChip(
                  label: l10n.inboundMcpActiveSubscriptionsCount(
                    client.activeSubscriptionCount,
                  ),
                  color: palette.textMuted,
                ),
            ],
          ),
          const SizedBox(height: 8),
          Wrap(
            spacing: 6,
            runSpacing: 6,
            children: [
              if (client.scopes.isEmpty)
                WorkspaceTagChip(
                  label: l10n.inboundMcpNoScopesChip,
                  color: palette.textMuted,
                )
              else
                for (final scope in client.scopes)
                  Tooltip(
                    message: scope.wireName,
                    child: WorkspaceTagChip(
                      label: localizedInboundMcpScopeLabel(l10n, scope),
                      color: scope == InboundMcpScope.unknown
                          ? AppColors.warning
                          : palette.brand,
                    ),
                  ),
            ],
          ),
          if (client.allowedSessionIds.isNotEmpty) ...[
            const SizedBox(height: 8),
            Text(
              l10n.inboundMcpAllowedSessionsLabel(
                client.allowedSessionIds.join(', '),
              ),
              style: workspaceMonoStyle.copyWith(color: palette.textMuted),
            ),
          ],
          const SizedBox(height: 8),
          Text(
            client.lastUsedAt == null
                ? l10n.inboundMcpLastUsedNever
                : l10n.inboundMcpLastUsedLabel(
                    formatWorkspaceUtc(l10n, client.lastUsedAt!),
                  ),
            style: TextStyle(
              fontSize: 12,
              color: palette.textMuted,
              fontFeatures: workspaceTabularFigures,
            ),
          ),
          if (client.isRevoked && client.revokedAt != null) ...[
            const SizedBox(height: 4),
            Text(
              l10n.inboundMcpRevokedAtLabel(
                formatWorkspaceUtc(l10n, client.revokedAt!),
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
              if (client.isActive) ...[
                TextButton.icon(
                  key: Key('inboundMcpEditScopes-${client.clientId}'),
                  onPressed: busy ? null : onEditScopes,
                  icon: const Icon(Icons.tune_outlined, size: 16),
                  label: Text(l10n.inboundMcpEditScopesAction),
                ),
                TextButton.icon(
                  key: Key('inboundMcpRotateToken-${client.clientId}'),
                  onPressed: busy ? null : onRotateToken,
                  icon: const Icon(Icons.key_outlined, size: 16),
                  label: Text(l10n.inboundMcpRotateTokenAction),
                ),
                TextButton.icon(
                  key: Key('inboundMcpRevokeClient-${client.clientId}'),
                  onPressed: busy ? null : onRevoke,
                  icon: const Icon(Icons.block_outlined, size: 16),
                  label: Text(l10n.inboundMcpRevokeAction),
                ),
              ],
              TextButton.icon(
                key: Key('inboundMcpDeleteClient-${client.clientId}'),
                onPressed: busy ? null : onDelete,
                icon: const Icon(Icons.delete_outline, size: 16),
                label: Text(l10n.inboundMcpDeleteAction),
              ),
            ],
          ),
        ],
      ),
    );
  }
}

class _InboundMcpSubscriptionCard extends StatelessWidget {
  const _InboundMcpSubscriptionCard({
    required this.subscription,
    required this.clientLabel,
    required this.palette,
    required this.l10n,
    required this.busy,
    required this.onRevoke,
  });

  final InboundMcpEventSubscription subscription;
  final String clientLabel;
  final AppPalette palette;
  final AppLocalizations l10n;
  final bool busy;
  final VoidCallback onRevoke;

  @override
  Widget build(BuildContext context) {
    final statusColor = switch (subscription.status) {
      InboundMcpSubscriptionStatus.active => AppColors.success,
      InboundMcpSubscriptionStatus.revoked => AppColors.danger,
      InboundMcpSubscriptionStatus.unknown => AppColors.warning,
    };

    return Container(
      key: ValueKey('inbound-mcp-sub-${subscription.subscriptionId}'),
      padding: const EdgeInsets.all(14),
      decoration: BoxDecoration(
        color: palette.surface,
        borderRadius: BorderRadius.circular(10),
        border: Border.all(color: palette.border),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Expanded(
                child: Text(
                  subscription.eventName,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: workspaceMonoStyle.copyWith(
                    fontSize: 13,
                    fontWeight: FontWeight.w600,
                    color: palette.text,
                  ),
                ),
              ),
              const SizedBox(width: 8),
              WorkspaceTagChip(
                label: localizedInboundMcpSubscriptionStatusLabel(
                  l10n,
                  subscription.status,
                ),
                color: statusColor,
              ),
            ],
          ),
          const SizedBox(height: 6),
          Text(
            l10n.inboundMcpSubscriptionClientLabel(clientLabel),
            style: TextStyle(fontSize: 12.5, color: palette.textMuted),
          ),
          if (subscription.callbackUrl.isNotEmpty) ...[
            const SizedBox(height: 4),
            Tooltip(
              message: subscription.callbackUrl,
              child: SelectionArea(
                child: Text(
                  subscription.callbackUrl,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: workspaceMonoStyle.copyWith(color: palette.textMuted),
                ),
              ),
            ),
          ],
          if (subscription.expiresAt != null) ...[
            const SizedBox(height: 4),
            Text(
              l10n.inboundMcpSubscriptionExpiresLabel(
                formatWorkspaceUtc(l10n, subscription.expiresAt!),
              ),
              style: TextStyle(
                fontSize: 12,
                color: palette.textMuted,
                fontFeatures: workspaceTabularFigures,
              ),
            ),
          ],
          if (subscription.isActive) ...[
            const SizedBox(height: 6),
            TextButton.icon(
              key: Key('inboundMcpRevokeSub-${subscription.subscriptionId}'),
              onPressed: busy ? null : onRevoke,
              icon: const Icon(Icons.block_outlined, size: 16),
              label: Text(l10n.inboundMcpRevokeAction),
            ),
          ],
        ],
      ),
    );
  }
}

class _InboundMcpScopesForm extends StatelessWidget {
  const _InboundMcpScopesForm({
    required this.scopes,
    required this.allowedSessionsController,
    required this.keyPrefix,
    required this.allowedSessionsFieldKey,
    required this.enabled,
    required this.palette,
    required this.l10n,
    required this.onToggleScope,
    this.error,
  });

  final Set<InboundMcpScope> scopes;
  final TextEditingController allowedSessionsController;
  final String keyPrefix;
  final Key allowedSessionsFieldKey;
  final bool enabled;
  final AppPalette palette;
  final AppLocalizations l10n;
  final void Function(InboundMcpScope scope, bool checked) onToggleScope;
  final String? error;

  @override
  Widget build(BuildContext context) {
    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        for (final scope in InboundMcpScope.selectable)
          CheckboxListTile(
            key: Key('$keyPrefix-${scope.wireName}'),
            value: scopes.contains(scope),
            onChanged: enabled
                ? (checked) => onToggleScope(scope, checked ?? false)
                : null,
            controlAffinity: ListTileControlAffinity.leading,
            contentPadding: EdgeInsets.zero,
            dense: true,
            title: Text(
              localizedInboundMcpScopeLabel(l10n, scope),
              style: TextStyle(fontSize: 13, color: palette.text),
            ),
            subtitle: Text(
              localizedInboundMcpScopeHint(l10n, scope),
              style: TextStyle(fontSize: 12, color: palette.textMuted),
            ),
          ),
        const SizedBox(height: 12),
        TextField(
          key: allowedSessionsFieldKey,
          controller: allowedSessionsController,
          enabled: enabled,
          minLines: 1,
          maxLines: 3,
          style: workspaceMonoStyle.copyWith(color: palette.text),
          decoration: InputDecoration(
            labelText: l10n.inboundMcpAllowedSessionsFieldLabel,
            helperText: l10n.inboundMcpAllowedSessionsFieldHelper,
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

/// Dialog creating a new inbound MCP client with explicit zero-default scopes.
class CreateInboundMcpClientDialog extends StatefulWidget {
  const CreateInboundMcpClientDialog({
    super.key,
    required this.apiClient,
    this.onReloadRequested,
  });

  final TuringApi apiClient;
  final VoidCallback? onReloadRequested;

  @override
  State<CreateInboundMcpClientDialog> createState() =>
      _CreateInboundMcpClientDialogState();
}

class _CreateInboundMcpClientDialogState
    extends State<CreateInboundMcpClientDialog> {
  final TextEditingController _name = TextEditingController();
  final TextEditingController _allowedSessions = TextEditingController();
  final Set<InboundMcpScope> _scopes = {};
  bool _saving = false;
  String? _error;

  @override
  void dispose() {
    _name.dispose();
    _allowedSessions.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    if (_saving) return;
    final l10n = AppLocalizations.of(context);
    final name = _name.text.trim();
    if (name.isEmpty) {
      setState(() => _error = l10n.inboundMcpNameRequiredError);
      return;
    }
    if (name.runes.length > _maxClientNameRunes) {
      setState(() => _error = l10n.inboundMcpNameTooLongError);
      return;
    }
    final parsed = _parseAllowedSessionIds(_allowedSessions.text, l10n);
    if (parsed.error != null) {
      setState(() => _error = parsed.error);
      return;
    }
    setState(() {
      _saving = true;
      _error = null;
    });
    try {
      final created = await widget.apiClient.createInboundMcpClient(
        name: name,
        scopes: [
          for (final scope in InboundMcpScope.selectable)
            if (_scopes.contains(scope)) scope,
        ],
        allowedSessionIds: parsed.sessionIds!,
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
        title: Text(l10n.inboundMcpCreateDialogTitle),
        content: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 480),
          child: SingleChildScrollView(
            child: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                TextField(
                  key: const Key('inboundMcpCreateName'),
                  controller: _name,
                  autofocus: true,
                  enabled: !_saving,
                  decoration: InputDecoration(
                    labelText: l10n.inboundMcpNameLabel,
                    helperText: l10n.inboundMcpNameHelper,
                  ),
                ),
                const SizedBox(height: 14),
                Text(
                  l10n.inboundMcpScopesHeading,
                  style: TextStyle(
                    fontSize: 13,
                    fontWeight: FontWeight.w600,
                    color: palette.text,
                  ),
                ),
                const SizedBox(height: 6),
                _InboundMcpScopesForm(
                  scopes: _scopes,
                  allowedSessionsController: _allowedSessions,
                  keyPrefix: 'inboundMcpScope',
                  allowedSessionsFieldKey: const Key(
                    'inboundMcpCreateAllowedSessions',
                  ),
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
            child: Text(l10n.inboundMcpCancelAction),
          ),
          FilledButton(
            key: const Key('inboundMcpCreateSubmit'),
            onPressed: _saving ? null : _submit,
            child: Text(
              _saving
                  ? l10n.inboundMcpCreatingSubmit
                  : l10n.inboundMcpCreateSubmit,
            ),
          ),
        ],
      ),
    );
  }
}

/// Dialog editing an existing active inbound MCP client's scopes and allowed
/// session IDs.
class UpdateInboundMcpClientScopesDialog extends StatefulWidget {
  const UpdateInboundMcpClientScopesDialog({
    super.key,
    required this.apiClient,
    required this.client,
    this.onReloadRequested,
  });

  final TuringApi apiClient;
  final InboundMcpClient client;
  final VoidCallback? onReloadRequested;

  @override
  State<UpdateInboundMcpClientScopesDialog> createState() =>
      _UpdateInboundMcpClientScopesDialogState();
}

class _UpdateInboundMcpClientScopesDialogState
    extends State<UpdateInboundMcpClientScopesDialog> {
  late final Set<InboundMcpScope> _scopes = {
    for (final scope in widget.client.scopes)
      if (scope != InboundMcpScope.unknown) scope,
  };
  late final TextEditingController _allowedSessions = TextEditingController(
    text: widget.client.allowedSessionIds.join(', '),
  );
  bool _saving = false;
  String? _error;

  bool get _hasUnknownScopes =>
      widget.client.scopes.contains(InboundMcpScope.unknown);

  @override
  void dispose() {
    _allowedSessions.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    if (_saving) return;
    final l10n = AppLocalizations.of(context);
    final parsed = _parseAllowedSessionIds(_allowedSessions.text, l10n);
    if (parsed.error != null) {
      setState(() => _error = parsed.error);
      return;
    }
    setState(() {
      _saving = true;
      _error = null;
    });
    try {
      final updated = await widget.apiClient.updateInboundMcpClientScopes(
        clientId: widget.client.clientId,
        scopes: [
          for (final scope in InboundMcpScope.selectable)
            if (_scopes.contains(scope)) scope,
        ],
        allowedSessionIds: parsed.sessionIds!,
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
        title: Text(l10n.inboundMcpUpdateScopesTitle(widget.client.name)),
        content: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 480),
          child: SingleChildScrollView(
            child: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                if (_hasUnknownScopes) ...[
                  Container(
                    key: const Key('inboundMcpEditUnknownScopesNotice'),
                    padding: const EdgeInsets.all(10),
                    decoration: BoxDecoration(
                      color: Color.alphaBlend(
                        palette.warning.withValues(
                          alpha: palette.isDark ? 0.08 : 0.06,
                        ),
                        palette.raised,
                      ),
                      borderRadius: BorderRadius.circular(8),
                      border: Border.all(
                        color: palette.warning.withValues(alpha: 0.36),
                      ),
                    ),
                    child: Row(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Icon(
                          Icons.warning_amber_outlined,
                          size: 16,
                          color: palette.warning,
                        ),
                        const SizedBox(width: 8),
                        Expanded(
                          child: Text(
                            l10n.inboundMcpEditUnknownScopesWarning,
                            style: TextStyle(
                              fontSize: 12,
                              height: 1.45,
                              color: palette.text,
                            ),
                          ),
                        ),
                      ],
                    ),
                  ),
                  const SizedBox(height: 12),
                ],
                _InboundMcpScopesForm(
                  scopes: _scopes,
                  allowedSessionsController: _allowedSessions,
                  keyPrefix: 'inboundMcpEditScope',
                  allowedSessionsFieldKey: const Key(
                    'inboundMcpEditAllowedSessions',
                  ),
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
            child: Text(l10n.inboundMcpCancelAction),
          ),
          FilledButton(
            key: const Key('inboundMcpEditScopesSubmit'),
            onPressed: _saving ? null : _submit,
            child: Text(
              _saving
                  ? l10n.inboundMcpSavingSubmit
                  : l10n.inboundMcpSaveScopesSubmit,
            ),
          ),
        ],
      ),
    );
  }
}

/// Modal confirmation dialog that executes token rotation while guarding
/// dismissal via [PopScope] so the user cannot navigate away mid-RPC and lose
/// the replacement one-time token.
class _RotateInboundMcpTokenDialog extends StatefulWidget {
  const _RotateInboundMcpTokenDialog({
    required this.apiClient,
    required this.client,
    this.onReloadRequested,
  });

  final TuringApi apiClient;
  final InboundMcpClient client;
  final VoidCallback? onReloadRequested;

  @override
  State<_RotateInboundMcpTokenDialog> createState() =>
      _RotateInboundMcpTokenDialogState();
}

class _RotateInboundMcpTokenDialogState
    extends State<_RotateInboundMcpTokenDialog> {
  bool _rotating = false;
  String? _error;

  Future<void> _rotate() async {
    if (_rotating) return;
    setState(() {
      _rotating = true;
      _error = null;
    });
    try {
      final rotated = await widget.apiClient.rotateInboundMcpClientToken(
        clientId: widget.client.clientId,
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
        title: Text(l10n.inboundMcpRotateConfirmTitle(widget.client.name)),
        content: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 440),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(l10n.inboundMcpRotateConfirmBody),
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
            child: Text(l10n.inboundMcpCancelAction),
          ),
          FilledButton(
            key: const Key('inboundMcpConfirmRotate'),
            onPressed: _rotating ? null : _rotate,
            child: Text(
              _rotating
                  ? l10n.inboundMcpRotatingSubmit
                  : l10n.inboundMcpRotateTokenAction,
            ),
          ),
        ],
      ),
    );
  }
}

/// Displays a freshly minted bearer token exactly once for copying.
/// Never stores the token beyond this dialog's lifetime.
class OneTimeBearerTokenDialog extends StatelessWidget {
  const OneTimeBearerTokenDialog({
    super.key,
    required this.clientName,
    required this.bearerToken,
    required this.isRotation,
  });

  final String clientName;
  final String bearerToken;
  final bool isRotation;

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    final l10n = AppLocalizations.of(context);
    return AlertDialog(
      title: Text(
        isRotation
            ? l10n.inboundMcpOneTimeTokenRotatedTitle(clientName)
            : l10n.inboundMcpOneTimeTokenCreatedTitle(clientName),
      ),
      content: ConstrainedBox(
        constraints: const BoxConstraints(maxWidth: 480),
        child: SingleChildScrollView(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Container(
                padding: const EdgeInsets.all(12),
                decoration: BoxDecoration(
                  color: Color.alphaBlend(
                    palette.warning.withValues(
                      alpha: palette.isDark ? 0.08 : 0.06,
                    ),
                    palette.raised,
                  ),
                  borderRadius: BorderRadius.circular(10),
                  border: Border.all(
                    color: palette.warning.withValues(alpha: 0.36),
                  ),
                ),
                child: Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Icon(
                      Icons.warning_amber_outlined,
                      size: 18,
                      color: palette.warning,
                    ),
                    const SizedBox(width: 10),
                    Expanded(
                      child: Text(
                        l10n.inboundMcpOneTimeTokenWarning,
                        style: TextStyle(
                          fontSize: 12.5,
                          height: 1.45,
                          color: palette.text,
                        ),
                      ),
                    ),
                  ],
                ),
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
                  key: const Key('inboundMcpOneTimeTokenValue'),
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
          key: const Key('inboundMcpCopyTokenButton'),
          onPressed: () async {
            await Clipboard.setData(ClipboardData(text: bearerToken));
            if (!context.mounted) return;
            ScaffoldMessenger.of(context).showSnackBar(
              SnackBar(content: Text(l10n.inboundMcpTokenCopiedMessage)),
            );
          },
          icon: const Icon(Icons.copy_outlined, size: 16),
          label: Text(l10n.inboundMcpCopyTokenAction),
        ),
        FilledButton(
          key: const Key('inboundMcpOneTimeTokenDone'),
          onPressed: () => Navigator.of(context).pop(),
          child: Text(l10n.inboundMcpDoneAction),
        ),
      ],
    );
  }
}
