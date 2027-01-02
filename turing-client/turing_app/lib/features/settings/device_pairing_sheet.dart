import 'dart:async';
import 'dart:convert';

import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../models/blind_relay.dart';
import '../../models/device.dart';
import '../../networking/api_client.dart';
import '../../networking/auth_storage.dart';
import '../../networking/blind_relay_crypto.dart';
import '../../networking/device_auth_controller.dart';
import '../../networking/tls_config.dart';
import '../setup/setup_drafts.dart';
import '../setup/setup_widgets.dart';

const int _maxPairingDeviceNameBytes = 128;

/// How [DevicePairingDialog] presents itself across form factors and wizard
/// steps.
enum DevicePairingPresentation {
  /// Centered Material 3 dialog for desktop / wide viewports (`>= 840dp`).
  dialog,

  /// Full-screen Material 3 modal route for phones / compact viewports
  /// (`< 840dp`) with a thumb-zone sticky action bar.
  fullScreen,

  /// Embedded inline inside a parent setup step or desktop split pane.
  embedded,
}

/// Opens the adaptive SEC-001 **Pair this device** experience and returns the
/// issued [PairedDeviceCredential] when pairing completes, or `null` if
/// cancelled.
///
/// On compact viewports (`< 840dp`), presents a native full-screen Material 3
/// route with edge-to-edge safe areas and a keyboard-safe sticky bottom action
/// bar. On wide viewports (`>= 840dp`), presents a centered dialog.
Future<PairedDeviceCredential?> showDevicePairingDialog(
  BuildContext context, {
  required ClientAuthStorage authStorage,
  String initialBackendUrl = '',
  String initialDisplayName = '',
  TuringTlsConfig? initialTlsConfig,
  BlindRelayConfig? activeRelayConfig,
  bool isRevokedRepair = false,
  PairingApiFactory? apiFactory,
  ValueChanged<BlindRelayPublicIdentity>? onRelayBundleDetected,
  SetupPairingDraft? draft,
}) {
  final isCompact = MediaQuery.sizeOf(context).width < kSetupWideBreakpoint;
  if (isCompact) {
    return Navigator.of(context).push<PairedDeviceCredential>(
      MaterialPageRoute<PairedDeviceCredential>(
        fullscreenDialog: true,
        builder: (_) => DevicePairingDialog(
          authStorage: authStorage,
          initialBackendUrl: initialBackendUrl,
          initialDisplayName: initialDisplayName,
          initialTlsConfig: initialTlsConfig,
          activeRelayConfig: activeRelayConfig,
          isRevokedRepair: isRevokedRepair,
          apiFactory: apiFactory,
          onRelayBundleDetected: onRelayBundleDetected,
          draft: draft,
          presentation: DevicePairingPresentation.fullScreen,
        ),
      ),
    );
  }
  return showDialog<PairedDeviceCredential>(
    context: context,
    barrierDismissible: false,
    builder: (_) => DevicePairingDialog(
      authStorage: authStorage,
      initialBackendUrl: initialBackendUrl,
      initialDisplayName: initialDisplayName,
      initialTlsConfig: initialTlsConfig,
      activeRelayConfig: activeRelayConfig,
      isRevokedRepair: isRevokedRepair,
      apiFactory: apiFactory,
      onRelayBundleDetected: onRelayBundleDetected,
      draft: draft,
      presentation: DevicePairingPresentation.dialog,
    ),
  );
}

/// Interactive SEC-001 device pairing experience: supports one-tap smart
/// clipboard bundle paste, manual JSON paste, progressive-disclosure manual
/// entry (hub URL, challenge ID, pairing code, nonce), device display name,
/// and optional server TLS CA PEM / SHA-256 fingerprint pinning.
class DevicePairingDialog extends StatefulWidget {
  const DevicePairingDialog({
    super.key,
    required this.authStorage,
    this.initialBackendUrl = '',
    this.initialDisplayName = '',
    this.initialTlsConfig,
    this.activeRelayConfig,
    this.isRevokedRepair = false,
    this.apiFactory,
    this.onRelayBundleDetected,
    this.onPaired,
    this.onBusyChanged,
    this.draft,
    this.presentation = DevicePairingPresentation.dialog,
  });

