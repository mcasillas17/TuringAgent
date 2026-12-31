import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../l10n/bridge_localizations.dart';
import '../../l10n/generated/app_localizations.dart';
import '../../models/tool_descriptor.dart';
import '../../models/webhook.dart';
import '../../networking/api_client.dart';
import 'workspace_bridge_widgets.dart';
import 'workspace_pages.dart';

final RegExp _webhookNamePattern = RegExp(r'^[a-z0-9][a-z0-9._-]{0,63}$');
const int _maxWebhookDisplayNameRunes = 64;

/// Governed outbound HTTPS webhooks managed on [IntegrationsPage].
///
/// Loads independently so a failure or mutation here never disturbs account
/// connections. Older backends or test fakes that do not implement
/// `WebhookService` return `webhooks_unsupported`/`unimplemented` and leave
/// this section hidden.
class WebhooksSection extends StatefulWidget {
  const WebhooksSection({super.key, required this.apiClient});

  final TuringApi apiClient;

  @override
  State<WebhooksSection> createState() => _WebhooksSectionState();
}

class _WebhooksSectionState extends State<WebhooksSection> {
  OutboundWebhooksCatalog? _catalog;
  List<ToolDescriptor> _tools = const [];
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
      final catalog = await widget.apiClient.listWebhooks();
      if (!mounted) return;
      List<ToolDescriptor> tools = const [];
      if (widget.apiClient is PseudoServerPolicyApi) {
        try {
          tools = await (widget.apiClient as PseudoServerPolicyApi)
              .listPseudoServerTools(serverName: 'webhooks');
        } catch (_) {
          // Tool-policy fetch failures must never hide webhook management.
        }
      }
      if (!mounted) return;
      setState(() {
        _catalog = catalog;
        _tools = tools;
        _loading = false;
      });
    } on TuringApiException catch (error) {
      if (!mounted) return;
      if (error.code == 'webhooks_unsupported' ||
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
    final created = await showDialog<OutboundWebhook>(
      context: context,
      barrierDismissible: false,
      builder: (_) => CreateWebhookDialog(
        apiClient: widget.apiClient,
        onReloadRequested: _requestReload,
      ),
    );
    if (created != null && mounted) {
      await _load();
    }
  }

  Future<void> _confirmAndRevoke(OutboundWebhook hook) async {
    if (_locked || !hook.isActive) return;
    final l10n = AppLocalizations.of(context);
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (dialogContext) => AlertDialog(
        title: Text(l10n.webhooksRevokeConfirmTitle(hook.label)),
        content: Text(l10n.webhooksRevokeConfirmBody),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(dialogContext).pop(false),
            child: Text(l10n.webhooksCancelAction),
          ),
          TextButton(
            key: const Key('webhookConfirmRevoke'),
            onPressed: () => Navigator.of(dialogContext).pop(true),
            child: Text(l10n.webhooksRevokeAction),
          ),
        ],
      ),
    );
    if (confirmed != true || !mounted) return;
    await _runMutation(
      hook,
      () => widget.apiClient.revokeWebhook(webhookId: hook.webhookId),
    );
  }

  Future<void> _confirmAndDelete(OutboundWebhook hook) async {
    if (_locked) return;
    final l10n = AppLocalizations.of(context);
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (dialogContext) => AlertDialog(
        title: Text(l10n.webhooksDeleteConfirmTitle(hook.label)),
        content: Text(l10n.webhooksDeleteConfirmBody),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(dialogContext).pop(false),
            child: Text(l10n.webhooksCancelAction),
          ),
          TextButton(
            key: const Key('webhookConfirmDelete'),
            onPressed: () => Navigator.of(dialogContext).pop(true),
            child: Text(l10n.webhooksDeleteAction),
          ),
        ],
      ),
    );
    if (confirmed != true || !mounted) return;
    await _runMutation(
      hook,
      () => widget.apiClient.deleteWebhook(webhookId: hook.webhookId),
    );
  }

  Future<void> _runMutation(
    OutboundWebhook hook,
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
            content: Text(l10n.webhooksMutationError(hook.label, detail)),
          ),
        );
    } finally {
      if (mounted) setState(() => _changing = false);
    }
    if (mounted) await _load();
  }

  Future<void> _setPolicy(ToolDescriptor tool, ToolPolicy policy) async {
    if (_locked || widget.apiClient is! PseudoServerPolicyApi) return;
    final l10n = AppLocalizations.of(context);
    setState(() => _changing = true);
    try {
      await (widget.apiClient as PseudoServerPolicyApi).updateToolPolicyByName(
        serverName: 'webhooks',
        toolName: tool.toolName,
        policy: policy,
      );
    } catch (error) {
      if (!mounted) return;
      final detail = error is TuringApiException ? error.message : '$error';
      ScaffoldMessenger.of(context)
        ..hideCurrentSnackBar()
        ..showSnackBar(
          SnackBar(content: Text(l10n.webhooksPolicyUpdateError(detail))),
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
                  l10n.webhooksSectionTitle,
                  style: TextStyle(
                    fontSize: 16,
                    fontWeight: FontWeight.w700,
                    color: palette.text,
                  ),
                ),
              ),
              IconButton(
                key: const Key('webhooksRefreshButton'),
                icon: const Icon(Icons.refresh, size: 18),
                tooltip: l10n.webhooksRefreshTooltip,
                color: palette.textMuted,
                visualDensity: VisualDensity.compact,
                onPressed: _locked ? null : _load,
              ),
            ],
          ),
          const SizedBox(height: 4),
          Text(
            l10n.webhooksSectionSubtitle,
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
    final catalog = _catalog;
    if (_loading && catalog == null) {
      return const [WorkspaceLoading()];
    }
    final error = _error;
    if (error != null) {
      return [
        WorkspaceNotice(
          icon: Icons.error_outline,
          title: l10n.webhooksLoadErrorTitle,
          body: error is TuringApiException ? error.message : '$error',
          onRetry: _load,
          tone: AppColors.danger,
        ),
      ];
    }
    if (catalog == null) return const [];

    return [
      if (!catalog.credentialStorageConfigured) ...[
        WorkspaceNotice(
          key: const Key('webhooksStorageUnconfiguredNotice'),
          icon: Icons.key_off_outlined,
          title: l10n.webhooksStorageUnconfiguredTitle,
          body: catalog.storageUnconfiguredReason.isEmpty
              ? l10n.webhooksStorageUnconfiguredFallback
              : catalog.storageUnconfiguredReason,
          tone: AppColors.danger,
        ),
        const SizedBox(height: 12),
      ],
      Align(
        alignment: Alignment.centerLeft,
        child: FilledButton.icon(
          key: const Key('webhooksAddButton'),
          onPressed: _locked || !catalog.credentialStorageConfigured
              ? null
              : _openCreateDialog,
          icon: const Icon(Icons.add, size: 18),
          label: Text(l10n.webhooksAddAction),
        ),
      ),
      const SizedBox(height: 12),
      if (catalog.webhooks.isEmpty)
        WorkspaceNotice(
          icon: Icons.webhook_outlined,
          title: l10n.webhooksEmptyTitle,
          body: l10n.webhooksEmptyBody,
        )
      else
        for (final hook in catalog.webhooks)
          Padding(
            padding: const EdgeInsets.only(bottom: 10),
            child: _WebhookCard(
              webhook: hook,
              palette: palette,
              l10n: l10n,
              busy: _locked,
              onRevoke: () => _confirmAndRevoke(hook),
              onDelete: () => _confirmAndDelete(hook),
            ),
          ),
      if (_tools.isNotEmpty) ...[
        const SizedBox(height: 8),
        Container(
          padding: const EdgeInsets.all(14),
          decoration: BoxDecoration(
            color: palette.surface,
            borderRadius: BorderRadius.circular(10),
            border: Border.all(color: palette.border),
          ),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                l10n.webhooksToolPolicyHeading,
                style: TextStyle(
                  fontSize: 13.5,
                  fontWeight: FontWeight.w600,
                  color: palette.text,
                ),
              ),
              const SizedBox(height: 8),
              for (final tool in _tools)
                Wrap(
                  spacing: 12,
                  runSpacing: 8,
                  alignment: WrapAlignment.spaceBetween,
                  crossAxisAlignment: WrapCrossAlignment.center,
                  children: [
                    Text(
                      tool.toolName,
                      style: workspaceMonoStyle.copyWith(
                        fontSize: 13,
                        color: palette.text,
                      ),
                    ),
                    DropdownButton<ToolPolicy>(
                      key: Key('webhookToolPolicy-${tool.toolName}'),
                      value: tool.policy == ToolPolicy.unspecified
                          ? null
                          : tool.policy,
                      isDense: true,
                      onChanged: _locked
                          ? null
                          : (policy) {
                              if (policy != null) _setPolicy(tool, policy);
                            },
                      items: [
                        DropdownMenuItem(
                          value: ToolPolicy.safe,
                          child: Text(
                            localizedWebhookToolPolicyLabel(
                              l10n,
                              ToolPolicy.safe,
                            ),
                          ),
                        ),
                        DropdownMenuItem(
                          value: ToolPolicy.approvalRequired,
                          child: Text(
                            localizedWebhookToolPolicyLabel(
                              l10n,
                              ToolPolicy.approvalRequired,
                            ),
                          ),
                        ),
                        DropdownMenuItem(
                          value: ToolPolicy.disabled,
                          child: Text(
                            localizedWebhookToolPolicyLabel(
                              l10n,
                              ToolPolicy.disabled,
                            ),
                          ),
                        ),
                      ],
                    ),
                  ],
                ),
            ],
          ),
        ),
      ],
    ];
  }
}

