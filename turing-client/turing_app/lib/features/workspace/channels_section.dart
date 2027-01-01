import 'dart:convert';

import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../l10n/bridge_localizations.dart';
import '../../l10n/generated/app_localizations.dart';
import '../../models/channel.dart';
import '../../networking/api_client.dart';
import 'workspace_bridge_widgets.dart';
import 'workspace_pages.dart';

const int _maxBindingNameRunes = 120;
const int _maxChannelTokenBytes = 4096;
const int _maxSigningSecretBytes = 512;
const int _maxChannelDeliveriesLimit = 200;
const String _telegramWorkspaceId = 'telegram';

const List<ChannelDeliveryStatus> _filterableDeliveryStatuses = [
  ChannelDeliveryStatus.queued,
  ChannelDeliveryStatus.inFlight,
  ChannelDeliveryStatus.sent,
  ChannelDeliveryStatus.deferred,
  ChannelDeliveryStatus.dropped,
  ChannelDeliveryStatus.gone,
  ChannelDeliveryStatus.uncertain,
  ChannelDeliveryStatus.expired,
];

final RegExp _slackWorkspaceIdPattern = RegExp(r'^[TE][A-Za-z0-9]{1,63}$');
final RegExp _slackUserIdPattern = RegExp(r'^[UW][A-Za-z0-9]{1,63}$');
final RegExp _slackDmChannelIdPattern = RegExp(r'^D[A-Za-z0-9]{1,63}$');
final RegExp _positiveTelegramIdPattern = RegExp(r'^[1-9][0-9]{0,18}$');
final BigInt _maxSignedInt64 = BigInt.parse('9223372036854775807');
final RegExp _telegramTokenSecretPattern = RegExp(r'^[A-Za-z0-9_-]{20,256}$');
final RegExp _whatsAppPhoneNumberIdPattern = RegExp(r'^[0-9]{5,32}$');
final RegExp _whatsAppWaIdPattern = RegExp(r'^[1-9][0-9]{6,14}$');
final RegExp _uuidPattern = RegExp(
  r'^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$',
);

bool _isValidWhatsAppAccessToken(String value) {
  final len = utf8.encode(value).length;
  return len >= 20 &&
      len <= _maxChannelTokenBytes &&
      !hasForbiddenControlOrSpace(value);
}

bool _isValidWhatsAppAppSecret(String value) {
  final len = utf8.encode(value).length;
  return len >= 16 &&
      len <= _maxSigningSecretBytes &&
      !hasForbiddenControlOrSpace(value);
}

bool _isValidTeamsConversationId(String value) {
  final len = utf8.encode(value).length;
  if (len < 3 || len > 128 || hasForbiddenControlOrSpace(value)) {
    return false;
  }
  final lower = value.toLowerCase();
  return !lower.contains('@thread.tacv2') &&
      !lower.contains('@thread.v2') &&
      !lower.contains(';messageid=');
}

bool _isValidTeamsClientSecret(String value) {
  final len = utf8.encode(value).length;
  return len >= 8 &&
      len <= _maxChannelTokenBytes &&
      !hasForbiddenControlOrSpace(value);
}

bool _isValidSlackToken(String value, String prefix) {
  if (value.isEmpty || !value.startsWith(prefix) || value.length <= prefix.length) {
    return false;
  }
  if (utf8.encode(value).length > _maxChannelTokenBytes) {
    return false;
  }
  return !hasForbiddenControlOrSpace(value);
}

bool _isPositiveTelegramId(String value) {
  if (!_positiveTelegramIdPattern.hasMatch(value)) {
    return false;
  }
  final parsed = BigInt.tryParse(value);
  return parsed != null && parsed > BigInt.zero && parsed <= _maxSignedInt64;
}

bool _isValidTelegramBotToken(String value) {
  if (value.isEmpty ||
      utf8.encode(value).length > _maxChannelTokenBytes ||
      hasForbiddenControlOrSpace(value)) {
    return false;
  }
  final colon = value.indexOf(':');
  if (colon <= 0) return false;
  final botId = value.substring(0, colon);
  final secret = value.substring(colon + 1);
  return _isPositiveTelegramId(botId) &&
      _telegramTokenSecretPattern.hasMatch(secret);
}

bool _isValidSigningSecret(String value) {
  if (value.isEmpty) return true;
  if (utf8.encode(value).length > _maxSigningSecretBytes) {
    return false;
  }
  return !hasForbiddenControlOrSpace(value);
}

/// Owner-only Channel Gateway DM bindings (CHN-000..CHN-002, CHN-SL-001,
/// CHN-TG-001) and durable outbound delivery ledger, mounted on
/// [IntegrationsPage] beside [WebhooksSection].
///
/// Loads independently so a failure or mutation here never disturbs account
/// connections or outbound webhooks. Older backends or test fakes that do not
/// implement `ChannelService` return `channels_unsupported`/`unimplemented`
/// and leave this section hidden.
class ChannelsSection extends StatefulWidget {
  const ChannelsSection({super.key, required this.apiClient});

  final TuringApi apiClient;

  @override
  State<ChannelsSection> createState() => _ChannelsSectionState();
}

