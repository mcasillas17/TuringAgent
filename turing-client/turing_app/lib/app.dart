import 'dart:async';

import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

import 'constants/app_colors.dart';
import 'features/settings/device_pairing_sheet.dart';
import 'features/settings/settings_screen.dart';
import 'features/setup/setup_flow_screen.dart';
import 'logic/theme_logic.dart';
import 'l10n/app_localizations_delegates.dart';
import 'l10n/generated/app_localizations.dart';
import 'models/blind_relay.dart';
import 'models/device.dart';
import 'networking/api_client.dart';
import 'networking/auth_storage.dart';
import 'networking/blind_relay_client.dart';
import 'networking/blind_relay_event_source.dart';
import 'networking/blind_relay_grpc_channel.dart';
import 'networking/device_auth_controller.dart';
import 'networking/grpc_client.dart';
import 'networking/grpc_event_source.dart';
import 'networking/event_source.dart';
import 'networking/tls_config.dart';
import 'ui/shell/responsive_shell.dart';
import 'ui/widgets/turing_mark.dart';

typedef TuringApiFactory =
    TuringApi Function({required String baseUrl, required String apiKey});
typedef TuringEventSourceFactory =
    TuringEventSource Function({
      required String baseUrl,
      required String apiKey,
    });

class TuringApp extends StatefulWidget {
  const TuringApp({
    super.key,
    this.authStorage = const AuthStorage(),
    this.apiFactory,
    this.eventSourceFactory,
    @visibleForTesting this.blindRelayClientFactory,
  });

  final ClientAuthStorage authStorage;
  final TuringApiFactory? apiFactory;
  final TuringEventSourceFactory? eventSourceFactory;
  final BlindRelayClient Function(BlindRelayConfig config)?
  blindRelayClientFactory;

  @override
  State<TuringApp> createState() => _TuringAppState();
}

class _TuringAppState extends State<TuringApp> {
  _ClientConfig? _config;
  BlindRelayClient? _activeRelayClient;
  BlindRelayConfig? _activeRelayConfig;
  bool _initialLoadComplete = false;
  int _configLoadGeneration = 0;

  @override
  void initState() {
    super.initState();
    unawaited(ThemeLogic().attachStorage(widget.authStorage));
    unawaited(_refreshConfig());
  }