  final ClientAuthStorage authStorage;
  final String initialBackendUrl;
  final String initialDisplayName;
  final TuringTlsConfig? initialTlsConfig;
  final BlindRelayConfig? activeRelayConfig;
  final bool isRevokedRepair;
  final PairingApiFactory? apiFactory;
  final ValueChanged<BlindRelayPublicIdentity>? onRelayBundleDetected;
  final ValueChanged<PairedDeviceCredential>? onPaired;
  final ValueChanged<bool>? onBusyChanged;
  final SetupPairingDraft? draft;
  final DevicePairingPresentation presentation;

  @override
  State<DevicePairingDialog> createState() => _DevicePairingDialogState();
}

class _DevicePairingDialogState extends State<DevicePairingDialog> {
  final TextEditingController _bundle = TextEditingController();
  final TextEditingController _backendUrl = TextEditingController();
  final TextEditingController _displayName = TextEditingController();
  final TextEditingController _challengeId = TextEditingController();
  final TextEditingController _pairingCode = TextEditingController();
  final TextEditingController _challengeNonce = TextEditingController();
  final TextEditingController _tlsFingerprint = TextEditingController();
  final TextEditingController _tlsCaPem = TextEditingController();

  SetupPairingDraft? _ownedDraft;
  SetupPairingDraft get _draft => widget.draft ?? _ownedDraft!;

  bool _syncingControllers = false;
  bool _pairing = false;

  bool get _nestedInBorderedSurface =>
      widget.presentation != DevicePairingPresentation.fullScreen;

  @override
  void initState() {
    super.initState();
    if (widget.draft == null) {
      _ownedDraft = SetupPairingDraft();
    }
    if (!_draft.backendUrlInitialized) {
      _draft.backendUrl = widget.initialBackendUrl;
      _draft.backendUrlInitialized = true;
    }
    if (!_draft.displayNameInitialized) {
      _draft.displayName = widget.initialDisplayName;
      _draft.deviceNameEditedByUser =
          widget.initialDisplayName.trim().isNotEmpty;
      _draft.displayNameInitialized = true;
    }
    if (!_draft.tlsInitialized) {
      final pin = widget.initialTlsConfig?.certificateFingerprintSha256 ?? '';
      final pem = widget.initialTlsConfig?.trustedCaPem ?? '';
      _draft.tlsFingerprint = pin;
      _draft.tlsCaPem = pem;
      if (!_draft.userToggledTls) {
        _draft.tlsExpanded = pin.trim().isNotEmpty || pem.trim().isNotEmpty;
      }
      _draft.tlsInitialized = true;
    }
    _syncControllersFromDraft();

    _bundle.addListener(_onTextFieldsChanged);
    _backendUrl.addListener(_onTextFieldsChanged);
    _displayName.addListener(_onTextFieldsChanged);
    _challengeId.addListener(_onTextFieldsChanged);
    _pairingCode.addListener(_onTextFieldsChanged);
    _challengeNonce.addListener(_onTextFieldsChanged);
    _tlsFingerprint.addListener(_onTextFieldsChanged);
    _tlsCaPem.addListener(_onTextFieldsChanged);
    _draft.addListener(_onDraftChanged);
  }