class _ChannelsSectionState extends State<ChannelsSection> {
  ChannelBindingsCatalog? _catalog;
  List<ChannelDelivery>? _deliveries;
  String _selectedBindingId = '';
  ChannelDeliveryStatus? _selectedStatusFilter;
  Object? _error;
  Object? _deliveriesError;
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
      _deliveriesError = null;
      _unsupported = false;
    });
    try {
      final catalog = await widget.apiClient.listChannelBindings();
      if (!mounted) return;
      var filterId = _selectedBindingId;
      if (filterId.isNotEmpty &&
          !catalog.bindings.any((b) => b.bindingId == filterId)) {
        filterId = '';
      }
      List<ChannelDelivery>? deliveries;
      Object? deliveriesError;
      try {
        deliveries = await widget.apiClient.listChannelDeliveries(
          bindingId: filterId,
          limit: _maxChannelDeliveriesLimit,
        );
      } catch (error) {
        deliveriesError = error;
      }
      if (!mounted) return;
      setState(() {
        _catalog = catalog;
        _selectedBindingId = filterId;
        _deliveries = deliveries;
        _deliveriesError = deliveriesError;
        _loading = false;
      });
    } on TuringApiException catch (error) {
      if (!mounted) return;
      if (error.code == 'channels_unsupported' ||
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

  Future<void> _selectDeliveryFilter(String bindingId) async {
    if (_locked || bindingId == _selectedBindingId) return;
    setState(() {
      _selectedBindingId = bindingId;
      _changing = true;
      _deliveriesError = null;
    });
    try {
      final deliveries = await widget.apiClient.listChannelDeliveries(
        bindingId: bindingId,
        limit: _maxChannelDeliveriesLimit,
      );
      if (!mounted) return;
      setState(() {
        _deliveries = deliveries;
        _changing = false;
      });
    } catch (error) {
      if (!mounted) return;
      setState(() {
        _deliveriesError = error;
        _changing = false;
      });
    }
  }

  void _requestReload() {
    if (!mounted) return;
    _load();
  }

  Future<void> _openCreateDialog() async {
    if (_locked) return;
    final created = await showDialog<ChannelBinding>(
      context: context,
      barrierDismissible: false,
      builder: (_) => CreateChannelBindingDialog(
        apiClient: widget.apiClient,
        onReloadRequested: _requestReload,
      ),
    );
    if (created != null && mounted) {
      await _load();
    }
  }

  Future<void> _openRotateTokensDialog(ChannelBinding binding) async {
    if (_locked || !binding.isActive) return;
    final rotated = await showDialog<ChannelBinding>(
      context: context,
      barrierDismissible: false,
      builder: (_) => RotateChannelBindingTokensDialog(
        apiClient: widget.apiClient,
        binding: binding,
        onReloadRequested: _requestReload,
      ),
    );
    if (rotated != null && mounted) {
      await _load();
    }
  }

  Future<void> _confirmAndRevoke(ChannelBinding binding) async {
    if (_locked || !binding.isActive) return;
    final l10n = AppLocalizations.of(context);
    final confirmBody = switch (binding.platform) {
      ChannelPlatform.slack => l10n.channelsRevokeConfirmBody,
      ChannelPlatform.telegram => l10n.channelsRevokeConfirmBodyTelegram,
      ChannelPlatform.whatsapp => l10n.channelsRevokeConfirmBodyWhatsApp,
      ChannelPlatform.teams => l10n.channelsRevokeConfirmBodyTeams,
      ChannelPlatform.unknown => l10n.channelsRevokeConfirmBodyGeneric,
    };
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (dialogContext) => AlertDialog(
        title: Text(l10n.channelsRevokeConfirmTitle(binding.label)),
        content: Text(confirmBody),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(dialogContext).pop(false),
            child: Text(l10n.channelsCancelAction),
          ),
          TextButton(
            key: const Key('channelsConfirmRevoke'),
            onPressed: () => Navigator.of(dialogContext).pop(true),
            child: Text(l10n.channelsRevokeAction),
          ),
        ],
      ),
    );
    if (confirmed != true || !mounted) return;
    await _runBindingAction(
      binding,
      () => widget.apiClient.revokeChannelBinding(bindingId: binding.bindingId),
    );
  }

  Future<void> _confirmAndDelete(ChannelBinding binding) async {
    if (_locked) return;
    final l10n = AppLocalizations.of(context);
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (dialogContext) => AlertDialog(
        title: Text(l10n.channelsDeleteConfirmTitle(binding.label)),
        content: Text(l10n.channelsDeleteConfirmBody),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(dialogContext).pop(false),
            child: Text(l10n.channelsCancelAction),
          ),
          TextButton(
            key: const Key('channelsConfirmDelete'),
            onPressed: () => Navigator.of(dialogContext).pop(true),
            child: Text(l10n.channelsDeleteAction),
          ),
        ],
      ),
    );
    if (confirmed != true || !mounted) return;
    await _runBindingAction(
      binding,
      () => widget.apiClient.deleteChannelBinding(bindingId: binding.bindingId),
    );
  }

  Future<void> _runBindingAction(
    ChannelBinding binding,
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
            content: Text(l10n.channelsMutationError(binding.label, detail)),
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
                  l10n.channelsSectionTitle,
                  style: TextStyle(
                    fontSize: 16,
                    fontWeight: FontWeight.w700,
                    color: palette.text,
                  ),
                ),
              ),
              IconButton(
                key: const Key('channelsRefreshButton'),
                icon: const Icon(Icons.refresh, size: 18),
                tooltip: l10n.channelsRefreshTooltip,
                color: palette.textMuted,
                visualDensity: VisualDensity.compact,
                onPressed: _locked ? null : _load,
              ),
            ],
          ),
          const SizedBox(height: 4),
          Text(
            l10n.channelsSectionSubtitle,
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
          title: l10n.channelsLoadErrorTitle,
          body: error is TuringApiException ? error.message : '$error',
          onRetry: _load,
          tone: AppColors.danger,
        ),
      ];
    }
    if (catalog == null) return const [];

    final bindingLabels = <String, String>{
      for (final binding in catalog.bindings) binding.bindingId: binding.label,
    };
    final bindingPlatforms = <String, ChannelPlatform>{
      for (final binding in catalog.bindings)
        binding.bindingId: binding.platform,
    };
    final allDeliveries = _deliveries ?? const <ChannelDelivery>[];
    final visibleDeliveries = _selectedStatusFilter == null
        ? allDeliveries
        : allDeliveries
              .where((d) => d.status == _selectedStatusFilter)
              .toList(growable: false);
    final isDeliveriesTruncated =
        allDeliveries.length >= _maxChannelDeliveriesLimit;

    return [
      WorkspaceNotice(
        key: const Key('channelsCustodyNotice'),
        icon: Icons.shield_outlined,
        title: l10n.channelsCustodyNoticeTitle,
        body: l10n.channelsCustodyNoticeBody,
        tone: AppColors.warning,
        compact: true,
      ),
      const SizedBox(height: 12),
      if (!catalog.credentialStorageConfigured) ...[
        WorkspaceNotice(
          key: const Key('channelsStorageUnconfiguredNotice'),
          icon: Icons.key_off_outlined,
          title: l10n.channelsStorageUnconfiguredTitle,
          body: catalog.storageUnconfiguredReason.isEmpty
              ? l10n.channelsStorageUnconfiguredFallback
              : catalog.storageUnconfiguredReason,
          tone: AppColors.danger,
        ),
        const SizedBox(height: 12),
      ],
      Align(
        alignment: Alignment.centerLeft,
        child: FilledButton.icon(
          key: const Key('channelsAddBindingButton'),
          onPressed: _locked || !catalog.credentialStorageConfigured
              ? null
              : _openCreateDialog,
          icon: const Icon(Icons.add, size: 18),
          label: Text(l10n.channelsAddBindingAction),
        ),
      ),
      const SizedBox(height: 12),
      if (catalog.bindings.isEmpty)
        WorkspaceNotice(
          icon: Icons.forum_outlined,
          title: l10n.channelsEmptyTitle,
          body: l10n.channelsEmptyBody,
        )
      else
        for (final binding in catalog.bindings)
          Padding(
            padding: const EdgeInsets.only(bottom: 10),
            child: _ChannelBindingCard(
              binding: binding,
              storageConfigured: catalog.credentialStorageConfigured,
              palette: palette,
              l10n: l10n,
              busy: _locked,
              onRotateTokens: () => _openRotateTokensDialog(binding),
              onRevoke: () => _confirmAndRevoke(binding),
              onDelete: () => _confirmAndDelete(binding),
            ),
          ),
      const SizedBox(height: 16),
      Text(
        l10n.channelsDeliveriesHeading,
        style: TextStyle(
          fontSize: 14.5,
          fontWeight: FontWeight.w600,
          color: palette.text,
        ),
      ),
      if (catalog.bindings.isNotEmpty) ...[
        const SizedBox(height: 8),
        Wrap(
          spacing: 6,
          runSpacing: 6,
          children: [
            WorkspaceChoicePill(
              key: const Key('channelsDeliveriesFilter-all'),
              label: l10n.channelsDeliveriesFilterAll,
              selected: _selectedBindingId.isEmpty,
              palette: palette,
              onTap: _locked ? null : () => _selectDeliveryFilter(''),
            ),
            for (final binding in catalog.bindings)
              WorkspaceChoicePill(
                key: Key('channelsDeliveriesFilter-${binding.bindingId}'),
                label: binding.label,
                selected: _selectedBindingId == binding.bindingId,
                palette: palette,
                onTap: _locked
                    ? null
                    : () => _selectDeliveryFilter(binding.bindingId),
              ),
          ],
        ),
      ],
      const SizedBox(height: 8),
      Wrap(
        spacing: 6,
        runSpacing: 6,
        children: [
          WorkspaceChoicePill(
            key: const Key('channelsDeliveriesStatusFilter-all'),
            label: l10n.channelsDeliveriesStatusFilterAll,
            selected: _selectedStatusFilter == null,
            palette: palette,
            onTap: _locked
                ? null
                : () => setState(() => _selectedStatusFilter = null),
          ),
          for (final status in _filterableDeliveryStatuses)
            WorkspaceChoicePill(
              key: Key('channelsDeliveriesStatusFilter-${status.name}'),
              label: localizedChannelDeliveryStatusLabel(l10n, status),
              selected: _selectedStatusFilter == status,
              palette: palette,
              onTap: _locked
                  ? null
                  : () => setState(() => _selectedStatusFilter = status),
            ),
        ],
      ),
      if (isDeliveriesTruncated) ...[
        const SizedBox(height: 6),
        Text(
          l10n.channelsDeliveriesTruncatedNote(_maxChannelDeliveriesLimit),
          key: const Key('channelsDeliveriesTruncatedNote'),
          style: TextStyle(
            fontSize: 12,
            color: palette.textMuted,
            fontFeatures: workspaceTabularFigures,
          ),
        ),
      ],
      const SizedBox(height: 8),
      if (_deliveriesError != null)
        WorkspaceNotice(
          icon: Icons.error_outline,
          title: l10n.channelsDeliveriesLoadErrorTitle,
          body: _deliveriesError is TuringApiException
              ? (_deliveriesError as TuringApiException).message
              : '$_deliveriesError',
          onRetry: _load,
          tone: AppColors.warning,
          compact: true,
        )
      else if (visibleDeliveries.isEmpty)
        Text(
          l10n.channelsDeliveriesEmptyBody,
          style: TextStyle(fontSize: 12.5, color: palette.textMuted),
        )
      else
        for (final delivery in visibleDeliveries)
          Padding(
            padding: const EdgeInsets.only(bottom: 8),
            child: _ChannelDeliveryCard(
              delivery: delivery,
              bindingLabel:
                  bindingLabels[delivery.bindingId] ?? delivery.bindingId,
              bindingPlatform: bindingPlatforms[delivery.bindingId],
              palette: palette,
              l10n: l10n,
            ),
          ),
    ];
  }
}

