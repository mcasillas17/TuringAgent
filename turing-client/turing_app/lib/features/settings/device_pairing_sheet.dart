import 'dart:async';
import 'dart:convert';

import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../models/device.dart';
import '../../networking/api_client.dart';
import '../../networking/auth_storage.dart';
import '../../networking/device_auth_controller.dart';
import '../../networking/tls_config.dart';

const int _maxPairingDeviceNameBytes = 128;

/// Opens the mobile-friendly SEC-001 **Pair this device** dialog and returns
/// the issued [PairedDeviceCredential] when pairing completes, or `null` if
/// cancelled.
Future<PairedDeviceCredential?> showDevicePairingDialog(
  BuildContext context, {
  required ClientAuthStorage authStorage,
  String initialBackendUrl = '',
  TuringTlsConfig? initialTlsConfig,
  PairingApiFactory? apiFactory,
}) {
  return showDialog<PairedDeviceCredential>(
    context: context,
    barrierDismissible: false,
    builder: (_) => DevicePairingDialog(
      authStorage: authStorage,
      initialBackendUrl: initialBackendUrl,
      initialTlsConfig: initialTlsConfig,
      apiFactory: apiFactory,
    ),
  );
}

/// Interactive SEC-001 device pairing dialog: accepts a pasted JSON pairing
/// bundle or manual entry of hub URL, challenge ID, pairing code, nonce,
/// display name, and optional server TLS CA PEM / SHA-256 fingerprint pin.
class DevicePairingDialog extends StatefulWidget {
  const DevicePairingDialog({
    super.key,
    required this.authStorage,
    this.initialBackendUrl = '',
    this.initialTlsConfig,
    this.apiFactory,
  });

  final ClientAuthStorage authStorage;
  final String initialBackendUrl;
  final TuringTlsConfig? initialTlsConfig;
  final PairingApiFactory? apiFactory;

  @override
  State<DevicePairingDialog> createState() => _DevicePairingDialogState();
}

class _DevicePairingDialogState extends State<DevicePairingDialog> {
  final TextEditingController _bundle = TextEditingController();
  late final TextEditingController _backendUrl;
  final TextEditingController _displayName = TextEditingController();
  final TextEditingController _challengeId = TextEditingController();
  final TextEditingController _pairingCode = TextEditingController();
  final TextEditingController _challengeNonce = TextEditingController();
  late final TextEditingController _tlsFingerprint;
  late final TextEditingController _tlsCaPem;

  bool _obscureCode = true;
  bool _tlsExpanded = false;
  bool _pairing = false;
  String? _error;
  String? _bundleFeedback;

  @override
  void initState() {
    super.initState();
    _backendUrl = TextEditingController(text: widget.initialBackendUrl);
    _tlsFingerprint = TextEditingController(
      text: widget.initialTlsConfig?.certificateFingerprintSha256 ?? '',
    );
    _tlsCaPem = TextEditingController(
      text: widget.initialTlsConfig?.trustedCaPem ?? '',
    );
    _tlsExpanded =
        _tlsFingerprint.text.trim().isNotEmpty ||
        _tlsCaPem.text.trim().isNotEmpty;
  }

  @override
  void dispose() {
    _bundle.dispose();
    _backendUrl.dispose();
    _displayName.dispose();
    _challengeId.dispose();
    _pairingCode.dispose();
    _challengeNonce.dispose();
    _tlsFingerprint.dispose();
    _tlsCaPem.dispose();
    super.dispose();
  }

  void _applyBundle() {
    final raw = _bundle.text.trim();
    if (raw.isEmpty) {
      setState(() {
        _error = 'Paste a JSON pairing bundle from your hub first.';
        _bundleFeedback = null;
      });
      return;
    }
    try {
      final parsed = DevicePairingBundle.parseJsonString(raw);
      setState(() {
        if (parsed.backendUrl != null) {
          final bundleUri = Uri.tryParse(parsed.backendUrl!);
          final isBundleLoopback =
              bundleUri != null &&
              TuringTlsConfig.isLoopbackHost(bundleUri.host);
          // Never overwrite an already-typed remote URL with a desktop
          // loopback address from the bundle.
          if (!isBundleLoopback || _backendUrl.text.trim().isEmpty) {
            _backendUrl.text = parsed.backendUrl!;
          }
        }
        _challengeId.text = parsed.challengeId;
        _pairingCode.text = parsed.pairingCode;
        _challengeNonce.text = parsed.challengeNonceBase64Url;
        if (parsed.displayName != null && _displayName.text.trim().isEmpty) {
          _displayName.text = parsed.displayName!;
        }
        if (parsed.tlsFingerprintSha256 != null) {
          _tlsFingerprint.text = parsed.tlsFingerprintSha256!;
          _tlsExpanded = true;
        }
        if (parsed.tlsCaPem != null) {
          _tlsCaPem.text = parsed.tlsCaPem!;
          _tlsExpanded = true;
        }
        _error = null;
        _bundleFeedback = 'Pairing bundle loaded. Review and tap Pair device.';
      });
    } on FormatException catch (error) {
      setState(() {
        _error = error.message;
        _bundleFeedback = null;
      });
    }
  }

