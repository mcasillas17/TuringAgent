import 'dart:async';

import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../logic/theme_logic.dart';
import '../../models/blind_relay.dart';
import '../../models/device.dart';
import '../../models/model_provider.dart';
import '../../networking/api_client.dart';
import '../../networking/auth_storage.dart';
import '../../networking/database_unlock_agent.dart';
import '../../networking/device_auth_controller.dart';
import '../../networking/tls_config.dart';
import '../../ui/widgets/turing_mark.dart';
import '../chat/model_provider_selector.dart';
import '../setup/setup_widgets.dart';
import '../workspace/provider_section_header.dart';
import 'database_security_section.dart';
import 'device_pairing_sheet.dart';
import 'devices_section.dart';
import 'private_relay_section.dart';
import 'readiness_panel.dart';
import 'server_settings_section.dart';

typedef BackendConnectionTester =
    Future<BackendHealth> Function({
      required String backendUrl,
      required String apiKey,
    });

typedef BackendTlsConnectionTester =
    Future<BackendHealth> Function({
      required String backendUrl,
      required String apiKey,
      TuringTlsConfig? tlsConfig,
    });

class SettingsScreen extends StatefulWidget {
  const SettingsScreen({
    super.key,
    required this.authStorage,
    this.onSaved,
    this.initialBackendUrl = 'http://localhost:3000',
    this.initialApiKey = '',
    this.embedded = false,
    this.loadLocalEngine,
    this.loadLocalEnginesConfig,
    this.onOpenProviders,
    this.testConnection,
    this.testConnectionWithTls,
    this.pairingApiFactory,
    this.deviceAuthStatus = DeviceAuthStatus.notPaired,
    this.blindRelayStatus,
    this.apiClient,
  });

  final ClientAuthStorage authStorage;
  final VoidCallback? onSaved;
  final String initialBackendUrl;
  final String initialApiKey;
  final bool embedded;

  /// Reads which engine and model serve the local route. Absent before the
  /// app has a backend to ask; the local entry then reads only "Local".
  final Future<LocalEngine?> Function()? loadLocalEngine;

  /// Reads all local inference engines advertised by the backend (DS4, Ollama,
  /// and any local OpenAI-compatible server). Falls back to [apiClient] or
  /// [loadLocalEngine] when omitted.
  final Future<LocalEnginesConfig> Function()? loadLocalEnginesConfig;

  /// Optional callback to open the dedicated Providers workspace surface from
  /// the Cloud Model Providers subsection.
  final VoidCallback? onOpenProviders;

  /// Probes the backend URL and API key typed in the form via `HealthService`.
  final BackendConnectionTester? testConnection;

  /// Optional TLS-aware connection tester used when custom CA PEM or
  /// certificate fingerprint pinning is configured.
  final BackendTlsConnectionTester? testConnectionWithTls;

  /// Optional API factory injected into the SEC-001 **Pair this device** flow.
  final PairingApiFactory? pairingApiFactory;

  /// Current paired-device authentication status when connected as a paired
  /// device.
  final DeviceAuthStatus deviceAuthStatus;

  /// Current MOB-002 blind-relay transport status when private relay is enabled.
  final BlindRelayStatus? blindRelayStatus;

  /// Authenticated backend API for managing paired remote devices. Absent
  /// before the app is configured.
  final TuringApi? apiClient;

  @override
  State<SettingsScreen> createState() => _SettingsScreenState();
}

class _SettingsScreenState extends State<SettingsScreen> {
  late final TextEditingController _backendUrl;
  late final TextEditingController _apiKey;
  final TextEditingController _tlsFingerprint = TextEditingController();
  final TextEditingController _tlsCaPem = TextEditingController();
  String _modelProvider = localModelProvider;
  String? _selectedLocalEngineId;
  LocalEngine? _localEngine;
  LocalEnginesConfig _localEnginesConfig = const LocalEnginesConfig();
  PairedDeviceIdentity? _pairedDevice;
  TuringTlsConfig? _loadedTlsConfig;
  BlindRelayConfig? _loadedRelayConfig;
  bool _saving = false;
  bool _testing = false;
  bool _obscureApiKey = true;
  int _healthCheckGeneration = 0;
  String _lastUrlText = '';
  String _lastApiKeyText = '';
  String _lastTlsFingerprintText = '';
  String _lastTlsCaPemText = '';
  BackendHealth? _healthResult;
  String? _healthError;
  BackendHealth? _liveHealth;
  String? _liveHealthError;
  bool _loadingLiveHealth = false;

