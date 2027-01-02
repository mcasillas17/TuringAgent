import 'dart:async';
import 'dart:convert';
import 'dart:math';

import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../models/blind_relay.dart';
import '../../models/device.dart';
import '../../networking/auth_storage.dart';
import '../../networking/blind_relay_client.dart';
import '../../networking/blind_relay_crypto.dart';
import '../../networking/device_auth_controller.dart';
import '../../networking/tls_config.dart';
import '../settings/device_pairing_sheet.dart';
import 'setup_widgets.dart';

/// Outcome returned by [SetupRelayScreen].
class RelayWizardResult {
  const RelayWizardResult({
    this.savedConfig,
    this.cleared = false,
    this.pairedCredential,
  });

  final BlindRelayConfig? savedConfig;
  final bool cleared;
  final PairedDeviceCredential? pairedCredential;
}

/// Guided 3-step native Material 3 wizard for MOB-002 Private Blind Relay
/// setup:
/// 1. Relay HTTPS URL + home hub public bundle (`turing-relay export-pub`).
/// 2. On-device Ed25519 + X25519 relay keys + one-tap `peers.json` copy +
///    optional live relay probe.
/// 3. Pair this device over the newly enabled Private Relay (when launched
///    during first-run setup with [continueToPairing] enabled).
class SetupRelayScreen extends StatefulWidget {
  const SetupRelayScreen({
    super.key,
    required this.storage,
    this.authStorage,
    this.pairingApiFactory,
    this.blindRelayClientFactory,
    this.initialHubIdentity,
    this.continueToPairing = true,
    this.allowInsecureLoopback = false,
    this.random,
    this.onConfigCommitted,
  });

  final BlindRelayStorage storage;

  /// Required when [continueToPairing] is `true` so Step 3 can run SEC-001
  /// pairing immediately over the saved relay.
  final ClientAuthStorage? authStorage;
  final PairingApiFactory? pairingApiFactory;
  final BlindRelayClient Function(BlindRelayConfig config)?
  blindRelayClientFactory;

  /// Optional hub public bundle pre-populated from smart clipboard handoff.
  final BlindRelayPublicIdentity? initialHubIdentity;

  /// When `true` (first-run setup), runs all 3 steps including Step 3 pairing.
  /// When `false` (editing from Settings), saves on Step 2 and returns.
  final bool continueToPairing;
  final bool allowInsecureLoopback;
  final Random? random;
  final FutureOr<void> Function(BlindRelayConfig? config)? onConfigCommitted;

  @override
  State<SetupRelayScreen> createState() => _SetupRelayScreenState();
}

class _SetupRelayScreenState extends State<SetupRelayScreen> {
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

  int _step = 1;
  bool _loading = true;
  bool _saving = false;
  bool _probing = false;
  bool _pairingBusy = false;
  bool _hubManualExpanded = false;
  bool _advancedExpanded = false;
  bool _hubImported = false;
  bool _copiedPeerEntry = false;
  bool _enabled = true;
  BlindRelayConfig? _savedConfig;
  BlindRelayIdentity? _localPeerIdentity;
  String? _error;
  ({String message, SetupBannerTone tone})? _probeFeedback;

  int get _totalSteps =>
      (widget.continueToPairing && widget.authStorage != null) ? 3 : 2;