class _WebhookCard extends StatelessWidget {
  const _WebhookCard({
    required this.webhook,
    required this.palette,
    required this.l10n,
    required this.busy,
    required this.onRevoke,
    required this.onDelete,
  });

  final OutboundWebhook webhook;
  final AppPalette palette;
  final AppLocalizations l10n;
  final bool busy;
  final VoidCallback onRevoke;
  final VoidCallback onDelete;

  @override
  Widget build(BuildContext context) {
    final statusColor = switch (webhook.status) {
      WebhookStatus.active => AppColors.success,
      WebhookStatus.revoked => AppColors.danger,
      WebhookStatus.unknown => AppColors.warning,
    };

    return Container(
      key: ValueKey('webhook-${webhook.webhookId}'),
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
              Icon(Icons.webhook_outlined, size: 17, color: palette.brand),
              const SizedBox(width: 10),
              Expanded(
                child: Text(
                  webhook.label,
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
                label: localizedWebhookStatusLabel(l10n, webhook.status),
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
                label: webhook.name,
                color: palette.textMuted,
                monospace: true,
              ),
              WorkspaceTagChip(
                label: localizedWebhookAuthModeLabel(l10n, webhook.authMode),
                color: webhook.authMode == WebhookAuthMode.unknown
                    ? AppColors.warning
                    : palette.brand,
              ),
              if (webhook.credentialHint.isNotEmpty &&
                  !webhook.credentialUnreadable)
                WorkspaceTagChip(
                  label: l10n.webhooksCredentialHintLabel(
                    webhook.credentialHint,
                  ),
                  color: palette.textMuted,
                  monospace: true,
                ),
            ],
          ),
          const SizedBox(height: 8),
          Tooltip(
            message: webhook.endpoint,
            child: SelectionArea(
              child: Text(
                webhook.endpointHost.isNotEmpty &&
                        webhook.endpointHost != webhook.endpoint
                    ? '${webhook.endpointHost} · ${webhook.endpoint}'
                    : webhook.endpoint,
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: workspaceMonoStyle.copyWith(color: palette.textMuted),
              ),
            ),
          ),
          if (webhook.credentialUnreadable) ...[
            const SizedBox(height: 8),
            Text(
              l10n.webhooksCredentialUnreadableWarning,
              style: TextStyle(
                fontSize: 12.5,
                height: 1.45,
                color: palette.danger,
              ),
            ),
          ],
          if (webhook.isRevoked && webhook.revokedAt != null) ...[
            const SizedBox(height: 6),
            Text(
              l10n.webhooksRevokedAtLabel(
                formatWorkspaceUtc(l10n, webhook.revokedAt!),
              ),
              style: TextStyle(
                fontSize: 12,
                color: palette.danger,
                fontFeatures: workspaceTabularFigures,
              ),
            ),
          ],
          if (webhook.grantedScopes.isNotEmpty) ...[
            const SizedBox(height: 8),
            for (final grant in webhook.grantedScopes)
              Padding(
                padding: const EdgeInsets.only(bottom: 2),
                child: Text(
                  grant,
                  style: TextStyle(
                    fontSize: 12,
                    height: 1.45,
                    color: palette.textMuted,
                  ),
                ),
              ),
          ],
          const SizedBox(height: 8),
          Wrap(
            spacing: 4,
            runSpacing: 4,
            children: [
              if (webhook.isActive)
                TextButton.icon(
                  key: Key('webhookRevoke-${webhook.webhookId}'),
                  onPressed: busy ? null : onRevoke,
                  icon: const Icon(Icons.block_outlined, size: 16),
                  label: Text(l10n.webhooksRevokeAction),
                ),
              TextButton.icon(
                key: Key('webhookDelete-${webhook.webhookId}'),
                onPressed: busy ? null : onDelete,
                icon: const Icon(Icons.delete_outline, size: 16),
                label: Text(l10n.webhooksDeleteAction),
              ),
            ],
          ),
        ],
      ),
    );
  }
}

