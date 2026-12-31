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
const int _maxHostProfileRunes = 64;
const int _maxRedirectUris = 8;
const int _maxRedirectUriBytes = 512;
const int _minMaxResponseBytes = 1024;
const int _maxMaxResponseBytes = 16384;
const int _defaultMaxResponseBytes = 16384;

const List<(String id, String Function(AppLocalizations) label)>
_hostProfilePresets = [
  ('openai_dots', _openAiDotsLabel),
  ('claude_duet', _claudeDuetLabel),
  ('grok_bot', _grokBotLabel),
  ('gemini_spark', _geminiSparkLabel),
];

String _openAiDotsLabel(AppLocalizations l10n) =>
    l10n.inboundMcpHostPresetOpenAiDots;
String _claudeDuetLabel(AppLocalizations l10n) =>
    l10n.inboundMcpHostPresetClaudeDuet;
String _grokBotLabel(AppLocalizations l10n) => l10n.inboundMcpHostPresetGrokBot;
String _geminiSparkLabel(AppLocalizations l10n) =>
    l10n.inboundMcpHostPresetGeminiSpark;

({List<String>? sessionIds, String? error}) _parseAllowedSessionIds(
  String raw,
  AppLocalizations l10n,
) => parseInboundAllowedSessionIds(
  raw,
  tooLongError: l10n.inboundMcpAllowedSessionIdTooLongError,
  tooManyError: l10n.inboundMcpAllowedSessionsTooManyError,
);

({List<String>? redirectUris, String? error}) _parseRedirectUris(
  String raw,
  AppLocalizations l10n,
) {
  final seen = <String>{};
  final parsed = <String>[];
  for (final token in raw.split(RegExp(r'[\s,]+'))) {
    final trimmed = token.trim();
    if (trimmed.isEmpty) continue;
    if (utf8.encode(trimmed).length > _maxRedirectUriBytes ||
        trimmed.contains('*') ||
        hasForbiddenControlOrSpace(trimmed)) {
      return (redirectUris: null, error: l10n.inboundMcpRedirectUriInvalidError);
    }
    final uri = Uri.tryParse(trimmed);
    if (uri == null ||
        !uri.isAbsolute ||
        uri.scheme.toLowerCase() != 'https' ||
        uri.host.isEmpty ||
        uri.userInfo.isNotEmpty ||
        uri.hasQuery ||
        trimmed.contains('?') ||
        uri.hasFragment ||
        trimmed.contains('#')) {
      return (redirectUris: null, error: l10n.inboundMcpRedirectUriInvalidError);
    }
    if (seen.add(trimmed)) {
      parsed.add(trimmed);
    }
  }
  if (parsed.length > _maxRedirectUris) {
    return (redirectUris: null, error: l10n.inboundMcpRedirectUrisTooManyError);
  }
  return (redirectUris: parsed, error: null);
}

({int? bytes, String? error}) _parseMaxResponseBytes(
  String raw,
  AppLocalizations l10n,
) {
  final parsed = parseBoundedIntField(
    raw,
    min: _minMaxResponseBytes,
    max: _maxMaxResponseBytes,
    invalidError: l10n.inboundMcpMaxResponseBytesInvalidError,
  );
  return (bytes: parsed.value, error: parsed.error);
}

