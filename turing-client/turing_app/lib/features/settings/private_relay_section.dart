import 'dart:async';
import 'dart:convert';
import 'dart:math';

import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../models/blind_relay.dart';
import '../../networking/auth_storage.dart';
import '../../networking/blind_relay_crypto.dart';
import '../../networking/tls_config.dart';
import '../setup/setup_relay_screen.dart';
import '../setup/setup_widgets.dart';

/// Settings card for configuring the MOB-002 end-to-end encrypted opaque-envelope
/// blind relay client transport.
///
/// The relay never holds decryption keys or sees plaintext; this device's
/// Ed25519 and X25519 private keys stay strictly in platform secure storage and
/// are never displayed or included in exported peer bundles.
class PrivateRelaySection extends StatefulWidget {
  const PrivateRelaySection({
    super.key,
    required this.storage,
    this.status,
    this.isPairedDevice = false,
    this.onConfigChanged,
    this.allowInsecureLoopback = false,
    this.random,
  });

  final BlindRelayStorage storage;
  final BlindRelayStatus? status;
  final bool isPairedDevice;
  final VoidCallback? onConfigChanged;
  final bool allowInsecureLoopback;
  final Random? random;

  @override
  State<PrivateRelaySection> createState() => _PrivateRelaySectionState();
}

class _PrivateRelaySectionState extends State<PrivateRelaySection> {
  final TextEditingController _relayUrl = TextEditingController();
  final TextEditingController _hubBundleInput = TextEditingController();
  final TextEditingController _hubId = TextEditingController();
  final TextEditingController _hubEd25519Pub = TextEditingController();
  final TextEditingController _hubX25519Pub = TextEditingController();
  final TextEditingController _peerId = TextEditingController();
  final TextEditingController _relayTlsFingerprint = TextEditingController();
  final TextEditingController _relayTlsCaPem = TextEditingController();
  final TextEditingController _maxPayloadBytes = TextEditingController();
  final TextEditingController _envelopeTtlSeconds = TextEditingController();

  bool _enabled = false;
  bool _loading = true;
  bool _saving = false;
  BlindRelayConfig? _savedConfig;
  BlindRelayIdentity? _localPeerIdentity;
  String? _validationError;

  @override
  void initState() {
    super.initState();
    unawaited(_loadSavedConfig());
  }

  @override
  void dispose() {
    _relayUrl.dispose();
    _hubBundleInput.dispose();
    _hubId.dispose();
    _hubEd25519Pub.dispose();
    _hubX25519Pub.dispose();
    _peerId.dispose();
    _relayTlsFingerprint.dispose();
    _relayTlsCaPem.dispose();
    _maxPayloadBytes.dispose();
    _envelopeTtlSeconds.dispose();
    super.dispose();
  }

  Future<void> _loadSavedConfig() async {
    BlindRelayConfig? loaded;
    try {
      loaded = await widget.storage.readBlindRelayConfig();
    } catch (_) {}
    if (!mounted) return;
    setState(() {
      _loading = false;
      _savedConfig = loaded;
      if (loaded != null) {
        _enabled = loaded.enabled;
        _relayUrl.text = loaded.relayUrl;
        _hubId.text = loaded.hubId;
        _hubEd25519Pub.text = loaded.hubEd25519PublicBase64;
        _hubX25519Pub.text = loaded.hubX25519PublicBase64;
        _peerId.text = loaded.peerId;
        _localPeerIdentity = loaded.toPeerIdentity();
        _relayTlsFingerprint.text =
            loaded.tlsConfig?.certificateFingerprintSha256 ?? '';
        _relayTlsCaPem.text = loaded.tlsConfig?.trustedCaPem ?? '';
        _maxPayloadBytes.text = loaded.maxPayloadBytes.toString();
        _envelopeTtlSeconds.text = loaded.envelopeTtlSeconds.toString();
      }
    });
  }

  void _importHubBundle() {
    final raw = _hubBundleInput.text.trim();
    if (raw.isEmpty) {
      setState(() {
        _validationError =
            'Paste the JSON output of `turing-relay export-pub` first.';
      });
      return;
    }
    try {
      final hubPub = BlindRelayCrypto.parsePublicIdentityJson(raw);
      setState(() {
        _hubId.text = hubPub.id;
        _hubEd25519Pub.text = base64Encode(hubPub.signPub);
        _hubX25519Pub.text = base64Encode(hubPub.boxPub);
        _hubBundleInput.clear();
        _validationError = null;
      });
    } on BlindRelayCryptoException catch (err) {
      setState(() => _validationError = err.message);
    }
  }