class _ChannelBindingCard extends StatelessWidget {
  const _ChannelBindingCard({
    required this.binding,
    required this.storageConfigured,
    required this.palette,
    required this.l10n,
    required this.busy,
    required this.onRotateTokens,
    required this.onRevoke,
    required this.onDelete,
  });

  final ChannelBinding binding;
  final bool storageConfigured;
  final AppPalette palette;
  final AppLocalizations l10n;
  final bool busy;
  final VoidCallback onRotateTokens;
  final VoidCallback onRevoke;
  final VoidCallback onDelete;

  @override
  Widget build(BuildContext context) {
    final statusColor = switch (binding.status) {
      ChannelBindingStatus.active => AppColors.success,
      ChannelBindingStatus.revoked => AppColors.danger,
      ChannelBindingStatus.unknown => AppColors.warning,
    };

    return Container(
      key: ValueKey('channel-binding-${binding.bindingId}'),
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
              Icon(
                switch (binding.platform) {
                  ChannelPlatform.telegram => Icons.send_outlined,
                  ChannelPlatform.whatsapp => Icons.chat_outlined,
                  ChannelPlatform.teams => Icons.groups_outlined,
                  ChannelPlatform.slack ||
                  ChannelPlatform.unknown => Icons.forum_outlined,
                },
                size: 17,
                color: palette.brand,
              ),
              const SizedBox(width: 10),
              Expanded(
                child: Text(
                  binding.label,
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
                label: localizedChannelBindingStatusLabel(l10n, binding.status),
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
                label: localizedChannelPlatformLabel(l10n, binding.platform),
                color: binding.platform == ChannelPlatform.unknown
                    ? AppColors.warning
                    : AppColors.violet,
              ),
              WorkspaceTagChip(
                label: binding.allowPointerFallback
                    ? l10n.channelsPointerFallbackEnabledChip
                    : l10n.channelsPointerFallbackDisabledChip,
                color: palette.textMuted,
              ),
              if (!binding.credentialsUnreadable &&
                  binding.appTokenHint.isNotEmpty)
                WorkspaceTagChip(
                  label: l10n.channelsAppTokenHintLabel(binding.appTokenHint),
                  color: palette.textMuted,
                  monospace: true,
                ),
              if (!binding.credentialsUnreadable &&
                  binding.botTokenHint.isNotEmpty)
                WorkspaceTagChip(
                  label: l10n.channelsBotTokenHintLabel(binding.botTokenHint),
                  color: palette.textMuted,
                  monospace: true,
                ),
              if (!binding.credentialsUnreadable &&
                  binding.signingSecretHint.isNotEmpty)
                WorkspaceTagChip(
                  label: l10n.channelsSigningSecretHintLabel(
                    binding.signingSecretHint,
                  ),
                  color: palette.textMuted,
                  monospace: true,
                ),
            ],
          ),
          const SizedBox(height: 8),
          Wrap(
            spacing: 12,
            runSpacing: 4,
            children: [
              if (binding.platform == ChannelPlatform.whatsapp) ...[
                Text(
                  l10n.channelsWhatsAppPhoneNumberIdLabel(binding.workspaceId),
                  style: workspaceMonoStyle.copyWith(color: palette.textMuted),
                ),
                Text(
                  l10n.channelsWhatsAppOwnerPhoneLabel(binding.ownerUserId),
                  style: workspaceMonoStyle.copyWith(color: palette.textMuted),
                ),
              ] else if (binding.platform == ChannelPlatform.teams) ...[
                Text(
                  l10n.channelsTeamsTenantLabel(binding.workspaceId),
                  style: workspaceMonoStyle.copyWith(color: palette.textMuted),
                ),
                Text(
                  l10n.channelsTeamsOwnerAadLabel(binding.ownerUserId),
                  style: workspaceMonoStyle.copyWith(color: palette.textMuted),
                ),
                Text(
                  l10n.channelsTeamsConversationLabel(binding.dmChannelId),
                  style: workspaceMonoStyle.copyWith(color: palette.textMuted),
                ),
              ] else ...[
                if (binding.platform != ChannelPlatform.telegram ||
                    (binding.workspaceId.isNotEmpty &&
                        binding.workspaceId != _telegramWorkspaceId))
                  Text(
                    l10n.channelsWorkspaceLabel(binding.workspaceId),
                    style: workspaceMonoStyle.copyWith(
                      color: palette.textMuted,
                    ),
                  ),
                Text(
                  l10n.channelsOwnerUserLabel(binding.ownerUserId),
                  style: workspaceMonoStyle.copyWith(color: palette.textMuted),
                ),
                Text(
                  binding.platform == ChannelPlatform.telegram
                      ? l10n.channelsTelegramChatLabel(binding.dmChannelId)
                      : l10n.channelsDmChannelLabel(binding.dmChannelId),
                  style: workspaceMonoStyle.copyWith(color: palette.textMuted),
                ),
              ],
            ],
          ),
          if (binding.sessionId.isNotEmpty) ...[
            const SizedBox(height: 4),
            Text(
              l10n.channelsSessionLabel(binding.sessionId),
              style: workspaceMonoStyle.copyWith(color: palette.textMuted),
            ),
          ],
          if (binding.credentialsUnreadable && binding.isActive) ...[
            const SizedBox(height: 8),
            Text(
              l10n.channelsCredentialsUnreadableWarning,
              style: TextStyle(
                fontSize: 12.5,
                height: 1.45,
                color: palette.danger,
              ),
            ),
          ],
          if (binding.consentGrantedAt != null) ...[
            const SizedBox(height: 6),
            Text(
              l10n.channelsConsentGrantedAtLabel(
                formatWorkspaceUtc(l10n, binding.consentGrantedAt!),
              ),
              style: TextStyle(
                fontSize: 12,
                color: palette.textMuted,
                fontFeatures: workspaceTabularFigures,
              ),
            ),
          ],
          if (binding.isRevoked && binding.revokedAt != null) ...[
            const SizedBox(height: 4),
            Text(
              l10n.channelsRevokedAtLabel(
                formatWorkspaceUtc(l10n, binding.revokedAt!),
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
              if (binding.isActive) ...[
                TextButton.icon(
                  key: Key('channelsRotateTokens-${binding.bindingId}'),
                  onPressed:
                      busy ||
                          !storageConfigured ||
                          binding.platform == ChannelPlatform.unknown
                      ? null
                      : onRotateTokens,
                  icon: const Icon(Icons.key_outlined, size: 16),
                  label: Text(l10n.channelsRotateTokensAction),
                ),
                TextButton.icon(
                  key: Key('channelsRevokeBinding-${binding.bindingId}'),
                  onPressed: busy ? null : onRevoke,
                  icon: const Icon(Icons.block_outlined, size: 16),
                  label: Text(l10n.channelsRevokeAction),
                ),
              ],
              TextButton.icon(
                key: Key('channelsDeleteBinding-${binding.bindingId}'),
                onPressed: busy ? null : onDelete,
                icon: const Icon(Icons.delete_outline, size: 16),
                label: Text(l10n.channelsDeleteAction),
              ),
            ],
          ),
        ],
      ),
    );
  }
}

