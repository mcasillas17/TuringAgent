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
  });

  final ClientAuthStorage authStorage;
  final String? initialBackendUrl;
  final TuringTlsConfig? initialTlsConfig;
  final BackendConnectionTester? testConnection;
  final BackendTlsConnectionTester? testConnectionWithTls;

  @override
  State<SetupConnectionScreen> createState() => _SetupConnectionScreenState();
}

class _SetupConnectionScreenState extends State<SetupConnectionScreen> {
  final GlobalKey<SetupConnectionFormState> _formKey = GlobalKey();
  bool _saving = false;
  String? _error;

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
            showInlineActionBar: false,
            onSavingChanged: (busy) => setState(() => _saving = busy),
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

  bool _initializedDefaults = false;
  bool _obscureApiKey = true;
  bool _tlsExpanded = false;
  bool _saving = false;
  bool _testing = false;
  int _healthCheckGeneration = 0;
  String _lastUrlText = '';
  String _lastApiKeyText = '';
  String _lastTlsFingerprintText = '';
  String _lastTlsCaPemText = '';
  BackendHealth? _healthResult;
  String? _healthError;
  String? _formError;

  @override
  void initState() {
    super.initState();
    _tlsFingerprint.text =
        widget.initialTlsConfig?.certificateFingerprintSha256 ?? '';
    _tlsCaPem.text = widget.initialTlsConfig?.trustedCaPem ?? '';
    _tlsExpanded =
        _tlsFingerprint.text.trim().isNotEmpty ||
        _tlsCaPem.text.trim().isNotEmpty;
    _lastTlsFingerprintText = _tlsFingerprint.text;
    _lastTlsCaPemText = _tlsCaPem.text;

    _backendUrl.addListener(_invalidateHealthBadge);
    _apiKey.addListener(_invalidateHealthBadge);
    _tlsFingerprint.addListener(_invalidateHealthBadge);
    _tlsCaPem.addListener(_invalidateHealthBadge);
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_initializedDefaults) return;
    _initializedDefaults = true;
    final platform = Theme.of(context).platform;
    final supplied = widget.initialBackendUrl?.trim() ?? '';
    if (supplied.isNotEmpty) {
      final parsed = Uri.tryParse(supplied);
      final isLoopback =
          parsed != null && TuringTlsConfig.isLoopbackHost(parsed.host);
      if (!isLoopback || !isMobilePlatform(platform)) {
        _backendUrl.text = supplied;
      }
    } else {
      _backendUrl.text = defaultDirectUrlForPlatform(platform);
    }
    _lastUrlText = _backendUrl.text;
    _lastApiKeyText = _apiKey.text;
  }

  @override
  void dispose() {
    _backendUrl.removeListener(_invalidateHealthBadge);
    _apiKey.removeListener(_invalidateHealthBadge);
    _tlsFingerprint.removeListener(_invalidateHealthBadge);
    _tlsCaPem.removeListener(_invalidateHealthBadge);
    _backendUrl.dispose();
    _apiKey.dispose();
    _tlsFingerprint.dispose();
    _tlsCaPem.dispose();
    super.dispose();
  }

  void _invalidateHealthBadge() {
    final nextUrl = _backendUrl.text;
    final nextKey = _apiKey.text;
    final nextPin = _tlsFingerprint.text;
    final nextCa = _tlsCaPem.text;
    if (nextUrl == _lastUrlText &&
        nextKey == _lastApiKeyText &&
        nextPin == _lastTlsFingerprintText &&
        nextCa == _lastTlsCaPemText) {
      return;
    }
    _lastUrlText = nextUrl;
    _lastApiKeyText = nextKey;
    _lastTlsFingerprintText = nextPin;
    _lastTlsCaPemText = nextCa;
    _healthCheckGeneration++;
    if (_testing ||
        _healthResult != null ||
        _healthError != null ||
        _formError != null) {
      setState(() {
        _testing = false;
        _healthResult = null;
        _healthError = null;
        _formError = null;
      });
      widget.onErrorChanged?.call(null);
    }
  }

  void _setError(String? message) {
    setState(() => _formError = message);
    widget.onErrorChanged?.call(message);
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
      setState(() {
        _healthResult = null;
        _healthError = 'Enter both a backend URL and API key first.';
      });
      return;
    }
    try {
      TuringTlsConfig.validateBackendUrl(url);
    } on FormatException catch (error) {
      setState(() {
        _healthResult = null;
        _healthError = error.message;
      });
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
        setState(() {
          _healthResult = null;
          _healthError = error.message;
          _tlsExpanded = true;
        });
        return;
      }
    }

    setState(() {
      _testing = true;
      _healthResult = null;
      _healthError = null;
    });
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
      setState(() {
        _healthResult = result;
        _testing = false;
      });
    } on TuringApiException catch (error) {
      if (!mounted || generation != _healthCheckGeneration) return;
      setState(() {
        _healthError = 'Connection failed: ${error.message}';
        _testing = false;
      });
    } on Exception catch (error) {
      if (!mounted || generation != _healthCheckGeneration) return;
      setState(() {
        _healthError = 'Connection failed: $error';
        _testing = false;
      });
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
        setState(() => _tlsExpanded = true);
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
          obscureText: _obscureApiKey,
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
                  tooltip: _obscureApiKey ? 'Show API key' : 'Hide API key',
                  onPressed: () =>
                      setState(() => _obscureApiKey = !_obscureApiKey),
                  icon: Icon(
                    _obscureApiKey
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
              expanded: _tlsExpanded,
              onToggle: () => setState(() => _tlsExpanded = !_tlsExpanded),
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
          if (_healthResult != null) ...[
            const SizedBox(height: 10),
            SetupInlineBanner(
              message: _describeHealth(_healthResult!),
              tone: _healthResult!.ok
                  ? SetupBannerTone.success
                  : SetupBannerTone.error,
            ),
          ],
          if (_healthError != null) ...[
            const SizedBox(height: 10),
            SetupInlineBanner(
              message: _healthError!,
              tone: SetupBannerTone.error,
            ),
          ],
          if (_healthResult != null &&
              _healthResult!.components.isNotEmpty) ...[
            const SizedBox(height: 12),
            ReadinessPanel(health: _healthResult!),
          ],
        ],
        if (widget.showInlineActionBar)
          SetupBottomBar(
            primaryKey: const Key('setup-direct-connect'),
            primaryLabel: 'Connect',
            primaryIcon: Icons.link_rounded,
            busy: _saving,
            busyLabel: 'Connecting…',
            errorMessage: _formError,
            onPrimaryPressed: submit,
            embedded: true,
          ),
      ],
    );
  }
}