  void _generateLocalPeerKeys() {
    var peerIdText = _peerId.text.trim();
    if (peerIdText.isEmpty) {
      final rng = widget.random ?? Random.secure();
      final suffix = List<int>.generate(4, (_) => rng.nextInt(256))
          .map((b) => b.toRadixString(16).padLeft(2, '0'))
          .join();
      peerIdText = 'mobile-$suffix';
    }
    try {
      final generated = BlindRelayConfig.generatePeerIdentity(
        peerIdText,
        widget.random,
      );
      setState(() {
        _peerId.text = generated.id;
        _localPeerIdentity = generated;
        _validationError = null;
      });
    } on BlindRelayCryptoException catch (err) {
      setState(() => _validationError = err.message);
    }
  }

  Future<void> _copyPeerBundleJson() async {
    final peer = _effectivePeerIdentity();
    if (peer == null) {
      setState(() {
        _validationError = 'Generate relay keys for this device first.';
      });
      return;
    }
    await Clipboard.setData(ClipboardData(text: peer.exportPeerConfigJson()));
    if (!mounted) return;
    ScaffoldMessenger.of(context).showSnackBar(
      const SnackBar(
        content: Text(
          'Copied public peer entry for hub peers.json (no private keys included).',
        ),
      ),
    );
  }

  BlindRelayIdentity? _effectivePeerIdentity() {
    final existing = _localPeerIdentity;
    if (existing == null) return null;
    final currentId = _peerId.text.trim();
    if (currentId.isEmpty || currentId == existing.id) {
      return existing;
    }
    try {
      BlindRelayCrypto.validateActorId(currentId);
    } on BlindRelayCryptoException {
      return null;
    }
    return BlindRelayIdentity(
      id: currentId,
      signSeed: existing.signSeed,
      signPub: existing.signPub,
      boxPriv: existing.boxPriv,
      boxPub: existing.boxPub,
    );
  }