  @override
  void initState() {
    super.initState();
    if (widget.initialHubIdentity != null) {
      _applyHubIdentity(widget.initialHubIdentity!);
    }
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

  void _applyHubIdentity(BlindRelayPublicIdentity hubPub) {
    _hubId.text = hubPub.id;
    _hubEd25519Pub.text = base64Encode(hubPub.signPub);
    _hubX25519Pub.text = base64Encode(hubPub.boxPub);
    _hubImported = true;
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
        _enabled = widget.continueToPairing ? true : loaded.enabled;
        _relayUrl.text = loaded.relayUrl;
        if (widget.initialHubIdentity == null) {
          _hubId.text = loaded.hubId;
          _hubEd25519Pub.text = loaded.hubEd25519PublicBase64;
          _hubX25519Pub.text = loaded.hubX25519PublicBase64;
          _hubImported = true;
        }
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

  String? _hubFingerprintPreview() {
    try {
      final sign = BlindRelayCrypto.parseBase64Key(
        _hubEd25519Pub.text,
        expectedLength: 32,
        label: 'Hub Ed25519 public key',
      );
      final box = BlindRelayCrypto.parseBase64Key(
        _hubX25519Pub.text,
        expectedLength: 32,
        label: 'Hub X25519 public key',
      );
      final pub = BlindRelayPublicIdentity(
        id: _hubId.text.trim(),
        signPub: sign,
        boxPub: box,
      );
      return pub.keyFingerprint;
    } catch (_) {
      return null;
    }
  }

  Future<void> _pasteHubBundleFromClipboard() async {
    if (_saving) return;
    final data = await Clipboard.getData(Clipboard.kTextPlain);
    if (!mounted) return;
    final raw = data?.text?.trim() ?? '';
    if (raw.isEmpty) {
      HapticFeedback.lightImpact();
      setState(() {
        _error =
            'Clipboard is empty. Run `turing-relay export-pub` on your hub '
            'and copy the JSON output first.';
      });
      return;
    }
    _hubBundleInput.text = raw;
    _importHubBundleText(raw);
  }

  void _importHubBundle() {
    final raw = _hubBundleInput.text.trim();
    if (raw.isEmpty) {
      setState(() {
        _error = 'Paste the JSON output of `turing-relay export-pub` first.';
      });
      return;
    }
    _importHubBundleText(raw);
  }

  void _importHubBundleText(String raw) {
    try {
      final hubPub = BlindRelayCrypto.parsePublicIdentityJson(raw);
      HapticFeedback.mediumImpact();
      setState(() {
        _applyHubIdentity(hubPub);
        _hubBundleInput.clear();
        _error = null;
      });
    } on BlindRelayCryptoException catch (err) {
      HapticFeedback.lightImpact();
      setState(() => _error = err.message);
    }
  }

  void _ensureLocalPeerKeys() {
    if (_localPeerIdentity != null) return;
    _generateLocalPeerKeys(silent: true);
  }

  void _generateLocalPeerKeys({bool silent = false}) {
    var peerIdText = _peerId.text.trim();
    if (peerIdText.isEmpty) {
      final rng = widget.random ?? Random.secure();
      final suffix = List<int>.generate(4, (_) => rng.nextInt(256))
          .map((b) => b.toRadixString(16).padLeft(2, '0'))
          .join();
      final prefix = isMobilePlatform(Theme.of(context).platform)
          ? 'mobile'
          : 'desktop';
      peerIdText = '$prefix-$suffix';
    }
    try {
      final generated = BlindRelayConfig.generatePeerIdentity(
        peerIdText,
        widget.random,
      );
      if (!silent) {
        HapticFeedback.mediumImpact();
      }
      setState(() {
        _peerId.text = generated.id;
        _localPeerIdentity = generated;
        _copiedPeerEntry = false;
        _probeFeedback = null;
        _error = null;
      });
    } on BlindRelayCryptoException catch (err) {
      setState(() => _error = err.message);
    }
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

  Future<void> _copyPeerBundleJson() async {
    final peer = _effectivePeerIdentity();
    if (peer == null) {
      setState(() {
        _error = 'Enter a valid Peer ID or generate relay keys first.';
      });
      return;
    }
    await Clipboard.setData(ClipboardData(text: peer.exportPeerConfigJson()));
    if (!mounted) return;
    HapticFeedback.mediumImpact();
    setState(() {
      _copiedPeerEntry = true;
      _error = null;
    });
  }

  BlindRelayConfig _buildValidatedConfig({required bool enabled}) {
    final peer = _effectivePeerIdentity();
    if (peer == null) {
      throw const FormatException(
        'Generate this device\'s relay keypair (or enter a valid Peer ID) '
        'before continuing.',
      );
    }
    final rawPayload = _maxPayloadBytes.text.trim();
    final parsedMaxPayload = rawPayload.isEmpty
        ? (_savedConfig?.maxPayloadBytes ??
              BlindRelayCrypto.defaultMaxPayloadBytes)
        : int.tryParse(rawPayload);
    if (parsedMaxPayload == null) {
      throw const FormatException('Max payload bytes must be a whole number.');
    }
    final rawTtl = _envelopeTtlSeconds.text.trim();
    final parsedTtl = rawTtl.isEmpty
        ? (_savedConfig?.envelopeTtlSeconds ?? 60)
        : int.tryParse(rawTtl);
    if (parsedTtl == null) {
      throw const FormatException('Envelope TTL seconds must be a whole number.');
    }
    final relayTls = TuringTlsConfig.parseAndValidate(
      trustedCaPem: _relayTlsCaPem.text,
      certificateFingerprintSha256: _relayTlsFingerprint.text,
    );
    return BlindRelayConfig.parseAndValidate(
      enabled: enabled,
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
  }

  void _validateStep1AndContinue() {
    try {
      BlindRelayConfig.validateRelayUrl(
        _relayUrl.text,
        allowInsecureLoopback: widget.allowInsecureLoopback,
      );
      BlindRelayCrypto.validateActorId(_hubId.text.trim());
      BlindRelayCrypto.parseBase64Key(
        _hubEd25519Pub.text,
        expectedLength: 32,
        label: 'Hub Ed25519 public key',
      );
      BlindRelayCrypto.parseBase64Key(
        _hubX25519Pub.text,
        expectedLength: 32,
        label: 'Hub X25519 public key',
      );
      TuringTlsConfig.parseAndValidate(
        trustedCaPem: _relayTlsCaPem.text,
        certificateFingerprintSha256: _relayTlsFingerprint.text,
      );
      final rawPayload = _maxPayloadBytes.text.trim();
      if (rawPayload.isNotEmpty) {
        final v = int.tryParse(rawPayload);
        if (v == null ||
            v < BlindRelayCrypto.minTunnelPayloadBytes ||
            v > BlindRelayCrypto.hardMaxPayloadBytes) {
          throw FormatException(
            'Max payload bytes must be between '
            '${BlindRelayCrypto.minTunnelPayloadBytes} and '
            '${BlindRelayCrypto.hardMaxPayloadBytes}.',
          );
        }
      }
      final rawTtl = _envelopeTtlSeconds.text.trim();
      if (rawTtl.isNotEmpty) {
        final v = int.tryParse(rawTtl);
        if (v == null || v < 5 || v > 300) {
          throw const FormatException(
            'Envelope TTL must be between 5 and 300 seconds.',
          );
        }
      }
    } on BlindRelayCryptoException catch (err) {
      HapticFeedback.lightImpact();
      setState(() => _error = err.message);
      return;
    } on FormatException catch (err) {
      HapticFeedback.lightImpact();
      final lower = err.message.toLowerCase();
      setState(() {
        _error = err.message;
        if (lower.contains('payload') ||
            lower.contains('ttl') ||
            lower.contains('certificate') ||
            lower.contains('pem') ||
            lower.contains('fingerprint')) {
          _advancedExpanded = true;
        }
      });
      return;
    }

    HapticFeedback.selectionClick();
    _ensureLocalPeerKeys();
    setState(() {
      _step = 2;
      _error = null;
    });
  }

  Future<void> _probeRelay() async {
    if (_probing || _saving) return;
    final BlindRelayConfig candidate;
    try {
      candidate = _buildValidatedConfig(enabled: true);
    } on FormatException catch (err) {
      setState(() => _error = err.message);
      return;
    }

    setState(() {
      _probing = true;
      _probeFeedback = null;
      _error = null;
    });
    final client =
        widget.blindRelayClientFactory?.call(candidate) ??
        BlindRelayClient.fromConfig(
          candidate,
          allowInsecureLoopback: widget.allowInsecureLoopback,
          httpTimeout: const Duration(seconds: 8),
        );
    try {
      await client.probeRelay();
      if (!mounted) return;
      final status = client.status;
      setState(() {
        _probing = false;
        _probeFeedback = switch (status.state) {
          BlindRelayConnectionState.connected => (
            message: 'Relay reachable and this device\'s peer identity was accepted.',
            tone: SetupBannerTone.success,
          ),
          BlindRelayConnectionState.revoked => (
            message:
                'Relay is reachable, but this peer is not active on the relay '
                'yet. Add the copied entry to your hub\'s peers.json and reload.',
            tone: SetupBannerTone.warning,
          ),
          _ => (
            message:
                'Could not verify relay readiness'
                '${status.lastErrorCode.isEmpty ? '' : ' (${status.lastErrorCode})'}. '
                'Check the relay URL and network connectivity.',
            tone: SetupBannerTone.error,
          ),
        };
      });
    } catch (err) {
      if (!mounted) return;
      setState(() {
        _probing = false;
        _probeFeedback = (
          message: 'Could not reach relay: $err',
          tone: SetupBannerTone.error,
        );
      });
    } finally {
      await client.close();
    }
  }

  Future<void> _saveRelayConfig() async {
    if (_saving) return;
    final BlindRelayConfig validated;
    try {
      validated = _buildValidatedConfig(
        enabled: widget.continueToPairing ? true : _enabled,
      );
    } on FormatException catch (err) {
      HapticFeedback.lightImpact();
      setState(() => _error = err.message);
      return;
    }

    setState(() {
      _saving = true;
      _error = null;
    });
    try {
      await widget.storage.saveBlindRelayConfig(validated);
      await widget.onConfigCommitted?.call(validated);
      if (!mounted) return;
      HapticFeedback.mediumImpact();
      setState(() {
        _savedConfig = validated;
        _localPeerIdentity = validated.toPeerIdentity();
        _relayUrl.text = validated.relayUrl;
        _saving = false;
      });
      if (_totalSteps == 3) {
        setState(() => _step = 3);
      } else {
        Navigator.of(context).pop(RelayWizardResult(savedConfig: validated));
      }
    } catch (err) {
      if (!mounted) return;
      HapticFeedback.lightImpact();
      setState(() {
        _saving = false;
        _error = 'Could not save relay configuration: $err';
      });
    }
  }

  Future<void> _clearRelayConfig() async {
    if (_saving) return;
    setState(() {
      _saving = true;
      _error = null;
    });
    try {
      await widget.storage.saveBlindRelayConfig(null);
      await widget.onConfigCommitted?.call(null);
      if (!mounted) return;
      Navigator.of(context).pop(const RelayWizardResult(cleared: true));
    } catch (err) {
      if (!mounted) return;
      setState(() {
        _saving = false;
        _error = 'Could not clear relay configuration: $err';
      });
    }
  }

  void _handleStepBack() {
    if (_saving || _pairingBusy) return;
    if (_step > 1) {
      HapticFeedback.selectionClick();
      setState(() {
        _step--;
        _error = null;
      });
    } else {
      Navigator.of(context).pop(
        _savedConfig != null
            ? RelayWizardResult(savedConfig: _savedConfig)
            : null,
      );
    }
  }

  bool get _hasAdvancedOptions =>
      _relayTlsFingerprint.text.trim().isNotEmpty ||
      _relayTlsCaPem.text.trim().isNotEmpty;

  Widget _buildStep1(BuildContext context, AppPalette palette) {
    final hubFp = _hubFingerprintPreview();

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(
          'Connect to your relay',
          style: Theme.of(context).textTheme.headlineSmall,
        ),
        const SizedBox(height: 6),
        Text(
          'Messages stay encrypted end-to-end on this device. The relay only '
          'forwards sealed envelopes and never sees plaintext.',
          style: Theme.of(context).textTheme.bodySmall,
        ),
        if (!widget.continueToPairing) ...[
          const SizedBox(height: 14),
          SetupSurfaceGroup(
            child: SwitchListTile(
              key: const Key('relay-enabled-switch'),
              contentPadding: const EdgeInsets.symmetric(
                horizontal: 14,
                vertical: 2,
              ),
              title: Text(
                'Route paired-device RPCs through Private Relay',
                style: Theme.of(context).textTheme.bodyMedium,
              ),
              value: _enabled,
              onChanged: _saving
                  ? null
                  : (v) => setState(() => _enabled = v),
            ),
          ),
        ],
        const SizedBox(height: 16),
        TextField(
          key: const Key('relay-url-field'),
          controller: _relayUrl,
          enabled: !_saving,
          keyboardType: TextInputType.url,
          autocorrect: false,
          enableSuggestions: false,
          textInputAction: TextInputAction.done,
          onSubmitted: _saving ? null : (_) => _validateStep1AndContinue(),
          style: kSetupMonoStyle.copyWith(color: palette.text),
          decoration: const InputDecoration(
            labelText: 'Relay HTTPS URL',
            hintText: 'https://relay.yourdomain.example',
          ),
        ),
        const SizedBox(height: 16),
        if (_hubImported && _hubId.text.trim().isNotEmpty)
          Container(
            key: const ValueKey('relay-hub-ready'),
            padding: const EdgeInsets.all(16),
            decoration: BoxDecoration(
              color: palette.surface,
              borderRadius: BorderRadius.circular(12),
              border: Border.all(
                color: palette.success.withValues(alpha: 0.55),
                width: 1.25,
              ),
            ),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Row(
                  children: [
                    Icon(
                      Icons.check_circle_outline,
                      size: 19,
                      color: palette.success,
                    ),
                    const SizedBox(width: 8),
                    Expanded(
                      child: Text(
                        'Hub ready · ${_hubId.text.trim()}',
                        style: TextStyle(
                          fontSize: 14,
                          fontWeight: FontWeight.w600,
                          color: palette.success,
                        ),
                      ),
                    ),
                    TextButton(
                      onPressed: _saving
                          ? null
                          : () => setState(() {
                              _hubImported = false;
                              _error = null;
                            }),
                      child: const Text('Replace'),
                    ),
                  ],
                ),
                if (hubFp != null) ...[
                  const SizedBox(height: 8),
                  Container(
                    padding: const EdgeInsets.all(10),
                    decoration: BoxDecoration(
                      color: palette.raised,
                      borderRadius: BorderRadius.circular(8),
                    ),
                    child: Text(
                      'Key fingerprint $hubFp',
                      style: kSetupMonoStyle.copyWith(
                        fontSize: 12,
                        color: palette.textMuted,
                      ),
                    ),
                  ),
                ],
              ],
            ),
          )
        else
          Container(
            key: const ValueKey('relay-hub-paste'),
            padding: const EdgeInsets.all(16),
            decoration: BoxDecoration(
              color: palette.surface,
              borderRadius: BorderRadius.circular(12),
              border: Border.all(color: palette.border, width: 1.25),
            ),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Text(
                  'Home hub public bundle',
                  style: Theme.of(context).textTheme.titleMedium,
                ),
                const SizedBox(height: 4),
                Text(
                  'Run turing-relay export-pub on your hub and copy the JSON.',
                  style: Theme.of(context).textTheme.bodySmall,
                ),
                const SizedBox(height: 12),
                OutlinedButton.icon(
                  key: const Key('relay-paste-hub-bundle'),
                  onPressed: _saving ? null : _pasteHubBundleFromClipboard,
                  style: OutlinedButton.styleFrom(
                    minimumSize: const Size.fromHeight(48),
                    side: BorderSide(
                      color: palette.cyan.withValues(alpha: 0.55),
                      width: 1.25,
                    ),
                    foregroundColor: palette.cyan,
                  ),
                  icon: const Icon(Icons.content_paste_go_rounded, size: 18),
                  label: const Text('Paste hub public bundle'),
                ),
                const SizedBox(height: 12),
                TextField(
                  key: const Key('relay-hub-bundle-field'),
                  controller: _hubBundleInput,
                  enabled: !_saving,
                  autocorrect: false,
                  enableSuggestions: false,
                  textInputAction: TextInputAction.done,
                  minLines: 1,
                  maxLines: 3,
                  style: kSetupMonoStyle.copyWith(color: palette.text),
                  decoration: InputDecoration(
                    fillColor: palette.raised,
                    hintText:
                        '{"id":"hub-home","ed25519_public":"...","x25519_public":"..."}',
                    hintStyle: kSetupMonoStyle.copyWith(
                      color: palette.textMuted,
                    ),
                  ),
                  onSubmitted: _saving ? null : (_) => _importHubBundle(),
                ),
                const SizedBox(height: 8),
                Align(
                  alignment: Alignment.centerLeft,
                  child: TextButton.icon(
                    key: const Key('relay-import-hub-bundle'),
                    onPressed: _saving ? null : _importHubBundle,
                    icon: const Icon(Icons.download_done_outlined, size: 17),
                    label: const Text('Import hub bundle'),
                  ),
                ),
              ],
            ),
          ),
        const SizedBox(height: 14),
        SetupSurfaceGroup(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              SetupDisclosureTile(
                tileKey: const Key('relay-hub-manual-expansion'),
                title: 'Edit hub keys manually',
                icon: Icons.edit_note_outlined,
                iconColor: palette.violet,
                expanded: _hubManualExpanded,
                onToggle: () =>
                    setState(() => _hubManualExpanded = !_hubManualExpanded),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    TextField(
                      key: const Key('relay-hub-id-field'),
                      controller: _hubId,
                      enabled: !_saving,
                      autocorrect: false,
                      enableSuggestions: false,
                      onChanged: (_) => setState(() {}),
                      style: kSetupMonoStyle.copyWith(color: palette.text),
                      decoration: InputDecoration(
                        fillColor: palette.raised,
                        labelText: 'Hub ID',
                        hintText: 'hub-home',
                      ),
                    ),
                    const SizedBox(height: 10),
                    TextField(
                      key: const Key('relay-hub-ed25519-field'),
                      controller: _hubEd25519Pub,
                      enabled: !_saving,
                      autocorrect: false,
                      enableSuggestions: false,
                      onChanged: (_) => setState(() {}),
                      style: kSetupMonoStyle.copyWith(color: palette.text),
                      decoration: InputDecoration(
                        fillColor: palette.raised,
                        labelText: 'Hub Ed25519 public key (base64)',
                      ),
                    ),
                    const SizedBox(height: 10),
                    TextField(
                      key: const Key('relay-hub-x25519-field'),
                      controller: _hubX25519Pub,
                      enabled: !_saving,
                      autocorrect: false,
                      enableSuggestions: false,
                      onChanged: (_) => setState(() {}),
                      style: kSetupMonoStyle.copyWith(color: palette.text),
                      decoration: InputDecoration(
                        fillColor: palette.raised,
                        labelText: 'Hub X25519 public key (base64)',
                      ),
                    ),
                  ],
                ),
              ),
              Divider(height: 1, color: palette.border),
              SetupDisclosureTile(
                tileKey: const Key('relay-advanced-expansion'),
                title: 'Relay TLS & envelope limits (optional)',
                icon: Icons.tune_outlined,
                iconColor: palette.cyan,
                statusLabel: _hasAdvancedOptions ? 'Pinned' : null,
                statusColor: palette.success,
                expanded: _advancedExpanded,
                onToggle: () =>
                    setState(() => _advancedExpanded = !_advancedExpanded),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    TextField(
                      key: const Key('relay-tls-fingerprint-field'),
                      controller: _relayTlsFingerprint,
                      enabled: !_saving,
                      autocorrect: false,
                      enableSuggestions: false,
                      style: kSetupMonoStyle.copyWith(color: palette.text),
                      decoration: InputDecoration(
                        fillColor: palette.raised,
                        labelText: 'Relay TLS SHA-256 certificate pin',
                        hintText: 'sha256:aa:bb:cc:...',
                      ),
                    ),
                    const SizedBox(height: 10),
                    TextField(
                      key: const Key('relay-tls-ca-pem-field'),
                      controller: _relayTlsCaPem,
                      enabled: !_saving,
                      autocorrect: false,
                      enableSuggestions: false,
                      minLines: 2,
                      maxLines: 4,
                      style: kSetupMonoStyle.copyWith(color: palette.text),
                      decoration: InputDecoration(
                        fillColor: palette.raised,
                        labelText: 'Relay trusted CA PEM',
                        hintText: '-----BEGIN CERTIFICATE-----',
                      ),
                    ),
                    const SizedBox(height: 10),
                    TextField(
                      key: const Key('relay-max-payload-field'),
                      controller: _maxPayloadBytes,
                      enabled: !_saving,
                      keyboardType: TextInputType.number,
                      decoration: InputDecoration(
                        fillColor: palette.raised,
                        labelText: 'Max envelope payload bytes (16384–262144)',
                        hintText: '65536',
                      ),
                    ),
                    const SizedBox(height: 10),
                    TextField(
                      key: const Key('relay-ttl-field'),
                      controller: _envelopeTtlSeconds,
                      enabled: !_saving,
                      keyboardType: TextInputType.number,
                      decoration: InputDecoration(
                        fillColor: palette.raised,
                        labelText: 'Envelope TTL seconds (5–300)',
                        hintText: '60',
                      ),
                    ),
                  ],
                ),
              ),
            ],
          ),
        ),
        if (_savedConfig != null) ...[
          const SizedBox(height: 14),
          Align(
            alignment: Alignment.centerLeft,
            child: TextButton.icon(
              key: const Key('relay-clear-button'),
              onPressed: _saving ? null : _clearRelayConfig,
              icon: Icon(Icons.delete_outline, size: 17, color: palette.danger),
              label: Text(
                'Clear saved relay config',
                style: TextStyle(color: palette.danger),
              ),
            ),
          ),
        ],
      ],
    );
  }

  Widget _buildStep2(BuildContext context, AppPalette palette) {
    final peer = _effectivePeerIdentity();
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(
          'Authorize this device on your hub',
          style: Theme.of(context).textTheme.headlineSmall,
        ),
        const SizedBox(height: 6),
        Text(
          'Your Ed25519 and X25519 private keys stay in secure storage on this '
          'device and are never exported.',
          style: Theme.of(context).textTheme.bodySmall,
        ),
        const SizedBox(height: 16),
        Container(
          padding: const EdgeInsets.all(16),
          decoration: BoxDecoration(
            color: palette.surface,
            borderRadius: BorderRadius.circular(12),
            border: Border.all(color: palette.border, width: 1.25),
          ),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              TextField(
                key: const Key('relay-peer-id-field'),
                controller: _peerId,
                enabled: !_saving,
                autocorrect: false,
                enableSuggestions: false,
                style: kSetupMonoStyle.copyWith(color: palette.text),
                decoration: InputDecoration(
                  fillColor: palette.raised,
                  labelText: 'Device peer ID',
                  hintText: 'mobile-phone-1',
                ),
                onChanged: (_) => setState(() {
                  _copiedPeerEntry = false;
                  _probeFeedback = null;
                }),
              ),
              const SizedBox(height: 12),
              if (peer != null)
                Container(
                  key: const Key('relay-peer-fingerprint'),
                  padding: const EdgeInsets.all(12),
                  decoration: BoxDecoration(
                    color: palette.raised,
                    borderRadius: BorderRadius.circular(10),
                  ),
                  child: Row(
                    children: [
                      Icon(
                        Icons.key_outlined,
                        size: 18,
                        color: palette.success,
                      ),
                      const SizedBox(width: 10),
                      Expanded(
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            Text(
                              'Keys generated on device',
                              style: TextStyle(
                                fontSize: 13,
                                fontWeight: FontWeight.w600,
                                color: palette.text,
                              ),
                            ),
                            const SizedBox(height: 2),
                            Text(
                              'Fingerprint ${peer.keyFingerprint}',
                              style: kSetupMonoStyle.copyWith(
                                fontSize: 12,
                                color: palette.textMuted,
                              ),
                            ),
                          ],
                        ),
                      ),
                      TextButton(
                        key: const Key('relay-generate-keys'),
                        onPressed: _saving
                            ? null
                            : () => _generateLocalPeerKeys(),
                        child: const Text('Rotate'),
                      ),
                    ],
                  ),
                )
              else
                OutlinedButton.icon(
                  key: const Key('relay-generate-keys'),
                  onPressed: _saving ? null : () => _generateLocalPeerKeys(),
                  style: OutlinedButton.styleFrom(
                    minimumSize: const Size.fromHeight(48),
                  ),
                  icon: const Icon(Icons.key_outlined, size: 18),
                  label: const Text('Generate relay keys'),
                ),
              const SizedBox(height: 12),
              OutlinedButton.icon(
                key: const Key('relay-copy-peer-json'),
                onPressed: _saving || peer == null ? null : _copyPeerBundleJson,
                style: OutlinedButton.styleFrom(
                  minimumSize: const Size.fromHeight(48),
                  side: BorderSide(
                    color: palette.cyan.withValues(alpha: 0.55),
                    width: 1.25,
                  ),
                  foregroundColor: palette.cyan,
                ),
                icon: Icon(
                  _copiedPeerEntry ? Icons.check : Icons.copy_outlined,
                  size: 18,
                ),
                label: Text(
                  _copiedPeerEntry ? 'Copied peers.json entry' : 'Copy peers.json entry',
                ),
              ),
              if (_copiedPeerEntry) ...[
                const SizedBox(height: 10),
                const SetupInlineBanner(
                  message:
                      'Copied — add this public entry to your hub\'s '
                      'peers.json and reload the hub.',
                  tone: SetupBannerTone.success,
                ),
              ],
            ],
          ),
        ),
        const SizedBox(height: 14),
        OutlinedButton.icon(
          key: const Key('relay-test-connection'),
          onPressed: _probing || _saving || peer == null ? null : _probeRelay,
          style: OutlinedButton.styleFrom(
            minimumSize: const Size.fromHeight(48),
          ),
          icon: _probing
              ? SizedBox.square(
                  dimension: 15,
                  child: CircularProgressIndicator(
                    strokeWidth: 2,
                    color: palette.cyan,
                  ),
                )
              : Icon(
                  Icons.network_check_outlined,
                  size: 18,
                  color: palette.cyan,
                ),
          label: Text(_probing ? 'Testing relay…' : 'Test relay connection'),
        ),
        if (_probeFeedback != null) ...[
          const SizedBox(height: 10),
          SetupInlineBanner(
            message: _probeFeedback!.message,
            tone: _probeFeedback!.tone,
          ),
        ],
      ],
    );
  }

  Widget _buildStep3(BuildContext context, AppPalette palette) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(
          'Pair over Private Relay',
          style: Theme.of(context).textTheme.headlineSmall,
        ),
        const SizedBox(height: 6),
        Text(
          'Now pair this device with a one-time challenge from your hub. '
          'Pairing will travel end-to-end encrypted through your relay.',
          style: Theme.of(context).textTheme.bodySmall,
        ),
        const SizedBox(height: 14),
        DevicePairingDialog(
          authStorage: widget.authStorage!,
          activeRelayConfig: _savedConfig,
          apiFactory: widget.pairingApiFactory,
          presentation: DevicePairingPresentation.embedded,
          onBusyChanged: (busy) {
            if (mounted && busy != _pairingBusy) {
              setState(() => _pairingBusy = busy);
            }
          },
          onPaired: (credential) {
            if (!mounted) return;
            Navigator.of(context).pop(
              RelayWizardResult(
                savedConfig: _savedConfig,
                pairedCredential: credential,
              ),
            );
          },
        ),
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    final busy = _saving || _pairingBusy;

    return PopScope(
      canPop: _step == 1 && !busy,
      onPopInvokedWithResult: (didPop, _) {
        if (didPop) return;
        _handleStepBack();
      },
      child: Scaffold(
        backgroundColor: palette.background,
        appBar: AppBar(
          backgroundColor: palette.background,
          shape: const Border(),
          leading: IconButton(
            tooltip: 'Back',
            onPressed: busy ? null : _handleStepBack,
            icon: const Icon(Icons.arrow_back),
          ),
          title: const Text('Private Relay'),
          actions: [
            Padding(
              padding: const EdgeInsets.only(right: 16),
              child: Center(
                child: Text(
                  'Step $_step of $_totalSteps',
                  style: TextStyle(
                    fontSize: 12.5,
                    fontWeight: FontWeight.w600,
                    fontFeatures: const [FontFeature.tabularFigures()],
                    color: palette.textMuted,
                  ),
                ),
              ),
            ),
          ],
          bottom: PreferredSize(
            preferredSize: const Size.fromHeight(3),
            child: SetupStepProgressBar(step: _step, totalSteps: _totalSteps),
          ),
        ),
        body: _loading
            ? const Center(child: CircularProgressIndicator())
            : SetupKeyboardSafeBody(
                padding: const EdgeInsets.fromLTRB(20, 16, 20, 28),
                bottomBar: _step == 3
                    ? null
                    : SetupBottomBar(
                        primaryKey: _step == 1
                            ? const Key('relay-step1-continue')
                            : const Key('relay-save-continue'),
                        primaryLabel: _step == 1
                            ? 'Continue'
                            : (_totalSteps == 3
                                  ? 'Save & continue to pairing'
                                  : 'Save relay config'),
                        busy: _saving,
                        busyLabel: 'Saving relay config…',
                        errorMessage: _error,
                        onPrimaryPressed: _step == 1
                            ? _validateStep1AndContinue
                            : _saveRelayConfig,
                      ),
                child: switch (_step) {
                  1 => _buildStep1(context, palette),
                  2 => _buildStep2(context, palette),
                  _ => _buildStep3(context, palette),
                },
              ),
      ),
    );
  }
}