  @override
  void initState() {
    super.initState();
    _backendUrl = TextEditingController(text: widget.initialBackendUrl);
    _apiKey = TextEditingController(text: widget.initialApiKey);
    _lastUrlText = _backendUrl.text;
    _lastApiKeyText = _apiKey.text;
    _backendUrl.addListener(_invalidateHealthBadge);
    _apiKey.addListener(_invalidateHealthBadge);
    _tlsFingerprint.addListener(_invalidateHealthBadge);
    _tlsCaPem.addListener(_invalidateHealthBadge);
    unawaited(_loadModelProvider());
    unawaited(_loadLocalEngine());
    unawaited(_loadLiveHealth());
    unawaited(_loadMobileTrustAndPairing());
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
    if (_testing || _healthResult != null || _healthError != null) {
      setState(() {
        _testing = false;
        _healthResult = null;
        _healthError = null;
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    final body = SafeArea(
      top: false,
      child: SingleChildScrollView(
        padding: const EdgeInsets.fromLTRB(20, 16, 20, 28),
        child: Center(
        child: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 640),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              if (!widget.embedded) ...[
                Row(
                  children: [
                    const TuringMark(size: 32),
                    const SizedBox(width: 12),
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(
                            'Connect to your Turing backend',
                            style: TextStyle(
                              fontSize: 18,
                              fontWeight: FontWeight.w700,
                              letterSpacing: -0.2,
                              color: palette.text,
                            ),
                          ),
                          const SizedBox(height: 2),
                          Text(
                            'Stored locally on this machine. Run ./turing connect '
                            'in turing-backend to view your URL and client key.',
                            style: TextStyle(
                              fontSize: 12.5,
                              height: 1.45,
                              color: palette.textMuted,
                            ),
                          ),
                        ],
                      ),
                    ),
                  ],
                ),
                const SizedBox(height: 14),
              ],
              if (_showMobilePairingAboveConnection) ...[
                _buildMobilePairingCard(context, palette),
                const SizedBox(height: 14),
              ],
              Container(
                padding: const EdgeInsets.all(16),
                decoration: BoxDecoration(
                  color: palette.surface,
                  borderRadius: BorderRadius.circular(12),
                  border: Border.all(color: palette.border, width: 1.25),
                ),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Row(
                      children: [
                        Icon(
                          Icons.dns_outlined,
                          size: 16,
                          color: palette.violet,
                        ),
                        const SizedBox(width: 8),
                        Text(
                          'Connection',
                          style: TextStyle(
                            fontSize: 14.5,
                            fontWeight: FontWeight.w600,
                            color: palette.text,
                          ),
                        ),
                      ],
                    ),
                    const SizedBox(height: 14),
                    TextField(
                      controller: _backendUrl,
                      autocorrect: false,
                      enableSuggestions: false,
                      textInputAction: TextInputAction.next,
                      style: kSetupMonoStyle.copyWith(color: palette.text),
                      decoration: InputDecoration(
                        labelText: 'Backend URL',
                        hintText: hubUrlHintForPlatform(
                          Theme.of(context).platform,
                        ),
                      ),
                      keyboardType: TextInputType.url,
                    ),
                    const SizedBox(height: 12),
                    TextField(
                      controller: _apiKey,
                      autocorrect: false,
                      enableSuggestions: false,
                      textInputAction: TextInputAction.done,
                      onSubmitted: _saving ? null : (_) => unawaited(_save()),
                      style: kSetupMonoStyle.copyWith(color: palette.text),
                      decoration: InputDecoration(
                        labelText: 'API key',
                        suffixIcon: IconButton(
                          tooltip: _obscureApiKey
                              ? 'Show API key'
                              : 'Hide API key',
                          icon: Icon(
                            _obscureApiKey
                                ? Icons.visibility_outlined
                                : Icons.visibility_off_outlined,
                            size: 18,
                          ),
                          onPressed: () =>
                              setState(() => _obscureApiKey = !_obscureApiKey),
                        ),
                      ),
                      obscureText: _obscureApiKey,
                    ),
                    if (widget.authStorage is TlsTrustStorage) ...[
                      const SizedBox(height: 10),
                      Material(
                        type: MaterialType.transparency,
                        child: ExpansionTile(
                          key: const Key('settings-tls-expansion'),
                          tilePadding: EdgeInsets.zero,
                          leading: Icon(
                            Icons.verified_user_outlined,
                            size: 16,
                            color: palette.cyan,
                          ),
                          title: Text(
                            'Server TLS certificate (optional)',
                            style: Theme.of(context).textTheme.titleSmall,
                          ),
                          children: [
                            const SizedBox(height: 6),
                            Text(
                              'Pin your hub\'s SHA-256 certificate fingerprint '
                              'or paste a private CA PEM. TLS verification is '
                              'never disabled.',
                              style: Theme.of(context).textTheme.bodySmall,
                            ),
                            const SizedBox(height: 10),
                            TextField(
                              key: const Key('settings-tls-fingerprint'),
                              controller: _tlsFingerprint,
                              autocorrect: false,
                              enableSuggestions: false,
                              decoration: const InputDecoration(
                                labelText: 'Certificate SHA-256 fingerprint',
                                hintText: 'sha256:aa:bb:cc:...',
                              ),
                            ),
                            const SizedBox(height: 10),
                            TextField(
                              key: const Key('settings-tls-ca-pem'),
                              controller: _tlsCaPem,
                              autocorrect: false,
                              enableSuggestions: false,
                              minLines: 3,
                              maxLines: 5,
                              decoration: const InputDecoration(
                                labelText: 'Trusted server CA PEM',
                                hintText: '-----BEGIN CERTIFICATE-----',
                              ),
                            ),
                            const SizedBox(height: 6),
                          ],
                        ),
                      ),
                    ],
                    if (widget.testConnection != null ||
                        widget.testConnectionWithTls != null) ...[
                      const SizedBox(height: 14),
                      Wrap(
                        spacing: 12,
                        runSpacing: 8,
                        crossAxisAlignment: WrapCrossAlignment.center,
                        children: [
                          OutlinedButton.icon(
                            key: const Key('settings-test-connection'),
                            onPressed: _testing ? null : _testConnection,
                            icon: _testing
                                ? SizedBox.square(
                                    dimension: 14,
                                    child: CircularProgressIndicator(
                                      strokeWidth: 2,
                                      color: palette.cyan,
                                    ),
                                  )
                                : Icon(
                                    Icons.network_check_outlined,
                                    size: 16,
                                    color: palette.cyan,
                                  ),
                            label: Text(
                              _testing ? 'Checking...' : 'Test connection',
                            ),
                          ),
                          if (_healthResult != null)
                            _HealthPill(
                              ok: _healthResult!.ok,
                              label: _describeHealth(_healthResult!),
                              palette: palette,
                            ),
                          if (_healthError != null)
                            _HealthPill(
                              ok: false,
                              label: _healthError!,
                              palette: palette,
                            ),
                        ],
                      ),
                    ],
                  ],
                ),
              ),
              if (_displayedReadiness != null) ...[
                const SizedBox(height: 14),
                ReadinessPanel(
                  health: _displayedReadiness!,
                  onRefresh: widget.apiClient is BackendHealthApi
                      ? _refreshLiveHealth
                      : null,
                  refreshing: _loadingLiveHealth,
                ),
              ] else if (_liveHealthError != null) ...[
                const SizedBox(height: 14),
                Container(
                  padding: const EdgeInsets.all(14),
                  decoration: BoxDecoration(
                    color: palette.errorContainer,
                    borderRadius: BorderRadius.circular(12),
                    border: Border.all(
                      color: palette.danger.withValues(alpha: 0.45),
                    ),
                  ),
                  child: Wrap(
                    spacing: 12,
                    runSpacing: 8,
                    crossAxisAlignment: WrapCrossAlignment.center,
                    alignment: WrapAlignment.spaceBetween,
                    children: [
                      Row(
                        mainAxisSize: MainAxisSize.min,
                        children: [
                          Icon(
                            Icons.error_outline,
                            size: 16,
                            color: palette.onErrorContainer,
                          ),
                          const SizedBox(width: 8),
                          Flexible(
                            child: Text(
                              _liveHealthError!,
                              style: TextStyle(
                                fontSize: 12.5,
                                color: palette.onErrorContainer,
                              ),
                            ),
                          ),
                        ],
                      ),
                      TextButton.icon(
                        key: const Key('readiness-retry'),
                        onPressed: _loadingLiveHealth
                            ? null
                            : _refreshLiveHealth,
                        icon: const Icon(Icons.refresh, size: 15),
                        label: const Text('Retry'),
                      ),
                    ],
                  ),
                ),
              ],
              const SizedBox(height: 14),
              Container(
                key: const Key('settings-model-providers-card'),
                padding: const EdgeInsets.all(16),
                decoration: BoxDecoration(
                  color: palette.surface,
                  borderRadius: BorderRadius.circular(12),
                  border: Border.all(color: palette.border, width: 1.25),
                ),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Wrap(
                      spacing: 12,
                      runSpacing: 10,
                      crossAxisAlignment: WrapCrossAlignment.center,
                      alignment: WrapAlignment.spaceBetween,
                      children: [
                        Text(
                          'Model providers',
                          style: Theme.of(context).textTheme.titleMedium,
                        ),
                        ModelProviderSelector(
                          value: _modelProvider,
                          localEngineLabel: _localEngine?.label,
                          localEngines: _localEnginesConfig.engines,
                          defaultLocalEngineId:
                              _localEnginesConfig.defaultEngineId,
                          selectedLocalEngineId: _selectedLocalEngineId,
                          onChanged: (value) => setState(() {
                            _modelProvider = value;
                          }),
                          onLocalEngineChanged: (engineId) => setState(() {
                            _modelProvider = localModelProvider;
                            _selectedLocalEngineId = engineId;
                          }),
                        ),
                      ],
                    ),
                    const SizedBox(height: 8),
                    Text(
                      _localNote(),
                      style: Theme.of(context).textTheme.bodySmall,
                    ),
                    const SizedBox(height: 14),
                    _buildLocalProvidersSection(context, palette),
                    const SizedBox(height: 14),
                    Divider(height: 1, color: palette.border),
                    const SizedBox(height: 14),
                    _buildCloudProvidersSection(context, palette),
                  ],
                ),
              ),
              const SizedBox(height: 14),
              Align(
                alignment: Alignment.centerLeft,
                child: FilledButton.icon(
                  onPressed: _saving ? null : _save,
                  icon: const Icon(Icons.save, size: 18),
                  label: Text(_saving ? 'Saving...' : 'Save'),
                ),
              ),
              if (!_showMobilePairingAboveConnection) ...[
                const SizedBox(height: 16),
                _buildMobilePairingCard(context, palette),
              ],
              if (widget.authStorage is BlindRelayStorage) ...[
                const SizedBox(height: 16),
                PrivateRelaySection(
                  storage: widget.authStorage as BlindRelayStorage,
                  status: widget.blindRelayStatus,
                  isPairedDevice: _pairedDevice != null,
                  onConfigChanged: widget.onSaved,
                ),
              ],
              const SizedBox(height: 16),
              Container(
                padding: const EdgeInsets.symmetric(
                  horizontal: 18,
                  vertical: 14,
                ),
                decoration: BoxDecoration(
                  color: palette.surface,
                  borderRadius: BorderRadius.circular(12),
                  border: Border.all(color: palette.border, width: 1.25),
                ),
                child: ValueListenableBuilder<ThemeMode>(
                  valueListenable: ThemeLogic().mode,
                  builder: (context, mode, _) {
                    final isDark = mode == ThemeMode.dark;
                    return Wrap(
                      spacing: 12,
                      runSpacing: 10,
                      crossAxisAlignment: WrapCrossAlignment.center,
                      alignment: WrapAlignment.spaceBetween,
                      children: [
                        Row(
                          mainAxisSize: MainAxisSize.min,
                          children: [
                            Icon(
                              Icons.palette_outlined,
                              size: 16,
                              color: palette.violet,
                            ),
                            const SizedBox(width: 8),
                            Text(
                              'Appearance',
                              style: TextStyle(
                                fontSize: 14,
                                fontWeight: FontWeight.w600,
                                color: palette.text,
                              ),
                            ),
                          ],
                        ),
                        Row(
                          mainAxisSize: MainAxisSize.min,
                          children: [
                            _ThemeChoice(
                              key: const Key('settings-theme-dark'),
                              label: 'Dark',
                              icon: Icons.dark_mode_outlined,
                              selected: isDark,
                              palette: palette,
                              onTap: () =>
                                  ThemeLogic().setThemeMode(ThemeMode.dark),
                            ),
                            const SizedBox(width: 8),
                            _ThemeChoice(
                              key: const Key('settings-theme-light'),
                              label: 'Light',
                              icon: Icons.light_mode_outlined,
                              selected: !isDark,
                              palette: palette,
                              onTap: () =>
                                  ThemeLogic().setThemeMode(ThemeMode.light),
                            ),
                          ],
                        ),
                      ],
                    );
                  },
                ),
              ),
              if (widget.apiClient != null) ...[
                const SizedBox(height: 24),
                ServerSettingsSection(apiClient: widget.apiClient!),
                const SizedBox(height: 24),
                DatabaseSecuritySection(
                  apiClient: widget.apiClient!,
                  unlockAgent: DatabaseUnlockAgent(
                    api: widget.apiClient!,
                    keystore: SecureStorageHostKeystore(),
                  ),
                ),
                const SizedBox(height: 24),
                DevicesSection(
                  apiClient: widget.apiClient!,
                  backendUrl: _backendUrl.text.trim(),
                  tlsConfig: _loadedTlsConfig,
                ),
              ],
            ],
          ),
        ),
      ),
    ),
    );

    if (widget.embedded) {
      return body;
    }

    return Scaffold(
      appBar: AppBar(title: const Text('Project Turing Settings')),
      body: body,
    );
  }

  bool get _showMobilePairingAboveConnection =>
      widget.deviceAuthStatus == DeviceAuthStatus.revoked ||
      (!widget.embedded &&
          widget.initialApiKey.isEmpty &&
          widget.apiClient == null &&
          widget.loadLocalEngine == null &&
          widget.loadLocalEnginesConfig == null);

  BackendHealth? get _displayedReadiness {
    final probed = _healthResult;
    if (probed != null && probed.components.isNotEmpty) {
      return probed;
    }
    final live = _liveHealth;
    if (live != null && live.components.isNotEmpty) {
      return live;
    }
    return null;
  }

  Future<void> _refreshLiveHealth() => _loadLiveHealth(clearProbed: true);

  Future<void> _loadLiveHealth({bool clearProbed = false}) async {
    final api = widget.apiClient;
    if (api is! BackendHealthApi || _loadingLiveHealth) return;
    setState(() {
      _loadingLiveHealth = true;
      _liveHealthError = null;
      if (clearProbed) {
        _healthResult = null;
        _healthError = null;
      }
    });
    try {
      final result = await (api as BackendHealthApi).checkHealth();
      if (!mounted) return;
      setState(() {
        _liveHealth = result;
        _liveHealthError = null;
        _loadingLiveHealth = false;
      });
    } on Exception {
      if (!mounted) return;
      setState(() {
        _liveHealth = null;
        _liveHealthError = 'Could not reach the backend to read readiness.';
        _loadingLiveHealth = false;
      });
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

  Future<void> _loadMobileTrustAndPairing() async {
    final storage = widget.authStorage;
    TuringTlsConfig? tls;
    PairedDeviceIdentity? paired;
    BlindRelayConfig? relay;
    if (storage is TlsTrustStorage) {
      try {
        tls = await (storage as TlsTrustStorage).readTlsConfig();
      } catch (_) {}
    }
    if (storage is PairedDeviceStorage) {
      try {
        paired = await (storage as PairedDeviceStorage).readPairedDevice();
      } catch (_) {}
    }
    if (storage is BlindRelayStorage) {
      try {
        relay = await (storage as BlindRelayStorage).readBlindRelayConfig();
      } catch (_) {}
    }
    if (!mounted) return;
    setState(() {
      _loadedTlsConfig = tls;
      _pairedDevice = paired;
      _loadedRelayConfig = relay;
      if (tls?.certificateFingerprintSha256 != null) {
        _tlsFingerprint.text = tls!.certificateFingerprintSha256!;
        _lastTlsFingerprintText = _tlsFingerprint.text;
      }
      if (tls?.trustedCaPem != null) {
        _tlsCaPem.text = tls!.trustedCaPem!;
        _lastTlsCaPemText = _tlsCaPem.text;
      }
    });
  }

  Future<void> _openPairThisDevice() async {
    TuringTlsConfig? currentTls;
    try {
      currentTls = TuringTlsConfig.parseAndValidate(
        trustedCaPem: _tlsCaPem.text,
        certificateFingerprintSha256: _tlsFingerprint.text,
      );
    } on FormatException {
      currentTls = _loadedTlsConfig;
    }
    BlindRelayConfig? currentRelay = _loadedRelayConfig;
    if (widget.authStorage is BlindRelayStorage) {
      try {
        currentRelay = await (widget.authStorage as BlindRelayStorage)
            .readBlindRelayConfig();
        _loadedRelayConfig = currentRelay;
      } catch (_) {}
    }
    if (!mounted) return;
    final credential = await showDevicePairingDialog(
      context,
      authStorage: widget.authStorage,
      initialBackendUrl: _backendUrl.text.trim(),
      initialDisplayName: _pairedDevice?.displayName ?? '',
      initialTlsConfig: currentTls,
      activeRelayConfig: currentRelay,
      isRevokedRepair: widget.deviceAuthStatus == DeviceAuthStatus.revoked,
      apiFactory: widget.pairingApiFactory,
    );
    if (credential == null || !mounted) return;
    await _loadMobileTrustAndPairing();
    if (!mounted) return;
    final savedUrl = await widget.authStorage.readBackendUrl();
    final savedKey = await widget.authStorage.readApiKey();
    if (!mounted) return;
    setState(() {
      if (savedUrl != null) _backendUrl.text = savedUrl;
      if (savedKey != null) _apiKey.text = savedKey;
    });
    widget.onSaved?.call();
    if (Navigator.of(context).canPop()) {
      Navigator.of(context).pop();
    }
  }

  Future<void> _unpairThisDevice() async {
    await DeviceAuthController.clearLocalPairing(widget.authStorage);
    if (!mounted) return;
    setState(() {
      _pairedDevice = null;
      _apiKey.text = '';
    });
    widget.onSaved?.call();
    if (Navigator.of(context).canPop()) {
      Navigator.of(context).pop();
    }
  }

  Widget _buildMobilePairingCard(BuildContext context, AppPalette palette) {
    final paired = _pairedDevice;
    final revoked = widget.deviceAuthStatus == DeviceAuthStatus.revoked;
    final offline = widget.deviceAuthStatus == DeviceAuthStatus.offline;
    final authError = widget.deviceAuthStatus == DeviceAuthStatus.error;
    final refreshing = widget.deviceAuthStatus == DeviceAuthStatus.refreshing;

    return Container(
      key: const Key('settings-mobile-pairing-card'),
      padding: const EdgeInsets.all(16),
      decoration: BoxDecoration(
        color: palette.surface,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(
          color: revoked
              ? palette.danger.withValues(alpha: 0.6)
              : palette.border,
          width: 1.25,
        ),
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
                  Icon(
                    Icons.phonelink_lock_outlined,
                    size: 16,
                    color: revoked ? palette.danger : palette.brand,
                  ),
                  const SizedBox(width: 8),
                  Text(
                    paired != null ? 'This paired device' : 'Mobile pairing',
                    style: TextStyle(
                      fontSize: 14.5,
                      fontWeight: FontWeight.w600,
                      color: palette.text,
                    ),
                  ),
                ],
              ),
              if (paired == null)
                OutlinedButton.icon(
                  key: const Key('settings-pair-this-device'),
                  onPressed: _openPairThisDevice,
                  icon: const Icon(Icons.phonelink_lock_outlined, size: 17),
                  label: const Text('Pair this device'),
                )
              else
                Wrap(
                  spacing: 8,
                  runSpacing: 6,
                  children: [
                    OutlinedButton.icon(
                      key: const Key('settings-pair-again'),
                      onPressed: _openPairThisDevice,
                      icon: const Icon(Icons.sync_lock_outlined, size: 15),
                      label: Text(revoked ? 'Pair again' : 'Re-pair'),
                    ),
                    TextButton(
                      key: const Key('settings-unpair-device'),
                      onPressed: _unpairThisDevice,
                      child: const Text('Unpair'),
                    ),
                  ],
                ),
            ],
          ),
          const SizedBox(height: 8),
          if (paired == null)
            Text(
              'Connecting from a phone or remote device? Pair with a one-time '
              'challenge from your Turing hub using an on-device Ed25519 key '
              'and TLS instead of copying the loopback desktop API key.',
              style: Theme.of(context).textTheme.bodySmall,
            )
          else ...[
            if (revoked) ...[
              Container(
                padding: const EdgeInsets.all(10),
                decoration: BoxDecoration(
                  color: palette.errorContainer,
                  borderRadius: BorderRadius.circular(8),
                ),
                child: Text(
                  'This device was revoked or its credential is no longer '
                  'valid. Pair again with a fresh one-time challenge from '
                  'your hub to reconnect.',
                  style: TextStyle(
                    fontSize: 12.5,
                    color: palette.onErrorContainer,
                  ),
                ),
              ),
              const SizedBox(height: 8),
            ] else if (authError) ...[
              Text(
                'Could not refresh device credentials on this device. Retry '
                'or pair again.',
                style: TextStyle(fontSize: 12.5, color: palette.danger),
              ),
              const SizedBox(height: 6),
            ] else if (offline) ...[
              Text(
                'Hub unreachable — keeping this device\'s Ed25519 identity '
                'ready to refresh automatically once back online.',
                style: TextStyle(fontSize: 12.5, color: palette.warning),
              ),
              const SizedBox(height: 6),
            ] else if (refreshing) ...[
              Text(
                'Refreshing short-lived device token…',
                style: TextStyle(fontSize: 12.5, color: palette.cyan),
              ),
              const SizedBox(height: 6),
            ],
            Text(
              '${paired.displayName} · Key ${paired.shortFingerprint}',
              style: TextStyle(
                fontSize: 13,
                fontWeight: FontWeight.w500,
                color: palette.text,
              ),
            ),
            if (paired.scopes.isNotEmpty) ...[
              const SizedBox(height: 6),
              Wrap(
                spacing: 6,
                runSpacing: 6,
                children: [
                  for (final scope in paired.scopes)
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
                        style: TextStyle(
                          fontSize: 11.5,
                          color: palette.textMuted,
                        ),
                      ),
                    ),
                ],
              ),
            ],
          ],
        ],
      ),
    );
  }

  Widget _buildLocalProvidersSection(BuildContext context, AppPalette palette) {
    final engines = LocalEnginesConfig.withFirstClassEngines(
      _localEnginesConfig.engines,
    );
    final selectedId = _selectedLocalEngineId?.trim() ?? '';
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Wrap(
          spacing: 8,
          runSpacing: 4,
          crossAxisAlignment: WrapCrossAlignment.center,
          children: [
            Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                Icon(
                  Icons.computer_outlined,
                  size: 15,
                  color: palette.success,
                ),
                const SizedBox(width: 6),
                Flexible(
                  child: Text(
                    'Local · runs on this machine',
                    style: TextStyle(
                      fontSize: 13,
                      fontWeight: FontWeight.w600,
                      color: palette.text,
                    ),
                  ),
                ),
              ],
            ),
            Text(
              'No remote egress',
              style: TextStyle(
                fontSize: 11.5,
                fontWeight: FontWeight.w600,
                color: palette.success,
              ),
            ),
          ],
        ),
        const SizedBox(height: 8),
        for (final engine in engines)
          Padding(
            padding: const EdgeInsets.only(bottom: 8),
            child: Builder(
              builder: (_) {
                final isHostDefault = _localEnginesConfig.isDefaultEngine(
                  engine,
                );
                return _SettingsLocalEngineTile(
                  engine: engine,
                  isDefault: isHostDefault,
                  selected:
                      _modelProvider == localModelProvider &&
                      ((selectedId.isNotEmpty &&
                              selectedId == engine.engineId) ||
                          (selectedId.isEmpty &&
                              engine.available &&
                              isHostDefault)),
                  palette: palette,
                  onSelect: engine.available
                      ? () => setState(() {
                          _modelProvider = localModelProvider;
                          // Choosing the host's default follows the host
                          // default (null) rather than hard-pinning an engine
                          // ID that could break if the host later switches.
                          _selectedLocalEngineId = isHostDefault
                              ? null
                              : engine.engineId;
                        })
                      : null,
                );
              },
            ),
          ),
      ],
    );
  }

  Widget _buildCloudProvidersSection(BuildContext context, AppPalette palette) {
    final isCloudFallback = _modelProvider == cloudOpenAiCompatibleProvider;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Wrap(
          spacing: 8,
          runSpacing: 4,
          crossAxisAlignment: WrapCrossAlignment.center,
          children: [
            Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                Icon(Icons.cloud_outlined, size: 15, color: palette.warning),
                const SizedBox(width: 6),
                Flexible(
                  child: Text(
                    'Cloud · non-local',
                    style: TextStyle(
                      fontSize: 13,
                      fontWeight: FontWeight.w600,
                      color: palette.text,
                    ),
                  ),
                ),
              ],
            ),
            Text(
              'Per-run egress consent required',
              style: TextStyle(
                fontSize: 11.5,
                fontWeight: FontWeight.w600,
                color: palette.warning,
              ),
            ),
          ],
        ),
        const SizedBox(height: 8),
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
                'Cloud Model & Agent Providers (per conversation)',
                style: TextStyle(
                  fontSize: 12.5,
                  fontWeight: FontWeight.w600,
                  color: palette.text,
                ),
              ),
              const SizedBox(height: 4),
              Text(
                'Local engines (DS4, Ollama), cloud model providers '
                '(Anthropic, OpenAI, Google Gemini, xAI), and cloud agent '
                'providers (Claude, Codex, Copilot, Antigravity) are managed '
                'on the Providers page, then routed per conversation from the '
                'chat bar.',
                style: TextStyle(
                  fontSize: 12,
                  height: 1.45,
                  color: palette.textMuted,
                ),
              ),
              if (widget.onOpenProviders != null) ...[
                const SizedBox(height: 8),
                OutlinedButton.icon(
                  key: const Key('settings-open-providers'),
                  onPressed: () {
                    if (Navigator.of(context).canPop()) {
                      Navigator.of(context).pop();
                    }
                    widget.onOpenProviders?.call();
                  },
                  icon: const Icon(Icons.open_in_new, size: 15),
                  label: const Text('Manage providers'),
                ),
              ],
            ],
          ),
        ),
        const SizedBox(height: 8),
        Semantics(
          selected: isCloudFallback,
          inMutuallyExclusiveGroup: true,
          child: Material(
            color: isCloudFallback
                ? Color.alphaBlend(
                    palette.warning.withValues(
                      alpha: palette.isDark ? 0.16 : 0.10,
                    ),
                    palette.raised,
                  )
                : palette.raised,
            borderRadius: BorderRadius.circular(10),
            child: InkWell(
              key: const Key('settings-cloud-openai-compatible'),
              borderRadius: BorderRadius.circular(10),
              onTap: () => setState(() {
                _modelProvider = cloudOpenAiCompatibleProvider;
              }),
              child: Padding(
                padding: const EdgeInsets.all(12),
                child: Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Icon(
                      isCloudFallback
                          ? Icons.radio_button_checked
                          : Icons.radio_button_unchecked,
                      size: 18,
                      color: isCloudFallback
                          ? palette.warning
                          : palette.textMuted,
                    ),
                    const SizedBox(width: 10),
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(
                            'OpenAI-compatible (global fallback)',
                            style: TextStyle(
                              fontSize: 13,
                              fontWeight: FontWeight.w600,
                              color: palette.text,
                            ),
                          ),
                          const SizedBox(height: 3),
                          Text(
                            'Sends unrouted chats to your backend\'s global '
                            'OpenAI-compatible endpoint. Requires a destination '
                            'and data-category confirmation for every send.',
                            style: TextStyle(
                              fontSize: 12,
                              height: 1.4,
                              color: palette.textMuted,
                            ),
                          ),
                        ],
                      ),
                    ),
                  ],
                ),
              ),
            ),
          ),
        ),
      ],
    );
  }

  /// Where the local route runs, naming the selected or default engine and
  /// model once known.
  String _localNote() {
    final selectedId = _selectedLocalEngineId?.trim() ?? '';
    final chosen = selectedId.isNotEmpty
        ? _localEnginesConfig.engineById(selectedId)
        : _localEnginesConfig.defaultEngine;
    if (chosen != null && chosen.available) {
      final serving = chosen.model.isEmpty
          ? chosen.effectiveLabel
          : '${chosen.effectiveLabel} serving ${chosen.model}';
      return 'Local runs on this machine: $serving.';
    }
    final engine = _localEngine;
    if (engine == null) return 'Local runs entirely on this machine.';
    final serving = engine.label.isEmpty
        ? engine.model
        : '${engine.label} serving ${engine.model}';
    return 'Local runs on this machine: $serving.';
  }

  Future<void> _loadLocalEngine() async {
    final loadConfig = widget.loadLocalEnginesConfig;
    if (loadConfig != null) {
      try {
        final config = await loadConfig();
        if (!mounted) return;
        final preferred = config.defaultEngine;
        setState(() {
          _localEnginesConfig = config;
          if (preferred != null && preferred.available) {
            _localEngine = LocalEngine(
              label: preferred.effectiveLabel,
              model: preferred.model,
            );
          }
        });
        return;
      } on Exception {
        // Fall through to legacy loader or offline state.
      }
    }
    final loadLegacy = widget.loadLocalEngine;
    if (loadLegacy != null) {
      try {
        final engine = await loadLegacy();
        if (!mounted) return;
        if (engine != null) {
          setState(() {
            _localEngine = engine;
            _localEnginesConfig = LocalEnginesConfig.fromLegacyLocalEngine(
              engine,
            );
          });
        }
        return;
      } on Exception {
        // The note and the entry stay generic; settings must work offline.
      }
    }
    final api = widget.apiClient;
    if (api == null) return;
    try {
      final config = await api.getLocalEnginesConfig();
      if (!mounted) return;
      final preferred = config.defaultEngine;
      setState(() {
        _localEnginesConfig = config;
        if (preferred != null && preferred.available) {
          _localEngine = LocalEngine(
            label: preferred.effectiveLabel,
            model: preferred.model,
          );
        }
      });
    } on Exception {
      // Settings must stay usable offline.
    }
  }

  Future<void> _loadModelProvider() async {
    final stored = await widget.authStorage.readModelProvider();
    final storedLocalEngine = await widget.authStorage.readLocalEngineId();
    if (!mounted) return;
    setState(() {
      if (stored != null && stored.isNotEmpty) {
        _modelProvider = stored;
      }
      if (storedLocalEngine != null && storedLocalEngine.isNotEmpty) {
        _selectedLocalEngineId = storedLocalEngine;
      }
    });
  }

  Future<void> _save() async {
    setState(() => _saving = true);
    // Without this the button just flashes and nothing else happens: any
    // failure below escapes as an unhandled async error, leaving the user with
    // no result and no reason.
    try {
      final canonicalUrl = TuringTlsConfig.validateBackendUrl(
        _backendUrl.text,
      ).toString();
      final trimmedKey = _apiKey.text.trim();
      if (widget.authStorage is TlsTrustStorage) {
        final tlsConfig = TuringTlsConfig.parseAndValidate(
          trustedCaPem: _tlsCaPem.text,
          certificateFingerprintSha256: _tlsFingerprint.text,
        );
        await (widget.authStorage as TlsTrustStorage).saveTlsConfig(tlsConfig);
        _loadedTlsConfig = tlsConfig;
      }
      // If the user manually edited credentials away from a paired device's
      // token or hub URL, clear the old paired identity so token refresh
      // cannot overwrite the manual key or send the old device ID to a new hub.
      if (widget.authStorage is PairedDeviceStorage && _pairedDevice != null) {
        final previousKey = (await widget.authStorage.readApiKey())?.trim();
        final previousUrl = (await widget.authStorage.readBackendUrl())
            ?.trim()
            .replaceFirst(RegExp(r'/+$'), '');
        if (trimmedKey != previousKey || canonicalUrl != previousUrl) {
          await (widget.authStorage as PairedDeviceStorage).clearPairedDevice();
          _pairedDevice = null;
        }
      }
      await widget.authStorage.save(
        backendUrl: canonicalUrl,
        apiKey: trimmedKey,
      );
      await widget.authStorage.saveModelProvider(_modelProvider);
      await widget.authStorage.saveLocalEngineId(
        _modelProvider == localModelProvider ? _selectedLocalEngineId : null,
      );
      if (!mounted) return;
      widget.onSaved?.call();
      if (Navigator.of(context).canPop()) {
        Navigator.of(context).pop();
      }
    } on FormatException catch (error) {
      if (!mounted) return;
      ScaffoldMessenger.of(
        context,
      ).showSnackBar(SnackBar(content: Text(error.message)));
    } catch (error) {
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text('Could not save settings: $error')),
      );
    } finally {
      if (mounted) setState(() => _saving = false);
    }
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
}

