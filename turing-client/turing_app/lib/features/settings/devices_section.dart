import 'dart:async';
import 'dart:convert';

import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../models/device.dart';
import '../../networking/api_client.dart';
import '../../networking/tls_config.dart';

// Match orchestrator-go/internal/service/devices UTF-8 byte limits so
// multibyte/emoji input never passes UI validation only to fail with
// InvalidArgument on the server.
const int _maxDeviceDisplayNameBytes = 128;
const int _maxDeviceRevokeReasonBytes = 256;

/// Paired remote device management inside Settings (SEC-001): create one-time
/// pairing challenges, inspect paired devices (status, scopes, last seen), and
/// immediately revoke devices.
class DevicesSection extends StatefulWidget {
  const DevicesSection({
    super.key,
    required this.apiClient,
    this.backendUrl,
    this.tlsConfig,
  });

  final TuringApi apiClient;
  final String? backendUrl;
  final TuringTlsConfig? tlsConfig;

  @override
  State<DevicesSection> createState() => _DevicesSectionState();
}

class _DevicesSectionState extends State<DevicesSection> {
  late Future<List<PairedDevice>> _devicesFuture;
  bool _includeRevoked = true;
  final Set<String> _revokingIds = {};

  @override
  void initState() {
    super.initState();
    _devicesFuture = _loadDevices();
  }

  Future<List<PairedDevice>> _loadDevices() async {
    return widget.apiClient.listDevices(includeRevoked: _includeRevoked);
  }

  void _reload() {
    if (!mounted) return;
    setState(() {
      _devicesFuture = _loadDevices();
    });
  }

  Future<void> _openCreateChallengeDialog() async {
    await showDialog<void>(
      context: context,
      barrierDismissible: false,
      builder: (_) => _PairingChallengeDialog(
        apiClient: widget.apiClient,
        backendUrl: widget.backendUrl,
        tlsConfig: widget.tlsConfig,
      ),
    );
    _reload();
  }

  Future<void> _confirmAndRevoke(PairedDevice device) async {
    final reason = await showDialog<String>(
      context: context,
      builder: (_) => _RevokeDeviceDialog(displayName: device.displayName),
    );
    if (reason == null || !mounted) return;
    setState(() => _revokingIds.add(device.deviceId));
    try {
      await widget.apiClient.revokeDevice(
        deviceId: device.deviceId,
        reason: reason,
      );
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text('Revoked "${device.displayName}".')),
      );
    } catch (error) {
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text('Could not revoke device: $error')),
      );
    } finally {
      if (mounted) {
        setState(() => _revokingIds.remove(device.deviceId));
        _reload();
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    return Container(
      padding: const EdgeInsets.all(18),
      decoration: BoxDecoration(
        color: palette.surface,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: palette.border),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Wrap(
            spacing: 12,
            runSpacing: 8,
            crossAxisAlignment: WrapCrossAlignment.center,
            alignment: WrapAlignment.spaceBetween,
            children: [
              Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  Icon(Icons.devices_outlined, size: 16, color: palette.brand),
                  const SizedBox(width: 8),
                  Text(
                    'Paired devices',
                    style: TextStyle(
                      fontSize: 14.5,
                      fontWeight: FontWeight.w600,
                      color: palette.text,
                    ),
                  ),
                ],
              ),
              Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  IconButton(
                    tooltip: 'Refresh devices',
                    icon: const Icon(Icons.refresh, size: 18),
                    onPressed: _reload,
                  ),
                  OutlinedButton.icon(
                    onPressed: _openCreateChallengeDialog,
                    icon: const Icon(Icons.add_link, size: 16),
                    label: const Text('Pair device'),
                  ),
                ],
              ),
            ],
          ),
          const SizedBox(height: 6),
          Text(
            'Non-loopback clients authenticate with per-device Ed25519 keys '
            'and short-lived scoped tokens over TLS rather than sharing the '
            'loopback API key.',
            style: Theme.of(context).textTheme.bodySmall,
          ),
          const SizedBox(height: 10),
          Row(
            children: [
              Switch(
                value: _includeRevoked,
                onChanged: (value) {
                  setState(() {
                    _includeRevoked = value;
                    _devicesFuture = _loadDevices();
                  });
                },
              ),
              const SizedBox(width: 6),
              Text(
                'Show revoked devices',
                style: Theme.of(context).textTheme.bodySmall,
              ),
            ],
          ),
          const SizedBox(height: 8),
          FutureBuilder<List<PairedDevice>>(
            future: _devicesFuture,
            builder: (context, snapshot) {
              if (snapshot.connectionState != ConnectionState.done) {
                return const Padding(
                  padding: EdgeInsets.symmetric(vertical: 16),
                  child: Center(child: CircularProgressIndicator()),
                );
              }
              if (snapshot.hasError) {
                return Container(
                  padding: const EdgeInsets.all(12),
                  decoration: BoxDecoration(
                    color: palette.errorContainer,
                    borderRadius: BorderRadius.circular(8),
                  ),
                  child: Row(
                    children: [
                      Expanded(
                        child: Text(
                          'Could not load paired devices: ${snapshot.error}',
                          style: TextStyle(
                            fontSize: 12.5,
                            color: palette.onErrorContainer,
                          ),
                        ),
                      ),
                      TextButton(
                        onPressed: _reload,
                        child: const Text('Retry'),
                      ),
                    ],
                  ),
                );
              }
              final devices = snapshot.data ?? const <PairedDevice>[];
              if (devices.isEmpty) {
                return Padding(
                  padding: const EdgeInsets.symmetric(vertical: 12),
                  child: Text(
                    'No paired devices yet. Create a pairing challenge to '
                    'register a remote device.',
                    style: TextStyle(fontSize: 13, color: palette.textMuted),
                  ),
                );
              }
              return Column(
                children: [
                  for (var i = 0; i < devices.length; i++) ...[
                    if (i > 0) const Divider(height: 20),
                    _DeviceRow(
                      device: devices[i],
                      revoking: _revokingIds.contains(devices[i].deviceId),
                      onRevoke: () => _confirmAndRevoke(devices[i]),
                    ),
                  ],
                ],
              );
            },
          ),
        ],
      ),
    );
  }
}