  @override
  void didUpdateWidget(TuringApp oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.authStorage != widget.authStorage) {
      unawaited(ThemeLogic().attachStorage(widget.authStorage));
      unawaited(_refreshConfig());
    }
  }

  void _reloadConfig() {
    // Reload credentials in place without swapping the shell out for a loading
    // spinner, so short-lived paired-device token rotations preserve the active
    // conversation and composer draft via didUpdateWidget.
    unawaited(_refreshConfig());
  }

  Future<void> _refreshConfig() async {
    final generation = ++_configLoadGeneration;
    final loaded = await _loadConfig();
    if (!mounted || generation != _configLoadGeneration) return;
    setState(() {
      _config = loaded;
      _initialLoadComplete = true;
    });
  }

  static SystemUiOverlayStyle _systemOverlayStyle(AppPalette palette) {
    final iconBrightness = palette.isDark ? Brightness.light : Brightness.dark;
    return SystemUiOverlayStyle(
      statusBarColor: Colors.transparent,
      statusBarIconBrightness: iconBrightness,
      statusBarBrightness: palette.isDark ? Brightness.dark : Brightness.light,
      systemNavigationBarColor: Colors.transparent,
      systemNavigationBarDividerColor: Colors.transparent,
      systemNavigationBarIconBrightness: iconBrightness,
      systemNavigationBarContrastEnforced: false,
    );
  }

  @override
  Widget build(BuildContext context) {
    return ValueListenableBuilder<ThemeMode>(
      valueListenable: ThemeLogic().mode,
      builder: (context, currentMode, _) {
        final config = _config;
        return MaterialApp(
          title: 'Project Turing',
          debugShowCheckedModeBanner: false,
          localizationsDelegates: appLocalizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          theme: _buildTheme(Brightness.light),
          darkTheme: _buildTheme(Brightness.dark),
          themeMode: currentMode,
          builder: (context, child) {
            final palette = AppColors.of(context);
            return AnnotatedRegion<SystemUiOverlayStyle>(
              value: _systemOverlayStyle(palette),
              child: child ?? const SizedBox.shrink(),
            );
          },
          home: !_initialLoadComplete
              ? const _LaunchSplashScaffold()
              : config == null
              ? SetupFlowScreen(
                  authStorage: widget.authStorage,
                  onSetupCompleted: _refreshConfig,
                  testConnection: _probeBackendHealth,
                  testConnectionWithTls: _probeBackendHealthWithTls,
                  pairingApiFactory: _buildPairingApi,
                  blindRelayClientFactory: widget.blindRelayClientFactory,
                )
              : _ConfiguredTuringShell(
                  config: config,
                  authStorage: widget.authStorage,
                  onSettingsChanged: _reloadConfig,
                  onActiveRelayClientChanged: (client, relayConfig) {
                    _activeRelayClient = client;
                    _activeRelayConfig = client == null ? null : relayConfig;
                  },
                  apiFactory: widget.apiFactory,
                  eventSourceFactory: widget.eventSourceFactory,
                  blindRelayClientFactory: widget.blindRelayClientFactory,
                  testConnection: _probeBackendHealth,
                  testConnectionWithTls: _probeBackendHealthWithTls,
                  pairingApiFactory: _buildPairingApi,
                ),
        );
      },
    );
  }

  Future<TuringApi> _buildPairingApi({
    required String baseUrl,
    TuringTlsConfig? tlsConfig,
  }) async {
    final override = widget.apiFactory;
    if (override != null) {
      return override(baseUrl: baseUrl, apiKey: '');
    }
    BlindRelayConfig? relay;
    if (widget.authStorage is BlindRelayStorage) {
      try {
        relay = await (widget.authStorage as BlindRelayStorage)
            .readBlindRelayConfig();
      } catch (error) {
        throw TuringApiException(
          code: 'relay_config_unavailable',
          message: 'Could not read saved Private Relay configuration: $error',
        );
      }
    }
    if (relay != null && relay.enabled) {
      final reusable =
          _activeRelayClient != null && _activeRelayConfig == relay
          ? _activeRelayClient
          : null;
      return _buildBlindRelayGrpcApi(
        baseUrl: baseUrl,
        apiKey: '',
        tlsConfig: tlsConfig,
        relayConfig: relay,
        sharedClient: reusable,
        clientFactory: widget.blindRelayClientFactory,
      );
    }
    return TuringGrpcApi(baseUrl: baseUrl, apiKey: '', tlsConfig: tlsConfig);
  }

  Future<BackendHealth> _probeBackendHealth({
    required String backendUrl,
    required String apiKey,
  }) {
    return _probeBackendHealthWithTls(backendUrl: backendUrl, apiKey: apiKey);
  }

  Future<BackendHealth> _probeBackendHealthWithTls({
    required String backendUrl,
    required String apiKey,
    TuringTlsConfig? tlsConfig,
  }) async {
    final override = widget.apiFactory;
    final client = override != null
        ? override(baseUrl: backendUrl, apiKey: apiKey)
        : TuringGrpcApi(
            baseUrl: backendUrl,
            apiKey: apiKey,
            tlsConfig: tlsConfig,
          );
    try {
      if (client is BackendHealthApi) {
        return await (client as BackendHealthApi).checkHealth();
      }
      throw const TuringApiException(
        code: 'health_unsupported',
        message: 'This client cannot check backend health',
      );
    } finally {
      if (client is ClosableTuringApi) {
        await client.close();
      }
    }
  }

  Future<_ClientConfig?> _loadConfig() async {
    BlindRelayConfig? blindRelay;
    if (widget.authStorage is BlindRelayStorage) {
      try {
        blindRelay = await (widget.authStorage as BlindRelayStorage)
            .readBlindRelayConfig();
      } catch (_) {}
    }

    final backendUrl = await widget.authStorage.readBackendUrl();
    final apiKey = await widget.authStorage.readApiKey();
    if (backendUrl == null ||
        apiKey == null ||
        backendUrl.isEmpty ||
        apiKey.isEmpty) {
      return null;
    }
    TuringTlsConfig? tlsConfig;
    if (widget.authStorage is TlsTrustStorage) {
      try {
        tlsConfig = await (widget.authStorage as TlsTrustStorage)
            .readTlsConfig();
      } catch (_) {}
    }
    PairedDeviceIdentity? pairedDevice;
    if (widget.authStorage is PairedDeviceStorage) {
      try {
        pairedDevice = await (widget.authStorage as PairedDeviceStorage)
            .readPairedDevice();
      } catch (_) {}
    }
    return _ClientConfig(
      backendUrl: backendUrl,
      apiKey: apiKey,
      tlsConfig: tlsConfig,
      pairedDevice: pairedDevice,
      blindRelay: blindRelay,
    );
  }

  ThemeData _buildTheme(Brightness brightness) {
    final isDark = brightness == Brightness.dark;
    final palette = isDark ? const AppPalette.dark() : const AppPalette.light();
    final scheme =
        ColorScheme.fromSeed(
          seedColor: palette.brandFill,
          brightness: brightness,
        ).copyWith(
          primary: palette.brandFill,
          onPrimary: palette.onBrand,
          secondary: palette.cyan,
          onSecondary: isDark ? const Color(0xFF041A20) : Colors.white,
          tertiary: palette.violet,
          onTertiary: isDark ? const Color(0xFF12062A) : Colors.white,
          surface: palette.surface,
          onSurface: palette.text,
          onSurfaceVariant: palette.textMuted,
          surfaceContainerLowest: palette.background,
          surfaceContainerLow: palette.surface,
          surfaceContainer: palette.surface,
          surfaceContainerHigh: palette.raised,
          surfaceContainerHighest: palette.raised,
          outline: palette.border,
          outlineVariant: palette.border,
          error: palette.danger,
          onError: isDark ? const Color(0xFF1A050A) : Colors.white,
          errorContainer: palette.errorContainer,
          onErrorContainer: palette.onErrorContainer,
        );

    // A conversation is long-form reading, so the body text is sized and
    // spaced for that rather than for dense UI chrome. Every role derives from
    // `base.textTheme` via `copyWith` so platform font families stay intact.
    final base = isDark ? ThemeData.dark() : ThemeData.light();
    final bt = base.textTheme;
    final text = bt.copyWith(
      headlineSmall: bt.headlineSmall?.copyWith(
        fontSize: 20,
        fontWeight: FontWeight.w700,
        letterSpacing: -0.25,
        color: palette.text,
      ),
      titleLarge: bt.titleLarge?.copyWith(
        fontSize: 17,
        fontWeight: FontWeight.w600,
        letterSpacing: -0.15,
        color: palette.text,
      ),
      bodyLarge: bt.bodyLarge?.copyWith(
        fontSize: 15,
        height: 1.55,
        color: palette.text,
      ),
      bodyMedium: bt.bodyMedium?.copyWith(
        fontSize: 14,
        height: 1.5,
        color: palette.text,
      ),
      bodySmall: bt.bodySmall?.copyWith(
        fontSize: 12.5,
        height: 1.45,
        color: palette.textMuted,
      ),
      titleMedium: bt.titleMedium?.copyWith(
        fontSize: 14.5,
        fontWeight: FontWeight.w600,
        color: palette.text,
      ),
      titleSmall: bt.titleSmall?.copyWith(
        fontSize: 13.5,
        fontWeight: FontWeight.w600,
        color: palette.text,
      ),
      labelLarge: bt.labelLarge?.copyWith(
        fontSize: 13.5,
        fontWeight: FontWeight.w600,
        color: palette.text,
      ),
      labelMedium: bt.labelMedium?.copyWith(
        fontSize: 12,
        fontWeight: FontWeight.w600,
        color: palette.textMuted,
      ),
      labelSmall: bt.labelSmall?.copyWith(
        fontSize: 11.5,
        fontWeight: FontWeight.w600,
        color: palette.textMuted,
      ),
    );

    return ThemeData(
      brightness: brightness,
      useMaterial3: true,
      colorScheme: scheme,
      scaffoldBackgroundColor: palette.background,
      textTheme: text,
      dividerTheme: DividerThemeData(
        color: palette.border,
        thickness: 1,
        space: 1,
      ),
      appBarTheme: AppBarTheme(
        backgroundColor: palette.surface,
        foregroundColor: palette.text,
        surfaceTintColor: Colors.transparent,
        systemOverlayStyle: _systemOverlayStyle(palette),
        scrolledUnderElevation: 0,
        elevation: 0,
        centerTitle: false,
        shape: Border(bottom: BorderSide(color: palette.border)),
        titleTextStyle: text.titleMedium?.copyWith(
          fontSize: 15,
          fontWeight: FontWeight.w600,
          color: palette.text,
        ),
      ),
      cardTheme: CardThemeData(
        color: palette.surface,
        surfaceTintColor: Colors.transparent,
        elevation: 0,
        margin: EdgeInsets.zero,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(10),
          side: BorderSide(color: palette.border, width: 1.25),
        ),
      ),
      dialogTheme: DialogThemeData(
        backgroundColor: palette.surface,
        surfaceTintColor: Colors.transparent,
        elevation: 0,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(12),
          side: BorderSide(color: palette.border, width: 1.25),
        ),
        titleTextStyle: text.titleLarge?.copyWith(
          fontSize: 17,
          fontWeight: FontWeight.w700,
          letterSpacing: -0.2,
          color: palette.text,
        ),
        contentTextStyle: text.bodyMedium?.copyWith(
          fontSize: 13.5,
          height: 1.55,
          color: palette.textMuted,
        ),
      ),
      bottomSheetTheme: BottomSheetThemeData(
        backgroundColor: palette.surface,
        surfaceTintColor: Colors.transparent,
        elevation: 0,
        showDragHandle: true,
        dragHandleColor: palette.cyan.withValues(alpha: 0.45),
        shape: RoundedRectangleBorder(
          borderRadius: const BorderRadius.vertical(top: Radius.circular(14)),
          side: BorderSide(color: palette.border, width: 1.25),
        ),
      ),
      popupMenuTheme: PopupMenuThemeData(
        color: palette.raised,
        surfaceTintColor: Colors.transparent,
        elevation: 4,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(8),
          side: BorderSide(color: palette.border, width: 1.25),
        ),
        textStyle: text.bodyMedium?.copyWith(
          fontSize: 13.5,
          color: palette.text,
        ),
      ),
      tooltipTheme: TooltipThemeData(
        waitDuration: const Duration(milliseconds: 450),
        decoration: BoxDecoration(
          color: isDark ? const Color(0xFF1D2336) : const Color(0xFF151824),
          borderRadius: BorderRadius.circular(6),
          border: Border.all(
            color: palette.cyan.withValues(alpha: 0.4),
          ),
        ),
        textStyle: text.bodySmall?.copyWith(fontSize: 12, color: Colors.white),
      ),
      textSelectionTheme: TextSelectionThemeData(
        cursorColor: palette.cyan,
        selectionColor: palette.brand.withValues(alpha: 0.28),
        selectionHandleColor: palette.brand,
      ),
      scrollbarTheme: ScrollbarThemeData(
        radius: const Radius.circular(4),
        thickness: WidgetStateProperty.all(6),
        thumbColor: WidgetStateProperty.resolveWith((states) {
          if (states.contains(WidgetState.hovered) ||
              states.contains(WidgetState.dragged)) {
            return palette.textMuted.withValues(alpha: 0.55);
          }
          return palette.border;
        }),
      ),
      expansionTileTheme: ExpansionTileThemeData(
        iconColor: palette.textMuted,
        collapsedIconColor: palette.textMuted,
        textColor: palette.text,
        collapsedTextColor: palette.text,
        shape: const Border(),
        collapsedShape: const Border(),
      ),
      switchTheme: SwitchThemeData(
        thumbColor: WidgetStateProperty.resolveWith((states) {
          if (states.contains(WidgetState.disabled)) {
            return palette.textMuted.withValues(alpha: 0.45);
          }
          if (states.contains(WidgetState.selected)) return palette.onBrand;
          return palette.textMuted;
        }),
        trackColor: WidgetStateProperty.resolveWith((states) {
          if (states.contains(WidgetState.disabled)) {
            if (states.contains(WidgetState.selected)) {
              return palette.brandFill.withValues(alpha: 0.35);
            }
            return palette.raised.withValues(alpha: 0.6);
          }
          if (states.contains(WidgetState.selected)) return palette.brandFill;
          return palette.raised;
        }),
        trackOutlineColor: WidgetStateProperty.resolveWith((states) {
          if (states.contains(WidgetState.disabled)) {
            return palette.border.withValues(alpha: 0.55);
          }
          if (states.contains(WidgetState.selected)) return Colors.transparent;
          return palette.border;
        }),
      ),
      checkboxTheme: CheckboxThemeData(
        fillColor: WidgetStateProperty.resolveWith((states) {
          if (states.contains(WidgetState.disabled)) {
            if (states.contains(WidgetState.selected)) {
              return palette.textMuted.withValues(alpha: 0.35);
            }
            return Colors.transparent;
          }
          if (states.contains(WidgetState.selected)) return palette.brandFill;
          return Colors.transparent;
        }),
        checkColor: WidgetStateProperty.resolveWith((states) {
          if (states.contains(WidgetState.disabled)) {
            return palette.surface.withValues(alpha: 0.8);
          }
          return palette.onBrand;
        }),
        side: WidgetStateBorderSide.resolveWith((states) {
          if (states.contains(WidgetState.disabled)) {
            return BorderSide(
              color: palette.textMuted.withValues(alpha: 0.4),
              width: 1.5,
            );
          }
          if (states.contains(WidgetState.selected)) {
            return BorderSide(color: palette.brandFill, width: 1.5);
          }
          return BorderSide(color: palette.textMuted, width: 1.5);
        }),
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(4)),
      ),
      badgeTheme: BadgeThemeData(
        backgroundColor: palette.brandFill,
        textColor: palette.onBrand,
      ),
      chipTheme: ChipThemeData(
        backgroundColor: palette.raised,
        selectedColor: palette.brand.withValues(alpha: 0.16),
        side: BorderSide(color: palette.border),
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(20)),
        labelStyle: text.bodySmall?.copyWith(
          fontSize: 12.5,
          color: palette.text,
        ),
      ),
      inputDecorationTheme: InputDecorationTheme(
        filled: true,
        fillColor: palette.surface,
        hintStyle: TextStyle(color: palette.textMuted),
        labelStyle: TextStyle(color: palette.textMuted),
        floatingLabelStyle: WidgetStateTextStyle.resolveWith((states) {
          if (states.contains(WidgetState.error)) {
            return TextStyle(color: palette.danger);
          }
          if (states.contains(WidgetState.focused)) {
            return TextStyle(color: palette.cyan);
          }
          return TextStyle(color: palette.textMuted);
        }),
        contentPadding: const EdgeInsets.symmetric(
          horizontal: 14,
          vertical: 12,
        ),
        border: OutlineInputBorder(
          borderRadius: BorderRadius.circular(8),
          borderSide: BorderSide(color: palette.border, width: 1.25),
        ),
        enabledBorder: OutlineInputBorder(
          borderRadius: BorderRadius.circular(8),
          borderSide: BorderSide(color: palette.border, width: 1.25),
        ),
        focusedBorder: OutlineInputBorder(
          borderRadius: BorderRadius.circular(8),
          borderSide: BorderSide(color: palette.cyan, width: 1.5),
        ),
        errorBorder: OutlineInputBorder(
          borderRadius: BorderRadius.circular(8),
          borderSide: BorderSide(color: palette.danger),
        ),
        focusedErrorBorder: OutlineInputBorder(
          borderRadius: BorderRadius.circular(8),
          borderSide: BorderSide(color: palette.danger, width: 1.5),
        ),
      ),
      filledButtonTheme: FilledButtonThemeData(
        style:
            FilledButton.styleFrom(
              foregroundColor: palette.onBrand,
              disabledBackgroundColor: palette.raised,
              disabledForegroundColor: palette.textMuted,
              elevation: 0,
              minimumSize: const Size(48, 48),
              padding: const EdgeInsets.symmetric(horizontal: 18, vertical: 13),
              shape: RoundedRectangleBorder(
                borderRadius: BorderRadius.circular(8),
              ),
            ).copyWith(
              backgroundColor: WidgetStateProperty.resolveWith((states) {
                if (states.contains(WidgetState.disabled)) {
                  return palette.raised;
                }
                if (states.contains(WidgetState.pressed)) {
                  return AppColors.brandMuted;
                }
                return palette.brandFill;
              }),
            ),
      ),
      outlinedButtonTheme: OutlinedButtonThemeData(
        style: OutlinedButton.styleFrom(
          foregroundColor: palette.text,
          side: BorderSide(color: palette.border, width: 1.25),
          minimumSize: const Size(48, 48),
          padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 12),
          shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(8)),
        ),
      ),
      textButtonTheme: TextButtonThemeData(
        style: TextButton.styleFrom(
          foregroundColor: palette.cyan,
          shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(6)),
        ),
      ),
      listTileTheme: ListTileThemeData(
        iconColor: palette.textMuted,
        textColor: palette.text,
        selectedColor: palette.brand,
        selectedTileColor: palette.brand.withValues(alpha: 0.12),
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(8)),
      ),
      snackBarTheme: SnackBarThemeData(
        backgroundColor: palette.raised,
        contentTextStyle: text.bodyMedium?.copyWith(
          fontSize: 13.5,
          color: palette.text,
        ),
        behavior: SnackBarBehavior.floating,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(10),
          side: BorderSide(color: palette.border),
        ),
      ),
    );
  }
}