/// Inbound Turing MCP clients (MCPX-001), OAuth 2.1 + PKCE authorization
/// requests (MCPX-002), and persisted OpenAI MCP Events webhook subscriptions,
/// mounted on [McpsPage].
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
  List<InboundMcpOAuthRequest>? _oauthRequests;
  Object? _error;
  Object? _subscriptionsError;
  Object? _oauthRequestsError;
  bool _oauthUnsupported = false;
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
      _oauthRequestsError = null;
      _oauthUnsupported = false;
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
      List<InboundMcpOAuthRequest>? oauthRequests;
      Object? oauthError;
      var oauthUnsupported = false;
      try {
        oauthRequests = await widget.apiClient.listInboundMcpOAuthRequests();
      } on TuringApiException catch (error) {
        if (error.code == 'inbound_mcp_unsupported' ||
            error.code == 'unimplemented') {
          oauthUnsupported = true;
        } else {
          oauthError = error;
        }
      } catch (error) {
        oauthError = error;
      }
      if (!mounted) return;
      setState(() {
        _clients = clients;
        _subscriptions = subs;
        _subscriptionsError = subsError;
        _oauthRequests = oauthRequests;
        _oauthRequestsError = oauthError;
        _oauthUnsupported = oauthUnsupported;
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
    // Show the one-time bearer token (and OAuth client ID when configured)
    // immediately before awaiting a list reload so navigating away during a
    // slow reload can never discard it.
    if (created.bearerToken.isNotEmpty || created.client.isOAuth) {
      await showDialog<void>(
        context: context,
        barrierDismissible: false,
        builder: (_) => OneTimeBearerTokenDialog(
          clientName: created.client.name,
          bearerToken: created.bearerToken,
          isRotation: false,
          clientId: created.client.clientId,
          isOAuth: created.client.isOAuth,
        ),
      );
    }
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

  Future<void> _openEditEgressPolicyDialog(InboundMcpClient client) async {
    if (_locked || !client.isActive) return;
    final updated = await showDialog<InboundMcpClient>(
      context: context,
      barrierDismissible: false,
      builder: (_) => UpdateInboundMcpClientEgressPolicyDialog(
        apiClient: widget.apiClient,
        client: client,
        onReloadRequested: _requestReload,
      ),
    );
    if (updated != null && mounted) {
      await _load();
    }
  }

  Future<void> _openApproveOAuthDialog(InboundMcpOAuthRequest request) async {
    if (_locked || !request.isPending) return;
    final existingClient = _clients
        ?.where((c) => c.clientId == request.clientId)
        .firstOrNull;
    final approved = await showDialog<InboundMcpOAuthApprovalResult>(
      context: context,
      barrierDismissible: false,
      builder: (_) => ApproveInboundMcpOAuthDialog(
        apiClient: widget.apiClient,
        request: request,
        existingClient: existingClient,
        onReloadRequested: _requestReload,
      ),
    );
    if (approved == null || !mounted) return;
    // Show the one-time authorization code and callback URL immediately before
    // reloading so a slow reload or navigation never discards them.
    await showDialog<void>(
      context: context,
      barrierDismissible: false,
      builder: (_) => OneTimeOAuthApprovalDialog(result: approved),
    );
    if (mounted) await _load();
  }

  Future<void> _confirmAndDenyOAuthRequest(
    InboundMcpOAuthRequest request,
  ) async {
    if (_locked || !request.isPending) return;
    final l10n = AppLocalizations.of(context);
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (dialogContext) => AlertDialog(
        title: Text(
          l10n.inboundMcpOAuthDenyConfirmTitle(request.displayClientName),
        ),
        content: Text(l10n.inboundMcpOAuthDenyConfirmBody),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(dialogContext).pop(false),
            child: Text(l10n.inboundMcpCancelAction),
          ),
          TextButton(
            key: const Key('inboundMcpConfirmDenyOAuth'),
            onPressed: () => Navigator.of(dialogContext).pop(true),
            child: Text(l10n.inboundMcpOAuthDenyAction),
          ),
        ],
      ),
    );
    if (confirmed != true || !mounted) return;
    setState(() => _changing = true);
    try {
      await widget.apiClient.denyInboundMcpOAuthRequest(
        requestId: request.requestId,
      );
    } catch (error) {
      if (!mounted) return;
      final detail = error is TuringApiException ? error.message : '$error';
      ScaffoldMessenger.of(context)
        ..hideCurrentSnackBar()
        ..showSnackBar(
          SnackBar(content: Text(l10n.inboundMcpOAuthDenyError(detail))),
        );
    } finally {
      if (mounted) setState(() => _changing = false);
    }
    if (mounted) await _load();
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
    final oauthRequests = _oauthRequests ?? const <InboundMcpOAuthRequest>[];
    final pendingOAuthCount = oauthRequests.where((r) => r.isPending).length;

    return [
      if (!_oauthUnsupported) ...[
        Row(
          children: [
            Expanded(
              child: Text(
                l10n.inboundMcpOAuthRequestsHeading,
                style: TextStyle(
                  fontSize: 14.5,
                  fontWeight: FontWeight.w600,
                  color: palette.text,
                ),
              ),
            ),
            if (pendingOAuthCount > 0)
              WorkspaceTagChip(
                label: l10n.inboundMcpOAuthPendingCount(pendingOAuthCount),
                color: AppColors.warning,
              ),
          ],
        ),
        const SizedBox(height: 8),
        if (_oauthRequestsError != null)
          WorkspaceNotice(
            icon: Icons.error_outline,
            title: l10n.inboundMcpOAuthLoadErrorTitle,
            body: _oauthRequestsError is TuringApiException
                ? (_oauthRequestsError as TuringApiException).message
                : '$_oauthRequestsError',
            onRetry: _load,
            tone: AppColors.warning,
            compact: true,
          )
        else if (oauthRequests.isEmpty)
          Text(
            l10n.inboundMcpOAuthEmptyBody,
            style: TextStyle(fontSize: 12.5, color: palette.textMuted),
          )
        else
          for (final request in oauthRequests)
            Padding(
              padding: const EdgeInsets.only(bottom: 10),
              child: _InboundMcpOAuthRequestCard(
                request: request,
                palette: palette,
                l10n: l10n,
                busy: _locked,
                onApprove: () => _openApproveOAuthDialog(request),
                onDeny: () => _confirmAndDenyOAuthRequest(request),
              ),
            ),
        const SizedBox(height: 16),
      ],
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
              onEditEgressPolicy: () => _openEditEgressPolicyDialog(client),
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

class _InboundMcpOAuthRequestCard extends StatelessWidget {
  const _InboundMcpOAuthRequestCard({
    required this.request,
    required this.palette,
    required this.l10n,
    required this.busy,
    required this.onApprove,
    required this.onDeny,
  });

  final InboundMcpOAuthRequest request;
  final AppPalette palette;
  final AppLocalizations l10n;
  final bool busy;
  final VoidCallback onApprove;
  final VoidCallback onDeny;

  @override
  Widget build(BuildContext context) {
    final statusColor = switch (request.status) {
      InboundMcpOAuthRequestStatus.pending => AppColors.warning,
      InboundMcpOAuthRequestStatus.approved => AppColors.success,
      InboundMcpOAuthRequestStatus.denied => AppColors.danger,
      InboundMcpOAuthRequestStatus.expired => palette.textMuted,
      InboundMcpOAuthRequestStatus.unknown => AppColors.warning,
    };

    return Container(
      key: ValueKey('inbound-mcp-oauth-${request.requestId}'),
      padding: const EdgeInsets.all(14),
      decoration: BoxDecoration(
        color: palette.surface,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(
          color: request.isPending
              ? palette.warning.withValues(alpha: 0.45)
              : palette.border,
          width: request.isPending ? 1.25 : 1,
        ),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Icon(
                Icons.verified_user_outlined,
                size: 17,
                color: request.isPending ? palette.warning : palette.violet,
              ),
              const SizedBox(width: 8),
              Expanded(
                child: Text(
                  request.displayClientName,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: TextStyle(
                    fontSize: 14,
                    fontWeight: FontWeight.w600,
                    color: palette.text,
                  ),
                ),
              ),
              const SizedBox(width: 8),
              WorkspaceTagChip(
                label: localizedInboundMcpOAuthRequestStatusLabel(
                  l10n,
                  request.status,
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
              WorkspaceTagChip(
                label: l10n.inboundMcpOAuthPkceChip,
                color: AppColors.cyan,
                monospace: true,
              ),
              for (final scope
                  in request.isApproved && request.approvedScopes.isNotEmpty
                      ? request.approvedScopes
                      : request.requestedScopes)
                Tooltip(
                  message: scope.wireName,
                  child: WorkspaceTagChip(
                    label: localizedInboundMcpScopeLabel(l10n, scope),
                    color: scope == InboundMcpScope.unknown
                        ? AppColors.warning
                        : palette.brand,
                  ),
                ),
              if (request.requestedScopes.isEmpty &&
                  request.approvedScopes.isEmpty)
                WorkspaceTagChip(
                  label: l10n.inboundMcpNoScopesChip,
                  color: palette.textMuted,
                ),
            ],
          ),
          if (request.clientId.isNotEmpty) ...[
            const SizedBox(height: 6),
            SelectionArea(
              child: Text(
                l10n.inboundMcpClientIdLabel(request.clientId),
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: workspaceMonoStyle.copyWith(color: palette.textMuted),
              ),
            ),
          ],
          if (request.redirectUri.isNotEmpty) ...[
            const SizedBox(height: 8),
            Tooltip(
              message: request.redirectUri,
              child: SelectionArea(
                child: Text(
                  l10n.inboundMcpOAuthRedirectUriLabel(request.redirectUri),
                  maxLines: 2,
                  overflow: TextOverflow.ellipsis,
                  style: workspaceMonoStyle.copyWith(color: palette.textMuted),
                ),
              ),
            ),
          ],
          if (request.resource.isNotEmpty) ...[
            const SizedBox(height: 4),
            Tooltip(
              message: request.resource,
              child: SelectionArea(
                child: Text(
                  l10n.inboundMcpOAuthResourceLabel(request.resource),
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: workspaceMonoStyle.copyWith(color: palette.textMuted),
                ),
              ),
            ),
          ],
          if (request.expiresAt != null) ...[
            const SizedBox(height: 6),
            Text(
              l10n.inboundMcpOAuthExpiresLabel(
                formatWorkspaceUtc(l10n, request.expiresAt!),
              ),
              style: TextStyle(
                fontSize: 12,
                color: palette.textMuted,
                fontFeatures: workspaceTabularFigures,
              ),
            ),
          ],
          if (request.decidedAt != null) ...[
            const SizedBox(height: 2),
            Text(
              l10n.inboundMcpOAuthDecidedLabel(
                formatWorkspaceUtc(l10n, request.decidedAt!),
              ),
              style: TextStyle(
                fontSize: 12,
                color: palette.textMuted,
                fontFeatures: workspaceTabularFigures,
              ),
            ),
          ],
          if (request.isPending) ...[
            const SizedBox(height: 10),
            Wrap(
              spacing: 8,
              runSpacing: 6,
              children: [
                OutlinedButton.icon(
                  key: Key('inboundMcpOAuthApprove-${request.requestId}'),
                  onPressed: busy ? null : onApprove,
                  icon: const Icon(Icons.check_circle_outline, size: 16),
                  label: Text(l10n.inboundMcpOAuthApproveAction),
                ),
                TextButton.icon(
                  key: Key('inboundMcpOAuthDeny-${request.requestId}'),
                  onPressed: busy ? null : onDeny,
                  icon: const Icon(Icons.close, size: 16),
                  label: Text(l10n.inboundMcpOAuthDenyAction),
                ),
              ],
            ),
          ],
        ],
      ),
    );
  }
}