class _DeviceRow extends StatelessWidget {
  const _DeviceRow({
    required this.device,
    required this.revoking,
    required this.onRevoke,
  });

  final PairedDevice device;
  final bool revoking;
  final VoidCallback onRevoke;

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    final statusLabel = switch (device.status) {
      DeviceStatus.active => 'Active',
      DeviceStatus.revoked => 'Revoked',
      DeviceStatus.unknown => 'Unknown',
    };
    final statusColor = device.isActive ? palette.brand : palette.danger;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Row(
          crossAxisAlignment: CrossAxisAlignment.center,
          children: [
            Expanded(
              child: Text(
                device.displayName,
                style: TextStyle(
                  fontSize: 14,
                  fontWeight: FontWeight.w600,
                  color: palette.text,
                ),
              ),
            ),
            Container(
              padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 3),
              decoration: BoxDecoration(
                color: statusColor.withValues(alpha: 0.14),
                borderRadius: BorderRadius.circular(999),
              ),
              child: Text(
                statusLabel,
                style: TextStyle(
                  fontSize: 11.5,
                  fontWeight: FontWeight.w600,
                  color: statusColor,
                ),
              ),
            ),
            if (device.isActive) ...[
              const SizedBox(width: 8),
              TextButton(
                onPressed: revoking ? null : onRevoke,
                child: Text(revoking ? 'Revoking...' : 'Revoke'),
              ),
            ],
          ],
        ),
        const SizedBox(height: 4),
        Text(
          'Key fingerprint: ${device.shortFingerprint}',
          style: TextStyle(
            fontSize: 12,
            fontFamily: 'monospace',
            color: palette.textMuted,
          ),
        ),
        const SizedBox(height: 4),
        Text(
          'Paired ${_formatTimestamp(device.createdAt)} · '
          'Last seen ${device.lastSeenAt == null ? 'never' : _formatTimestamp(device.lastSeenAt!)}',
          style: TextStyle(fontSize: 12, color: palette.textMuted),
        ),
        if (device.isRevoked && device.revokedAt != null) ...[
          const SizedBox(height: 2),
          Text(
            device.revokedReason.isEmpty
                ? 'Revoked ${_formatTimestamp(device.revokedAt!)}'
                : 'Revoked ${_formatTimestamp(device.revokedAt!)} — ${device.revokedReason}',
            style: TextStyle(fontSize: 12, color: palette.danger),
          ),
        ],
        if (device.scopes.isNotEmpty) ...[
          const SizedBox(height: 8),
          Wrap(
            spacing: 6,
            runSpacing: 6,
            children: [
              for (final scope in device.scopes)
                Container(
                  padding: const EdgeInsets.symmetric(
                    horizontal: 8,
                    vertical: 3,
                  ),
                  decoration: BoxDecoration(
                    color: palette.raised,
                    borderRadius: BorderRadius.circular(6),
                    border: Border.all(color: palette.border),
                  ),
                  child: Text(
                    scope.label,
                    style: TextStyle(fontSize: 11.5, color: palette.textMuted),
                  ),
                ),
            ],
          ),
        ],
      ],
    );
  }
}

