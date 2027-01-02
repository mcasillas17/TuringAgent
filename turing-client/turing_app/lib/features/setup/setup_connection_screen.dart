import 'dart:async';

import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../models/blind_relay.dart';
import '../../networking/api_client.dart';
import '../../networking/auth_storage.dart';
import '../../networking/tls_config.dart';
import '../settings/readiness_panel.dart';
import '../settings/settings_screen.dart';
import 'setup_drafts.dart';
import 'setup_widgets.dart';

/// Result returned when a direct URL + API key connection succeeds during
/// first-run setup.
class DirectConnectionResult {
  const DirectConnectionResult({required this.backendUrl});

  final String backendUrl;
}

/// Native full-screen route for connecting directly with a hub URL and API key.
class SetupConnectionScreen extends StatefulWidget {
  const SetupConnectionScreen({
    super.key,
    required this.authStorage,
    this.initialBackendUrl,
    this.initialTlsConfig,
    this.testConnection,
    this.testConnectionWithTls,
    this.draft,
    this.onSavingChanged,
  });

  final ClientAuthStorage authStorage;
  final String? initialBackendUrl;
  final TuringTlsConfig? initialTlsConfig;
  final BackendConnectionTester? testConnection;
  final BackendTlsConnectionTester? testConnectionWithTls;
  final SetupDirectDraft? draft;
  final ValueChanged<bool>? onSavingChanged;

  @override
  State<SetupConnectionScreen> createState() => _SetupConnectionScreenState();
}

class _SetupConnectionScreenState extends State<SetupConnectionScreen> {
  final GlobalKey<SetupConnectionFormState> _formKey = GlobalKey();
  bool _saving = false;
  String? _error;

  @override
  void initState() {
    super.initState();
    _error = widget.draft?.formError;
  }

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    return PopScope(
      canPop: !_saving,
      child: Scaffold(
        backgroundColor: palette.background,
        appBar: AppBar(
          backgroundColor: palette.background,
          shape: const Border(),
          title: const Text('Direct connection'),
        ),
        body: SetupKeyboardSafeBody(
          bottomBar: SetupBottomBar(
            primaryKey: const Key('setup-direct-connect'),
            primaryLabel: 'Connect',
            primaryIcon: Icons.link_rounded,
            busy: _saving,
            busyLabel: 'Connecting…',
            errorMessage: _error,
            onPrimaryPressed: () => _formKey.currentState?.submit(),
          ),
          child: SetupConnectionForm(
            key: _formKey,
            authStorage: widget.authStorage,
            initialBackendUrl: widget.initialBackendUrl,
            initialTlsConfig: widget.initialTlsConfig,
            testConnection: widget.testConnection,
            testConnectionWithTls: widget.testConnectionWithTls,
            draft: widget.draft,
            showInlineActionBar: false,
            onSavingChanged: (busy) {
              setState(() => _saving = busy);
              widget.onSavingChanged?.call(busy);
            },
            onErrorChanged: (err) => setState(() => _error = err),
            onConnected: (result) {
              if (mounted) {
                Navigator.of(context).pop(result);
              }
            },
          ),
        ),
      ),
    );
  }
}

/// Reusable direct URL + API key + TLS form used by [SetupConnectionScreen]
/// (compact phones) and the right-hand pane of [SetupFlowScreen] (desktop/wide).
class SetupConnectionForm extends StatefulWidget {
  const SetupConnectionForm({
    super.key,
    required this.authStorage,
    required this.onConnected,
    this.initialBackendUrl,
    this.initialTlsConfig,
    this.testConnection,
    this.testConnectionWithTls,
    this.draft,
    this.showInlineActionBar = true,
    this.nestedInSurface = false,
    this.onSavingChanged,
    this.onErrorChanged,
  });

  final ClientAuthStorage authStorage;
  final ValueChanged<DirectConnectionResult> onConnected;
  final String? initialBackendUrl;
  final TuringTlsConfig? initialTlsConfig;
  final BackendConnectionTester? testConnection;
  final BackendTlsConnectionTester? testConnectionWithTls;
  final SetupDirectDraft? draft;
  final bool showInlineActionBar;
  final bool nestedInSurface;
  final ValueChanged<bool>? onSavingChanged;
  final ValueChanged<String?>? onErrorChanged;

  @override
  State<SetupConnectionForm> createState() => SetupConnectionFormState();
}