class _InboundMcpClientCard extends StatelessWidget {
  const _InboundMcpClientCard({
    required this.client,
    required this.palette,
    required this.l10n,
    required this.busy,
    required this.onEditScopes,
    required this.onEditEgressPolicy,
    required this.onRotateToken,
    required this.onRevoke,
    required this.onDelete,
  });

  final InboundMcpClient client;
  final AppPalette palette;
  final AppLocalizations l10n;
  final bool busy;
  final VoidCallback onEditScopes;
  final VoidCallback onEditEgressPolicy;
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
              WorkspaceTagChip(
                label: localizedInboundMcpAuthModeLabel(l10n, client.authMode),
                color: client.authMode == InboundMcpAuthMode.unknown
                    ? AppColors.warning
                    : AppColors.violet,
              ),
              if (client.hostProfile.isNotEmpty)
                WorkspaceTagChip(
                  label: l10n.inboundMcpHostProfileChip(
                    localizedInboundMcpHostProfileLabel(
                      l10n,
                      client.hostProfile,
                    ),
                  ),
                  color: AppColors.cyan,
                ),
              WorkspaceTagChip(
                label: client.egressGranted
                    ? l10n.inboundMcpEgressGrantedChip
                    : l10n.inboundMcpEgressBlockedChip,
                color: client.egressGranted
                    ? AppColors.success
                    : AppColors.warning,
              ),
              if (client.maxResponseBytes > 0)
                WorkspaceTagChip(
                  label: l10n.inboundMcpMaxResponseBytesChip(
                    formatWorkspaceInt(client.maxResponseBytes),
                  ),
                  color: palette.textMuted,
                  monospace: true,
                ),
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
          if (client.clientId.isNotEmpty) ...[
            const SizedBox(height: 8),
            Wrap(
              spacing: 6,
              runSpacing: 4,
              crossAxisAlignment: WrapCrossAlignment.center,
              children: [
                SelectionArea(
                  child: Text(
                    l10n.inboundMcpClientIdLabel(client.clientId),
                    style: workspaceMonoStyle.copyWith(color: palette.textMuted),
                  ),
                ),
                TextButton.icon(
                  key: Key('inboundMcpCopyClientId-${client.clientId}'),
                  onPressed: () async {
                    await Clipboard.setData(
                      ClipboardData(text: client.clientId),
                    );
                    if (!context.mounted) return;
                    ScaffoldMessenger.of(context)
                      ..hideCurrentSnackBar()
                      ..showSnackBar(
                        SnackBar(
                          content: Text(l10n.inboundMcpClientIdCopiedMessage),
                        ),
                      );
                  },
                  icon: const Icon(Icons.copy_outlined, size: 14),
                  label: Text(l10n.inboundMcpCopyClientIdAction),
                ),
              ],
            ),
          ],
          if (client.allowedSessionIds.isNotEmpty) ...[
            const SizedBox(height: 8),
            Text(
              l10n.inboundMcpAllowedSessionsLabel(
                client.allowedSessionIds.join(', '),
              ),
              style: workspaceMonoStyle.copyWith(color: palette.textMuted),
            ),
          ],
          if (client.allowedTools.isNotEmpty) ...[
            const SizedBox(height: 4),
            Text(
              l10n.inboundMcpAllowedToolsLabel(client.allowedTools.join(', ')),
              style: workspaceMonoStyle.copyWith(color: palette.textMuted),
            ),
          ],
          if (client.redirectUris.isNotEmpty) ...[
            const SizedBox(height: 4),
            SelectionArea(
              child: Text(
                l10n.inboundMcpRedirectUrisLabel(
                  client.redirectUris.join(', '),
                ),
                style: workspaceMonoStyle.copyWith(color: palette.textMuted),
              ),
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
                  key: Key('inboundMcpEditEgressPolicy-${client.clientId}'),
                  onPressed: busy ? null : onEditEgressPolicy,
                  icon: const Icon(Icons.shield_outlined, size: 16),
                  label: Text(l10n.inboundMcpEditEgressPolicyAction),
                ),
                if (!client.isOAuth)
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
  final TextEditingController _hostProfile = TextEditingController();
  final TextEditingController _allowedSessions = TextEditingController();
  final TextEditingController _allowedTools = TextEditingController();
  final TextEditingController _redirectUris = TextEditingController();
  final TextEditingController _maxResponseBytes = TextEditingController(
    text: '$_defaultMaxResponseBytes',
  );
  final Set<InboundMcpScope> _scopes = {};
  bool _egressGranted = true;
  bool _egressManuallySet = false;
  bool _saving = false;
  String? _error;

  @override
  void initState() {
    super.initState();
    _redirectUris.addListener(_syncDefaultEgressFromRedirects);
  }

  @override
  void dispose() {
    _redirectUris.removeListener(_syncDefaultEgressFromRedirects);
    _name.dispose();
    _hostProfile.dispose();
    _allowedSessions.dispose();
    _allowedTools.dispose();
    _redirectUris.dispose();
    _maxResponseBytes.dispose();
    super.dispose();
  }

  void _syncDefaultEgressFromRedirects() {
    if (_egressManuallySet) return;
    final hasRedirects = _redirectUris.text.trim().isNotEmpty;
    final desired = !hasRedirects;
    if (desired != _egressGranted) {
      setState(() => _egressGranted = desired);
    }
  }

  void _applyPreset(String profileId, String displayLabel) {
    setState(() {
      _hostProfile.text = profileId;
      if (_name.text.trim().isEmpty) {
        _name.text = displayLabel;
      }
      _error = null;
    });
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
    final hostProfile = _hostProfile.text.trim();
    if (hostProfile.runes.length > _maxHostProfileRunes) {
      setState(() => _error = l10n.inboundMcpHostProfileTooLongError);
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
    final parsedRedirects = _parseRedirectUris(_redirectUris.text, l10n);
    if (parsedRedirects.error != null) {
      setState(() => _error = parsedRedirects.error);
      return;
    }
    final parsedMaxBytes = _parseMaxResponseBytes(_maxResponseBytes.text, l10n);
    if (parsedMaxBytes.error != null) {
      setState(() => _error = parsedMaxBytes.error);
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
        allowedSessionIds: parsedSessions.sessionIds!,
        redirectUris: parsedRedirects.redirectUris!,
        egressGranted: _egressGranted,
        maxResponseBytes: parsedMaxBytes.bytes!,
        allowedTools: parsedTools.tools!,
        hostProfile: hostProfile,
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
          constraints: const BoxConstraints(maxWidth: 500),
          child: SingleChildScrollView(
            child: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Wrap(
                  spacing: 6,
                  runSpacing: 6,
                  children: [
                    for (final preset in _hostProfilePresets)
                      WorkspaceChoicePill(
                        key: Key('inboundMcpHostPreset-${preset.$1}'),
                        label: preset.$2(l10n),
                        selected: _hostProfile.text.trim() == preset.$1,
                        palette: palette,
                        onTap: _saving
                            ? null
                            : () => _applyPreset(preset.$1, preset.$2(l10n)),
                      ),
                  ],
                ),
                const SizedBox(height: 12),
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
                const SizedBox(height: 12),
                TextField(
                  key: const Key('inboundMcpCreateHostProfile'),
                  controller: _hostProfile,
                  enabled: !_saving,
                  onChanged: (_) => setState(() {}),
                  style: workspaceMonoStyle.copyWith(color: palette.text),
                  decoration: InputDecoration(
                    labelText: l10n.inboundMcpHostProfileFieldLabel,
                    helperText: l10n.inboundMcpHostProfileFieldHelper,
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
                const SizedBox(height: 12),
                TextField(
                  key: const Key('inboundMcpCreateAllowedTools'),
                  controller: _allowedTools,
                  enabled: !_saving,
                  minLines: 1,
                  maxLines: 3,
                  style: workspaceMonoStyle.copyWith(color: palette.text),
                  decoration: InputDecoration(
                    labelText: l10n.inboundMcpAllowedToolsFieldLabel,
                    helperText: l10n.inboundMcpAllowedToolsFieldHelper,
                    helperMaxLines: 3,
                  ),
                ),
                const SizedBox(height: 12),
                TextField(
                  key: const Key('inboundMcpCreateRedirectUris'),
                  controller: _redirectUris,
                  enabled: !_saving,
                  minLines: 1,
                  maxLines: 3,
                  style: workspaceMonoStyle.copyWith(color: palette.text),
                  decoration: InputDecoration(
                    labelText: l10n.inboundMcpRedirectUrisFieldLabel,
                    helperText: l10n.inboundMcpRedirectUrisFieldHelper,
                    helperMaxLines: 3,
                  ),
                ),
                const SizedBox(height: 12),
                TextField(
                  key: const Key('inboundMcpCreateMaxResponseBytes'),
                  controller: _maxResponseBytes,
                  enabled: !_saving,
                  keyboardType: TextInputType.number,
                  style: workspaceMonoStyle.copyWith(
                    color: palette.text,
                    fontFeatures: workspaceTabularFigures,
                  ),
                  decoration: InputDecoration(
                    labelText: l10n.inboundMcpMaxResponseBytesFieldLabel,
                    helperText: l10n.inboundMcpMaxResponseBytesFieldHelper,
                  ),
                ),
                const SizedBox(height: 8),
                CheckboxListTile(
                  key: const Key('inboundMcpCreateEgressGranted'),
                  value: _egressGranted,
                  onChanged: _saving
                      ? null
                      : (checked) => setState(() {
                          _egressGranted = checked ?? false;
                          _egressManuallySet = true;
                        }),
                  controlAffinity: ListTileControlAffinity.leading,
                  contentPadding: EdgeInsets.zero,
                  dense: true,
                  title: Text(
                    l10n.inboundMcpEgressGrantedFieldLabel,
                    style: TextStyle(fontSize: 13, color: palette.text),
                  ),
                  subtitle: Text(
                    l10n.inboundMcpEgressGrantedFieldHelper,
                    style: TextStyle(fontSize: 12, color: palette.textMuted),
                  ),
                ),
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
                  WorkspaceWarningCallout(
                    key: const Key('inboundMcpEditUnknownScopesNotice'),
                    message: l10n.inboundMcpEditUnknownScopesWarning,
                    compact: true,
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

/// Displays a freshly minted bearer token (and OAuth client ID when created
/// with redirect URIs) exactly once for copying. Never stores the token beyond
/// this dialog's lifetime.
class OneTimeBearerTokenDialog extends StatelessWidget {
  const OneTimeBearerTokenDialog({
    super.key,
    required this.clientName,
    required this.bearerToken,
    required this.isRotation,
    this.clientId = '',
    this.isOAuth = false,
  });

  final String clientName;
  final String bearerToken;
  final bool isRotation;
  final String clientId;
  final bool isOAuth;

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    final l10n = AppLocalizations.of(context);
    final showOAuthClientId = isOAuth && !isRotation && clientId.isNotEmpty;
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
              WorkspaceWarningCallout(
                message: showOAuthClientId
                    ? l10n.inboundMcpOneTimeOAuthClientTokenWarning
                    : l10n.inboundMcpOneTimeTokenWarning,
              ),
              if (showOAuthClientId) ...[
                const SizedBox(height: 12),
                Text(
                  l10n.inboundMcpClientIdFieldHeading,
                  style: TextStyle(
                    fontSize: 12.5,
                    fontWeight: FontWeight.w600,
                    color: palette.text,
                  ),
                ),
                const SizedBox(height: 4),
                Container(
                  padding: const EdgeInsets.all(12),
                  decoration: BoxDecoration(
                    color: palette.raised,
                    borderRadius: BorderRadius.circular(8),
                    border: Border.all(color: palette.border),
                  ),
                  child: SelectableText(
                    clientId,
                    key: const Key('inboundMcpOneTimeClientIdValue'),
                    style: workspaceMonoStyle.copyWith(
                      fontSize: 12.5,
                      color: palette.text,
                    ),
                  ),
                ),
              ],
              if (bearerToken.isNotEmpty) ...[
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
            ],
          ),
        ),
      ),
      actions: [
        if (showOAuthClientId)
          OutlinedButton.icon(
            key: const Key('inboundMcpCopyClientIdDialogButton'),
            onPressed: () async {
              await Clipboard.setData(ClipboardData(text: clientId));
              if (!context.mounted) return;
              ScaffoldMessenger.of(context).showSnackBar(
                SnackBar(content: Text(l10n.inboundMcpClientIdCopiedMessage)),
              );
            },
            icon: const Icon(Icons.copy_outlined, size: 16),
            label: Text(l10n.inboundMcpCopyClientIdAction),
          ),
        if (bearerToken.isNotEmpty)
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

/// Dialog editing an active inbound MCP client's remote egress permission,
/// response byte ceiling, explicit allowed tools, and OAuth redirect URIs.
class UpdateInboundMcpClientEgressPolicyDialog extends StatefulWidget {
  const UpdateInboundMcpClientEgressPolicyDialog({
    super.key,
    required this.apiClient,
    required this.client,
    this.onReloadRequested,
  });

  final TuringApi apiClient;
  final InboundMcpClient client;
  final VoidCallback? onReloadRequested;

  @override
  State<UpdateInboundMcpClientEgressPolicyDialog> createState() =>
      _UpdateInboundMcpClientEgressPolicyDialogState();
}

class _UpdateInboundMcpClientEgressPolicyDialogState
    extends State<UpdateInboundMcpClientEgressPolicyDialog> {
  late bool _egressGranted = widget.client.egressGranted;
  late final TextEditingController _maxResponseBytes = TextEditingController(
    text:
        '${widget.client.maxResponseBytes > 0 ? widget.client.maxResponseBytes : _defaultMaxResponseBytes}',
  );
  late final TextEditingController _allowedTools = TextEditingController(
    text: widget.client.allowedTools.join('\n'),
  );
  late final TextEditingController _redirectUris = TextEditingController(
    text: widget.client.redirectUris.join('\n'),
  );
  bool _saving = false;
  String? _error;

  @override
  void dispose() {
    _maxResponseBytes.dispose();
    _allowedTools.dispose();
    _redirectUris.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    if (_saving) return;
    final l10n = AppLocalizations.of(context);
    final parsedMaxBytes = _parseMaxResponseBytes(_maxResponseBytes.text, l10n);
    if (parsedMaxBytes.error != null) {
      setState(() => _error = parsedMaxBytes.error);
      return;
    }
    final parsedTools = parseInboundAllowedTools(_allowedTools.text, l10n);
    if (parsedTools.error != null) {
      setState(() => _error = parsedTools.error);
      return;
    }
    final parsedRedirects = _parseRedirectUris(_redirectUris.text, l10n);
    if (parsedRedirects.error != null) {
      setState(() => _error = parsedRedirects.error);
      return;
    }
    setState(() {
      _saving = true;
      _error = null;
    });
    try {
      final updated = await widget.apiClient.updateInboundMcpClientEgressPolicy(
        clientId: widget.client.clientId,
        egressGranted: _egressGranted,
        maxResponseBytes: parsedMaxBytes.bytes!,
        allowedTools: parsedTools.tools!,
        redirectUris: parsedRedirects.redirectUris!,
        replaceAllowedTools: true,
        replaceRedirectUris: true,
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
        title: Text(
          l10n.inboundMcpUpdateEgressPolicyTitle(widget.client.name),
        ),
        content: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 480),
          child: SingleChildScrollView(
            child: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                CheckboxListTile(
                  key: const Key('inboundMcpPolicyEgressGranted'),
                  value: _egressGranted,
                  onChanged: _saving
                      ? null
                      : (checked) =>
                            setState(() => _egressGranted = checked ?? false),
                  controlAffinity: ListTileControlAffinity.leading,
                  contentPadding: EdgeInsets.zero,
                  dense: true,
                  title: Text(
                    l10n.inboundMcpEgressGrantedFieldLabel,
                    style: TextStyle(fontSize: 13, color: palette.text),
                  ),
                  subtitle: Text(
                    l10n.inboundMcpEgressGrantedFieldHelper,
                    style: TextStyle(fontSize: 12, color: palette.textMuted),
                  ),
                ),
                const SizedBox(height: 12),
                TextField(
                  key: const Key('inboundMcpPolicyMaxResponseBytes'),
                  controller: _maxResponseBytes,
                  enabled: !_saving,
                  keyboardType: TextInputType.number,
                  style: workspaceMonoStyle.copyWith(
                    color: palette.text,
                    fontFeatures: workspaceTabularFigures,
                  ),
                  decoration: InputDecoration(
                    labelText: l10n.inboundMcpMaxResponseBytesFieldLabel,
                    helperText: l10n.inboundMcpMaxResponseBytesFieldHelper,
                  ),
                ),
                const SizedBox(height: 12),
                TextField(
                  key: const Key('inboundMcpPolicyAllowedTools'),
                  controller: _allowedTools,
                  enabled: !_saving,
                  minLines: 1,
                  maxLines: 3,
                  style: workspaceMonoStyle.copyWith(color: palette.text),
                  decoration: InputDecoration(
                    labelText: l10n.inboundMcpAllowedToolsFieldLabel,
                    helperText: l10n.inboundMcpAllowedToolsFieldHelper,
                    helperMaxLines: 3,
                  ),
                ),
                const SizedBox(height: 12),
                TextField(
                  key: const Key('inboundMcpPolicyRedirectUris'),
                  controller: _redirectUris,
                  enabled: !_saving,
                  minLines: 1,
                  maxLines: 3,
                  style: workspaceMonoStyle.copyWith(color: palette.text),
                  decoration: InputDecoration(
                    labelText: l10n.inboundMcpRedirectUrisFieldLabel,
                    helperText: l10n.inboundMcpRedirectUrisFieldHelper,
                    helperMaxLines: 3,
                  ),
                ),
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
        ),
        actions: [
          TextButton(
            onPressed: _saving ? null : () => Navigator.of(context).pop(),
            child: Text(l10n.inboundMcpCancelAction),
          ),
          FilledButton(
            key: const Key('inboundMcpPolicySubmit'),
            onPressed: _saving ? null : _submit,
            child: Text(
              _saving
                  ? l10n.inboundMcpSavingSubmit
                  : l10n.inboundMcpSavePolicySubmit,
            ),
          ),
        ],
      ),
    );
  }
}

/// Owner consent dialog for a pending OAuth 2.1 + PKCE authorization request
/// (MCPX-002), disclosing redirect URI, resource, and PKCE S256 binding while
/// letting the owner narrow scopes, sessions, host egress, byte cap, and tools.
class ApproveInboundMcpOAuthDialog extends StatefulWidget {
  const ApproveInboundMcpOAuthDialog({
    super.key,
    required this.apiClient,
    required this.request,
    this.existingClient,
    this.onReloadRequested,
  });

  final TuringApi apiClient;
  final InboundMcpOAuthRequest request;
  final InboundMcpClient? existingClient;
  final VoidCallback? onReloadRequested;

  @override
  State<ApproveInboundMcpOAuthDialog> createState() =>
      _ApproveInboundMcpOAuthDialogState();
}

class _ApproveInboundMcpOAuthDialogState
    extends State<ApproveInboundMcpOAuthDialog> {
  late final Set<InboundMcpScope> _scopes = {
    for (final scope in widget.request.requestedScopes)
      if (scope != InboundMcpScope.unknown) scope,
  };
  late final TextEditingController _allowedSessions = TextEditingController(
    text: (widget.existingClient?.allowedSessionIds ?? const []).join(', '),
  );
  late final TextEditingController _allowedTools = TextEditingController(
    text: (widget.existingClient?.allowedTools ?? const []).join('\n'),
  );
  late final TextEditingController _maxResponseBytes = TextEditingController(
    text:
        '${(widget.existingClient?.maxResponseBytes ?? 0) > 0 ? widget.existingClient!.maxResponseBytes : _defaultMaxResponseBytes}',
  );
  late bool _egressGranted = widget.existingClient?.egressGranted ?? false;
  bool _saving = false;
  String? _error;

  bool get _hasUnknownRequestedScopes =>
      widget.request.requestedScopes.contains(InboundMcpScope.unknown);

  List<InboundMcpScope> get _unrequestedSelectedScopes => [
    for (final scope in InboundMcpScope.selectable)
      if (_scopes.contains(scope) &&
          !widget.request.requestedScopes.contains(scope))
        scope,
  ];

  List<InboundMcpScope> get _removedExistingScopes {
    final existing = widget.existingClient;
    if (existing == null) return const [];
    return [
      for (final scope in existing.scopes)
        if (scope != InboundMcpScope.unknown && !_scopes.contains(scope)) scope,
    ];
  }

  int get _revokedSubscriptionCount {
    final existing = widget.existingClient;
    if (existing == null || existing.activeSubscriptionCount <= 0) return 0;
    if (!_egressGranted || !_scopes.contains(InboundMcpScope.eventsSubscribe)) {
      return existing.activeSubscriptionCount;
    }
    return 0;
  }

  @override
  void dispose() {
    _allowedSessions.dispose();
    _allowedTools.dispose();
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
    final parsedMaxBytes = _parseMaxResponseBytes(_maxResponseBytes.text, l10n);
    if (parsedMaxBytes.error != null) {
      setState(() => _error = parsedMaxBytes.error);
      return;
    }
    setState(() {
      _saving = true;
      _error = null;
    });
    try {
      final result = await widget.apiClient.approveInboundMcpOAuthRequest(
        requestId: widget.request.requestId,
        approvedScopes: [
          for (final scope in InboundMcpScope.selectable)
            if (_scopes.contains(scope)) scope,
        ],
        allowedSessionIds: parsedSessions.sessionIds!,
        egressGranted: _egressGranted,
        maxResponseBytes: parsedMaxBytes.bytes!,
        allowedTools: parsedTools.tools!,
        replaceAllowedTools: true,
      );
      if (!mounted) return;
      Navigator.of(context).pop(result);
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
        title: Text(
          l10n.inboundMcpOAuthApproveDialogTitle(
            widget.request.displayClientName,
          ),
        ),
        content: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 500),
          child: SingleChildScrollView(
            child: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.start,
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
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Row(
                        children: [
                          Icon(
                            Icons.shield_outlined,
                            size: 16,
                            color: palette.warning,
                          ),
                          const SizedBox(width: 8),
                          WorkspaceTagChip(
                            label: l10n.inboundMcpOAuthPkceChip,
                            color: AppColors.cyan,
                            monospace: true,
                          ),
                        ],
                      ),
                      const SizedBox(height: 8),
                      Text(
                        l10n.inboundMcpOAuthConsentDisclosure,
                        style: TextStyle(
                          fontSize: 12.5,
                          height: 1.45,
                          color: palette.text,
                        ),
                      ),
                      const SizedBox(height: 8),
                      SelectionArea(
                        child: Text(
                          l10n.inboundMcpClientIdLabel(widget.request.clientId),
                          style: workspaceMonoStyle.copyWith(
                            color: palette.textMuted,
                          ),
                        ),
                      ),
                      const SizedBox(height: 4),
                      SelectionArea(
                        child: Text(
                          l10n.inboundMcpOAuthRedirectUriLabel(
                            widget.request.redirectUri,
                          ),
                          style: workspaceMonoStyle.copyWith(
                            color: palette.text,
                          ),
                        ),
                      ),
                      if (widget.request.resource.isNotEmpty) ...[
                        const SizedBox(height: 4),
                        SelectionArea(
                          child: Text(
                            l10n.inboundMcpOAuthResourceLabel(
                              widget.request.resource,
                            ),
                            style: workspaceMonoStyle.copyWith(
                              color: palette.textMuted,
                            ),
                          ),
                        ),
                      ],
                    ],
                  ),
                ),
                const SizedBox(height: 12),
                Text(
                  l10n.inboundMcpOAuthRequestedScopesLabel,
                  style: TextStyle(
                    fontSize: 12.5,
                    fontWeight: FontWeight.w600,
                    color: palette.text,
                  ),
                ),
                const SizedBox(height: 6),
                Wrap(
                  key: const Key('inboundMcpOAuthRequestedScopesChips'),
                  spacing: 6,
                  runSpacing: 6,
                  children: [
                    if (widget.request.requestedScopes.isEmpty)
                      WorkspaceTagChip(
                        label: l10n.inboundMcpNoScopesChip,
                        color: palette.textMuted,
                      )
                    else
                      for (final scope in widget.request.requestedScopes)
                        Tooltip(
                          message: scope.wireName,
                          child: WorkspaceTagChip(
                            label: localizedInboundMcpScopeLabel(l10n, scope),
                            color: scope == InboundMcpScope.unknown
                                ? AppColors.warning
                                : AppColors.violet,
                          ),
                        ),
                  ],
                ),
                if (_hasUnknownRequestedScopes) ...[
                  const SizedBox(height: 10),
                  WorkspaceWarningCallout(
                    message: l10n.inboundMcpOAuthRequestedUnknownScopesWarning,
                    compact: true,
                  ),
                ],
                if (_unrequestedSelectedScopes.isNotEmpty) ...[
                  const SizedBox(height: 10),
                  WorkspaceWarningCallout(
                    key: const Key('inboundMcpOAuthUnrequestedScopesNotice'),
                    message: l10n.inboundMcpOAuthUnrequestedScopesWarning(
                      _unrequestedSelectedScopes
                          .map((s) => localizedInboundMcpScopeLabel(l10n, s))
                          .join(', '),
                    ),
                    compact: true,
                  ),
                ],
                if (_removedExistingScopes.isNotEmpty) ...[
                  const SizedBox(height: 10),
                  WorkspaceWarningCallout(
                    key: const Key('inboundMcpOAuthReplaceScopesNotice'),
                    message: l10n.inboundMcpOAuthReplaceScopesWarning(
                      _removedExistingScopes
                          .map((s) => localizedInboundMcpScopeLabel(l10n, s))
                          .join(', '),
                    ),
                    compact: true,
                  ),
                ],
                if (_revokedSubscriptionCount > 0) ...[
                  const SizedBox(height: 10),
                  WorkspaceWarningCallout(
                    key: const Key('inboundMcpOAuthRevokeSubsNotice'),
                    message: l10n.inboundMcpOAuthRevokeSubscriptionsWarning(
                      _revokedSubscriptionCount,
                    ),
                    compact: true,
                  ),
                ],
                const SizedBox(height: 12),
                Text(
                  l10n.inboundMcpOAuthApprovedScopesLabel,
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
                  keyPrefix: 'inboundMcpOAuthScope',
                  allowedSessionsFieldKey: const Key(
                    'inboundMcpOAuthAllowedSessions',
                  ),
                  enabled: !_saving,
                  palette: palette,
                  l10n: l10n,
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
                const SizedBox(height: 12),
                CheckboxListTile(
                  key: const Key('inboundMcpOAuthEgressGranted'),
                  value: _egressGranted,
                  onChanged: _saving
                      ? null
                      : (checked) =>
                            setState(() => _egressGranted = checked ?? false),
                  controlAffinity: ListTileControlAffinity.leading,
                  contentPadding: EdgeInsets.zero,
                  dense: true,
                  title: Text(
                    l10n.inboundMcpEgressGrantedFieldLabel,
                    style: TextStyle(fontSize: 13, color: palette.text),
                  ),
                  subtitle: Text(
                    l10n.inboundMcpEgressGrantedFieldHelper,
                    style: TextStyle(fontSize: 12, color: palette.textMuted),
                  ),
                ),
                const SizedBox(height: 12),
                TextField(
                  key: const Key('inboundMcpOAuthMaxResponseBytes'),
                  controller: _maxResponseBytes,
                  enabled: !_saving,
                  keyboardType: TextInputType.number,
                  style: workspaceMonoStyle.copyWith(
                    color: palette.text,
                    fontFeatures: workspaceTabularFigures,
                  ),
                  decoration: InputDecoration(
                    labelText: l10n.inboundMcpMaxResponseBytesFieldLabel,
                    helperText: l10n.inboundMcpMaxResponseBytesFieldHelper,
                  ),
                ),
                const SizedBox(height: 12),
                TextField(
                  key: const Key('inboundMcpOAuthAllowedTools'),
                  controller: _allowedTools,
                  enabled: !_saving,
                  minLines: 1,
                  maxLines: 3,
                  style: workspaceMonoStyle.copyWith(color: palette.text),
                  decoration: InputDecoration(
                    labelText: l10n.inboundMcpAllowedToolsFieldLabel,
                    helperText: l10n.inboundMcpAllowedToolsFieldHelper,
                    helperMaxLines: 3,
                  ),
                ),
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
        ),
        actions: [
          TextButton(
            onPressed: _saving ? null : () => Navigator.of(context).pop(),
            child: Text(l10n.inboundMcpCancelAction),
          ),
          FilledButton(
            key: const Key('inboundMcpOAuthApproveSubmit'),
            onPressed: _saving ? null : _submit,
            child: Text(
              _saving
                  ? l10n.inboundMcpOAuthApprovingSubmit
                  : l10n.inboundMcpOAuthApproveSubmit,
            ),
          ),
        ],
      ),
    );
  }
}

/// Displays a freshly minted single-use OAuth 2.1 authorization code and
/// redirect callback URL exactly once for copying.
class OneTimeOAuthApprovalDialog extends StatelessWidget {
  const OneTimeOAuthApprovalDialog({super.key, required this.result});

  final InboundMcpOAuthApprovalResult result;

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    final l10n = AppLocalizations.of(context);
    return AlertDialog(
      title: Text(
        l10n.inboundMcpOAuthApprovedResultTitle(
          result.request.displayClientName,
        ),
      ),
      content: ConstrainedBox(
        constraints: const BoxConstraints(maxWidth: 500),
        child: SingleChildScrollView(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              WorkspaceWarningCallout(
                message: l10n.inboundMcpOAuthApprovedResultWarning,
              ),
              const SizedBox(height: 12),
              Text(
                l10n.inboundMcpOAuthAuthCodeLabel,
                style: TextStyle(
                  fontSize: 12.5,
                  fontWeight: FontWeight.w600,
                  color: palette.text,
                ),
              ),
              const SizedBox(height: 4),
              Container(
                padding: const EdgeInsets.all(10),
                decoration: BoxDecoration(
                  color: palette.raised,
                  borderRadius: BorderRadius.circular(8),
                  border: Border.all(color: palette.border),
                ),
                child: SelectableText(
                  result.authorizationCode,
                  key: const Key('inboundMcpOAuthOneTimeCodeValue'),
                  style: workspaceMonoStyle.copyWith(
                    fontSize: 12.5,
                    color: palette.text,
                  ),
                ),
              ),
              if (result.callbackUrl.isNotEmpty) ...[
                const SizedBox(height: 12),
                Text(
                  l10n.inboundMcpOAuthCallbackUrlLabel,
                  style: TextStyle(
                    fontSize: 12.5,
                    fontWeight: FontWeight.w600,
                    color: palette.text,
                  ),
                ),
                const SizedBox(height: 4),
                Container(
                  padding: const EdgeInsets.all(10),
                  decoration: BoxDecoration(
                    color: palette.raised,
                    borderRadius: BorderRadius.circular(8),
                    border: Border.all(color: palette.border),
                  ),
                  child: SelectableText(
                    result.callbackUrl,
                    key: const Key('inboundMcpOAuthOneTimeCallbackValue'),
                    style: workspaceMonoStyle.copyWith(
                      fontSize: 12,
                      color: palette.text,
                    ),
                  ),
                ),
              ],
            ],
          ),
        ),
      ),
      actions: [
        OutlinedButton.icon(
          key: const Key('inboundMcpOAuthCopyCodeButton'),
          onPressed: () async {
            await Clipboard.setData(
              ClipboardData(text: result.authorizationCode),
            );
            if (!context.mounted) return;
            ScaffoldMessenger.of(context).showSnackBar(
              SnackBar(content: Text(l10n.inboundMcpOAuthCodeCopiedMessage)),
            );
          },
          icon: const Icon(Icons.copy_outlined, size: 16),
          label: Text(l10n.inboundMcpOAuthCopyCodeAction),
        ),
        if (result.callbackUrl.isNotEmpty)
          OutlinedButton.icon(
            key: const Key('inboundMcpOAuthCopyCallbackButton'),
            onPressed: () async {
              await Clipboard.setData(ClipboardData(text: result.callbackUrl));
              if (!context.mounted) return;
              ScaffoldMessenger.of(context).showSnackBar(
                SnackBar(
                  content: Text(l10n.inboundMcpOAuthCallbackCopiedMessage),
                ),
              );
            },
            icon: const Icon(Icons.link, size: 16),
            label: Text(l10n.inboundMcpOAuthCopyCallbackAction),
          ),
        FilledButton(
          key: const Key('inboundMcpOAuthApprovedDone'),
          onPressed: () => Navigator.of(context).pop(),
          child: Text(l10n.inboundMcpDoneAction),
        ),
      ],
    );
  }
}