class _ChannelDeliveryCard extends StatelessWidget {
  const _ChannelDeliveryCard({
    required this.delivery,
    required this.bindingLabel,
    this.bindingPlatform,
    required this.palette,
    required this.l10n,
  });

  final ChannelDelivery delivery;
  final String bindingLabel;
  final ChannelPlatform? bindingPlatform;
  final AppPalette palette;
  final AppLocalizations l10n;

  @override
  Widget build(BuildContext context) {
    final statusColor = switch (delivery.status) {
      ChannelDeliveryStatus.sent => AppColors.success,
      ChannelDeliveryStatus.inFlight => AppColors.running,
      ChannelDeliveryStatus.deferred => AppColors.warning,
      ChannelDeliveryStatus.uncertain => AppColors.warning,
      ChannelDeliveryStatus.gone => AppColors.danger,
      ChannelDeliveryStatus.queued => palette.textMuted,
      ChannelDeliveryStatus.dropped => palette.textMuted,
      ChannelDeliveryStatus.expired => palette.textMuted,
      ChannelDeliveryStatus.unknown => AppColors.warning,
    };

    return Container(
      key: ValueKey('channel-delivery-${delivery.deliveryId}'),
      padding: const EdgeInsets.all(14),
      decoration: BoxDecoration(
        color: palette.surface,
        borderRadius: BorderRadius.circular(10),
        border: Border.all(
          color: delivery.status == ChannelDeliveryStatus.uncertain
              ? palette.warning.withValues(alpha: 0.45)
              : palette.border,
        ),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Wrap(
            spacing: 6,
            runSpacing: 6,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              WorkspaceTagChip(
                label: localizedChannelDeliveryStatusLabel(
                  l10n,
                  delivery.status,
                ),
                color: statusColor,
              ),
              Tooltip(
                message: delivery.reason.wireName,
                child: WorkspaceTagChip(
                  label: localizedChannelDeliveryReasonLabel(
                    l10n,
                    delivery.reason,
                  ),
                  color: delivery.reason == ChannelDeliveryReason.unknown
                      ? AppColors.warning
                      : AppColors.violet,
                ),
              ),
              if (delivery.isPointerOnly)
                WorkspaceTagChip(
                  label: l10n.channelsDeliveryPointerOnlyChip,
                  color: AppColors.cyan,
                ),
            ],
          ),
          const SizedBox(height: 6),
          Text(
            l10n.channelsDeliveryBindingLabel(bindingLabel),
            style: TextStyle(fontSize: 12.5, color: palette.text),
          ),
          const SizedBox(height: 2),
          Text(
            l10n.channelsDeliveryMetaLine(
              delivery.sequence,
              delivery.generation,
              delivery.attemptCount,
              delivery.maxAttempts,
            ),
            style: TextStyle(
              fontSize: 12,
              color: palette.textMuted,
              fontFeatures: workspaceTabularFigures,
            ),
          ),
          if (delivery.payloadText.isNotEmpty &&
              !delivery.isContentFreeStatus) ...[
            const SizedBox(height: 6),
            Text(
              delivery.payloadText,
              maxLines: 3,
              overflow: TextOverflow.ellipsis,
              style: TextStyle(
                fontSize: 12.5,
                height: 1.45,
                color: palette.text,
              ),
            ),
          ] else if (delivery.isContentFreeStatus ||
              delivery.payloadText.isEmpty) ...[
            const SizedBox(height: 6),
            Text(
              l10n.channelsDeliveryContentFreeNote,
              style: TextStyle(fontSize: 12, color: palette.textMuted),
            ),
          ],
          if (delivery.status == ChannelDeliveryStatus.uncertain) ...[
            const SizedBox(height: 6),
            Text(
              l10n.channelsDeliveryUncertainWarning,
              style: TextStyle(
                fontSize: 12,
                height: 1.45,
                color: palette.warning,
              ),
            ),
          ],
          if (delivery.terminalReasonCode.isNotEmpty) ...[
            const SizedBox(height: 4),
            Text(
              l10n.channelsDeliveryTerminalReasonLabel(
                delivery.terminalReasonCode,
              ),
              style: workspaceMonoStyle.copyWith(
                color: delivery.status == ChannelDeliveryStatus.gone
                    ? palette.danger
                    : palette.textMuted,
              ),
            ),
          ],
          if (delivery.platformMessageId.isNotEmpty) ...[
            const SizedBox(height: 4),
            Text(
              switch (bindingPlatform) {
                ChannelPlatform.slack => l10n.channelsDeliveryPlatformMsgLabel(
                  delivery.platformMessageId,
                ),
                ChannelPlatform.telegram =>
                  l10n.channelsDeliveryTelegramMsgLabel(
                    delivery.platformMessageId,
                  ),
                ChannelPlatform.whatsapp =>
                  l10n.channelsDeliveryWhatsAppMsgLabel(
                    delivery.platformMessageId,
                  ),
                ChannelPlatform.teams => l10n.channelsDeliveryTeamsMsgLabel(
                  delivery.platformMessageId,
                ),
                ChannelPlatform.unknown || null =>
                  l10n.channelsDeliveryGenericMsgLabel(
                    delivery.platformMessageId,
                  ),
              },
              style: workspaceMonoStyle.copyWith(color: palette.textMuted),
            ),
          ],
          if (delivery.lastAttemptAt != null) ...[
            const SizedBox(height: 4),
            Text(
              l10n.channelsDeliveryLastAttemptLabel(
                formatWorkspaceUtc(l10n, delivery.lastAttemptAt!),
              ),
              style: TextStyle(
                fontSize: 12,
                color: palette.textMuted,
                fontFeatures: workspaceTabularFigures,
              ),
            ),
          ] else if (delivery.createdAt != null) ...[
            const SizedBox(height: 4),
            Text(
              l10n.channelsDeliveryCreatedAtLabel(
                formatWorkspaceUtc(l10n, delivery.createdAt!),
              ),
              style: TextStyle(
                fontSize: 12,
                color: palette.textMuted,
                fontFeatures: workspaceTabularFigures,
              ),
            ),
          ],
          if (delivery.nextAttemptAt != null &&
              (delivery.status == ChannelDeliveryStatus.queued ||
                  delivery.status == ChannelDeliveryStatus.deferred)) ...[
            const SizedBox(height: 2),
            Text(
              l10n.channelsDeliveryNextAttemptLabel(
                formatWorkspaceUtc(l10n, delivery.nextAttemptAt!),
              ),
              style: TextStyle(
                fontSize: 12,
                color: palette.textMuted,
                fontFeatures: workspaceTabularFigures,
              ),
            ),
          ],
        ],
      ),
    );
  }
}