  @override
  void didUpdateWidget(DevicePairingDialog oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.draft != widget.draft) {
      (oldWidget.draft ?? _ownedDraft)?.removeListener(_onDraftChanged);
      if (widget.draft == null && _ownedDraft == null) {
        _ownedDraft = SetupPairingDraft();
      }
      _draft.addListener(_onDraftChanged);
      _syncControllersFromDraft();
      setState(() {});
    }
  }

  @override
  void dispose() {
    _draft.removeListener(_onDraftChanged);
    _bundle.removeListener(_onTextFieldsChanged);
    _backendUrl.removeListener(_onTextFieldsChanged);
    _displayName.removeListener(_onTextFieldsChanged);
    _challengeId.removeListener(_onTextFieldsChanged);
    _pairingCode.removeListener(_onTextFieldsChanged);
    _challengeNonce.removeListener(_onTextFieldsChanged);
    _tlsFingerprint.removeListener(_onTextFieldsChanged);
    _tlsCaPem.removeListener(_onTextFieldsChanged);
    _bundle.dispose();
    _backendUrl.dispose();
    _displayName.dispose();
    _challengeId.dispose();
    _pairingCode.dispose();
    _challengeNonce.dispose();
    _tlsFingerprint.dispose();
    _tlsCaPem.dispose();
    _ownedDraft?.close();
    super.dispose();
  }

  static void _setText(TextEditingController controller, String value) {
    if (controller.text == value) return;
    controller.value = TextEditingValue(
      text: value,
      selection: TextSelection.collapsed(offset: value.length),
    );
  }

  void _syncControllersFromDraft() {
    _syncingControllers = true;
    try {
      _setText(_bundle, _draft.bundle);
      _setText(_backendUrl, _draft.backendUrl);
      _setText(_displayName, _draft.displayName);
      _setText(_challengeId, _draft.challengeId);
      _setText(_pairingCode, _draft.pairingCode);
      _setText(_challengeNonce, _draft.challengeNonce);
      _setText(_tlsFingerprint, _draft.tlsFingerprint);
      _setText(_tlsCaPem, _draft.tlsCaPem);
    } finally {
      _syncingControllers = false;
    }
  }

  void _onDraftChanged() {
    if (!mounted) return;
    _syncControllersFromDraft();
    setState(() {});
  }

  void _onTextFieldsChanged() {
    if (_syncingControllers) return;
    final urlChanged = _backendUrl.text != _draft.backendUrl;
    final pinChanged = _tlsFingerprint.text != _draft.tlsFingerprint;
    final caChanged = _tlsCaPem.text != _draft.tlsCaPem;
    _draft
      ..bundle = _bundle.text
      ..backendUrl = _backendUrl.text
      ..displayName = _displayName.text
      ..challengeId = _challengeId.text
      ..pairingCode = _pairingCode.text
      ..challengeNonce = _challengeNonce.text
      ..tlsFingerprint = _tlsFingerprint.text
      ..tlsCaPem = _tlsCaPem.text;
    if (urlChanged) {
      _draft.backendUrlInitialized = true;
      _draft.userEditedUrl = true;
    }
    if (pinChanged || caChanged) {
      _draft.tlsInitialized = true;
      _draft.userEditedTls = true;
    }
  }

  bool get _hasActiveRelay => widget.activeRelayConfig?.enabled == true;

  bool get _hasTlsTrust =>
      _tlsFingerprint.text.trim().isNotEmpty ||
      _tlsCaPem.text.trim().isNotEmpty;

  bool get _showDedicatedHubUrlField =>
      _draft.bundleLoaded &&
      _draft.needsDedicatedHubUrl &&
      !_draft.manualExpanded;

  Future<void> _pasteFromClipboard() async {
    if (_pairing) return;
    final data = await Clipboard.getData(Clipboard.kTextPlain);
    if (!mounted) return;
    final raw = data?.text?.trim() ?? '';
    if (raw.isEmpty) {
      HapticFeedback.lightImpact();
      _draft
        ..error =
            'Clipboard is empty. Copy the pairing bundle on your desktop hub '
            'first, or enter details manually below.'
        ..bundleFeedback = null
        ..detectedRelayHubBundle = null
        ..notifyChanged();
      return;
    }
    _bundle.text = raw;
    _applyBundleText(raw);
  }

  void _applyBundle() {
    final raw = _bundle.text.trim();
    if (raw.isEmpty) {
      _draft
        ..error = 'Paste a JSON pairing bundle from your hub first.'
        ..bundleFeedback = null
        ..detectedRelayHubBundle = null
        ..notifyChanged();
      return;
    }
    _applyBundleText(raw);
  }

  void _applyBundleText(String raw) {
    final mobile = isMobilePlatform(Theme.of(context).platform);
    try {
      final parsed = DevicePairingBundle.parseJsonString(raw);
      HapticFeedback.mediumImpact();
      if (parsed.backendUrl != null) {
        final bundleUri = Uri.tryParse(parsed.backendUrl!);
        final isBundleLoopback =
            bundleUri != null &&
            TuringTlsConfig.isLoopbackHost(bundleUri.host);
        // On Android/iOS, never import a desktop loopback address from the
        // bundle even when the field is empty. On desktop, preserve an
        // already-typed remote URL rather than clobbering it with localhost.
        final allowImportUrl =
            !isBundleLoopback || (!mobile && _draft.backendUrl.trim().isEmpty);
        if (allowImportUrl) {
          _draft.backendUrl = parsed.backendUrl!;
          _draft.backendUrlInitialized = true;
          _draft.userEditedUrl = true;
        }
      }
      _draft.challengeId = parsed.challengeId;
      _draft.pairingCode = parsed.pairingCode;
      _draft.challengeNonce = parsed.challengeNonceBase64Url;
      if (parsed.displayName != null &&
          (!_draft.deviceNameEditedByUser ||
              _draft.displayName.trim().isEmpty)) {
        _draft.displayName = parsed.displayName!;
        _draft.deviceNameEditedByUser = false;
      }
      if (parsed.tlsFingerprintSha256 != null) {
        _draft.tlsFingerprint = parsed.tlsFingerprintSha256!;
        _draft.tlsInitialized = true;
        _draft.userEditedTls = true;
        _draft.tlsExpanded = true;
      }
      if (parsed.tlsCaPem != null) {
        _draft.tlsCaPem = parsed.tlsCaPem!;
        _draft.tlsInitialized = true;
        _draft.userEditedTls = true;
        _draft.tlsExpanded = true;
      }
      _draft.bundleLoaded = true;
      _draft.needsDedicatedHubUrl = _draft.backendUrl.trim().isEmpty;
      _draft.error = null;
      _draft.detectedRelayHubBundle = null;
      _draft.bundleFeedback = _draft.needsDedicatedHubUrl
          ? 'Pairing bundle loaded. Add your hub HTTPS URL, then tap Pair device.'
          : 'Pairing bundle loaded. Review and tap Pair device.';
      _draft.notifyChanged();
    } on FormatException catch (error) {
      // Check if the user pasted a `turing-relay export-pub` hub bundle by
      // mistake so we can offer a one-tap handoff to Private Relay setup.
      BlindRelayPublicIdentity? relayBundle;
      try {
        relayBundle = BlindRelayCrypto.parsePublicIdentityJson(raw);
      } on BlindRelayCryptoException {
        relayBundle = null;
      }
      HapticFeedback.lightImpact();
      _draft
        ..bundleFeedback = null
        ..detectedRelayHubBundle = relayBundle
        ..error = relayBundle != null
            ? 'That looks like a Private Relay hub bundle, not a device '
                  'pairing bundle.'
            : error.message
        ..notifyChanged();
    }
  }

  void _resetBundleToPasteAgain() {
    HapticFeedback.selectionClick();
    _draft
      ..bundleLoaded = false
      ..needsDedicatedHubUrl = false
      ..bundleFeedback = null
      ..error = null
      ..detectedRelayHubBundle = null
      ..notifyChanged();
  }

  void _setPairing(bool value) {
    _pairing = value;
    widget.onBusyChanged?.call(value);
  }

  Future<void> _submit() async {
    if (_pairing) return;
    final platform = Theme.of(context).platform;
    final effectiveDisplayName = _displayName.text.trim().isNotEmpty
        ? _displayName.text.trim()
        : defaultDeviceNameForPlatform(platform);

    _setPairing(true);
    _draft
      ..error = null
      ..detectedRelayHubBundle = null
      ..notifyChanged();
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
        displayName: effectiveDisplayName,
        authStorage: widget.authStorage,
        tlsConfig: tlsConfig,
        apiFactory: widget.apiFactory,
      );
      if (!mounted) return;
      HapticFeedback.heavyImpact();
      if (widget.onPaired != null) {
        widget.onPaired!(credential);
      } else {
        Navigator.of(context).pop(credential);
      }
    } on FormatException catch (error) {
      if (!mounted) return;
      HapticFeedback.lightImpact();
      _draft.error = error.message;
      _revealFieldForValidationError(error.message);
      _draft.notifyChanged();
    } on TuringApiException catch (error) {
      if (!mounted) return;
      HapticFeedback.lightImpact();
      _draft.error = _describePairingError(error);
      if ((error.code == 'unavailable' ||
              error.code == 'deadline_exceeded') &&
          !_draft.needsDedicatedHubUrl) {
        _draft.manualExpanded = true;
      }
      _draft.notifyChanged();
    } catch (error) {
      if (!mounted) return;
      HapticFeedback.lightImpact();
      _draft
        ..error = 'Could not pair this device: $error'
        ..notifyChanged();
    } finally {
      if (mounted) {
        setState(() => _setPairing(false));
      }
    }
  }

  void _revealFieldForValidationError(String message) {
    final lower = message.toLowerCase();
    if (lower.contains('certificate') ||
        lower.contains('pem') ||
        lower.contains('fingerprint')) {
      _draft.tlsExpanded = true;
      return;
    }
    if (lower.contains('hub url') ||
        lower.contains('challenge') ||
        lower.contains('pairing code') ||
        lower.contains('nonce')) {
      _draft.manualExpanded = true;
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
        'Could not reach the hub over HTTPS. Check the URL, network '
            'reachability, and server TLS certificate settings.',
      _ => 'Pairing failed: ${error.message}',
    };
  }

  String _summarizeHubHost() {
    final raw = _backendUrl.text.trim();
    if (raw.isEmpty) {
      return _hasActiveRelay
          ? 'Enter hub HTTPS identity below'
          : 'Enter hub HTTPS address below';
    }
    final uri = Uri.tryParse(raw);
    if (uri != null && uri.host.isNotEmpty) {
      return uri.hasPort ? '${uri.host}:${uri.port}' : uri.host;
    }
    return raw;
  }

  String _shortChallengePreview() {
    final id = _challengeId.text.trim();
    if (id.length <= 22) return id;
    return '${id.substring(0, 18)}…';
  }

  String? _tlsSummaryLabel() {
    final pin = _tlsFingerprint.text.trim();
    if (pin.isNotEmpty) {
      return 'Certificate pinned (${TuringTlsConfig.formatShortFingerprint(pin.replaceFirst(RegExp(r'^sha-?256\s*[:=]\s*', caseSensitive: false), ''))})';
    }
    if (_tlsCaPem.text.trim().isNotEmpty) {
      return 'Custom CA certificate included';
    }
    return null;
  }

  Widget? _buildErrorAction(BuildContext context) {
    final relayBundle = _draft.detectedRelayHubBundle;
    final callback = widget.onRelayBundleDetected;
    if (relayBundle == null || callback == null) return null;
    return TextButton.icon(
      key: const Key('pair-handoff-relay'),
      onPressed: () {
        _draft
          ..bundle = ''
          ..error = null
          ..detectedRelayHubBundle = null
          ..notifyChanged();
        if (widget.presentation != DevicePairingPresentation.embedded &&
            Navigator.of(context).canPop()) {
          Navigator.of(context).pop(null);
        }
        callback(relayBundle);
      },
      icon: const Icon(Icons.vpn_lock_outlined, size: 16),
      label: const Text('Open Private Relay'),
    );
  }

  Widget _buildBundleCard(BuildContext context, AppPalette palette) {
    final disableAnimations = MediaQuery.disableAnimationsOf(context);
    final duration = disableAnimations
        ? Duration.zero
        : const Duration(milliseconds: 200);

    return AnimatedSwitcher(
      duration: duration,
      switchInCurve: Curves.easeOutCubic,
      switchOutCurve: Curves.easeOutCubic,
      child: _draft.bundleLoaded
          ? _buildLoadedBundleSummary(context, palette)
          : _buildPasteBundlePrompt(context, palette),
    );
  }

  Widget _buildPasteBundlePrompt(BuildContext context, AppPalette palette) {
    final borderless = _nestedInBorderedSurface;
    return SetupSurfaceGroup(
      key: const ValueKey('pair-bundle-prompt'),
      borderless: borderless,
      padding: const EdgeInsets.all(16),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Row(
            children: [
              Icon(
                Icons.content_paste_go_rounded,
                size: 19,
                color: palette.cyan,
              ),
              const SizedBox(width: 9),
              Expanded(
                child: Text(
                  'Quick fill from pairing bundle',
                  style: Theme.of(context).textTheme.titleMedium,
                ),
              ),
            ],
          ),
          const SizedBox(height: 6),
          Text(
            'Copy the one-time bundle in Turing → Settings → Paired devices on '
            'your computer, then paste it here.',
            style: Theme.of(context).textTheme.bodySmall,
          ),
          const SizedBox(height: 12),
          OutlinedButton.icon(
            key: const Key('pair-paste-clipboard'),
            onPressed: _pairing ? null : _pasteFromClipboard,
            style: OutlinedButton.styleFrom(
              minimumSize: const Size.fromHeight(48),
              side: BorderSide(
                color: palette.cyan.withValues(alpha: 0.55),
                width: 1.25,
              ),
              foregroundColor: palette.cyan,
            ),
            icon: const Icon(Icons.content_paste_go_rounded, size: 18),
            label: const Text('Paste from clipboard'),
          ),
          const SizedBox(height: 12),
          TextField(
            key: const Key('pair-bundle-input'),
            controller: _bundle,
            enabled: !_pairing,
            autocorrect: false,
            enableSuggestions: false,
            textInputAction: TextInputAction.done,
            minLines: 1,
            maxLines: 3,
            style: kSetupMonoStyle.copyWith(color: palette.text),
            decoration: InputDecoration(
              fillColor: borderless ? palette.surface : palette.raised,
              hintText: '{"v":1,"challengeId":...}',
              hintStyle: kSetupMonoStyle.copyWith(color: palette.textMuted),
            ),
            onSubmitted: _pairing ? null : (_) => _applyBundle(),
          ),
          const SizedBox(height: 8),
          Align(
            alignment: Alignment.centerLeft,
            child: TextButton.icon(
              key: const Key('pair-apply-bundle'),
              onPressed: _pairing ? null : _applyBundle,
              icon: const Icon(Icons.check_circle_outline, size: 17),
              label: const Text('Apply bundle'),
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildLoadedBundleSummary(BuildContext context, AppPalette palette) {
    final tlsSummary = _tlsSummaryLabel();
    final hubMissing = _backendUrl.text.trim().isEmpty;
    final borderless = _nestedInBorderedSurface;

    return SetupSurfaceGroup(
      key: const ValueKey('pair-bundle-loaded'),
      borderless: borderless,
      borderColor: palette.success.withValues(alpha: 0.55),
      padding: const EdgeInsets.all(16),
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
                  _draft.bundleFeedback ?? 'Pairing bundle loaded.',
                  style: TextStyle(
                    fontSize: 13.5,
                    fontWeight: FontWeight.w600,
                    color: palette.success,
                  ),
                ),
              ),
              TextButton(
                key: const Key('pair-paste-again'),
                onPressed: _pairing ? null : _resetBundleToPasteAgain,
                child: const Text('Paste again'),
              ),
            ],
          ),
          const SizedBox(height: 10),
          // Borderless tonal summary well (respects DESIGN.md Zero-Nesting Rule).
          Container(
            padding: const EdgeInsets.all(12),
            decoration: BoxDecoration(
              color: borderless ? palette.surface : palette.raised,
              borderRadius: BorderRadius.circular(10),
            ),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                _SummaryRow(
                  label: 'Hub',
                  value: _summarizeHubHost(),
                  valueColor: hubMissing ? palette.warning : palette.text,
                  palette: palette,
                ),
                const SizedBox(height: 6),
                _SummaryRow(
                  label: 'Challenge',
                  value: _shortChallengePreview(),
                  monospace: true,
                  palette: palette,
                ),
                if (tlsSummary != null) ...[
                  const SizedBox(height: 6),
                  _SummaryRow(
                    label: 'TLS',
                    value: tlsSummary,
                    valueColor: palette.success,
                    palette: palette,
                  ),
                ],
              ],
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildFormFields(BuildContext context, AppPalette palette) {
    final platform = Theme.of(context).platform;
    final relay = widget.activeRelayConfig;

    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (widget.isRevokedRepair) ...[
          const SetupInlineBanner(
            message:
                'This device was revoked on your hub. Paste a fresh one-time '
                'pairing bundle to reconnect.',
            tone: SetupBannerTone.error,
          ),
          const SizedBox(height: 12),
        ],
        if (_hasActiveRelay && relay != null) ...[
          SetupInlineBanner(
            message: 'Pairing over Private Relay · ${relay.hubId}',
            tone: SetupBannerTone.info,
            icon: Icons.vpn_lock_outlined,
          ),
          const SizedBox(height: 12),
        ],
        _buildBundleCard(context, palette),
        const SizedBox(height: 14),
        TextField(
          key: const Key('pair-device-name'),
          controller: _displayName,
          enabled: !_pairing,
          textCapitalization: TextCapitalization.words,
          textInputAction: _showDedicatedHubUrlField
              ? TextInputAction.next
              : TextInputAction.done,
          onChanged: (value) {
            _draft.deviceNameEditedByUser = value.trim().isNotEmpty;
          },
          onSubmitted: _pairing || _showDedicatedHubUrlField
              ? null
              : (_) => unawaited(_submit()),
          decoration: InputDecoration(
            labelText: 'Device name',
            hintText: defaultDeviceNameForPlatform(platform),
          ),
          inputFormatters: const [
            _Utf8ByteLengthFormatter(_maxPairingDeviceNameBytes),
          ],
        ),
        if (_showDedicatedHubUrlField) ...[
          const SizedBox(height: 12),
          TextField(
            key: const Key('pair-hub-url'),
            controller: _backendUrl,
            enabled: !_pairing,
            keyboardType: TextInputType.url,
            autocorrect: false,
            enableSuggestions: false,
            textInputAction: TextInputAction.done,
            onChanged: (_) => setState(() {}),
            onSubmitted: _pairing ? null : (_) => unawaited(_submit()),
            style: kSetupMonoStyle.copyWith(color: palette.text),
            decoration: InputDecoration(
              labelText: 'Hub URL',
              hintText: 'https://turing.example:3000',
              helperText: _hasActiveRelay
                  ? 'Enter your hub\'s HTTPS identity; requests route over '
                        'Private Relay.'
                  : 'Your desktop was on localhost. Enter the HTTPS address '
                        'this device can reach (such as your Tailscale URL).',
              helperMaxLines: 3,
            ),
          ),
        ],
        const SizedBox(height: 14),
        SetupSurfaceGroup(
          borderless: _nestedInBorderedSurface,
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              SetupDisclosureTile(
                tileKey: const Key('pair-manual-expansion'),
                title: 'Enter details manually',
                icon: Icons.edit_note_outlined,
                iconColor: palette.violet,
                expanded: _draft.manualExpanded,
                onToggle: () {
                  _draft.manualExpanded = !_draft.manualExpanded;
                  _draft.notifyChanged();
                },
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    TextField(
                      key: const Key('pair-hub-url'),
                      controller: _backendUrl,
                      enabled: !_pairing,
                      keyboardType: TextInputType.url,
                      autocorrect: false,
                      enableSuggestions: false,
                      textInputAction: TextInputAction.next,
                      onChanged: (_) {
                        if (_draft.bundleLoaded) setState(() {});
                      },
                      style: kSetupMonoStyle.copyWith(color: palette.text),
                      decoration: InputDecoration(
                        fillColor: _nestedInBorderedSurface
                            ? palette.surface
                            : palette.raised,
                        labelText: 'Hub URL',
                        hintText: 'https://turing.example:3000',
                      ),
                    ),
                    const SizedBox(height: 10),
                    TextField(
                      key: const Key('pair-challenge-id'),
                      controller: _challengeId,
                      enabled: !_pairing,
                      autocorrect: false,
                      enableSuggestions: false,
                      textInputAction: TextInputAction.next,
                      style: kSetupMonoStyle.copyWith(color: palette.text),
                      decoration: InputDecoration(
                        fillColor: _nestedInBorderedSurface
                            ? palette.surface
                            : palette.raised,
                        labelText: 'Challenge ID',
                        hintText: 'dch_...',
                      ),
                    ),
                    const SizedBox(height: 10),
                    TextField(
                      key: const Key('pair-pairing-code'),
                      controller: _pairingCode,
                      enabled: !_pairing,
                      obscureText: _draft.obscureCode,
                      autocorrect: false,
                      enableSuggestions: false,
                      textInputAction: TextInputAction.next,
                      style: kSetupMonoStyle.copyWith(color: palette.text),
                      decoration: InputDecoration(
                        fillColor: _nestedInBorderedSurface
                            ? palette.surface
                            : palette.raised,
                        labelText: 'Pairing code',
                        hintText: 'tpc_...',
                        suffixIcon: IconButton(
                          tooltip: _draft.obscureCode
                              ? 'Show pairing code'
                              : 'Hide pairing code',
                          icon: Icon(
                            _draft.obscureCode
                                ? Icons.visibility_outlined
                                : Icons.visibility_off_outlined,
                            size: 19,
                          ),
                          onPressed: () {
                            _draft.obscureCode = !_draft.obscureCode;
                            _draft.notifyChanged();
                          },
                        ),
                      ),
                    ),
                    const SizedBox(height: 10),
                    TextField(
                      key: const Key('pair-challenge-nonce'),
                      controller: _challengeNonce,
                      enabled: !_pairing,
                      autocorrect: false,
                      enableSuggestions: false,
                      textInputAction: TextInputAction.done,
                      onSubmitted: _pairing
                          ? null
                          : (_) => unawaited(_submit()),
                      style: kSetupMonoStyle.copyWith(color: palette.text),
                      decoration: InputDecoration(
                        fillColor: _nestedInBorderedSurface
                            ? palette.surface
                            : palette.raised,
                        labelText: 'Challenge nonce (base64url)',
                      ),
                    ),
                  ],
                ),
              ),
              Divider(height: 1, color: palette.border),
              SetupDisclosureTile(
                tileKey: const Key('pair-tls-expansion'),
                title: 'Server TLS certificate (optional)',
                icon: Icons.verified_user_outlined,
                iconColor: palette.cyan,
                statusLabel: _hasTlsTrust ? 'Pinned' : null,
                statusColor: palette.success,
                expanded: _draft.tlsExpanded,
                onToggle: () {
                  _draft.tlsExpanded = !_draft.tlsExpanded;
                  _draft.userToggledTls = true;
                  _draft.notifyChanged();
                },
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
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
                      autocorrect: false,
                      enableSuggestions: false,
                      textInputAction: TextInputAction.next,
                      style: kSetupMonoStyle.copyWith(color: palette.text),
                      decoration: InputDecoration(
                        fillColor: _nestedInBorderedSurface
                            ? palette.surface
                            : palette.raised,
                        labelText: 'Certificate SHA-256 fingerprint',
                        hintText: 'sha256:aa:bb:cc:...',
                      ),
                    ),
                    const SizedBox(height: 10),
                    TextField(
                      key: const Key('pair-tls-ca-pem'),
                      controller: _tlsCaPem,
                      enabled: !_pairing,
                      autocorrect: false,
                      enableSuggestions: false,
                      minLines: 3,
                      maxLines: 5,
                      style: kSetupMonoStyle.copyWith(color: palette.text),
                      decoration: InputDecoration(
                        fillColor: _nestedInBorderedSurface
                            ? palette.surface
                            : palette.raised,
                        labelText: 'Trusted server CA PEM',
                        hintText: '-----BEGIN CERTIFICATE-----',
                      ),
                    ),
                  ],
                ),
              ),
            ],
          ),
        ),
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    final primaryLabel = _hasActiveRelay ? 'Pair over relay' : 'Pair device';

    if (widget.presentation == DevicePairingPresentation.fullScreen) {
      return PopScope(
        canPop: !_pairing,
        child: Scaffold(
          backgroundColor: palette.background,
          appBar: AppBar(
            backgroundColor: palette.background,
            shape: const Border(),
            leading: IconButton(
              tooltip: 'Close',
              onPressed: _pairing
                  ? null
                  : () => Navigator.of(context).pop(null),
              icon: const Icon(Icons.close),
            ),
            title: const Text('Pair this device'),
          ),
          body: SetupKeyboardSafeBody(
            bottomBar: SetupBottomBar(
              primaryKey: const Key('pair-submit'),
              primaryLabel: primaryLabel,
              primaryIcon: Icons.phonelink_lock_outlined,
              busy: _pairing,
              busyLabel: 'Pairing device…',
              errorMessage: _draft.error,
              errorAction: _buildErrorAction(context),
              onPrimaryPressed: _submit,
            ),
            child: _buildFormFields(context, palette),
          ),
        ),
      );
    }

    if (widget.presentation == DevicePairingPresentation.embedded) {
      return Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          _buildFormFields(context, palette),
          SetupBottomBar(
            primaryKey: const Key('pair-submit'),
            primaryLabel: primaryLabel,
            primaryIcon: Icons.phonelink_lock_outlined,
            busy: _pairing,
            busyLabel: 'Pairing device…',
            errorMessage: _draft.error,
            errorAction: _buildErrorAction(context),
            onPrimaryPressed: _submit,
            embedded: true,
          ),
        ],
      );
    }

    // Wide desktop dialog presentation.
    final viewportWidth = MediaQuery.sizeOf(context).width;
    final dialogWidth = viewportWidth < 540 ? viewportWidth - 48 : 500.0;

    return PopScope(
      canPop: !_pairing,
      child: AlertDialog(
        insetPadding: const EdgeInsets.symmetric(horizontal: 20, vertical: 20),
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
                _buildFormFields(context, palette),
                if (_draft.error != null) ...[
                  const SizedBox(height: 12),
                  SetupInlineBanner(
                    message: _draft.error!,
                    tone: SetupBannerTone.error,
                    action: _buildErrorAction(context),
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
            child: Text(_pairing ? 'Pairing device…' : primaryLabel),
          ),
        ],
      ),
    );
  }
}

class _SummaryRow extends StatelessWidget {
  const _SummaryRow({
    required this.label,
    required this.value,
    required this.palette,
    this.valueColor,
    this.monospace = false,
  });

  final String label;
  final String value;
  final AppPalette palette;
  final Color? valueColor;
  final bool monospace;

  @override
  Widget build(BuildContext context) {
    final labelWidth = MediaQuery.textScalerOf(context).scale(84);
    return Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        SizedBox(
          width: labelWidth,
          child: Text(
            label,
            style: TextStyle(
              fontSize: 12,
              fontWeight: FontWeight.w600,
              color: palette.textMuted,
            ),
          ),
        ),
        Expanded(
          child: Text(
            value,
            style: (monospace ? kSetupMonoStyle : const TextStyle(fontSize: 13))
                .copyWith(color: valueColor ?? palette.text),
          ),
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