class _RevokeDeviceDialog extends StatefulWidget {
  const _RevokeDeviceDialog({required this.displayName});

  final String displayName;

  @override
  State<_RevokeDeviceDialog> createState() => _RevokeDeviceDialogState();
}

class _RevokeDeviceDialogState extends State<_RevokeDeviceDialog> {
  final TextEditingController _reasonController = TextEditingController();

  @override
  void dispose() {
    _reasonController.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return AlertDialog(
      title: Text('Revoke "${widget.displayName}"?'),
      content: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          const Text(
            'Revoking this device immediately invalidates every active '
            'token issued to it and permanently blocks its Ed25519 key '
            'from refreshing. To reconnect later, pair it again with a '
            'new key.',
          ),
          const SizedBox(height: 12),
          TextField(
            controller: _reasonController,
            decoration: const InputDecoration(
              labelText: 'Reason (optional)',
              hintText: 'Lost device, rotated hardware, etc.',
            ),
            inputFormatters: const [
              _Utf8ByteLengthLimitingFormatter(_maxDeviceRevokeReasonBytes),
            ],
          ),
        ],
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.of(context).pop(null),
          child: const Text('Cancel'),
        ),
        FilledButton(
          onPressed: () =>
              Navigator.of(context).pop(_reasonController.text.trim()),
          child: const Text('Revoke'),
        ),
      ],
    );
  }
}

class _PairingChallengeDialog extends StatefulWidget {
  const _PairingChallengeDialog({
    required this.apiClient,
    this.backendUrl,
    this.tlsConfig,
  });

  final TuringApi apiClient;
  final String? backendUrl;
  final TuringTlsConfig? tlsConfig;

  @override
  State<_PairingChallengeDialog> createState() =>
      _PairingChallengeDialogState();
}

class _PairingChallengeDialogState extends State<_PairingChallengeDialog> {
  final TextEditingController _displayName = TextEditingController();
  final Set<DeviceScope> _selectedScopes = {...DeviceScope.defaults};
  int _ttlSeconds = 300;
  bool _creating = false;
  String? _error;
  DevicePairingChallenge? _challenge;

  @override
  void dispose() {
    _displayName.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    if (_creating || _selectedScopes.isEmpty) return;
    setState(() {
      _creating = true;
      _error = null;
    });
    try {
      final challenge = await widget.apiClient.createPairingChallenge(
        displayName: _displayName.text.trim(),
        scopes: DeviceScope.assignable
            .where(_selectedScopes.contains)
            .toList(growable: false),
        ttlSeconds: _ttlSeconds,
      );
      if (!mounted) return;
      setState(() => _challenge = challenge);
    } catch (error) {
      if (!mounted) return;
      setState(() => _error = 'Could not create pairing challenge: $error');
    } finally {
      if (mounted) setState(() => _creating = false);
    }
  }

  Future<void> _copy(String label, String value) async {
    await Clipboard.setData(ClipboardData(text: value));
    if (!mounted) return;
    ScaffoldMessenger.of(
      context,
    ).showSnackBar(SnackBar(content: Text('Copied $label.')));
  }