class _SettingsLocalEngineTile extends StatelessWidget {
  const _SettingsLocalEngineTile({
    required this.engine,
    required this.isDefault,
    required this.selected,
    required this.palette,
    required this.onSelect,
  });

  final LocalEngineDescriptor engine;
  final bool isDefault;
  final bool selected;
  final AppPalette palette;
  final VoidCallback? onSelect;

  @override
  Widget build(BuildContext context) {
    final available = engine.available;
    final details = <String>[
      if (engine.model.isNotEmpty) engine.model,
      if (engine.maxContextTokens > 0)
        '${formatProviderTokenCount(engine.maxContextTokens)} ctx',
    ];
    return Semantics(
      selected: selected,
      inMutuallyExclusiveGroup: true,
      enabled: available,
      child: Material(
        color: selected
            ? Color.alphaBlend(
                palette.success.withValues(alpha: palette.isDark ? 0.16 : 0.10),
                palette.raised,
              )
            : palette.raised,
        borderRadius: BorderRadius.circular(10),
        child: InkWell(
          key: Key('settings-local-engine-${engine.engineId}'),
          borderRadius: BorderRadius.circular(10),
          onTap: onSelect,
          child: Padding(
            padding: const EdgeInsets.all(12),
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Icon(
                  available
                      ? (selected
                            ? Icons.radio_button_checked
                            : Icons.radio_button_unchecked)
                      : Icons.block_outlined,
                  size: 18,
                  color: available
                      ? (selected ? palette.success : palette.textMuted)
                      : palette.textMuted.withValues(alpha: 0.65),
                ),
                const SizedBox(width: 10),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Wrap(
                        spacing: 6,
                        runSpacing: 4,
                        crossAxisAlignment: WrapCrossAlignment.center,
                        children: [
                          Text(
                            engine.effectiveLabel,
                            style: TextStyle(
                              fontSize: 13,
                              fontWeight: FontWeight.w600,
                              color: available
                                  ? palette.text
                                  : palette.textMuted,
                            ),
                          ),
                          if (available)
                            _SettingsEngineBadge(
                              label: 'Ready',
                              color: palette.success,
                            )
                          else
                            _SettingsEngineBadge(
                              label: 'Not available',
                              color: palette.textMuted,
                            ),
                          if (available && isDefault)
                            _SettingsEngineBadge(
                              label: 'Default',
                              color: palette.cyan,
                            ),
                        ],
                      ),
                      const SizedBox(height: 3),
                      Text(
                        available
                            ? (details.isEmpty
                                  ? 'Configured and running locally'
                                  : details.join(' · '))
                            : engine.setupHint,
                        style: TextStyle(
                          fontSize: 12,
                          height: 1.4,
                          color: palette.textMuted,
                        ),
                      ),
                    ],
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

class _SettingsEngineBadge extends StatelessWidget {
  const _SettingsEngineBadge({required this.label, required this.color});

  final String label;
  final Color color;

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    final fill = Color.alphaBlend(
      color.withValues(alpha: palette.isDark ? 0.12 : 0.08),
      palette.surface,
    );
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 7, vertical: 2),
      decoration: BoxDecoration(
        color: fill,
        borderRadius: BorderRadius.circular(12),
      ),
      child: Text(
        label,
        style: TextStyle(
          fontSize: 11,
          fontWeight: FontWeight.w600,
          color: color,
        ),
      ),
    );
  }
}

class _HealthPill extends StatelessWidget {
  const _HealthPill({
    required this.ok,
    required this.label,
    required this.palette,
  });

  final bool ok;
  final String label;
  final AppPalette palette;

  @override
  Widget build(BuildContext context) {
    final tone = ok ? palette.success : palette.danger;
    return Semantics(
      liveRegion: true,
      container: true,
      child: Container(
        padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 6),
        decoration: BoxDecoration(
          color: tone.withValues(alpha: 0.13),
          borderRadius: BorderRadius.circular(20),
          border: Border.all(color: tone.withValues(alpha: 0.35)),
        ),
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            Icon(
              ok ? Icons.check_circle_outline : Icons.error_outline,
              size: 14,
              color: tone,
            ),
            const SizedBox(width: 6),
            Flexible(
              child: Text(
                label,
                style: TextStyle(
                  fontSize: 12,
                  fontWeight: FontWeight.w600,
                  color: tone,
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}

class _ThemeChoice extends StatelessWidget {
  const _ThemeChoice({
    super.key,
    required this.label,
    required this.icon,
    required this.selected,
    required this.palette,
    required this.onTap,
  });

  final String label;
  final IconData icon;
  final bool selected;
  final AppPalette palette;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    return Semantics(
      button: true,
      selected: selected,
      child: Material(
        color: selected
            ? palette.violet.withValues(alpha: palette.isDark ? 0.18 : 0.11)
            : palette.raised,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(8),
          side: BorderSide(
            color: selected
                ? palette.brand.withValues(alpha: 0.55)
                : palette.border,
            width: 1.25,
          ),
        ),
        child: InkWell(
          onTap: onTap,
          borderRadius: BorderRadius.circular(8),
          child: ConstrainedBox(
            constraints: const BoxConstraints(minHeight: 48, minWidth: 48),
            child: Padding(
              padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 10),
              child: Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  Icon(
                    icon,
                    size: 16,
                    color: selected ? palette.brand : palette.textMuted,
                  ),
                  const SizedBox(width: 7),
                  Text(
                    label,
                    style: TextStyle(
                      fontSize: 13.5,
                      fontWeight: selected ? FontWeight.w600 : FontWeight.w400,
                      color: selected ? palette.text : palette.textMuted,
                    ),
                  ),
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }
}
