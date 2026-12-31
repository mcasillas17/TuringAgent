import 'dart:async';

import 'package:material_ui/material_ui.dart';

import 'constants/app_colors.dart';
import 'features/settings/settings_screen.dart';
import 'logic/theme_logic.dart';
import 'l10n/app_localizations_delegates.dart';
import 'l10n/generated/app_localizations.dart';
import 'networking/api_client.dart';
import 'networking/auth_storage.dart';
import 'networking/grpc_client.dart';
import 'networking/grpc_event_source.dart';
import 'networking/event_source.dart';
import 'ui/shell/responsive_shell.dart';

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
    this.apiFactory = _createGrpcApi,
    this.eventSourceFactory = _createGrpcEventSource,
  });

  final ClientAuthStorage authStorage;
  final TuringApiFactory apiFactory;
  final TuringEventSourceFactory eventSourceFactory;

  @override
  State<TuringApp> createState() => _TuringAppState();
}

class _TuringAppState extends State<TuringApp> {
  late Future<_ClientConfig?> _configFuture;

  @override
  void initState() {
    super.initState();
    unawaited(ThemeLogic().attachStorage(widget.authStorage));
    _configFuture = _loadConfig();
  }

  @override
  void didUpdateWidget(TuringApp oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.authStorage != widget.authStorage) {
      unawaited(ThemeLogic().attachStorage(widget.authStorage));
    }
  }

  void _reloadConfig() {
    // Braces, not an arrow: `() => _configFuture = _loadConfig()` RETURNS the
    // assigned Future, and setState asserts its callback returns nothing. With
    // the arrow form saving credentials threw here, so the app never left the
    // Settings screen even though the write had succeeded.
    setState(() {
      _configFuture = _loadConfig();
    });
  }

  @override
  Widget build(BuildContext context) {
    return ValueListenableBuilder<ThemeMode>(
      valueListenable: ThemeLogic().mode,
      builder: (context, currentMode, _) {
        return MaterialApp(
          title: 'Project Turing',
          debugShowCheckedModeBanner: false,
          localizationsDelegates: appLocalizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          theme: _buildTheme(Brightness.light),
          darkTheme: _buildTheme(Brightness.dark),
          themeMode: currentMode,
          home: FutureBuilder<_ClientConfig?>(
            future: _configFuture,
            builder: (context, snapshot) {
              if (snapshot.connectionState != ConnectionState.done) {
                return const Scaffold(
                  body: Center(child: CircularProgressIndicator()),
                );
              }

              final config = snapshot.data;
              if (config == null) {
                return SettingsScreen(
                  authStorage: widget.authStorage,
                  onSaved: _reloadConfig,
                  testConnection: _probeBackendHealth,
                );
              }

              return _ConfiguredTuringShell(
                config: config,
                authStorage: widget.authStorage,
                onSettingsChanged: _reloadConfig,
                apiFactory: widget.apiFactory,
                eventSourceFactory: widget.eventSourceFactory,
                testConnection: _probeBackendHealth,
              );
            },
          ),
        );
      },
    );
  }

  Future<BackendHealth> _probeBackendHealth({
    required String backendUrl,
    required String apiKey,
  }) async {
    final client = widget.apiFactory(baseUrl: backendUrl, apiKey: apiKey);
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
    final backendUrl = await widget.authStorage.readBackendUrl();
    final apiKey = await widget.authStorage.readApiKey();
    if (backendUrl == null ||
        apiKey == null ||
        backendUrl.isEmpty ||
        apiKey.isEmpty) {
      return null;
    }
    return _ClientConfig(backendUrl: backendUrl, apiKey: apiKey);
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

class _ClientConfig {
  const _ClientConfig({required this.backendUrl, required this.apiKey});

  final String backendUrl;
  final String apiKey;
}

class _ConfiguredTuringShell extends StatefulWidget {
  const _ConfiguredTuringShell({
    required this.config,
    required this.authStorage,
    required this.onSettingsChanged,
    required this.apiFactory,
    required this.eventSourceFactory,
    required this.testConnection,
  });

  final _ClientConfig config;
  final ClientAuthStorage authStorage;
  final VoidCallback onSettingsChanged;
  final TuringApiFactory apiFactory;
  final TuringEventSourceFactory eventSourceFactory;
  final BackendConnectionTester testConnection;

  @override
  State<_ConfiguredTuringShell> createState() => _ConfiguredTuringShellState();
}

class _ConfiguredTuringShellState extends State<_ConfiguredTuringShell> {
  late TuringApi _apiClient;

  @override
  void initState() {
    super.initState();
    _apiClient = _createApiClient();
  }

  @override
  void didUpdateWidget(_ConfiguredTuringShell oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.config.backendUrl != widget.config.backendUrl ||
        oldWidget.config.apiKey != widget.config.apiKey ||
        oldWidget.apiFactory != widget.apiFactory) {
      _closeApiClient(_apiClient);
      _apiClient = _createApiClient();
    }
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
      eventSourceFactory: () => widget.eventSourceFactory(
        baseUrl: widget.config.backendUrl,
        apiKey: widget.config.apiKey,
      ),
      sessionUpdateSourceFactory: () {
        final source = widget.eventSourceFactory(
          baseUrl: widget.config.backendUrl,
          apiKey: widget.config.apiKey,
        );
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
    _closeApiClient(_apiClient);
    super.dispose();
  }

  TuringApi _createApiClient() {
    return widget.apiFactory(
      baseUrl: widget.config.backendUrl,
      apiKey: widget.config.apiKey,
    );
  }

  void _closeApiClient(TuringApi apiClient) {
    if (apiClient is ClosableTuringApi) {
      unawaited(apiClient.close());
    }
  }
}

TuringApi _createGrpcApi({required String baseUrl, required String apiKey}) {
  return TuringGrpcApi(baseUrl: baseUrl, apiKey: apiKey);
}

TuringEventSource _createGrpcEventSource({
  required String baseUrl,
  required String apiKey,
}) {
  return TuringGrpcEventSource(baseUrl: baseUrl, apiKey: apiKey);
}