  @override
  Widget build(BuildContext context) {
    final challenge = _challenge;
    if (challenge != null) {
      return AlertDialog(
        title: const Text('Pairing challenge ready'),
        content: SingleChildScrollView(
          child: SizedBox(
            width: 440,
            child: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                const Text(
                  'Transfer this one-time pairing code to the remote device '
                  'before it expires. The code is shown once and invalidated '
                  'as soon as pairing completes.',
                ),
                const SizedBox(height: 14),
                _CopyableCredentialRow(
                  label: 'Challenge ID',
                  value: challenge.challengeId,
                  onCopy: () => _copy('challenge ID', challenge.challengeId),
                ),
                const SizedBox(height: 10),
                _CopyableCredentialRow(
                  label: 'Pairing code',
                  value: challenge.pairingCode,
                  onCopy: () => _copy('pairing code', challenge.pairingCode),
                ),
                const SizedBox(height: 10),
                _CopyableCredentialRow(
                  label: 'Challenge nonce',
                  value: challenge.challengeNonceBase64Url,
                  onCopy: () => _copy(
                    'challenge nonce',
                    challenge.challengeNonceBase64Url,
                  ),
                ),
                const SizedBox(height: 12),
                OutlinedButton.icon(
                  key: const Key('copy-pairing-bundle'),
                  onPressed: () {
                    final rawUrl = widget.backendUrl?.trim() ?? '';
                    final parsedUrl = rawUrl.isEmpty
                        ? null
                        : Uri.tryParse(rawUrl);
                    final shareableUrl =
                        parsedUrl != null &&
                            parsedUrl.host.isNotEmpty &&
                            !TuringTlsConfig.isLoopbackHost(parsedUrl.host)
                        ? rawUrl
                        : null;
                    final bundle = DevicePairingBundle(
                      backendUrl: shareableUrl,
                      challengeId: challenge.challengeId,
                      pairingCode: challenge.pairingCode,
                      challengeNonce: challenge.challengeNonce,
                      displayName: challenge.displayName.isEmpty
                          ? null
                          : challenge.displayName,
                      tlsCaPem: widget.tlsConfig?.trustedCaPem,
                      tlsFingerprintSha256:
                          widget.tlsConfig?.certificateFingerprintSha256,
                    );
                    unawaited(_copy('pairing bundle', bundle.toJsonString()));
                  },
                  icon: const Icon(Icons.copy_all_outlined, size: 16),
                  label: const Text('Copy pairing bundle'),
                ),
                if (_isLoopbackBackendUrl(widget.backendUrl)) ...[
                  const SizedBox(height: 6),
                  Text(
                    'Loopback URL omitted from bundle — enter your hub\'s '
                    'reachable HTTPS address on the remote device.',
                    style: Theme.of(context).textTheme.bodySmall,
                  ),
                ],
                const SizedBox(height: 12),
                Text(
                  'Expires ${_formatTimestamp(challenge.expiresAt)}',
                  style: Theme.of(context).textTheme.bodySmall,
                ),
              ],
            ),
          ),
        ),
        actions: [
          FilledButton(
            onPressed: () => Navigator.of(context).pop(),
            child: const Text('Done'),
          ),
        ],
      );
    }

    return AlertDialog(
      title: const Text('Create pairing challenge'),
      content: SingleChildScrollView(
        child: SizedBox(
          width: 440,
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              TextField(
                controller: _displayName,
                decoration: const InputDecoration(
                  labelText: 'Device name (optional)',
                  hintText: 'MacBook Air, iPad, etc.',
                ),
                inputFormatters: const [
                  _Utf8ByteLengthLimitingFormatter(_maxDeviceDisplayNameBytes),
                ],
              ),
              const SizedBox(height: 8),
              Row(
                children: [
                  Expanded(
                    child: Text(
                      'Expires in',
                      style: Theme.of(context).textTheme.titleSmall,
                    ),
                  ),
                  DropdownButton<int>(
                    value: _ttlSeconds,
                    items: const [
                      DropdownMenuItem(value: 60, child: Text('1 minute')),
                      DropdownMenuItem(value: 300, child: Text('5 minutes')),
                      DropdownMenuItem(value: 900, child: Text('15 minutes')),
                    ],
                    onChanged: _creating
                        ? null
                        : (value) {
                            if (value != null) {
                              setState(() => _ttlSeconds = value);
                            }
                          },
                  ),
                ],
              ),
              const SizedBox(height: 10),
              Text('Scopes', style: Theme.of(context).textTheme.titleSmall),
              const SizedBox(height: 4),
              for (final scope in DeviceScope.assignable)
                CheckboxListTile(
                  dense: true,
                  contentPadding: EdgeInsets.zero,
                  value: _selectedScopes.contains(scope),
                  title: Text(scope.label),
                  subtitle: Text(scope.description),
                  onChanged: _creating
                      ? null
                      : (checked) {
                          setState(() {
                            if (checked == true) {
                              _selectedScopes.add(scope);
                            } else {
                              _selectedScopes.remove(scope);
                            }
                          });
                        },
                ),
              if (_error != null) ...[
                const SizedBox(height: 8),
                Text(
                  _error!,
                  style: TextStyle(
                    fontSize: 12.5,
                    color: Theme.of(context).colorScheme.error,
                  ),
                ),
              ],
            ],
          ),
        ),
      ),
      actions: [
        TextButton(
          onPressed: _creating ? null : () => Navigator.of(context).pop(),
          child: const Text('Cancel'),
        ),
        FilledButton(
          onPressed: _creating || _selectedScopes.isEmpty ? null : _submit,
          child: Text(_creating ? 'Creating...' : 'Create challenge'),
        ),
      ],
    );
  }
}