/// Dialog creating an owner-only Slack Socket Mode or Telegram long-polling DM
/// binding with write-only sealed credentials and explicit platform-custody
/// consent.
class CreateChannelBindingDialog extends StatefulWidget {
  const CreateChannelBindingDialog({
    super.key,
    required this.apiClient,
    this.onReloadRequested,
  });

  final TuringApi apiClient;
  final VoidCallback? onReloadRequested;

  @override
  State<CreateChannelBindingDialog> createState() =>
      _CreateChannelBindingDialogState();
}

class _CreateChannelBindingDialogState
    extends State<CreateChannelBindingDialog> {
  ChannelPlatform _platform = ChannelPlatform.slack;
  final TextEditingController _displayName = TextEditingController();
  final TextEditingController _workspaceId = TextEditingController();
  final TextEditingController _ownerUserId = TextEditingController();
  final TextEditingController _dmChannelId = TextEditingController();
  final TextEditingController _sessionId = TextEditingController();
  final TextEditingController _appToken = TextEditingController();
  final TextEditingController _botToken = TextEditingController();
  final TextEditingController _signingSecret = TextEditingController();
  bool _allowPointerFallback = true;
  bool _consented = false;
  bool _saving = false;
  String? _error;

  bool get _isTelegram => _platform == ChannelPlatform.telegram;
  bool get _isWhatsApp => _platform == ChannelPlatform.whatsapp;
  bool get _isTeams => _platform == ChannelPlatform.teams;
  bool get _isSlack => _platform == ChannelPlatform.slack;

  void _clearSecrets() {
    _appToken.clear();
    _botToken.clear();
    _signingSecret.clear();
  }

  void _selectPlatform(ChannelPlatform next) {
    if (_saving || next == _platform) return;
    _workspaceId.clear();
    _ownerUserId.clear();
    _dmChannelId.clear();
    _clearSecrets();
    setState(() {
      _platform = next;
      _consented = false;
      _error = null;
    });
  }

  @override
  void dispose() {
    _clearSecrets();
    _displayName.dispose();
    _workspaceId.dispose();
    _ownerUserId.dispose();
    _dmChannelId.dispose();
    _sessionId.dispose();
    _appToken.dispose();
    _botToken.dispose();
    _signingSecret.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    if (_saving || !_consented) return;
    final l10n = AppLocalizations.of(context);
    final displayName = _displayName.text.trim();
    var workspaceId = _isTelegram
        ? _telegramWorkspaceId
        : _workspaceId.text.trim();
    var ownerUserId = _ownerUserId.text.trim();
    var dmChannelId = _isWhatsApp ? ownerUserId : _dmChannelId.text.trim();
    final sessionId = _sessionId.text.trim();
    var appToken = (_isTelegram || _isWhatsApp) ? '' : _appToken.text.trim();
    final botToken = _botToken.text.trim();
    final signingSecret = (_isTelegram || _isTeams)
        ? ''
        : _signingSecret.text.trim();

    if (displayName.isEmpty ||
        displayName.runes.length > _maxBindingNameRunes) {
      setState(() => _error = l10n.channelsDisplayNameInvalidError);
      return;
    }

    if (_isTelegram) {
      if (!_isPositiveTelegramId(ownerUserId)) {
        setState(() => _error = l10n.channelsTelegramOwnerUserIdInvalidError);
        return;
      }
      if (!_isPositiveTelegramId(dmChannelId)) {
        setState(() => _error = l10n.channelsTelegramDmChannelIdInvalidError);
        return;
      }
      if (ownerUserId != dmChannelId) {
        setState(() => _error = l10n.channelsTelegramIdMismatchError);
        return;
      }
      if (!_isValidTelegramBotToken(botToken)) {
        setState(() => _error = l10n.channelsTelegramBotTokenInvalidError);
        return;
      }
    } else if (_isWhatsApp) {
      if (!_whatsAppPhoneNumberIdPattern.hasMatch(workspaceId)) {
        setState(() => _error = l10n.channelsWhatsAppPhoneNumberIdInvalidError);
        return;
      }
      if (!_whatsAppWaIdPattern.hasMatch(ownerUserId)) {
        setState(() => _error = l10n.channelsWhatsAppOwnerWaIdInvalidError);
        return;
      }
      if (!_isValidWhatsAppAccessToken(botToken)) {
        setState(() => _error = l10n.channelsWhatsAppAccessTokenInvalidError);
        return;
      }
      if (!_isValidWhatsAppAppSecret(signingSecret)) {
        setState(() => _error = l10n.channelsWhatsAppAppSecretInvalidError);
        return;
      }
    } else if (_isTeams) {
      workspaceId = workspaceId.toLowerCase();
      ownerUserId = ownerUserId.toLowerCase();
      appToken = appToken.toLowerCase();
      if (!_uuidPattern.hasMatch(workspaceId)) {
        setState(() => _error = l10n.channelsTeamsTenantIdInvalidError);
        return;
      }
      if (!_uuidPattern.hasMatch(ownerUserId)) {
        setState(() => _error = l10n.channelsTeamsOwnerAadInvalidError);
        return;
      }
      if (!_isValidTeamsConversationId(dmChannelId)) {
        setState(() => _error = l10n.channelsTeamsConversationIdInvalidError);
        return;
      }
      if (!_uuidPattern.hasMatch(appToken)) {
        setState(() => _error = l10n.channelsTeamsAppIdInvalidError);
        return;
      }
      if (!_isValidTeamsClientSecret(botToken)) {
        setState(() => _error = l10n.channelsTeamsClientSecretInvalidError);
        return;
      }
    } else {
      if (!_slackWorkspaceIdPattern.hasMatch(workspaceId)) {
        setState(() => _error = l10n.channelsWorkspaceIdInvalidError);
        return;
      }
      if (!_slackUserIdPattern.hasMatch(ownerUserId)) {
        setState(() => _error = l10n.channelsOwnerUserIdInvalidError);
        return;
      }
      if (!_slackDmChannelIdPattern.hasMatch(dmChannelId)) {
        setState(() => _error = l10n.channelsDmChannelIdInvalidError);
        return;
      }
      if (!_isValidSlackToken(appToken, 'xapp-')) {
        setState(() => _error = l10n.channelsAppTokenInvalidError);
        return;
      }
      if (!_isValidSlackToken(botToken, 'xoxb-')) {
        setState(() => _error = l10n.channelsBotTokenInvalidError);
        return;
      }
      if (!_isValidSigningSecret(signingSecret)) {
        setState(() => _error = l10n.channelsSigningSecretInvalidError);
        return;
      }
    }

    setState(() {
      _saving = true;
      _error = null;
    });
    try {
      final created = await widget.apiClient.createChannelBinding(
        platform: _platform,
        displayName: displayName,
        workspaceId: workspaceId,
        ownerUserId: ownerUserId,
        dmChannelId: dmChannelId,
        sessionId: sessionId,
        appToken: appToken,
        botToken: botToken,
        signingSecret: signingSecret,
        consentAcknowledged: _consented,
        disablePointerFallback: !_allowPointerFallback,
      );
      _clearSecrets();
      if (!mounted) return;
      Navigator.of(context).pop(created);
    } catch (error) {
      _clearSecrets();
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
        title: Text(l10n.channelsCreateDialogTitle),
        content: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 500),
          child: SingleChildScrollView(
            child: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  l10n.channelsCreatePlatformLabel,
                  style: TextStyle(
                    fontSize: 12,
                    fontWeight: FontWeight.w600,
                    color: palette.textMuted,
                  ),
                ),
                const SizedBox(height: 6),
                Wrap(
                  spacing: 6,
                  runSpacing: 6,
                  children: [
                    WorkspaceChoicePill(
                      key: const Key('channelsCreatePlatform-slack'),
                      label: localizedChannelPlatformLabel(
                        l10n,
                        ChannelPlatform.slack,
                      ),
                      selected: _isSlack,
                      palette: palette,
                      onTap: _saving
                          ? null
                          : () => _selectPlatform(ChannelPlatform.slack),
                    ),
                    WorkspaceChoicePill(
                      key: const Key('channelsCreatePlatform-telegram'),
                      label: localizedChannelPlatformLabel(
                        l10n,
                        ChannelPlatform.telegram,
                      ),
                      selected: _isTelegram,
                      palette: palette,
                      onTap: _saving
                          ? null
                          : () => _selectPlatform(ChannelPlatform.telegram),
                    ),
                    WorkspaceChoicePill(
                      key: const Key('channelsCreatePlatform-whatsapp'),
                      label: localizedChannelPlatformLabel(
                        l10n,
                        ChannelPlatform.whatsapp,
                      ),
                      selected: _isWhatsApp,
                      palette: palette,
                      onTap: _saving
                          ? null
                          : () => _selectPlatform(ChannelPlatform.whatsapp),
                    ),
                    WorkspaceChoicePill(
                      key: const Key('channelsCreatePlatform-teams'),
                      label: localizedChannelPlatformLabel(
                        l10n,
                        ChannelPlatform.teams,
                      ),
                      selected: _isTeams,
                      palette: palette,
                      onTap: _saving
                          ? null
                          : () => _selectPlatform(ChannelPlatform.teams),
                    ),
                  ],
                ),
                const SizedBox(height: 12),
                TextField(
                  key: const Key('channelsCreateDisplayName'),
                  controller: _displayName,
                  autofocus: true,
                  enabled: !_saving,
                  decoration: InputDecoration(
                    labelText: l10n.channelsDisplayNameLabel,
                    helperText: switch (_platform) {
                      ChannelPlatform.telegram =>
                        l10n.channelsTelegramDisplayNameHelper,
                      ChannelPlatform.whatsapp =>
                        l10n.channelsWhatsAppDisplayNameHelper,
                      ChannelPlatform.teams =>
                        l10n.channelsTeamsDisplayNameHelper,
                      ChannelPlatform.slack ||
                      ChannelPlatform.unknown => l10n.channelsDisplayNameHelper,
                    },
                  ),
                ),
                if (!_isTelegram) ...[
                  const SizedBox(height: 12),
                  TextField(
                    key: const Key('channelsCreateWorkspaceId'),
                    controller: _workspaceId,
                    enabled: !_saving,
                    autocorrect: false,
                    enableSuggestions: false,
                    style: workspaceMonoStyle.copyWith(color: palette.text),
                    decoration: InputDecoration(
                      labelText: switch (_platform) {
                        ChannelPlatform.whatsapp =>
                          l10n.channelsWhatsAppPhoneNumberIdInputLabel,
                        ChannelPlatform.teams =>
                          l10n.channelsTeamsTenantIdInputLabel,
                        _ => l10n.channelsWorkspaceIdLabel,
                      },
                      helperText: switch (_platform) {
                        ChannelPlatform.whatsapp =>
                          l10n.channelsWhatsAppPhoneNumberIdInputHelper,
                        ChannelPlatform.teams =>
                          l10n.channelsTeamsTenantIdInputHelper,
                        _ => l10n.channelsWorkspaceIdHelper,
                      },
                      helperMaxLines: 2,
                    ),
                  ),
                ],
                const SizedBox(height: 12),
                TextField(
                  key: const Key('channelsCreateOwnerUserId'),
                  controller: _ownerUserId,
                  enabled: !_saving,
                  autocorrect: false,
                  enableSuggestions: false,
                  style: workspaceMonoStyle.copyWith(color: palette.text),
                  decoration: InputDecoration(
                    labelText: switch (_platform) {
                      ChannelPlatform.telegram =>
                        l10n.channelsTelegramOwnerUserIdLabel,
                      ChannelPlatform.whatsapp =>
                        l10n.channelsWhatsAppOwnerWaIdInputLabel,
                      ChannelPlatform.teams =>
                        l10n.channelsTeamsOwnerAadInputLabel,
                      _ => l10n.channelsOwnerUserIdLabel,
                    },
                    helperText: switch (_platform) {
                      ChannelPlatform.telegram =>
                        l10n.channelsTelegramOwnerUserIdHelper,
                      ChannelPlatform.whatsapp =>
                        l10n.channelsWhatsAppOwnerWaIdInputHelper,
                      ChannelPlatform.teams =>
                        l10n.channelsTeamsOwnerAadInputHelper,
                      _ => l10n.channelsOwnerUserIdHelper,
                    },
                    helperMaxLines: 2,
                  ),
                ),
                if (!_isWhatsApp) ...[
                  const SizedBox(height: 12),
                  TextField(
                    key: const Key('channelsCreateDmChannelId'),
                    controller: _dmChannelId,
                    enabled: !_saving,
                    autocorrect: false,
                    enableSuggestions: false,
                    style: workspaceMonoStyle.copyWith(color: palette.text),
                    decoration: InputDecoration(
                      labelText: switch (_platform) {
                        ChannelPlatform.telegram =>
                          l10n.channelsTelegramDmChannelIdLabel,
                        ChannelPlatform.teams =>
                          l10n.channelsTeamsConversationIdInputLabel,
                        _ => l10n.channelsDmChannelIdLabel,
                      },
                      helperText: switch (_platform) {
                        ChannelPlatform.telegram =>
                          l10n.channelsTelegramDmChannelIdHelper,
                        ChannelPlatform.teams =>
                          l10n.channelsTeamsConversationIdInputHelper,
                        _ => l10n.channelsDmChannelIdHelper,
                      },
                      helperMaxLines: 2,
                    ),
                  ),
                ],
                const SizedBox(height: 12),
                TextField(
                  key: const Key('channelsCreateSessionId'),
                  controller: _sessionId,
                  enabled: !_saving,
                  autocorrect: false,
                  enableSuggestions: false,
                  style: workspaceMonoStyle.copyWith(color: palette.text),
                  decoration: InputDecoration(
                    labelText: l10n.channelsSessionIdLabel,
                    helperText: l10n.channelsSessionIdHelper,
                  ),
                ),
                if (_isSlack || _isTeams) ...[
                  const SizedBox(height: 12),
                  TextField(
                    key: const Key('channelsCreateAppToken'),
                    controller: _appToken,
                    obscureText: true,
                    autocorrect: false,
                    enableSuggestions: false,
                    enabled: !_saving,
                    decoration: InputDecoration(
                      labelText: _isTeams
                          ? l10n.channelsTeamsAppIdLabel
                          : l10n.channelsAppTokenLabel,
                      helperText: _isTeams
                          ? l10n.channelsTeamsAppIdHelper
                          : l10n.channelsAppTokenHelper,
                      helperMaxLines: 3,
                    ),
                  ),
                ],
                const SizedBox(height: 12),
                TextField(
                  key: const Key('channelsCreateBotToken'),
                  controller: _botToken,
                  obscureText: true,
                  autocorrect: false,
                  enableSuggestions: false,
                  enabled: !_saving,
                  decoration: InputDecoration(
                    labelText: switch (_platform) {
                      ChannelPlatform.telegram =>
                        l10n.channelsTelegramBotTokenLabel,
                      ChannelPlatform.whatsapp =>
                        l10n.channelsWhatsAppAccessTokenLabel,
                      ChannelPlatform.teams =>
                        l10n.channelsTeamsClientSecretLabel,
                      _ => l10n.channelsBotTokenLabel,
                    },
                    helperText: switch (_platform) {
                      ChannelPlatform.telegram =>
                        l10n.channelsTelegramBotTokenHelper,
                      ChannelPlatform.whatsapp =>
                        l10n.channelsWhatsAppAccessTokenHelper,
                      ChannelPlatform.teams =>
                        l10n.channelsTeamsClientSecretHelper,
                      _ => l10n.channelsBotTokenHelper,
                    },
                    helperMaxLines: 3,
                  ),
                ),
                if (_isSlack || _isWhatsApp) ...[
                  const SizedBox(height: 12),
                  TextField(
                    key: const Key('channelsCreateSigningSecret'),
                    controller: _signingSecret,
                    obscureText: true,
                    autocorrect: false,
                    enableSuggestions: false,
                    enabled: !_saving,
                    decoration: InputDecoration(
                      labelText: _isWhatsApp
                          ? l10n.channelsWhatsAppAppSecretLabel
                          : l10n.channelsSigningSecretLabel,
                      helperText: _isWhatsApp
                          ? l10n.channelsWhatsAppAppSecretHelper
                          : l10n.channelsSigningSecretHelper,
                      helperMaxLines: 3,
                    ),
                  ),
                ],
                const SizedBox(height: 12),
                CheckboxListTile(
                  key: const Key('channelsCreatePointerFallback'),
                  value: _allowPointerFallback,
                  onChanged: _saving
                      ? null
                      : (value) => setState(
                          () => _allowPointerFallback = value ?? true,
                        ),
                  controlAffinity: ListTileControlAffinity.leading,
                  contentPadding: EdgeInsets.zero,
                  dense: true,
                  title: Text(
                    switch (_platform) {
                      ChannelPlatform.telegram =>
                        l10n.channelsTelegramPointerFallbackCheckboxTitle,
                      ChannelPlatform.whatsapp =>
                        l10n.channelsWhatsAppPointerFallbackCheckboxTitle,
                      ChannelPlatform.teams =>
                        l10n.channelsTeamsPointerFallbackCheckboxTitle,
                      _ => l10n.channelsPointerFallbackCheckboxTitle,
                    },
                    style: TextStyle(fontSize: 12.5, color: palette.text),
                  ),
                  subtitle: Text(
                    l10n.channelsPointerFallbackCheckboxSubtitle,
                    style: TextStyle(fontSize: 12, color: palette.textMuted),
                  ),
                ),
                const SizedBox(height: 6),
                CheckboxListTile(
                  key: const Key('channelsCreateConsent'),
                  value: _consented,
                  onChanged: _saving
                      ? null
                      : (value) => setState(() => _consented = value ?? false),
                  controlAffinity: ListTileControlAffinity.leading,
                  contentPadding: EdgeInsets.zero,
                  title: Text(
                    switch (_platform) {
                      ChannelPlatform.telegram =>
                        l10n.channelsTelegramConsentCheckboxTitle,
                      ChannelPlatform.whatsapp =>
                        l10n.channelsWhatsAppConsentCheckboxTitle,
                      ChannelPlatform.teams =>
                        l10n.channelsTeamsConsentCheckboxTitle,
                      _ => l10n.channelsConsentCheckboxTitle,
                    },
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
            onPressed: _saving
                ? null
                : () {
                    _clearSecrets();
                    Navigator.of(context).pop();
                  },
            child: Text(l10n.channelsCancelAction),
          ),
          FilledButton(
            key: const Key('channelsCreateSubmit'),
            onPressed: _saving || !_consented ? null : _submit,
            child: Text(
              _saving
                  ? l10n.channelsCreatingSubmit
                  : l10n.channelsCreateSubmit,
            ),
          ),
        ],
      ),
    );
  }
}