/// Dialog registering a governed outbound HTTPS webhook with a write-only
/// secret and explicit remote egress consent.
class CreateWebhookDialog extends StatefulWidget {
  const CreateWebhookDialog({
    super.key,
    required this.apiClient,
    this.onReloadRequested,
  });

  final TuringApi apiClient;
  final VoidCallback? onReloadRequested;

  @override
  State<CreateWebhookDialog> createState() => _CreateWebhookDialogState();
}

class _CreateWebhookDialogState extends State<CreateWebhookDialog> {
  final TextEditingController _name = TextEditingController();
  final TextEditingController _displayName = TextEditingController();
  final TextEditingController _endpoint = TextEditingController();
  final TextEditingController _credential = TextEditingController();
  WebhookAuthMode _authMode = WebhookAuthMode.bearer;
  bool _consented = false;
  bool _saving = false;
  String? _error;

  @override
  void dispose() {
    _name.dispose();
    _displayName.dispose();
    _endpoint.dispose();
    _credential.clear();
    _credential.dispose();
    super.dispose();
  }

  void _selectAuthMode(WebhookAuthMode mode) {
    setState(() {
      _authMode = mode;
      _credential.clear();
      _error = null;
    });
  }

  Future<void> _submit() async {
    if (_saving || !_consented) return;
    final l10n = AppLocalizations.of(context);
    final name = _name.text.trim().toLowerCase();
    final displayName = _displayName.text.trim();
    final endpoint = _endpoint.text.trim();
    final credential = _credential.text.trim();

    if (!_webhookNamePattern.hasMatch(name)) {
      setState(() => _error = l10n.webhooksNameInvalidError);
      return;
    }
    if (displayName.isEmpty ||
        displayName.runes.length > _maxWebhookDisplayNameRunes) {
      setState(() => _error = l10n.webhooksDisplayNameInvalidError);
      return;
    }
    final parsed = Uri.tryParse(endpoint);
    if (parsed == null ||
        parsed.scheme.toLowerCase() != 'https' ||
        parsed.host.isEmpty ||
        parsed.hasQuery ||
        parsed.hasFragment ||
        parsed.userInfo.isNotEmpty) {
      setState(() => _error = l10n.webhooksEndpointInvalidError);
      return;
    }
    if (credential.isEmpty) {
      setState(() => _error = l10n.webhooksSecretRequiredError);
      return;
    }
    if (_authMode == WebhookAuthMode.standardWebhooksHmac &&
        !credential.startsWith('whsec_')) {
      setState(() => _error = l10n.webhooksHmacPrefixError);
      return;
    }

    setState(() {
      _saving = true;
      _error = null;
    });
    try {
      final created = await widget.apiClient.createWebhook(
        name: name,
        displayName: displayName,
        endpoint: endpoint,
        authMode: _authMode,
        credential: credential,
        consentAcknowledged: _consented,
      );
      _credential.clear();
      if (!mounted) return;
      Navigator.of(context).pop(created);
    } catch (error) {
      _credential.clear();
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
        title: Text(l10n.webhooksCreateDialogTitle),
        content: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 480),
          child: SingleChildScrollView(
            child: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                TextField(
                  key: const Key('webhookCreateName'),
                  controller: _name,
                  autofocus: true,
                  enabled: !_saving,
                  style: workspaceMonoStyle.copyWith(color: palette.text),
                  decoration: InputDecoration(
                    labelText: l10n.webhooksNameLabel,
                    helperText: l10n.webhooksNameHelper,
                  ),
                ),
                const SizedBox(height: 12),
                TextField(
                  key: const Key('webhookCreateDisplayName'),
                  controller: _displayName,
                  enabled: !_saving,
                  decoration: InputDecoration(
                    labelText: l10n.webhooksDisplayNameLabel,
                    helperText: l10n.webhooksDisplayNameHelper,
                  ),
                ),
                const SizedBox(height: 12),
                TextField(
                  key: const Key('webhookCreateEndpoint'),
                  controller: _endpoint,
                  enabled: !_saving,
                  style: workspaceMonoStyle.copyWith(color: palette.text),
                  decoration: InputDecoration(
                    labelText: l10n.webhooksEndpointLabel,
                    helperText: l10n.webhooksEndpointHelper,
                  ),
                ),
                const SizedBox(height: 12),
                DropdownButtonFormField<WebhookAuthMode>(
                  key: const Key('webhookCreateAuthMode'),
                  initialValue: _authMode,
                  isExpanded: true,
                  decoration: InputDecoration(
                    labelText: l10n.webhooksAuthModeLabel,
                  ),
                  items: [
                    for (final mode in WebhookAuthMode.selectable)
                      DropdownMenuItem(
                        value: mode,
                        child: Text(localizedWebhookAuthModeLabel(l10n, mode)),
                      ),
                  ],
                  onChanged: _saving
                      ? null
                      : (mode) {
                          if (mode != null) _selectAuthMode(mode);
                        },
                ),
                const SizedBox(height: 12),
                TextField(
                  key: const Key('webhookCreateCredential'),
                  controller: _credential,
                  obscureText: true,
                  enableSuggestions: false,
                  autocorrect: false,
                  enabled: !_saving,
                  decoration: InputDecoration(
                    labelText: _authMode == WebhookAuthMode.bearer
                        ? l10n.webhooksBearerSecretLabel
                        : l10n.webhooksHmacSecretLabel,
                    helperText: _authMode == WebhookAuthMode.bearer
                        ? l10n.webhooksBearerSecretHelper
                        : l10n.webhooksHmacSecretHelper,
                  ),
                ),
                const SizedBox(height: 12),
                CheckboxListTile(
                  key: const Key('webhookCreateConsent'),
                  value: _consented,
                  onChanged: _saving
                      ? null
                      : (value) => setState(() => _consented = value ?? false),
                  controlAffinity: ListTileControlAffinity.leading,
                  contentPadding: EdgeInsets.zero,
                  title: Text(
                    l10n.webhooksConsentLabel,
                    style: TextStyle(fontSize: 12.5, color: palette.text),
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
            child: Text(l10n.webhooksCancelAction),
          ),
          FilledButton(
            key: const Key('webhookCreateSubmit'),
            onPressed: _saving || !_consented ? null : _submit,
            child: Text(
              _saving
                  ? l10n.webhooksCreatingSubmit
                  : l10n.webhooksCreateSubmit,
            ),
          ),
        ],
      ),
    );
  }
}