class _CopyableCredentialRow extends StatelessWidget {
  const _CopyableCredentialRow({
    required this.label,
    required this.value,
    required this.onCopy,
  });

  final String label;
  final String value;
  final VoidCallback onCopy;

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(label, style: Theme.of(context).textTheme.labelMedium),
        const SizedBox(height: 4),
        Container(
          padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 8),
          decoration: BoxDecoration(
            color: palette.raised,
            borderRadius: BorderRadius.circular(8),
            border: Border.all(color: palette.border),
          ),
          child: Row(
            children: [
              Expanded(
                child: SelectableText(
                  value,
                  style: TextStyle(
                    fontSize: 12,
                    fontFamily: 'monospace',
                    color: palette.text,
                  ),
                ),
              ),
              IconButton(
                tooltip: 'Copy $label',
                icon: const Icon(Icons.copy, size: 16),
                onPressed: onCopy,
              ),
            ],
          ),
        ),
      ],
    );
  }
}

class _Utf8ByteLengthLimitingFormatter extends TextInputFormatter {
  const _Utf8ByteLengthLimitingFormatter(this.maxBytes);

  final int maxBytes;

  @override
  TextEditingValue formatEditUpdate(
    TextEditingValue oldValue,
    TextEditingValue newValue,
  ) {
    if (utf8.encode(newValue.text).length <= maxBytes) {
      return newValue;
    }
    // Truncate on valid Unicode rune boundaries so multibyte characters and
    // emoji are never split mid-sequence.
    final buffer = StringBuffer();
    var usedBytes = 0;
    for (final rune in newValue.text.runes) {
      final char = String.fromCharCode(rune);
      final charBytes = utf8.encode(char).length;
      if (usedBytes + charBytes > maxBytes) break;
      buffer.write(char);
      usedBytes += charBytes;
    }
    final truncated = buffer.toString();
    return TextEditingValue(
      text: truncated,
      selection: TextSelection.collapsed(offset: truncated.length),
    );
  }
}

String _formatTimestamp(DateTime value) {
  final utc = value.toUtc();
  String two(int n) => n.toString().padLeft(2, '0');
  return '${utc.year}-${two(utc.month)}-${two(utc.day)} '
      '${two(utc.hour)}:${two(utc.minute)} UTC';
}

bool _isLoopbackBackendUrl(String? rawUrl) {
  if (rawUrl == null || rawUrl.trim().isEmpty) return false;
  final uri = Uri.tryParse(rawUrl.trim());
  if (uri == null || uri.host.isEmpty) return false;
  return TuringTlsConfig.isLoopbackHost(uri.host);
}