  Future<void> _submit() async {
    if (_pairing) return;
    setState(() {
      _pairing = true;
      _error = null;
    });
    try {
      final nonce = DevicePairingBundle.decodeNonceBase64Url(
        _challengeNonce.text,
      );
      final tlsConfig = TuringTlsConfig.parseAndValidate(
        trustedCaPem: _tlsCaPem.text,
        certificateFingerprintSha256: _tlsFingerprint.text,
      );
      final credential = await DeviceAuthController.pairThisDevice(
        backendUrl: _backendUrl.text,
        challengeId: _challengeId.text,
        pairingCode: _pairingCode.text,
        challengeNonce: nonce,
        displayName: _displayName.text,
        authStorage: widget.authStorage,
        tlsConfig: tlsConfig,
        apiFactory: widget.apiFactory,
      );
      if (!mounted) return;
      Navigator.of(context).pop(credential);
    } on FormatException catch (error) {
      if (!mounted) return;
      setState(() => _error = error.message);
    } on TuringApiException catch (error) {
      if (!mounted) return;
      setState(() => _error = _describePairingError(error));
    } catch (error) {
      if (!mounted) return;
      setState(() => _error = 'Could not pair this device: $error');
    } finally {
      if (mounted) setState(() => _pairing = false);
    }
  }

  static String _describePairingError(TuringApiException error) {
    return switch (error.code) {
      'unauthenticated' =>
        'Pairing verification failed. Check that the code has not expired or '
            'already been used, and create a fresh challenge on your hub.',
      'invalid_argument' =>
        'Invalid pairing input: ${error.message}. Make sure the device name '
            'and challenge ID are filled in.',
      'unavailable' || 'deadline_exceeded' =>
        'Could not reach the hub over TLS. Check the URL, network '
            'reachability, and server TLS certificate settings.',
      _ => 'Pairing failed: ${error.message}',
    };
  }

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    final viewportWidth = MediaQuery.sizeOf(context).width;
    final dialogWidth = viewportWidth < 520 ? viewportWidth - 48 : 480.0;