class SetupConnectionFormState extends State<SetupConnectionForm> {
  final TextEditingController _backendUrl = TextEditingController();
  final TextEditingController _apiKey = TextEditingController();
  final TextEditingController _tlsFingerprint = TextEditingController();
  final TextEditingController _tlsCaPem = TextEditingController();

  SetupDirectDraft? _ownedDraft;
  SetupDirectDraft get _draft => widget.draft ?? _ownedDraft!;

  bool _initializedDefaults = false;
  bool _syncingControllers = false;
  bool _saving = false;
  bool _testing = false;
  int _healthCheckGeneration = 0;
  String? _lastReportedError;

  @override
  void initState() {
    super.initState();
    if (widget.draft == null) {
      _ownedDraft = SetupDirectDraft();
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
    _lastReportedError = _draft.formError;

    _backendUrl.addListener(_invalidateHealthBadge);
    _apiKey.addListener(_invalidateHealthBadge);
    _tlsFingerprint.addListener(_invalidateHealthBadge);
    _tlsCaPem.addListener(_invalidateHealthBadge);
    _draft.addListener(_onDraftChanged);
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_initializedDefaults) return;
    _initializedDefaults = true;
    if (_draft.backendUrlInitialized) return;

    final platform = Theme.of(context).platform;
    final supplied = widget.initialBackendUrl?.trim() ?? '';
    var resolved = '';
    if (supplied.isNotEmpty) {
      final parsed = Uri.tryParse(supplied);
      final isLoopback =
          parsed != null && TuringTlsConfig.isLoopbackHost(parsed.host);
      if (!isLoopback || !isMobilePlatform(platform)) {
        resolved = supplied;
      }
    } else {
      resolved = defaultDirectUrlForPlatform(platform);
    }
    _draft.backendUrl = resolved;
    _draft.backendUrlInitialized = true;
    _syncControllersFromDraft();
  }