class _LaunchSplashScaffold extends StatelessWidget {
  const _LaunchSplashScaffold();

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    return Scaffold(
      backgroundColor: palette.background,
      body: const Center(child: TuringMark(size: 56)),
    );
  }
}

class _ClientConfig {
  const _ClientConfig({
    required this.backendUrl,
    required this.apiKey,
    this.tlsConfig,
    this.pairedDevice,
    this.blindRelay,
  });

  final String backendUrl;
  final String apiKey;
  final TuringTlsConfig? tlsConfig;
  final PairedDeviceIdentity? pairedDevice;
  final BlindRelayConfig? blindRelay;
}

TuringGrpcApi _buildBlindRelayGrpcApi({
  required String baseUrl,
  required String apiKey,
  required BlindRelayConfig relayConfig,
  TuringTlsConfig? tlsConfig,
  BlindRelayClient? sharedClient,
  BlindRelayClient Function(BlindRelayConfig)? clientFactory,
  void Function(BlindRelayClient)? onCreatedClient,
}) {
  final ownsClient = sharedClient == null;
  final client =
      sharedClient ??
      (clientFactory?.call(relayConfig) ??
          BlindRelayClient.fromConfig(relayConfig));
  if (ownsClient) {
    onCreatedClient?.call(client);
  }
  final channel = BlindRelayGrpcChannel(client, ownsClient: ownsClient);
  return TuringGrpcApi(
    baseUrl: baseUrl,
    apiKey: apiKey,
    tlsConfig: tlsConfig,
    channel: channel,
    ownsChannel: true,
  );
}