/// Write-only token rotation dialog for an active channel binding.
class RotateChannelBindingTokensDialog extends StatefulWidget {
  const RotateChannelBindingTokensDialog({
    super.key,
    required this.apiClient,
    required this.binding,
    this.onReloadRequested,
  });

  final TuringApi apiClient;
  final ChannelBinding binding;
  final VoidCallback? onReloadRequested;

  @override
  State<RotateChannelBindingTokensDialog> createState() =>
      _RotateChannelBindingTokensDialogState();
}

class _RotateChannelBindingTokensDialogState
    extends State<RotateChannelBindingTokensDialog> {
  final TextEditingController _appToken = TextEditingController();
  final TextEditingController _botToken = TextEditingController();
  final TextEditingController _signingSecret = TextEditingController();
  bool _saving = false;
  String? _error;

  bool get _isTelegram => widget.binding.platform == ChannelPlatform.telegram;
  bool get _isWhatsApp => widget.binding.platform == ChannelPlatform.whatsapp;
  bool get _isTeams => widget.binding.platform == ChannelPlatform.teams;
  bool get _isSlack => widget.binding.platform == ChannelPlatform.slack;

  void _clearSecrets() {
    _appToken.clear();
    _botToken.clear();
    _signingSecret.clear();
  }

  @override
  void dispose() {
    _clearSecrets();
    _appToken.dispose();
    _botToken.dispose();
    _signingSecret.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    if (_saving) return;
    final l10n = AppLocalizations.of(context);
    var appToken = (_isTelegram || _isWhatsApp) ? '' : _appToken.text.trim();
    final botToken = _botToken.text.trim();
    final signingSecret = (_isTelegram || _isTeams)
        ? ''
        : _signingSecret.text.trim();

    if (_isTelegram) {
      if (botToken.isEmpty) {
        setState(() => _error = l10n.channelsRotateTelegramRequiresTokenError);
        return;
      }
      if (!_isValidTelegramBotToken(botToken)) {
        setState(() => _error = l10n.channelsTelegramBotTokenInvalidError);
        return;
      }
    } else if (_isWhatsApp) {
      if (botToken.isEmpty && signingSecret.isEmpty) {
        setState(() => _error = l10n.channelsRotateRequiresTokenError);
        return;
      }
      if (botToken.isNotEmpty && !_isValidWhatsAppAccessToken(botToken)) {
        setState(() => _error = l10n.channelsWhatsAppAccessTokenInvalidError);
        return;
      }
      if (signingSecret.isNotEmpty &&
          !_isValidWhatsAppAppSecret(signingSecret)) {
        setState(() => _error = l10n.channelsWhatsAppAppSecretInvalidError);
        return;
      }
    } else if (_isTeams) {
      if (appToken.isEmpty && botToken.isEmpty) {
        setState(() => _error = l10n.channelsRotateRequiresTokenError);
        return;
      }
      if (appToken.isNotEmpty) {
        appToken = appToken.toLowerCase();
        if (!_uuidPattern.hasMatch(appToken)) {
          setState(() => _error = l10n.channelsTeamsAppIdInvalidError);
          return;
        }
      }
      if (botToken.isNotEmpty && !_isValidTeamsClientSecret(botToken)) {
        setState(() => _error = l10n.channelsTeamsClientSecretInvalidError);
        return;
      }
    } else {
      if (appToken.isEmpty && botToken.isEmpty && signingSecret.isEmpty) {
        setState(() => _error = l10n.channelsRotateRequiresTokenError);
        return;
      }
      if (appToken.isNotEmpty && !_isValidSlackToken(appToken, 'xapp-')) {
        setState(() => _error = l10n.channelsAppTokenInvalidError);
        return;
      }
      if (botToken.isNotEmpty && !_isValidSlackToken(botToken, 'xoxb-')) {
        setState(() => _error = l10n.channelsBotTokenInvalidError);
        return;
      }
      if (!_isValidSigningSecret(signingSecret)) {
        setState(() => _error = l10n.channelsSigningSecretInvalidError);
        return;
      }
    }

    setState(() {
      _saving = true;
      _error = null;
    });
    try {
      final updated = await widget.apiClient.rotateChannelBindingTokens(
        bindingId: widget.binding.bindingId,
        appToken: appToken,
        botToken: botToken,
        signingSecret: signingSecret,
      );
      _clearSecrets();
      if (!mounted) return;
      Navigator.of(context).pop(updated);
    } catch (error) {
      _clearSecrets();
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
          _isTelegram
              ? l10n.channelsRotateTelegramDialogTitle(widget.binding.label)
              : l10n.channelsRotateDialogTitle(widget.binding.label),
        ),
        content: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 480),
          child: SingleChildScrollView(
            child: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  _isTelegram
                      ? l10n.channelsRotateTelegramDialogHelper
                      : l10n.channelsRotateDialogHelper,
                  style: TextStyle(
                    fontSize: 12.5,
                    height: 1.5,
                    color: palette.textMuted,
                  ),
                ),
                if (_isSlack || _isTeams) ...[
                  const SizedBox(height: 12),
                  TextField(
                    key: const Key('channelsRotateAppToken'),
                    controller: _appToken,
                    obscureText: true,
                    autocorrect: false,
                    enableSuggestions: false,
                    enabled: !_saving,
                    decoration: InputDecoration(
                      labelText: _isTeams
                          ? l10n.channelsRotateTeamsAppIdLabel
                          : l10n.channelsRotateAppTokenLabel,
                    ),
                  ),
                ],
                const SizedBox(height: 12),
                TextField(
                  key: const Key('channelsRotateBotToken'),
                  controller: _botToken,
                  obscureText: true,
                  autocorrect: false,
                  enableSuggestions: false,
                  enabled: !_saving,
                  decoration: InputDecoration(
                    labelText: switch (widget.binding.platform) {
                      ChannelPlatform.telegram =>
                        l10n.channelsRotateTelegramBotTokenLabel,
                      ChannelPlatform.whatsapp =>
                        l10n.channelsRotateWhatsAppAccessTokenLabel,
                      ChannelPlatform.teams =>
                        l10n.channelsRotateTeamsClientSecretLabel,
                      _ => l10n.channelsRotateBotTokenLabel,
                    },
                  ),
                ),
                if (_isSlack || _isWhatsApp) ...[
                  const SizedBox(height: 12),
                  TextField(
                    key: const Key('channelsRotateSigningSecret'),
                    controller: _signingSecret,
                    obscureText: true,
                    autocorrect: false,
                    enableSuggestions: false,
                    enabled: !_saving,
                    decoration: InputDecoration(
                      labelText: _isWhatsApp
                          ? l10n.channelsRotateWhatsAppAppSecretLabel
                          : l10n.channelsRotateSigningSecretLabel,
                    ),
                  ),
                ],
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
            onPressed: _saving
                ? null
                : () {
                    _clearSecrets();
                    Navigator.of(context).pop();
                  },
            child: Text(l10n.channelsCancelAction),
          ),
          FilledButton(
            key: const Key('channelsRotateSubmit'),
            onPressed: _saving ? null : _submit,
            child: Text(
              _saving
                  ? l10n.channelsRotatingSubmit
                  : l10n.channelsRotateSubmit,
            ),
          ),
        ],
      ),
    );
  }
}