    return AlertDialog(
      insetPadding: const EdgeInsets.symmetric(horizontal: 16, vertical: 16),
      title: Row(
        children: [
          Icon(Icons.phonelink_lock_outlined, size: 20, color: palette.brand),
          const SizedBox(width: 8),
          const Expanded(child: Text('Pair this device')),
        ],
      ),
      content: SingleChildScrollView(
        child: SizedBox(
          width: dialogWidth,
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Text(
                'Generate a fresh Ed25519 identity on this device and pair it '
                'using a one-time challenge from your desktop hub '
                '(Settings → Paired devices).',
                style: Theme.of(context).textTheme.bodySmall,
              ),
              const SizedBox(height: 14),
              Container(
                padding: const EdgeInsets.all(12),
                decoration: BoxDecoration(
                  color: palette.raised,
                  borderRadius: BorderRadius.circular(10),
                  border: Border.all(color: palette.border),
                ),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    Text(
                      'Quick fill from pairing bundle',
                      style: Theme.of(context).textTheme.titleSmall,
                    ),
                    const SizedBox(height: 6),
                    TextField(
                      key: const Key('pair-bundle-input'),
                      controller: _bundle,
                      enabled: !_pairing,
                      minLines: 2,
                      maxLines: 3,
                      decoration: const InputDecoration(
                        hintText: '{"v":1,"challengeId":...}',
                      ),
                    ),
                    const SizedBox(height: 8),
                    Align(
                      alignment: Alignment.centerLeft,
                      child: OutlinedButton.icon(
                        key: const Key('pair-apply-bundle'),
                        onPressed: _pairing ? null : _applyBundle,
                        icon: const Icon(Icons.paste_outlined, size: 15),
                        label: const Text('Apply bundle'),
                      ),
                    ),
                    if (_bundleFeedback != null) ...[
                      const SizedBox(height: 6),
                      Text(
                        _bundleFeedback!,
                        style: TextStyle(fontSize: 12, color: palette.success),
                      ),
                    ],
                  ],
                ),
              ),
              const SizedBox(height: 14),
              TextField(
                key: const Key('pair-hub-url'),
                controller: _backendUrl,
                enabled: !_pairing,
                keyboardType: TextInputType.url,
                decoration: const InputDecoration(
                  labelText: 'Hub URL',
                  hintText: 'https://turing.example:3000',
                ),
              ),
              const SizedBox(height: 10),
              TextField(
                key: const Key('pair-device-name'),
                controller: _displayName,
                enabled: !_pairing,
                decoration: const InputDecoration(
                  labelText: 'Device name',
                  hintText: 'My iPhone, Pixel 9, etc.',
                ),
                inputFormatters: const [
                  _Utf8ByteLengthFormatter(_maxPairingDeviceNameBytes),
                ],
              ),
              const SizedBox(height: 10),
              TextField(
                key: const Key('pair-challenge-id'),
                controller: _challengeId,
                enabled: !_pairing,
                decoration: const InputDecoration(
                  labelText: 'Challenge ID',
                  hintText: 'dch_...',
                ),
              ),
              const SizedBox(height: 10),
              TextField(
                key: const Key('pair-pairing-code'),
                controller: _pairingCode,
                enabled: !_pairing,
                obscureText: _obscureCode,
                decoration: InputDecoration(
                  labelText: 'Pairing code',
                  hintText: 'tpc_...',
                  suffixIcon: IconButton(
                    tooltip: _obscureCode
                        ? 'Show pairing code'
                        : 'Hide pairing code',
                    icon: Icon(
                      _obscureCode
                          ? Icons.visibility_outlined
                          : Icons.visibility_off_outlined,
                      size: 18,
                    ),
                    onPressed: () =>
                        setState(() => _obscureCode = !_obscureCode),
                  ),
                ),
              ),
              const SizedBox(height: 10),
              TextField(
                key: const Key('pair-challenge-nonce'),
                controller: _challengeNonce,
                enabled: !_pairing,
                decoration: const InputDecoration(
                  labelText: 'Challenge nonce (base64url)',
                ),
              ),
              const SizedBox(height: 10),
              Material(
                type: MaterialType.transparency,
                child: ExpansionTile(
                  key: const Key('pair-tls-expansion'),
                  tilePadding: EdgeInsets.zero,
                  initiallyExpanded: _tlsExpanded,
                  onExpansionChanged: (expanded) =>
                      setState(() => _tlsExpanded = expanded),
                  leading: Icon(
                    Icons.verified_user_outlined,
                    size: 17,
                    color: palette.cyan,
                  ),
                  title: Text(
                    'Server TLS certificate (optional)',
                    style: Theme.of(context).textTheme.titleSmall,
                  ),
                  children: [
                    const SizedBox(height: 6),
                    Text(
                      'For a home hub using a private CA or self-signed TLS '
                      'certificate, pin its SHA-256 fingerprint or paste its '
                      'CA PEM. Verification is never disabled.',
                      style: Theme.of(context).textTheme.bodySmall,
                    ),
                    const SizedBox(height: 10),
                    TextField(
                      key: const Key('pair-tls-fingerprint'),
                      controller: _tlsFingerprint,
                      enabled: !_pairing,
                      decoration: const InputDecoration(
                        labelText: 'Certificate SHA-256 fingerprint',
                        hintText: 'sha256:aa:bb:cc:...',
                      ),
                    ),
                    const SizedBox(height: 10),
                    TextField(
                      key: const Key('pair-tls-ca-pem'),
                      controller: _tlsCaPem,
                      enabled: !_pairing,
                      minLines: 3,
                      maxLines: 5,
                      decoration: const InputDecoration(
                        labelText: 'Trusted server CA PEM',
                        hintText: '-----BEGIN CERTIFICATE-----',
                      ),
                    ),
                    const SizedBox(height: 8),
                  ],
                ),
              ),
              if (_error != null) ...[
                const SizedBox(height: 10),
                Container(
                  padding: const EdgeInsets.all(10),
                  decoration: BoxDecoration(
                    color: palette.errorContainer,
                    borderRadius: BorderRadius.circular(8),
                    border: Border.all(
                      color: palette.danger.withValues(alpha: 0.45),
                    ),
                  ),
                  child: Text(
                    _error!,
                    style: TextStyle(
                      fontSize: 12.5,
                      color: palette.onErrorContainer,
                    ),
                  ),
                ),
              ],
            ],
          ),
        ),
      ),
      actions: [
        TextButton(
          onPressed: _pairing ? null : () => Navigator.of(context).pop(null),
          child: const Text('Cancel'),
        ),
        FilledButton(
          key: const Key('pair-submit'),
          onPressed: _pairing ? null : _submit,
          child: Text(_pairing ? 'Pairing...' : 'Pair device'),
        ),
      ],
    );
  }
}

class _Utf8ByteLengthFormatter extends TextInputFormatter {
  const _Utf8ByteLengthFormatter(this.maxBytes);

  final int maxBytes;

  @override
  TextEditingValue formatEditUpdate(
    TextEditingValue oldValue,
    TextEditingValue newValue,
  ) {
    if (utf8.encode(newValue.text).length <= maxBytes) {
      return newValue;
    }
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
