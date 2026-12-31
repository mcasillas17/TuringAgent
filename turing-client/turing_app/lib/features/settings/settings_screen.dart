import 'dart:async';

import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../logic/theme_logic.dart';
import '../../models/model_provider.dart';
import '../../networking/api_client.dart';
import '../../networking/auth_storage.dart';
import '../../ui/widgets/turing_mark.dart';
import '../chat/model_provider_selector.dart';
import 'devices_section.dart';
import 'readiness_panel.dart';
import 'server_settings_section.dart';

typedef BackendConnectionTester =
    Future<BackendHealth> Function({
      required String backendUrl,
      required String apiKey,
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
    this.testConnection,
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

  /// Probes the backend URL and API key typed in the form via `HealthService`.
  final BackendConnectionTester? testConnection;

  /// Authenticated backend API for managing paired remote devices. Absent
  /// before the app is configured.
  final TuringApi? apiClient;

  @override
  State<SettingsScreen> createState() => _SettingsScreenState();
}

class _SettingsScreenState extends State<SettingsScreen> {
  late final TextEditingController _backendUrl;
  late final TextEditingController _apiKey;
  String _modelProvider = localModelProvider;
  LocalEngine? _localEngine;
  bool _saving = false;
  bool _testing = false;
  bool _obscureApiKey = true;
  int _healthCheckGeneration = 0;
  String _lastUrlText = '';
  String _lastApiKeyText = '';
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
    unawaited(_loadModelProvider());
    unawaited(_loadLocalEngine());
    unawaited(_loadLiveHealth());
  }

  void _invalidateHealthBadge() {
    final nextUrl = _backendUrl.text;
    final nextKey = _apiKey.text;
    if (nextUrl == _lastUrlText && nextKey == _lastApiKeyText) return;
    _lastUrlText = nextUrl;
    _lastApiKeyText = nextKey;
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
    final body = SingleChildScrollView(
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
                      decoration: const InputDecoration(
                        labelText: 'Backend URL',
                        hintText: 'http://localhost:3000',
                      ),
                      keyboardType: TextInputType.url,
                    ),
                    const SizedBox(height: 12),
                    TextField(
                      controller: _apiKey,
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
                    if (widget.testConnection != null) ...[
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
                        Expanded(
                          child: Text(
                            'Model provider',
                            style: Theme.of(context).textTheme.titleMedium,
                          ),
                        ),
                        // The full label is in the note below; the selector only
                        // has to fit beside its heading.
                        Flexible(
                          child: ModelProviderSelector(
                            value: _modelProvider,
                            localEngineLabel: _localEngine?.label,
                            onChanged: (value) =>
                                setState(() => _modelProvider = value),
                          ),
                        ),
                      ],
                    ),
                    const SizedBox(height: 8),
                    Text(
                      '${_localNote()} An OpenAI-compatible provider requires a '
                      'destination and data-category confirmation for every send.',
                      style: Theme.of(context).textTheme.bodySmall,
                    ),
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
                    return Row(
                      children: [
                        Icon(
                          Icons.palette_outlined,
                          size: 16,
                          color: palette.violet,
                        ),
                        const SizedBox(width: 8),
                        Expanded(
                          child: Text(
                            'Appearance',
                            style: TextStyle(
                              fontSize: 14,
                              fontWeight: FontWeight.w600,
                              color: palette.text,
                            ),
                          ),
                        ),
                        _ThemeChoice(
                          key: const Key('settings-theme-dark'),
                          label: 'Dark',
                          icon: Icons.dark_mode_outlined,
                          selected: isDark,
                          palette: palette,
                          onTap: () =>
                              ThemeLogic().setThemeMode(ThemeMode.dark),
                        ),
                        const SizedBox(width: 6),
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
                    );
                  },
                ),
              ),
              if (widget.apiClient != null) ...[
                const SizedBox(height: 24),
                ServerSettingsSection(apiClient: widget.apiClient!),
                const SizedBox(height: 24),
                DevicesSection(apiClient: widget.apiClient!),
              ],
            ],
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
    final tester = widget.testConnection;
    if (tester == null || _testing) return;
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
    setState(() {
      _testing = true;
      _healthResult = null;
      _healthError = null;
    });
    try {
      final result = await tester(backendUrl: url, apiKey: key);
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

  /// Where the local route runs, naming the engine and model once known.
  String _localNote() {
    final engine = _localEngine;
    if (engine == null) return 'Local runs entirely on this machine.';
    final serving = engine.label.isEmpty
        ? engine.model
        : '${engine.label} serving ${engine.model}';
    return 'Local runs on this machine: $serving.';
  }

  Future<void> _loadLocalEngine() async {
    final load = widget.loadLocalEngine;
    if (load == null) return;
    try {
      final engine = await load();
      if (!mounted) return;
      setState(() => _localEngine = engine);
    } on Exception {
      // The note and the entry stay generic; settings must work offline.
    }
  }

  Future<void> _loadModelProvider() async {
    final stored = await widget.authStorage.readModelProvider();
    if (!mounted || stored == null || stored.isEmpty) return;
    setState(() => _modelProvider = stored);
  }

  Future<void> _save() async {
    setState(() => _saving = true);
    // Without this the button just flashes and nothing else happens: any
    // failure below escapes as an unhandled async error, leaving the user with
    // no result and no reason.
    try {
      await widget.authStorage.save(
        backendUrl: _backendUrl.text,
        apiKey: _apiKey.text,
      );
      await widget.authStorage.saveModelProvider(_modelProvider);
      if (!mounted) return;
      widget.onSaved?.call();
      if (Navigator.of(context).canPop()) {
        Navigator.of(context).pop();
      }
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
    _backendUrl.dispose();
    _apiKey.dispose();
    super.dispose();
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
          child: Padding(
            padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
            child: Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                Icon(
                  icon,
                  size: 15,
                  color: selected ? palette.brand : palette.textMuted,
                ),
                const SizedBox(width: 7),
                Text(
                  label,
                  style: TextStyle(
                    fontSize: 13,
                    fontWeight: selected ? FontWeight.w600 : FontWeight.w400,
                    color: selected ? palette.text : palette.textMuted,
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