class _ConfiguredTuringShell extends StatefulWidget {
  const _ConfiguredTuringShell({
    required this.config,
    required this.authStorage,
    required this.onSettingsChanged,
    this.onActiveRelayClientChanged,
    required this.apiFactory,
    required this.eventSourceFactory,
    this.blindRelayClientFactory,
    required this.testConnection,
    required this.testConnectionWithTls,
    required this.pairingApiFactory,
  });

  final _ClientConfig config;
  final ClientAuthStorage authStorage;
  final VoidCallback onSettingsChanged;
  final void Function(BlindRelayClient? client, BlindRelayConfig? config)?
  onActiveRelayClientChanged;
  final TuringApiFactory? apiFactory;
  final TuringEventSourceFactory? eventSourceFactory;
  final BlindRelayClient Function(BlindRelayConfig)? blindRelayClientFactory;
  final BackendConnectionTester testConnection;
  final BackendTlsConnectionTester testConnectionWithTls;
  final PairingApiFactory pairingApiFactory;

  @override
  State<_ConfiguredTuringShell> createState() => _ConfiguredTuringShellState();
}

class _ConfiguredTuringShellState extends State<_ConfiguredTuringShell> {
  late TuringApi _apiClient;
  BlindRelayClient? _relayClient;
  final ValueNotifier<DeviceAuthStatus> _deviceAuthStatus = ValueNotifier(
    DeviceAuthStatus.notPaired,
  );
  final ValueNotifier<BlindRelayStatus> _blindRelayStatus = ValueNotifier(
    const BlindRelayStatus(),
  );
  Timer? _proactiveRefreshTimer;
  Future<DeviceAuthStatus>? _refreshInFlight;
  int _refreshBackoffAttempts = 0;