  @override
  void didUpdateWidget(SetupConnectionForm oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.draft != widget.draft) {
      (oldWidget.draft ?? _ownedDraft)?.removeListener(_onDraftChanged);
      if (widget.draft == null && _ownedDraft == null) {
        _ownedDraft = SetupDirectDraft();
      }
      _draft.addListener(_onDraftChanged);
      _syncControllersFromDraft();
      _notifyErrorIfChanged();
      setState(() {});
    }
  }

  @override
  void dispose() {
    _draft.removeListener(_onDraftChanged);
    _backendUrl.removeListener(_invalidateHealthBadge);
    _apiKey.removeListener(_invalidateHealthBadge);
    _tlsFingerprint.removeListener(_invalidateHealthBadge);
    _tlsCaPem.removeListener(_invalidateHealthBadge);
    _backendUrl.dispose();
    _apiKey.dispose();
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
      _setText(_backendUrl, _draft.backendUrl);
      _setText(_apiKey, _draft.apiKey);
      _setText(_tlsFingerprint, _draft.tlsFingerprint);
      _setText(_tlsCaPem, _draft.tlsCaPem);
    } finally {
      _syncingControllers = false;
    }
  }

  void _notifyErrorIfChanged() {
    if (_lastReportedError == _draft.formError) return;
    _lastReportedError = _draft.formError;
    widget.onErrorChanged?.call(_draft.formError);
  }

  void _onDraftChanged() {
    if (!mounted) return;
    _syncControllersFromDraft();
    _notifyErrorIfChanged();
    setState(() {});
  }

  void _invalidateHealthBadge() {
    if (_syncingControllers) return;
    final nextUrl = _backendUrl.text;
    final nextKey = _apiKey.text;
    final nextPin = _tlsFingerprint.text;
    final nextCa = _tlsCaPem.text;
    final urlChanged = nextUrl != _draft.backendUrl;
    final keyChanged = nextKey != _draft.apiKey;
    final pinChanged = nextPin != _draft.tlsFingerprint;
    final caChanged = nextCa != _draft.tlsCaPem;
    if (!urlChanged && !keyChanged && !pinChanged && !caChanged) {
      return;
    }
    _healthCheckGeneration++;

    _draft.backendUrl = nextUrl;
    if (urlChanged) {
      _draft.backendUrlInitialized = true;
      _draft.userEditedUrl = true;
    }
    _draft.apiKey = nextKey;
    _draft.tlsFingerprint = nextPin;
    _draft.tlsCaPem = nextCa;
    if (pinChanged || caChanged) {
      _draft.tlsInitialized = true;
      _draft.userEditedTls = true;
    }

    final hadStatus =
        _testing ||
        _draft.healthResult != null ||
        _draft.healthError != null ||
        _draft.formError != null;
    if (hadStatus) {
      _testing = false;
      _draft.healthResult = null;
      _draft.healthError = null;
      _draft.formError = null;
      _draft.notifyChanged();
    }
  }

  void _setError(String? message) {
    _draft.formError = message;
    _draft.notifyChanged();
  }

  void _setSaving(bool busy) {
    setState(() => _saving = busy);
    widget.onSavingChanged?.call(busy);
  }

  Future<void> _pasteApiKey() async {
    if (_saving) return;
    final data = await Clipboard.getData(Clipboard.kTextPlain);
    if (!mounted) return;
    final pasted = data?.text?.trim() ?? '';
    if (pasted.isEmpty) {
      HapticFeedback.lightImpact();
      _setError('Clipboard is empty. Copy your API key first.');
      return;
    }
    HapticFeedback.selectionClick();
    _apiKey.text = pasted;
    _setError(null);
  }

  Future<void> _testConnection() async {
    final tlsTester = widget.testConnectionWithTls;
    final tester = widget.testConnection;
    if ((tlsTester == null && tester == null) || _testing) return;
    final url = _backendUrl.text.trim();
    final key = _apiKey.text.trim();
    final generation = ++_healthCheckGeneration;
    if (url.isEmpty || key.isEmpty) {
      _draft.healthResult = null;
      _draft.healthError = 'Enter both a backend URL and API key first.';
      _draft.notifyChanged();
      return;
    }
    try {
      TuringTlsConfig.validateBackendUrl(url);
    } on FormatException catch (error) {
      _draft.healthResult = null;
      _draft.healthError = error.message;
      _draft.notifyChanged();
      return;
    }
    TuringTlsConfig? tlsConfig;
    if (widget.authStorage is TlsTrustStorage) {
      try {
        tlsConfig = TuringTlsConfig.parseAndValidate(
          trustedCaPem: _tlsCaPem.text,
          certificateFingerprintSha256: _tlsFingerprint.text,
        );
      } on FormatException catch (error) {
        _draft.healthResult = null;
        _draft.healthError = error.message;
        _draft.tlsExpanded = true;
        _draft.notifyChanged();
        return;
      }
    }

    _testing = true;
    _draft.healthResult = null;
    _draft.healthError = null;
    _draft.notifyChanged();
    try {
      final result = tlsTester != null
          ? await tlsTester(
              backendUrl: url,
              apiKey: key,
              tlsConfig: tlsConfig,
            )
          : await tester!(backendUrl: url, apiKey: key);
      if (!mounted || generation != _healthCheckGeneration) return;
      if (result.ok) {
        HapticFeedback.mediumImpact();
      }
      _testing = false;
      _draft.healthResult = result;
      _draft.healthError = null;
      _draft.notifyChanged();
    } on TuringApiException catch (error) {
      if (!mounted || generation != _healthCheckGeneration) return;
      _testing = false;
      _draft.healthResult = null;
      _draft.healthError = 'Connection failed: ${error.message}';
      _draft.notifyChanged();
    } on Exception catch (error) {
      if (!mounted || generation != _healthCheckGeneration) return;
      _testing = false;
      _draft.healthResult = null;
      _draft.healthError = 'Connection failed: $error';
      _draft.notifyChanged();
    }
  }

  /// Validates and saves the direct hub URL, API key, and optional TLS trust
  /// configuration, then notifies [widget.onConnected].
  Future<void> submit() async {
    if (_saving) return;
    final trimmedKey = _apiKey.text.trim();
    if (_backendUrl.text.trim().isEmpty || trimmedKey.isEmpty) {
      HapticFeedback.lightImpact();
      _setError('Enter both a hub URL and an API key to connect.');
      return;
    }

    final String canonicalUrl;
    TuringTlsConfig? tlsConfig;
    try {
      canonicalUrl = TuringTlsConfig.validateBackendUrl(
        _backendUrl.text,
      ).toString();
      if (widget.authStorage is TlsTrustStorage) {
        tlsConfig = TuringTlsConfig.parseAndValidate(
          trustedCaPem: _tlsCaPem.text,
          certificateFingerprintSha256: _tlsFingerprint.text,
        );
      }
    } on FormatException catch (error) {
      HapticFeedback.lightImpact();
      if (error.message.toLowerCase().contains('certificate') ||
          error.message.toLowerCase().contains('pem') ||
          error.message.toLowerCase().contains('fingerprint')) {
        _draft.tlsExpanded = true;
      }
      _setError(error.message);
      return;
    }

    _setSaving(true);
    _setError(null);
    try {
      if (widget.authStorage is TlsTrustStorage) {
        await (widget.authStorage as TlsTrustStorage).saveTlsConfig(tlsConfig);
      }
      if (widget.authStorage is PairedDeviceStorage) {
        await (widget.authStorage as PairedDeviceStorage).clearPairedDevice();
      }
      // If the user started Private Relay setup earlier, backed out, and chose
      // direct URL + API key instead, disable the saved relay (preserving its
      // keys/URL) so the shell connects directly rather than routing a desktop
      // key into an unauthorized relay.
      if (widget.authStorage is BlindRelayStorage) {
        final relayStorage = widget.authStorage as BlindRelayStorage;
        final savedRelay = await relayStorage.readBlindRelayConfig();
        if (savedRelay != null && savedRelay.enabled) {
          await relayStorage.saveBlindRelayConfig(
            BlindRelayConfig(
              enabled: false,
              relayUrl: savedRelay.relayUrl,
              hubId: savedRelay.hubId,
              hubEd25519PublicBase64: savedRelay.hubEd25519PublicBase64,
              hubX25519PublicBase64: savedRelay.hubX25519PublicBase64,
              peerId: savedRelay.peerId,
              peerEd25519SeedBase64: savedRelay.peerEd25519SeedBase64,
              peerEd25519PublicBase64: savedRelay.peerEd25519PublicBase64,
              peerX25519PrivateBase64: savedRelay.peerX25519PrivateBase64,
              peerX25519PublicBase64: savedRelay.peerX25519PublicBase64,
              maxPayloadBytes: savedRelay.maxPayloadBytes,
              envelopeTtlSeconds: savedRelay.envelopeTtlSeconds,
              tlsConfig: savedRelay.tlsConfig,
            ),
          );
        }
      }
      await widget.authStorage.save(
        backendUrl: canonicalUrl,
        apiKey: trimmedKey,
      );
      if (!mounted) return;
      HapticFeedback.heavyImpact();
      widget.onConnected(DirectConnectionResult(backendUrl: canonicalUrl));
    } catch (error) {
      if (!mounted) return;
      HapticFeedback.lightImpact();
      _setError('Could not save connection settings: $error');
    } finally {
      if (mounted) {
        _setSaving(false);
      }
    }
  }

  static String _describeHealth(BackendHealth health) {
    if (!health.ok) return 'Backend reported unhealthy';
    final parts = <String>[
      'Connected',
      if (health.version.isNotEmpty) health.version,
      if (health.schemaVersion.isNotEmpty) 'schema ${health.schemaVersion}',
    ];
    return parts.join(' · ');
  }

  bool get _hasTlsTrust =>
      _tlsFingerprint.text.trim().isNotEmpty ||
      _tlsCaPem.text.trim().isNotEmpty;

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    final platform = Theme.of(context).platform;
    final mobile = isMobilePlatform(platform);
    final canTest =
        widget.testConnection != null || widget.testConnectionWithTls != null;

    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(
          mobile
              ? 'Connect directly to a Turing hub over HTTPS (Tailscale, '
                    'WireGuard, or a home domain). The desktop loopback API '
                    'key only works on the host computer.'
              : 'Stored locally on this machine. Run ./turing connect in '
                    'turing-backend to view your URL and client key.',
          style: Theme.of(context).textTheme.bodySmall,
        ),
        const SizedBox(height: 16),
        TextField(
          key: const Key('setup-direct-url'),
          controller: _backendUrl,
          enabled: !_saving,
          keyboardType: TextInputType.url,
          autocorrect: false,
          enableSuggestions: false,
          textInputAction: TextInputAction.next,
          style: kSetupMonoStyle.copyWith(color: palette.text),
          decoration: InputDecoration(
            labelText: 'Backend URL',
            hintText: hubUrlHintForPlatform(platform),
          ),
        ),
        const SizedBox(height: 12),
        TextField(
          key: const Key('setup-direct-api-key'),
          controller: _apiKey,
          enabled: !_saving,
          obscureText: _draft.obscureApiKey,
          autocorrect: false,
          enableSuggestions: false,
          textInputAction: TextInputAction.done,
          onSubmitted: _saving ? null : (_) => unawaited(submit()),
          style: kSetupMonoStyle.copyWith(color: palette.text),
          decoration: InputDecoration(
            labelText: 'API key',
            suffixIcon: Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                IconButton(
                  key: const Key('setup-direct-paste-key'),
                  tooltip: 'Paste API key',
                  onPressed: _saving ? null : _pasteApiKey,
                  icon: Icon(
                    Icons.content_paste_outlined,
                    size: 19,
                    color: palette.cyan,
                  ),
                ),
                IconButton(
                  tooltip: _draft.obscureApiKey
                      ? 'Show API key'
                      : 'Hide API key',
                  onPressed: () {
                    _draft.obscureApiKey = !_draft.obscureApiKey;
                    _draft.notifyChanged();
                  },
                  icon: Icon(
                    _draft.obscureApiKey
                        ? Icons.visibility_outlined
                        : Icons.visibility_off_outlined,
                    size: 19,
                  ),
                ),
              ],
            ),
          ),
        ),
        if (widget.authStorage is TlsTrustStorage) ...[
          const SizedBox(height: 14),
          SetupSurfaceGroup(
            borderless: widget.nestedInSurface,
            child: SetupDisclosureTile(
              tileKey: const Key('settings-tls-expansion'),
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
                    'Pin your hub\'s SHA-256 certificate fingerprint or paste '
                    'a private CA PEM. TLS verification is never disabled.',
                    style: Theme.of(context).textTheme.bodySmall,
                  ),
                  const SizedBox(height: 10),
                  TextField(
                    key: const Key('settings-tls-fingerprint'),
                    controller: _tlsFingerprint,
                    enabled: !_saving,
                    autocorrect: false,
                    enableSuggestions: false,
                    style: kSetupMonoStyle.copyWith(color: palette.text),
                    decoration: InputDecoration(
                      fillColor: widget.nestedInSurface
                          ? palette.surface
                          : palette.raised,
                      labelText: 'Certificate SHA-256 fingerprint',
                      hintText: 'sha256:aa:bb:cc:...',
                    ),
                  ),
                  const SizedBox(height: 10),
                  TextField(
                    key: const Key('settings-tls-ca-pem'),
                    controller: _tlsCaPem,
                    enabled: !_saving,
                    autocorrect: false,
                    enableSuggestions: false,
                    minLines: 3,
                    maxLines: 5,
                    style: kSetupMonoStyle.copyWith(color: palette.text),
                    decoration: InputDecoration(
                      fillColor: widget.nestedInSurface
                          ? palette.surface
                          : palette.raised,
                      labelText: 'Trusted server CA PEM',
                      hintText: '-----BEGIN CERTIFICATE-----',
                    ),
                  ),
                ],
              ),
            ),
          ),
        ],
        if (canTest) ...[
          const SizedBox(height: 14),
          Wrap(
            spacing: 12,
            runSpacing: 10,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              OutlinedButton.icon(
                key: const Key('settings-test-connection'),
                onPressed: _testing || _saving ? null : _testConnection,
                style: OutlinedButton.styleFrom(
                  minimumSize: const Size(48, 48),
                ),
                icon: _testing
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
                label: Text(_testing ? 'Checking…' : 'Test connection'),
              ),
            ],
          ),
          if (_draft.healthResult != null) ...[
            const SizedBox(height: 10),
            SetupInlineBanner(
              message: _describeHealth(_draft.healthResult!),
              tone: _draft.healthResult!.ok
                  ? SetupBannerTone.success
                  : SetupBannerTone.error,
            ),
          ],
          if (_draft.healthError != null) ...[
            const SizedBox(height: 10),
            SetupInlineBanner(
              message: _draft.healthError!,
              tone: SetupBannerTone.error,
            ),
          ],
          if (_draft.healthResult != null &&
              _draft.healthResult!.components.isNotEmpty) ...[
            const SizedBox(height: 12),
            ReadinessPanel(health: _draft.healthResult!),
          ],
        ],
        if (widget.showInlineActionBar)
          SetupBottomBar(
            primaryKey: const Key('setup-direct-connect'),
            primaryLabel: 'Connect',
            primaryIcon: Icons.link_rounded,
            busy: _saving,
            busyLabel: 'Connecting…',
            errorMessage: _draft.formError,
            onPrimaryPressed: submit,
            embedded: true,
          ),
      ],
    );
  }
}