  Future<void> _save() async {
    final peer = _effectivePeerIdentity();
    if (peer == null) {
      setState(() {
        _validationError =
            'Generate this device\'s relay keypair (or enter a valid Peer ID) '
            'before saving.';
      });
      return;
    }

    final BlindRelayConfig validated;
    try {
      final rawPayload = _maxPayloadBytes.text.trim();
      final parsedMaxPayload = rawPayload.isEmpty
          ? (_savedConfig?.maxPayloadBytes ??
                BlindRelayCrypto.defaultMaxPayloadBytes)
          : int.tryParse(rawPayload);
      if (parsedMaxPayload == null) {
        throw const FormatException(
          'Max payload bytes must be a whole number.',
        );
      }
      final rawTtl = _envelopeTtlSeconds.text.trim();
      final parsedTtl = rawTtl.isEmpty
          ? (_savedConfig?.envelopeTtlSeconds ?? 60)
          : int.tryParse(rawTtl);
      if (parsedTtl == null) {
        throw const FormatException(
          'Envelope TTL seconds must be a whole number.',
        );
      }
      final relayTls = TuringTlsConfig.parseAndValidate(
        trustedCaPem: _relayTlsCaPem.text,
        certificateFingerprintSha256: _relayTlsFingerprint.text,
      );
      validated = BlindRelayConfig.parseAndValidate(
        enabled: _enabled,
        relayUrl: _relayUrl.text,
        hubId: _hubId.text,
        hubEd25519PublicBase64: _hubEd25519Pub.text,
        hubX25519PublicBase64: _hubX25519Pub.text,
        peerId: peer.id,
        peerEd25519SeedBase64: base64Encode(peer.signSeed),
        peerEd25519PublicBase64: base64Encode(peer.signPub),
        peerX25519PrivateBase64: base64Encode(peer.boxPriv),
        peerX25519PublicBase64: base64Encode(peer.boxPub),
        maxPayloadBytes: parsedMaxPayload,
        envelopeTtlSeconds: parsedTtl,
        tlsConfig: relayTls,
        allowInsecureLoopback: widget.allowInsecureLoopback,
      );
    } on FormatException catch (err) {
      setState(() => _validationError = err.message);
      return;
    }

    setState(() {
      _saving = true;
      _validationError = null;
    });
    try {
      await widget.storage.saveBlindRelayConfig(validated);
      if (!mounted) return;
      setState(() {
        _savedConfig = validated;
        _localPeerIdentity = validated.toPeerIdentity();
        _relayUrl.text = validated.relayUrl;
        _saving = false;
      });
      widget.onConfigChanged?.call();
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(
          content: Text(
            validated.enabled
                ? 'Private blind relay enabled for ${validated.hubId}.'
                : 'Private blind relay configuration saved (disabled).',
          ),
        ),
      );
    } catch (err) {
      if (!mounted) return;
      setState(() {
        _saving = false;
        _validationError = 'Could not save relay configuration: $err';
      });
    }
  }

  Future<void> _clear() async {
    setState(() {
      _saving = true;
      _validationError = null;
    });
    try {
      await widget.storage.saveBlindRelayConfig(null);
      if (!mounted) return;
      setState(() {
        _savedConfig = null;
        _localPeerIdentity = null;
        _enabled = false;
        _relayUrl.clear();
        _hubBundleInput.clear();
        _hubId.clear();
        _hubEd25519Pub.clear();
        _hubX25519Pub.clear();
        _peerId.clear();
        _relayTlsFingerprint.clear();
        _relayTlsCaPem.clear();
        _maxPayloadBytes.clear();
        _envelopeTtlSeconds.clear();
        _saving = false;
      });
      widget.onConfigChanged?.call();
    } catch (err) {
      if (!mounted) return;
      setState(() {
        _saving = false;
        _validationError = 'Could not clear relay configuration: $err';
      });
    }
  }

  ({String label, Color color}) _statusChip(AppPalette palette) {
    final saved = _savedConfig;
    if (saved == null) {
      return (label: 'Not configured', color: palette.textMuted);
    }
    if (!saved.enabled) {
      return (label: 'Disabled', color: palette.textMuted);
    }
    final state = widget.status?.state ?? BlindRelayConnectionState.unknown;
    switch (state) {
      case BlindRelayConnectionState.connected:
        return (label: 'Connected', color: palette.success);
      case BlindRelayConnectionState.degraded:
        return (label: 'Degraded', color: palette.warning);
      case BlindRelayConnectionState.outage:
        return (label: 'Outage', color: palette.danger);
      case BlindRelayConnectionState.revoked:
        return (label: 'Revoked / Expired', color: palette.danger);
      case BlindRelayConnectionState.unknown:
        return (label: 'Ready', color: palette.cyan);
    }
  }

  Future<void> _openCompactWizard() async {
    final result = await Navigator.of(context).push<RelayWizardResult>(
      MaterialPageRoute<RelayWizardResult>(
        builder: (_) => SetupRelayScreen(
          storage: widget.storage,
          continueToPairing: false,
          allowInsecureLoopback: widget.allowInsecureLoopback,
          random: widget.random,
        ),
      ),
    );
    if (!mounted || result == null) return;
    await _loadSavedConfig();
    if (!mounted) return;
    widget.onConfigChanged?.call();
  }

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    final chip = _statusChip(palette);
    final status = widget.status;
    final showStatusAlert =
        _savedConfig?.enabled == true &&
        status != null &&
        status.needsBanner;
    final isCompact = MediaQuery.sizeOf(context).width < kSetupWideBreakpoint;

    return Container(
      key: const Key('settings-private-relay-card'),
      padding: const EdgeInsets.all(16),
      decoration: BoxDecoration(
        color: palette.surface,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(
          color: showStatusAlert
              ? (status.state == BlindRelayConnectionState.degraded
                    ? palette.warning.withValues(alpha: 0.6)
                    : palette.danger.withValues(alpha: 0.6))
              : palette.border,
          width: 1.25,
        ),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Wrap(
            spacing: 10,
            runSpacing: 8,
            crossAxisAlignment: WrapCrossAlignment.center,
            alignment: WrapAlignment.spaceBetween,
            children: [
              Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  Icon(
                    Icons.vpn_lock_outlined,
                    size: 16,
                    color: palette.cyan,
                  ),
                  const SizedBox(width: 8),
                  Flexible(
                    child: Text(
                      'Private relay (MOB-002)',
                      style: TextStyle(
                        fontSize: 14.5,
                        fontWeight: FontWeight.w600,
                        color: palette.text,
                      ),
                    ),
                  ),
                ],
              ),
              Container(
                key: const Key('relay-status-pill'),
                padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 4),
                decoration: BoxDecoration(
                  color: chip.color.withValues(alpha: 0.14),
                  borderRadius: BorderRadius.circular(20),
                  border: Border.all(color: chip.color.withValues(alpha: 0.4)),
                ),
                child: Text(
                  chip.label,
                  style: TextStyle(
                    fontSize: 11.5,
                    fontWeight: FontWeight.w600,
                    color: chip.color,
                  ),
                ),
              ),
            ],
          ),
          const SizedBox(height: 8),
          Text(
            'Reach your home hub without opening a direct public port. Every '
            'unary RPC is sealed end-to-end with ephemeral X25519 + '
            'AES-256-GCM and signed with Ed25519 — the relay sees only '
            'ciphertext, routing IDs, and TTL. Only SEC-001 paired-device '
            'tokens are accepted over the relay.',
            style: Theme.of(context).textTheme.bodySmall,
          ),
          if (!widget.isPairedDevice && _enabled) ...[
            const SizedBox(height: 10),
            const SetupInlineBanner(
              key: Key('relay-pairing-note'),
              message:
                  'Pair this device first (or complete pairing over the relay). '
                  'The loopback desktop API key is never accepted over the blind relay.',
              tone: SetupBannerTone.warning,
            ),
          ],
          if (showStatusAlert) ...[
            const SizedBox(height: 10),
            SetupInlineBanner(
              key: const Key('relay-status-alert'),
              message: _describeAlert(status),
              tone: status.state == BlindRelayConnectionState.degraded
                  ? SetupBannerTone.warning
                  : SetupBannerTone.error,
            ),
          ],
          if (_loading) ...[
            const SizedBox(height: 12),
            const LinearProgressIndicator(),
          ] else if (isCompact) ...[
            if (_savedConfig != null) ...[
              const SizedBox(height: 12),
              Container(
                padding: const EdgeInsets.all(12),
                decoration: BoxDecoration(
                  color: palette.raised,
                  borderRadius: BorderRadius.circular(10),
                ),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      'Hub ${_savedConfig!.hubId} · Peer ${_savedConfig!.peerId}',
                      style: TextStyle(
                        fontSize: 13,
                        fontWeight: FontWeight.w600,
                        color: palette.text,
                      ),
                    ),
                    const SizedBox(height: 3),
                    Text(
                      _savedConfig!.relayUrl,
                      style: kSetupMonoStyle.copyWith(
                        fontSize: 12,
                        color: palette.textMuted,
                      ),
                    ),
                  ],
                ),
              ),
            ],
            const SizedBox(height: 12),
            OutlinedButton.icon(
              key: const Key('relay-open-wizard'),
              onPressed: _openCompactWizard,
              style: OutlinedButton.styleFrom(
                minimumSize: const Size.fromHeight(48),
              ),
              icon: const Icon(Icons.vpn_lock_outlined, size: 17),
              label: Text(
                _savedConfig == null
                    ? 'Set up Private Relay'
                    : 'Manage Private Relay',
              ),
            ),
          ] else ...[
            const SizedBox(height: 12),
            MergeSemantics(
              child: InkWell(
                onTap: _saving
                    ? null
                    : () => setState(() => _enabled = !_enabled),
                borderRadius: BorderRadius.circular(8),
                child: Padding(
                  padding: const EdgeInsets.symmetric(vertical: 4),
                  child: Row(
                    children: [
                      Expanded(
                        child: Text(
                          'Route paired-device RPCs through private blind relay',
                          style: TextStyle(
                            fontSize: 13.5,
                            fontWeight: FontWeight.w500,
                            color: palette.text,
                          ),
                        ),
                      ),
                      Switch(
                        key: const Key('relay-enabled-switch'),
                        value: _enabled,
                        onChanged: _saving
                            ? null
                            : (value) => setState(() => _enabled = value),
                      ),
                    ],
                  ),
                ),
              ),
            ),
            const SizedBox(height: 10),
            TextField(
              key: const Key('relay-url-field'),
              controller: _relayUrl,
              autocorrect: false,
              enableSuggestions: false,
              style: kSetupMonoStyle.copyWith(color: palette.text),
              decoration: const InputDecoration(
                labelText: 'Blind relay URL',
                hintText: 'https://relay.yourdomain.example',
              ),
              keyboardType: TextInputType.url,
            ),
            const SizedBox(height: 12),
            Text(
              'Home hub public keys',
              style: Theme.of(context).textTheme.titleSmall,
            ),
            const SizedBox(height: 6),
            TextField(
              key: const Key('relay-hub-bundle-field'),
              controller: _hubBundleInput,
              autocorrect: false,
              enableSuggestions: false,
              textInputAction: TextInputAction.done,
              onSubmitted: _saving ? null : (_) => _importHubBundle(),
              style: kSetupMonoStyle.copyWith(color: palette.text),
              minLines: 2,
              maxLines: 4,
              decoration: const InputDecoration(
                labelText: 'Paste hub public bundle JSON (turing-relay export-pub)',
                hintText: '{"id":"hub-home","ed25519_public":"...","x25519_public":"..."}',
              ),
            ),
            const SizedBox(height: 8),
            Align(
              alignment: Alignment.centerLeft,
              child: OutlinedButton.icon(
                key: const Key('relay-import-hub-bundle'),
                onPressed: _saving ? null : _importHubBundle,
                icon: const Icon(Icons.download_done_outlined, size: 16),
                label: const Text('Import hub bundle'),
              ),
            ),
            const SizedBox(height: 10),
            TextField(
              key: const Key('relay-hub-id-field'),
              controller: _hubId,
              autocorrect: false,
              enableSuggestions: false,
              style: kSetupMonoStyle.copyWith(color: palette.text),
              decoration: const InputDecoration(
                labelText: 'Hub ID',
                hintText: 'hub-home',
              ),
            ),
            const SizedBox(height: 10),
            TextField(
              key: const Key('relay-hub-ed25519-field'),
              controller: _hubEd25519Pub,
              autocorrect: false,
              enableSuggestions: false,
              style: kSetupMonoStyle.copyWith(color: palette.text),
              decoration: const InputDecoration(
                labelText: 'Hub Ed25519 public key (base64)',
              ),
            ),
            const SizedBox(height: 10),
            TextField(
              key: const Key('relay-hub-x25519-field'),
              controller: _hubX25519Pub,
              autocorrect: false,
              enableSuggestions: false,
              style: kSetupMonoStyle.copyWith(color: palette.text),
              decoration: const InputDecoration(
                labelText: 'Hub X25519 public key (base64)',
              ),
            ),
            const SizedBox(height: 14),
            Text(
              'This device\'s relay identity',
              style: Theme.of(context).textTheme.titleSmall,
            ),
            const SizedBox(height: 6),
            TextField(
              key: const Key('relay-peer-id-field'),
              controller: _peerId,
              autocorrect: false,
              enableSuggestions: false,
              style: kSetupMonoStyle.copyWith(color: palette.text),
              decoration: const InputDecoration(
                labelText: 'Peer ID',
                hintText: 'mobile-phone-1',
              ),
            ),
            const SizedBox(height: 8),
            if (_localPeerIdentity != null)
              Padding(
                padding: const EdgeInsets.only(bottom: 8),
                child: Text(
                  'On-device Ed25519 + X25519 keypair ready · '
                  'Fingerprint ${_localPeerIdentity!.keyFingerprint}',
                  key: const Key('relay-peer-fingerprint'),
                  style: TextStyle(fontSize: 12.5, color: palette.textMuted),
                ),
              ),
            Wrap(
              spacing: 8,
              runSpacing: 8,
              children: [
                OutlinedButton.icon(
                  key: const Key('relay-generate-keys'),
                  onPressed: _saving ? null : _generateLocalPeerKeys,
                  icon: const Icon(Icons.key_outlined, size: 16),
                  label: Text(
                    _localPeerIdentity == null
                        ? 'Generate relay keys'
                        : 'Rotate relay keys',
                  ),
                ),
                if (_localPeerIdentity != null)
                  OutlinedButton.icon(
                    key: const Key('relay-copy-peer-json'),
                    onPressed: _saving ? null : _copyPeerBundleJson,
                    icon: const Icon(Icons.copy_outlined, size: 16),
                    label: const Text('Copy hub peers.json entry'),
                  ),
              ],
            ),
            const SizedBox(height: 10),
            Material(
              type: MaterialType.transparency,
              child: ExpansionTile(
                key: const Key('relay-advanced-expansion'),
                tilePadding: EdgeInsets.zero,
                leading: Icon(
                  Icons.tune_outlined,
                  size: 16,
                  color: palette.cyan,
                ),
                title: Text(
                  'Relay TLS & envelope limits (optional)',
                  style: Theme.of(context).textTheme.titleSmall,
                ),
                children: [
                  const SizedBox(height: 6),
                  TextField(
                    key: const Key('relay-tls-fingerprint-field'),
                    controller: _relayTlsFingerprint,
                    decoration: const InputDecoration(
                      labelText: 'Relay TLS SHA-256 certificate pin',
                      hintText: 'sha256:aa:bb:cc:...',
                    ),
                  ),
                  const SizedBox(height: 10),
                  TextField(
                    key: const Key('relay-tls-ca-pem-field'),
                    controller: _relayTlsCaPem,
                    minLines: 2,
                    maxLines: 4,
                    decoration: const InputDecoration(
                      labelText: 'Relay trusted CA PEM',
                      hintText: '-----BEGIN CERTIFICATE-----',
                    ),
                  ),
                  const SizedBox(height: 10),
                  TextField(
                    key: const Key('relay-max-payload-field'),
                    controller: _maxPayloadBytes,
                    keyboardType: TextInputType.number,
                    decoration: const InputDecoration(
                      labelText: 'Max envelope payload bytes (16384–262144)',
                      hintText: '65536',
                    ),
                  ),
                  const SizedBox(height: 10),
                  TextField(
                    key: const Key('relay-ttl-field'),
                    controller: _envelopeTtlSeconds,
                    keyboardType: TextInputType.number,
                    decoration: const InputDecoration(
                      labelText: 'Envelope TTL seconds (5–300)',
                      hintText: '60',
                    ),
                  ),
                  const SizedBox(height: 6),
                ],
              ),
            ),
            if (_validationError != null) ...[
              const SizedBox(height: 10),
              Text(
                _validationError!,
                key: const Key('relay-validation-error'),
                style: TextStyle(fontSize: 12.5, color: palette.danger),
              ),
            ],
            const SizedBox(height: 12),
            Wrap(
              spacing: 10,
              runSpacing: 8,
              children: [
                OutlinedButton.icon(
                  key: const Key('relay-save-button'),
                  onPressed: _saving ? null : _save,
                  icon: const Icon(Icons.save_outlined, size: 16),
                  label: Text(_saving ? 'Saving…' : 'Save relay config'),
                ),
                if (_savedConfig != null)
                  TextButton.icon(
                    key: const Key('relay-clear-button'),
                    onPressed: _saving ? null : _clear,
                    icon: const Icon(Icons.delete_outline, size: 16),
                    label: const Text('Clear relay config'),
                  ),
              ],
            ),
          ],
        ],
      ),
    );
  }

  static String _describeAlert(BlindRelayStatus status) {
    final codeSuffix = status.lastErrorCode.isEmpty
        ? ''
        : ' (${status.lastErrorCode})';
    switch (status.state) {
      case BlindRelayConnectionState.revoked:
        return 'This device\'s blind-relay peer identity was revoked or '
            'expired$codeSuffix. Rotate relay keys and update peers.json on '
            'your home hub to reconnect.';
      case BlindRelayConnectionState.outage:
        return 'Private relay outage after ${status.consecutiveFailures} '
            'failed attempt(s)$codeSuffix. Remote requests are paused until '
            'the relay recovers.';
      case BlindRelayConnectionState.degraded:
        return 'Private relay connection degraded$codeSuffix — retrying with '
            'exponential backoff.';
      case BlindRelayConnectionState.connected:
      case BlindRelayConnectionState.unknown:
        return '';
    }
  }
}