  @override
  void initState() {
    super.initState();
    _apiClient = _createApiClient();
    _syncPairedDeviceState();
  }

  @override
  void didUpdateWidget(_ConfiguredTuringShell oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.config.backendUrl != widget.config.backendUrl ||
        oldWidget.config.apiKey != widget.config.apiKey ||
        oldWidget.config.tlsConfig != widget.config.tlsConfig ||
        oldWidget.config.blindRelay != widget.config.blindRelay ||
        oldWidget.apiFactory != widget.apiFactory) {
      _detachRelayClient();
      _closeApiClient(_apiClient);
      _apiClient = _createApiClient();
    }
    final identityChanged =
        oldWidget.config.pairedDevice?.deviceId !=
            widget.config.pairedDevice?.deviceId ||
        oldWidget.config.pairedDevice?.publicKeyFingerprint !=
            widget.config.pairedDevice?.publicKeyFingerprint;
    if (identityChanged ||
        oldWidget.config.pairedDevice?.tokenId !=
            widget.config.pairedDevice?.tokenId ||
        oldWidget.config.pairedDevice?.tokenExpiresAt !=
            widget.config.pairedDevice?.tokenExpiresAt ||
        oldWidget.config.apiKey != widget.config.apiKey) {
      _syncPairedDeviceState(identityChanged: identityChanged);
    }
  }

  void _syncPairedDeviceState({bool identityChanged = false}) {
    _proactiveRefreshTimer?.cancel();
    _proactiveRefreshTimer = null;
    _refreshBackoffAttempts = 0;
    final paired = widget.config.pairedDevice;
    if (paired == null) {
      _deviceAuthStatus.value = DeviceAuthStatus.notPaired;
      return;
    }
    // Revocation is permanent for a given keypair: only a newly paired
    // identity may clear the revoked state.
    if (!identityChanged &&
        _deviceAuthStatus.value == DeviceAuthStatus.revoked) {
      return;
    }
    _deviceAuthStatus.value = DeviceAuthStatus.active;
    final expiresAt = paired.tokenExpiresAt;
    if (expiresAt == null) return;
    final refreshAt = expiresAt.subtract(
      DeviceAuthController.defaultRefreshLeadTime,
    );
    final delay = refreshAt.difference(DateTime.now().toUtc());
    if (delay <= Duration.zero) {
      unawaited(_ensureDeviceAuth(force: false));
      return;
    }
    _proactiveRefreshTimer = Timer(delay, () {
      _proactiveRefreshTimer = null;
      if (mounted) unawaited(_ensureDeviceAuth(force: false));
    });
  }

  void _scheduleRefreshRetryBackoff() {
    if (!mounted ||
        widget.config.pairedDevice == null ||
        _deviceAuthStatus.value == DeviceAuthStatus.revoked) {
      return;
    }
    _proactiveRefreshTimer?.cancel();
    final exponent = _refreshBackoffAttempts.clamp(0, 4);
    final seconds = (2 << exponent).clamp(2, 60);
    _refreshBackoffAttempts++;
    _proactiveRefreshTimer = Timer(Duration(seconds: seconds), () {
      _proactiveRefreshTimer = null;
      if (mounted) unawaited(_ensureDeviceAuth(force: true));
    });
  }

  Future<DeviceAuthStatus> _ensureDeviceAuth({bool force = false}) {
    final existing = _refreshInFlight;
    if (existing != null) return existing;
    if (widget.config.pairedDevice == null) {
      return Future.value(DeviceAuthStatus.notPaired);
    }
    // Revocation is permanent for the paired Ed25519 keypair: never clear
    // revoked status from a local clock check on resume.
    if (_deviceAuthStatus.value == DeviceAuthStatus.revoked) {
      return Future.value(DeviceAuthStatus.revoked);
    }
    // When currently offline or errored, require an actual hub round-trip
    // instead of letting a future local expiry clear the warning banner.
    final effectiveForce =
        force ||
        _deviceAuthStatus.value == DeviceAuthStatus.offline ||
        _deviceAuthStatus.value == DeviceAuthStatus.error;
    final future = _runDeviceAuthCheck(force: effectiveForce);
    _refreshInFlight = future;
    future.whenComplete(() {
      if (identical(_refreshInFlight, future)) {
        _refreshInFlight = null;
      }
    });
    return future;
  }

  Future<DeviceAuthStatus> _runDeviceAuthCheck({required bool force}) async {
    if (force && _deviceAuthStatus.value != DeviceAuthStatus.revoked) {
      _deviceAuthStatus.value = DeviceAuthStatus.refreshing;
    }
    final outcome = await DeviceAuthController.refreshIfNeeded(
      authStorage: widget.authStorage,
      apiClient: _apiClient,
      backendUrl: widget.config.backendUrl,
      force: force,
    );
    if (!mounted) return outcome.status;
    _deviceAuthStatus.value = outcome.status;
    if (outcome.status == DeviceAuthStatus.revoked) {
      _proactiveRefreshTimer?.cancel();
      _proactiveRefreshTimer = null;
      _refreshBackoffAttempts = 0;
    } else if (outcome.status == DeviceAuthStatus.offline ||
        outcome.status == DeviceAuthStatus.error) {
      _scheduleRefreshRetryBackoff();
    } else {
      _refreshBackoffAttempts = 0;
    }
    if (outcome.didRefresh) {
      widget.onSettingsChanged();
    }
    return outcome.status;
  }

  Future<void> _repairDevice(BuildContext context) async {
    final credential = await showDevicePairingDialog(
      context,
      authStorage: widget.authStorage,
      initialBackendUrl: widget.config.backendUrl,
      initialDisplayName: widget.config.pairedDevice?.displayName ?? '',
      initialTlsConfig: widget.config.tlsConfig,
      activeRelayConfig: widget.config.blindRelay,
      isRevokedRepair: _deviceAuthStatus.value == DeviceAuthStatus.revoked,
      apiFactory: widget.pairingApiFactory,
    );
    if (credential != null && mounted) {
      widget.onSettingsChanged();
    }
  }

  Future<void> _retryBlindRelay() async {
    final relay = _relayClient;
    if (relay == null) return;
    await relay.probeRelay();
  }

  void _onRelayStatusChanged() {
    final relay = _relayClient;
    if (relay == null || !mounted) return;
    _blindRelayStatus.value = relay.status;
  }

  void _detachRelayClient() {
    final old = _relayClient;
    if (old != null) {
      old.statusListenable.removeListener(_onRelayStatusChanged);
      _relayClient = null;
    }
    widget.onActiveRelayClientChanged?.call(null, null);
    _blindRelayStatus.value = const BlindRelayStatus();
  }

  @override
  Widget build(BuildContext context) {
    return ResponsiveShell(
      apiClient: _apiClient,
      authStorage: widget.authStorage,
      initialBackendUrl: widget.config.backendUrl,
      initialApiKey: widget.config.apiKey,
      onSettingsChanged: widget.onSettingsChanged,
      testConnection: widget.testConnection,
      testConnectionWithTls: widget.testConnectionWithTls,
      pairingApiFactory: widget.pairingApiFactory,
      deviceAuthStatus: _deviceAuthStatus,
      blindRelayStatus: _blindRelayStatus,
      onRetryBlindRelay: _relayClient != null ? _retryBlindRelay : null,
      onCheckDeviceAuth: _ensureDeviceAuth,
      onRepairDevice: _repairDevice,
      eventSourceFactory: _createEventSource,
      sessionUpdateSourceFactory: () {
        final source = _createEventSource();
        if (source is TuringSessionUpdateSource) {
          return source as TuringSessionUpdateSource;
        }
        source.close();
        return null;
      },
    );
  }

  @override
  void dispose() {
    _proactiveRefreshTimer?.cancel();
    _detachRelayClient();
    _deviceAuthStatus.dispose();
    _blindRelayStatus.dispose();
    _closeApiClient(_apiClient);
    super.dispose();
  }

  TuringApi _createApiClient() {
    final override = widget.apiFactory;
    if (override != null) {
      return override(
        baseUrl: widget.config.backendUrl,
        apiKey: widget.config.apiKey,
      );
    }
    final relayConfig = widget.config.blindRelay;
    if (relayConfig != null && relayConfig.enabled) {
      return _buildBlindRelayGrpcApi(
        baseUrl: widget.config.backendUrl,
        apiKey: widget.config.apiKey,
        tlsConfig: widget.config.tlsConfig,
        relayConfig: relayConfig,
        clientFactory: widget.blindRelayClientFactory,
        onCreatedClient: (relayClient) {
          _relayClient = relayClient;
          widget.onActiveRelayClientChanged?.call(relayClient, relayConfig);
          relayClient.statusListenable.addListener(_onRelayStatusChanged);
          _blindRelayStatus.value = relayClient.status;
        },
      );
    }
    return TuringGrpcApi(
      baseUrl: widget.config.backendUrl,
      apiKey: widget.config.apiKey,
      tlsConfig: widget.config.tlsConfig,
    );
  }

  TuringEventSource _createEventSource() {
    final override = widget.eventSourceFactory;
    if (override != null) {
      return override(
        baseUrl: widget.config.backendUrl,
        apiKey: widget.config.apiKey,
      );
    }
    if (_relayClient != null) {
      return BlindRelayEventSource(apiClient: _apiClient);
    }
    return TuringGrpcEventSource(
      baseUrl: widget.config.backendUrl,
      apiKey: widget.config.apiKey,
      tlsConfig: widget.config.tlsConfig,
    );
  }

  void _closeApiClient(TuringApi apiClient) {
    if (apiClient is ClosableTuringApi) {
      unawaited(apiClient.close());
    }
  }
}
