import 'dart:async';
import 'dart:math' as math;

import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../logic/theme_logic.dart';
import '../../models/blind_relay.dart';
import '../../models/device.dart';
import '../../networking/auth_storage.dart';
import '../../networking/blind_relay_client.dart';
import '../../networking/blind_relay_crypto.dart';
import '../../networking/device_auth_controller.dart';
import '../../networking/tls_config.dart';
import '../../ui/widgets/spiderverse_backdrop.dart';
import '../../ui/widgets/turing_mark.dart';
import '../settings/device_pairing_sheet.dart';
import '../settings/settings_screen.dart';
import 'setup_connection_screen.dart';
import 'setup_drafts.dart';
import 'setup_foldable_posture.dart';
import 'setup_relay_screen.dart';
import 'setup_widgets.dart';

enum _SetupRenderMode { compact, wide, book, tabletop }

/// Native first-run setup experience shown by [TuringApp] before credentials
/// are stored.
///
/// - On compact viewports (`< 840dp` with no separating hinge): presents an
///   edge-to-edge Beyond Void / Earth-1610 welcome canvas with a single
///   thumb-zone primary CTA and clean grouped Material 3 navigation rows into
///   focused sub-flows (`Pair this device`, `Private Relay`, `Direct URL &
///   API key`).
/// - On wide continuous viewports (`>= 840dp`, desktop and tablets): presents
///   a calm two-column workbench with left path rail and inline right panel.
/// - On foldable devices with a separating hinge or half-opened fold
///   (`MediaQuery.displayFeaturesOf(context)`): aligns panes strictly beside a
///   vertical hinge (book posture) or above/below a horizontal fold (tabletop
///   posture) so zero content straddles the seam.
/// - Lifts unsubmitted direct-connection and pairing drafts plus active path
///   selection so folding, unfolding, rotating, or resizing across `840dp`
///   never drops typed input.
class SetupFlowScreen extends StatefulWidget {
  const SetupFlowScreen({
    super.key,
    required this.authStorage,
    required this.onSetupCompleted,
    this.testConnection,
    this.testConnectionWithTls,
    this.pairingApiFactory,
    this.blindRelayClientFactory,
  });

  final ClientAuthStorage authStorage;
  final FutureOr<void> Function() onSetupCompleted;
  final BackendConnectionTester? testConnection;
  final BackendTlsConnectionTester? testConnectionWithTls;
  final PairingApiFactory? pairingApiFactory;
  final BlindRelayClient Function(BlindRelayConfig config)?
  blindRelayClientFactory;

  @override
  State<SetupFlowScreen> createState() => _SetupFlowScreenState();
}

class _SetupFlowScreenState extends State<SetupFlowScreen> {
  final SetupDirectDraft _directDraft = SetupDirectDraft();
  final SetupPairingDraft _pairingDraft = SetupPairingDraft();
  final GlobalKey _activeFormStackKey = GlobalKey();

  bool _contextLoaded = false;
  bool _pendingHydration = false;
  bool _wideBusy = false;
  bool _retainInlineFormOnCompact = false;
  TargetPlatform? _platform;
  String? _savedBackendUrl;
  TuringTlsConfig? _savedTlsConfig;
  BlindRelayConfig? _savedBlindRelay;
  SetupPath? _activePath;
  ({String title, String subtitle})? _confirmation;

  Route<dynamic>? _activeCompactRoute;
  bool _compactRouteBusy = false;
  bool _lastLayoutIsMultiPane = false;
  bool _handoffScheduled = false;

  @override
  void initState() {
    super.initState();
    unawaited(_loadExistingSetupContext());
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    final platform = Theme.of(context).platform;
    _platform = platform;
    _activePath ??= isMobilePlatform(platform)
        ? SetupPath.pair
        : SetupPath.direct;
    if (_pendingHydration) {
      _pendingHydration = false;
      scheduleMicrotask(() {
        if (!mounted) return;
        _hydrateDrafts(_platform ?? platform);
      });
    }
  }

  @override
  void dispose() {
    _directDraft.close();
    _pairingDraft.close();
    super.dispose();
  }

  Future<void> _loadExistingSetupContext() async {
    String? savedUrl;
    TuringTlsConfig? savedTls;
    BlindRelayConfig? savedRelay;
    try {
      savedUrl = await widget.authStorage.readBackendUrl();
    } catch (_) {}
    if (widget.authStorage is TlsTrustStorage) {
      try {
        savedTls = await (widget.authStorage as TlsTrustStorage)
            .readTlsConfig();
      } catch (_) {}
    }
    if (widget.authStorage is BlindRelayStorage) {
      try {
        savedRelay = await (widget.authStorage as BlindRelayStorage)
            .readBlindRelayConfig();
      } catch (_) {}
    }
    if (!mounted) return;
    setState(() {
      _contextLoaded = true;
      _savedBackendUrl = savedUrl;
      _savedTlsConfig = savedTls;
      _savedBlindRelay = savedRelay;
    });
    final platform = _platform;
    if (platform != null) {
      _hydrateDrafts(platform);
    } else {
      _pendingHydration = true;
    }
  }

  void _hydrateDrafts(TargetPlatform platform) {
    final safeUrl = _initialMobileSafeHubUrl(platform);
    _directDraft.hydrateSaved(
      backendUrl: safeUrl,
      tlsConfig: _savedTlsConfig,
    );
    _pairingDraft.hydrateSaved(
      backendUrl: safeUrl,
      tlsConfig: _savedTlsConfig,
    );
  }

  String _initialMobileSafeHubUrl(TargetPlatform platform) {
    final saved = _savedBackendUrl?.trim() ?? '';
    if (saved.isEmpty) return '';
    final parsed = Uri.tryParse(saved);
    if (parsed != null &&
        TuringTlsConfig.isLoopbackHost(parsed.host) &&
        isMobilePlatform(platform)) {
      return '';
    }
    return saved;
  }

  void _enterConfirmation({required String title, required String subtitle}) {
    _directDraft.clearSensitive();
    _pairingDraft.clearSensitive();
    setState(() {
      _wideBusy = false;
      _retainInlineFormOnCompact = false;
      _confirmation = (title: title, subtitle: subtitle);
    });
  }

  void _completeAfterConfirmation() {
    unawaited(Future<void>.value(widget.onSetupCompleted()));
  }

  void _handleCompactRouteBusyChanged(bool busy) {
    _compactRouteBusy = busy;
    if (!busy) {
      _maybeHandoffCompactRouteToMultiPane(_lastLayoutIsMultiPane);
    }
  }

  void _maybeHandoffCompactRouteToMultiPane(bool isMultiPane) {
    _lastLayoutIsMultiPane = isMultiPane;
    if (!isMultiPane) return;
    final route = _activeCompactRoute;
    if (route == null || _compactRouteBusy || _handoffScheduled) return;
    _handoffScheduled = true;
    WidgetsBinding.instance.addPostFrameCallback((_) {
      _handoffScheduled = false;
      if (!mounted || !_lastLayoutIsMultiPane) return;
      final current = _activeCompactRoute;
      if (current == null || current != route || _compactRouteBusy) return;
      if (current.isCurrent) {
        Navigator.of(context).pop(null);
      }
    });
  }

  Future<void> _openPairingFlow() async {
    HapticFeedback.selectionClick();
    setState(() => _activePath = SetupPath.pair);
    final platform = Theme.of(context).platform;
    BlindRelayPublicIdentity? handedOffRelayHub;
    final route = MaterialPageRoute<PairedDeviceCredential>(
      fullscreenDialog: true,
      builder: (_) => DevicePairingDialog(
        authStorage: widget.authStorage,
        initialBackendUrl: _initialMobileSafeHubUrl(platform),
        initialTlsConfig: _savedTlsConfig,
        activeRelayConfig: _savedBlindRelay,
        apiFactory: widget.pairingApiFactory,
        draft: _pairingDraft,
        presentation: DevicePairingPresentation.fullScreen,
        onBusyChanged: _handleCompactRouteBusyChanged,
        onRelayBundleDetected: widget.authStorage is BlindRelayStorage
            ? (hub) => handedOffRelayHub = hub
            : null,
      ),
    );
    _activeCompactRoute = route;
    _compactRouteBusy = false;
    PairedDeviceCredential? credential;
    try {
      credential = await Navigator.of(context).push<PairedDeviceCredential>(
        route,
      );
    } finally {
      if (_activeCompactRoute == route) {
        _activeCompactRoute = null;
        _compactRouteBusy = false;
      }
    }
    if (!mounted) return;
    if (handedOffRelayHub != null) {
      await _openRelayWizard(initialHubIdentity: handedOffRelayHub);
      return;
    }
    if (credential != null) {
      final relay = _savedBlindRelay;
      final subtitle = relay != null && relay.enabled
          ? 'Via Private Relay · ${relay.hubId}'
          : _hostLabel(await widget.authStorage.readBackendUrl());
      if (!mounted) return;
      _enterConfirmation(
        title: 'Paired as ${credential.device.displayName}',
        subtitle: subtitle,
      );
    }
  }

  Future<void> _openRelayWizard({
    BlindRelayPublicIdentity? initialHubIdentity,
  }) async {
    if (widget.authStorage is! BlindRelayStorage) return;
    HapticFeedback.selectionClick();
    setState(() => _activePath = SetupPath.relay);
    final result = await Navigator.of(context).push<RelayWizardResult>(
      MaterialPageRoute<RelayWizardResult>(
        builder: (_) => _FoldableRelayRoute(
          child: SetupRelayScreen(
            storage: widget.authStorage as BlindRelayStorage,
            authStorage: widget.authStorage,
            pairingApiFactory: widget.pairingApiFactory,
            blindRelayClientFactory: widget.blindRelayClientFactory,
            initialHubIdentity: initialHubIdentity,
            continueToPairing: true,
          ),
        ),
      ),
    );
    if (!mounted) return;
    await _loadExistingSetupContext();
    if (!mounted || result == null) return;
    final credential = result.pairedCredential;
    if (credential != null) {
      final hubId = result.savedConfig?.hubId ?? _savedBlindRelay?.hubId ?? '';
      _enterConfirmation(
        title: 'Paired as ${credential.device.displayName}',
        subtitle: hubId.isEmpty
            ? 'Connected over Private Relay'
            : 'Via Private Relay · $hubId',
      );
    }
  }

  Future<void> _openDirectConnection() async {
    HapticFeedback.selectionClick();
    setState(() => _activePath = SetupPath.direct);
    final platform = Theme.of(context).platform;
    final route = MaterialPageRoute<DirectConnectionResult>(
      builder: (_) => SetupConnectionScreen(
        authStorage: widget.authStorage,
        initialBackendUrl: _initialMobileSafeHubUrl(platform),
        initialTlsConfig: _savedTlsConfig,
        testConnection: widget.testConnection,
        testConnectionWithTls: widget.testConnectionWithTls,
        draft: _directDraft,
        onSavingChanged: _handleCompactRouteBusyChanged,
      ),
    );
    _activeCompactRoute = route;
    _compactRouteBusy = false;
    DirectConnectionResult? result;
    try {
      result = await Navigator.of(context).push<DirectConnectionResult>(route);
    } finally {
      if (_activeCompactRoute == route) {
        _activeCompactRoute = null;
        _compactRouteBusy = false;
      }
    }
    if (!mounted || result == null) return;
    _enterConfirmation(
      title: 'Connected to Turing',
      subtitle: _hostLabel(result.backendUrl),
    );
  }

  static String _hostLabel(String? rawUrl) {
    if (rawUrl == null || rawUrl.trim().isEmpty) return '';
    final uri = Uri.tryParse(rawUrl.trim());
    if (uri == null || uri.host.isEmpty) return rawUrl.trim();
    return uri.hasPort ? '${uri.host}:${uri.port}' : uri.host;
  }

  @override
  Widget build(BuildContext context) {
    final confirmation = _confirmation;
    if (confirmation != null) {
      return SetupConfirmationView(
        title: confirmation.title,
        subtitle: confirmation.subtitle,
        onFinished: _completeAfterConfirmation,
      );
    }

    final palette = AppColors.of(context);
    final mediaSize = MediaQuery.sizeOf(context);
    final viewInsets = MediaQuery.viewInsetsOf(context);
    final displayFeatures = MediaQuery.displayFeaturesOf(context);
    if (_activeCompactRoute != null) {
      final livePosture = SetupFoldablePosture.resolve(
        displayFeatures: displayFeatures,
        viewportSize: mediaSize,
      );
      final liveIsMultiPane =
          livePosture.isSplit || mediaSize.width >= kSetupWideBreakpoint;
      _maybeHandoffCompactRouteToMultiPane(liveIsMultiPane);
    }

    return Scaffold(
      backgroundColor: palette.background,
      body: SpiderVerseBackdrop(
        child: LayoutBuilder(
          builder: (context, constraints) {
            // Resolve posture against the keyboard-excluded height so opening
            // the soft keyboard never flips tabletop into compact/wide and
            // unmounts the focused TextField.
            final fullViewport = Size(
              constraints.maxWidth,
              constraints.maxHeight + viewInsets.bottom,
            );
            final posture = SetupFoldablePosture.resolve(
              displayFeatures: displayFeatures,
              viewportSize: fullViewport,
            );
            final renderMode = switch (posture.kind) {
              SetupPostureKind.book => _SetupRenderMode.book,
              SetupPostureKind.tabletop => _SetupRenderMode.tabletop,
              SetupPostureKind.continuous =>
                constraints.maxWidth >= kSetupWideBreakpoint
                    ? _SetupRenderMode.wide
                    : _SetupRenderMode.compact,
            };

            final isMultiPane = renderMode != _SetupRenderMode.compact;
            if (isMultiPane) {
              _retainInlineFormOnCompact = false;
            } else if (_wideBusy) {
              // Keep the active inline form mounted across a mid-submit fold
              // to compact so completion and error handling never drop.
              _retainInlineFormOnCompact = true;
            }
            if (_activeCompactRoute == null) {
              _lastLayoutIsMultiPane = isMultiPane;
            }

            return switch (renderMode) {
              _SetupRenderMode.book => _buildBookWorkbench(
                context,
                constraints,
                posture,
              ),
              _SetupRenderMode.tabletop => _buildTabletopWorkbench(
                context,
                constraints,
                posture,
                viewInsets.bottom,
              ),
              _SetupRenderMode.wide => _buildWideWorkbench(
                context,
                constraints,
              ),
              _SetupRenderMode.compact =>
                _retainInlineFormOnCompact
                    ? _buildCompactRetainedForm(context)
                    : _buildCompactWelcome(context, constraints),
            };
          },
        ),
      ),
    );
  }

  Widget _buildThemeToggleButton(AppPalette palette) {
    return ValueListenableBuilder<ThemeMode>(
      valueListenable: ThemeLogic().mode,
      builder: (context, mode, _) {
        final isDark = mode == ThemeMode.dark;
        return IconButton(
          key: const Key('setup-theme-toggle'),
          tooltip: isDark ? 'Switch to light mode' : 'Switch to dark mode',
          onPressed: () {
            HapticFeedback.selectionClick();
            ThemeLogic().setThemeMode(isDark ? ThemeMode.light : ThemeMode.dark);
          },
          icon: Icon(
            isDark ? Icons.light_mode_outlined : Icons.dark_mode_outlined,
            size: 21,
            color: palette.textMuted,
          ),
        );
      },
    );
  }

  Widget _buildWideThemeButton() {
    return ValueListenableBuilder<ThemeMode>(
      valueListenable: ThemeLogic().mode,
      builder: (context, mode, _) {
        final isDark = mode == ThemeMode.dark;
        return OutlinedButton.icon(
          key: const Key('setup-theme-toggle'),
          style: OutlinedButton.styleFrom(
            minimumSize: const Size(48, 48),
          ),
          onPressed: () {
            HapticFeedback.selectionClick();
            ThemeLogic().setThemeMode(isDark ? ThemeMode.light : ThemeMode.dark);
          },
          icon: Icon(
            isDark ? Icons.light_mode_outlined : Icons.dark_mode_outlined,
            size: 17,
          ),
          label: Text(isDark ? 'Light mode' : 'Dark mode'),
        );
      },
    );
  }

  Widget _buildCompactWelcome(
    BuildContext context,
    BoxConstraints constraints,
  ) {
    final palette = AppColors.of(context);
    final platform = Theme.of(context).platform;
    final mobile = isMobilePlatform(platform);
    final shortViewport = constraints.maxHeight < 560;
    final supportsRelay = widget.authStorage is BlindRelayStorage;
    final relay = _savedBlindRelay;

    final secondaryRows = <Widget>[
      if (!mobile)
        _PathRow(
          rowKey: const Key('settings-pair-this-device'),
          icon: Icons.phonelink_lock_outlined,
          iconColor: palette.brand,
          title: 'Pair this device',
          subtitle: 'One-time bundle with an on-device Ed25519 key',
          onTap: _openPairingFlow,
        ),
      if (supportsRelay)
        _PathRow(
          rowKey: const Key('setup-open-relay'),
          icon: Icons.vpn_lock_outlined,
          iconColor: palette.cyan,
          title: 'Private Relay',
          subtitle: relay != null && relay.enabled
              ? 'Ready for ${relay.hubId} · tap to edit or pair'
              : 'Reach home without opening a port',
          onTap: _openRelayWizard,
        ),
      if (mobile)
        _PathRow(
          rowKey: const Key('setup-open-direct'),
          icon: Icons.link_rounded,
          iconColor: palette.violet,
          title: 'Direct URL & API key',
          subtitle: 'Tailscale, local network, or direct HTTPS',
          onTap: _openDirectConnection,
        ),
    ];

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        SafeArea(
          bottom: false,
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              const ChromaticHairline(),
              Padding(
                padding: const EdgeInsets.symmetric(
                  horizontal: 12,
                  vertical: 4,
                ),
                child: Row(
                  mainAxisAlignment: MainAxisAlignment.end,
                  children: [_buildThemeToggleButton(palette)],
                ),
              ),
            ],
          ),
        ),
        Expanded(
          child: SafeArea(
            top: false,
            bottom: false,
            child: LayoutBuilder(
              builder: (context, inner) {
                final topPad = shortViewport ? 4.0 : 16.0;
                const bottomPad = 20.0;
                return SingleChildScrollView(
                  padding: EdgeInsets.fromLTRB(20, topPad, 20, bottomPad),
                  child: ConstrainedBox(
                    constraints: BoxConstraints(
                      minHeight: math.max(
                        0.0,
                        inner.maxHeight - topPad - bottomPad,
                      ),
                    ),
                    child: Center(
                      child: ConstrainedBox(
                        constraints: const BoxConstraints(maxWidth: 440),
                        child: Column(
                          mainAxisAlignment: MainAxisAlignment.spaceBetween,
                          crossAxisAlignment: CrossAxisAlignment.stretch,
                          children: [
                            Padding(
                              padding: EdgeInsets.symmetric(
                                vertical: shortViewport ? 8 : 24,
                              ),
                              child: Column(
                                mainAxisSize: MainAxisSize.min,
                                children: [
                                  TuringMark(size: shortViewport ? 46 : 64),
                                  SizedBox(height: shortViewport ? 12 : 18),
                                  Text(
                                    'Connect to your Turing hub',
                                    textAlign: TextAlign.center,
                                    style: TextStyle(
                                      fontSize: shortViewport ? 21 : 24,
                                      fontWeight: FontWeight.w700,
                                      letterSpacing: -0.3,
                                      height: 1.25,
                                      color: palette.text,
                                    ),
                                  ),
                                  const SizedBox(height: 8),
                                  ConstrainedBox(
                                    constraints: const BoxConstraints(
                                      maxWidth: 330,
                                    ),
                                    child: Text(
                                      'Your private AI workspace stays on '
                                      'your computer. Connect this device to '
                                      'chat, review approvals, and manage '
                                      'memory securely.',
                                      textAlign: TextAlign.center,
                                      style: TextStyle(
                                        fontSize: 14,
                                        height: 1.5,
                                        color: palette.textMuted,
                                      ),
                                    ),
                                  ),
                                ],
                              ),
                            ),
                            if (secondaryRows.isNotEmpty) ...[
                              const SizedBox(height: 16),
                              SetupSurfaceGroup(
                                child: Column(
                                  mainAxisSize: MainAxisSize.min,
                                  children: [
                                    for (
                                      var i = 0;
                                      i < secondaryRows.length;
                                      i++
                                    ) ...[
                                      if (i > 0)
                                        Divider(
                                          height: 1,
                                          indent: 54,
                                          color: palette.border,
                                        ),
                                      secondaryRows[i],
                                    ],
                                  ],
                                ),
                              ),
                            ],
                          ],
                        ),
                      ),
                    ),
                  ),
                );
              },
            ),
          ),
        ),
        if (mobile)
          SetupBottomBar(
            primaryKey: const Key('settings-pair-this-device'),
            primaryLabel: 'Pair this device',
            primaryIcon: Icons.phonelink_lock_outlined,
            caption: 'Uses a one-time pairing bundle from your desktop hub.',
            onPrimaryPressed: _openPairingFlow,
          )
        else
          SetupBottomBar(
            primaryKey: const Key('setup-open-direct'),
            primaryLabel: 'Connect directly',
            primaryIcon: Icons.link_rounded,
            caption:
                'Run ./turing connect in turing-backend to view your URL and key.',
            onPrimaryPressed: _openDirectConnection,
          ),
      ],
    );
  }

  Widget _buildRailColumn(
    AppPalette palette,
    SetupPath activePath,
    bool supportsRelay,
  ) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      mainAxisSize: MainAxisSize.min,
      children: [
        const TuringMark(size: 48),
        const SizedBox(height: 14),
        Text(
          'Connect to your Turing hub',
          style: TextStyle(
            fontSize: 24,
            fontWeight: FontWeight.w700,
            letterSpacing: -0.3,
            height: 1.25,
            color: palette.text,
          ),
        ),
        const SizedBox(height: 8),
        Text(
          'Your private AI workspace stays on your computer. Choose how this '
          'device connects.',
          style: TextStyle(
            fontSize: 13.5,
            height: 1.5,
            color: palette.textMuted,
          ),
        ),
        const SizedBox(height: 22),
        _SetupPathOption(
          optionKey: const Key('setup-rail-direct'),
          icon: Icons.link_rounded,
          iconColor: palette.violet,
          title: 'Direct URL & API key',
          subtitle: 'Local machine, Tailscale, or HTTPS',
          selected: activePath == SetupPath.direct,
          onTap: _wideBusy
              ? null
              : () => setState(() => _activePath = SetupPath.direct),
        ),
        const SizedBox(height: 8),
        _SetupPathOption(
          optionKey: const Key('settings-pair-this-device'),
          icon: Icons.phonelink_lock_outlined,
          iconColor: palette.brand,
          title: 'Pair this device',
          subtitle: 'One-time challenge & Ed25519 key',
          selected: activePath == SetupPath.pair,
          onTap: _wideBusy
              ? null
              : () => setState(() => _activePath = SetupPath.pair),
        ),
        if (supportsRelay) ...[
          const SizedBox(height: 8),
          _SetupPathOption(
            optionKey: const Key('setup-open-relay'),
            icon: Icons.vpn_lock_outlined,
            iconColor: palette.cyan,
            title: 'Private Relay',
            subtitle: 'End-to-end encrypted, no open port',
            selected: activePath == SetupPath.relay,
            onTap: _wideBusy
                ? null
                : () => setState(() => _activePath = SetupPath.relay),
          ),
        ],
        const SizedBox(height: 24),
        _buildWideThemeButton(),
      ],
    );
  }

  Widget _buildActiveFormCard(
    BuildContext context,
    SetupPath activePath,
    bool supportsRelay, {
    double cardPadding = 24,
  }) {
    final platform = Theme.of(context).platform;
    return SetupSurfaceGroup(
      radius: 14,
      padding: EdgeInsets.all(cardPadding),
      child: !_contextLoaded
          ? const Padding(
              padding: EdgeInsets.symmetric(vertical: 48),
              child: Center(child: TuringMark(size: 40)),
            )
          : IndexedStack(
              key: _activeFormStackKey,
              index: switch (activePath) {
                SetupPath.direct => 0,
                SetupPath.pair => 1,
                SetupPath.relay => 2,
              },
              children: [
                SetupConnectionForm(
                  key: const ValueKey('setup-direct-form'),
                  authStorage: widget.authStorage,
                  initialBackendUrl: _initialMobileSafeHubUrl(platform),
                  initialTlsConfig: _savedTlsConfig,
                  testConnection: widget.testConnection,
                  testConnectionWithTls: widget.testConnectionWithTls,
                  draft: _directDraft,
                  nestedInSurface: true,
                  onSavingChanged: (busy) => setState(() => _wideBusy = busy),
                  onConnected: (res) => _enterConfirmation(
                    title: 'Connected to Turing',
                    subtitle: _hostLabel(res.backendUrl),
                  ),
                ),
                DevicePairingDialog(
                  key: const ValueKey('setup-pair-form'),
                  authStorage: widget.authStorage,
                  initialBackendUrl: _initialMobileSafeHubUrl(platform),
                  initialTlsConfig: _savedTlsConfig,
                  activeRelayConfig: _savedBlindRelay,
                  apiFactory: widget.pairingApiFactory,
                  draft: _pairingDraft,
                  presentation: DevicePairingPresentation.embedded,
                  onBusyChanged: (busy) => setState(() => _wideBusy = busy),
                  onRelayBundleDetected: supportsRelay
                      ? (hub) => unawaited(
                          _openRelayWizard(initialHubIdentity: hub),
                        )
                      : null,
                  onPaired: (credential) async {
                    final url = await widget.authStorage.readBackendUrl();
                    if (!mounted) return;
                    final relay = _savedBlindRelay;
                    _enterConfirmation(
                      title: 'Paired as ${credential.device.displayName}',
                      subtitle: relay != null && relay.enabled
                          ? 'Via Private Relay · ${relay.hubId}'
                          : _hostLabel(url),
                    );
                  },
                ),
                Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Text(
                      'Private Relay',
                      style: Theme.of(context).textTheme.headlineSmall,
                    ),
                    const SizedBox(height: 8),
                    Text(
                      'Connect to your home hub without opening a public port. '
                      'Every request is sealed end-to-end with X25519 + '
                      'AES-256-GCM and signed with Ed25519.',
                      style: Theme.of(context).textTheme.bodySmall,
                    ),
                    if (_savedBlindRelay != null) ...[
                      const SizedBox(height: 14),
                      SetupInlineBanner(
                        message:
                            'Configured for ${_savedBlindRelay!.hubId} '
                            '(${_savedBlindRelay!.enabled ? 'enabled' : 'disabled'}).',
                        tone: SetupBannerTone.info,
                        icon: Icons.vpn_lock_outlined,
                      ),
                    ],
                    const SizedBox(height: 18),
                    Align(
                      alignment: Alignment.centerLeft,
                      child: FilledButton.icon(
                        key: const Key('setup-launch-relay'),
                        onPressed: _wideBusy ? null : _openRelayWizard,
                        style: FilledButton.styleFrom(
                          minimumSize: const Size(48, 48),
                        ),
                        icon: const Icon(Icons.vpn_lock_outlined, size: 18),
                        label: Text(
                          _savedBlindRelay == null
                              ? 'Set up Private Relay'
                              : 'Edit & pair over Private Relay',
                        ),
                      ),
                    ),
                  ],
                ),
              ],
            ),
    );
  }

  Widget _buildWideWorkbench(BuildContext context, BoxConstraints constraints) {
    final palette = AppColors.of(context);
    final supportsRelay = widget.authStorage is BlindRelayStorage;
    final activePath = _activePath ?? SetupPath.direct;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        const SafeArea(bottom: false, child: ChromaticHairline()),
        Expanded(
          child: SafeArea(
            top: false,
            child: Center(
              child: SingleChildScrollView(
                padding: const EdgeInsets.all(28),
                child: ConstrainedBox(
                  constraints: const BoxConstraints(maxWidth: 920),
                  child: Row(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      SizedBox(
                        width: 310,
                        child: _buildRailColumn(
                          palette,
                          activePath,
                          supportsRelay,
                        ),
                      ),
                      const SizedBox(width: 28),
                      Expanded(
                        child: _buildActiveFormCard(
                          context,
                          activePath,
                          supportsRelay,
                        ),
                      ),
                    ],
                  ),
                ),
              ),
            ),
          ),
        ),
      ],
    );
  }

  Widget _buildBookWorkbench(
    BuildContext context,
    BoxConstraints constraints,
    SetupFoldablePosture posture,
  ) {
    final palette = AppColors.of(context);
    final supportsRelay = widget.authStorage is BlindRelayStorage;
    final activePath = _activePath ?? SetupPath.direct;
    final isRtl = Directionality.of(context) == TextDirection.rtl;
    final secondaryWidth = isRtl
        ? posture.firstPaneExtent
        : posture.secondPaneExtent;
    final cardPadding = secondaryWidth < 380 ? 16.0 : 24.0;

    final primaryPane = KeyedSubtree(
      key: const Key('setup-posture-primary-pane'),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          const ChromaticHairline(),
          Expanded(
            child: SingleChildScrollView(
              padding: const EdgeInsets.fromLTRB(20, 20, 20, 24),
              child: Align(
                alignment: Alignment.topCenter,
                child: ConstrainedBox(
                  constraints: const BoxConstraints(maxWidth: 420),
                  child: _buildRailColumn(palette, activePath, supportsRelay),
                ),
              ),
            ),
          ),
        ],
      ),
    );

    final secondaryPane = KeyedSubtree(
      key: const Key('setup-posture-secondary-pane'),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          const ChromaticHairline(),
          Expanded(
            child: SingleChildScrollView(
              keyboardDismissBehavior: ScrollViewKeyboardDismissBehavior.onDrag,
              padding: const EdgeInsets.fromLTRB(20, 20, 20, 24),
              child: Align(
                alignment: Alignment.topCenter,
                child: ConstrainedBox(
                  constraints: const BoxConstraints(maxWidth: 520),
                  child: _buildActiveFormCard(
                    context,
                    activePath,
                    supportsRelay,
                    cardPadding: cardPadding,
                  ),
                ),
              ),
            ),
          ),
        ],
      ),
    );

    final leftChild = isRtl ? secondaryPane : primaryPane;
    final rightChild = isRtl ? primaryPane : secondaryPane;

    return Row(
      textDirection: TextDirection.ltr,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        SizedBox(
          width: posture.firstPaneExtent,
          child: SafeArea(right: false, child: leftChild),
        ),
        SizedBox(
          key: const Key('setup-posture-hinge-gap'),
          width: posture.seamExtent,
        ),
        Expanded(
          child: SafeArea(left: false, child: rightChild),
        ),
      ],
    );
  }

  Widget _buildCompactRetainedForm(BuildContext context) {
    final palette = AppColors.of(context);
    final supportsRelay = widget.authStorage is BlindRelayStorage;
    final activePath = _activePath ?? SetupPath.direct;
    final title = switch (activePath) {
      SetupPath.direct => 'Direct connection',
      SetupPath.pair => 'Pair this device',
      SetupPath.relay => 'Private Relay',
    };

    return PopScope(
      canPop: false,
      onPopInvokedWithResult: (didPop, _) {
        if (!didPop && !_wideBusy && mounted) {
          setState(() => _retainInlineFormOnCompact = false);
        }
      },
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          SafeArea(
            bottom: false,
            child: Column(
              mainAxisSize: MainAxisSize.min,
              children: [
                const ChromaticHairline(),
                Padding(
                  padding: const EdgeInsets.symmetric(
                    horizontal: 8,
                    vertical: 4,
                  ),
                  child: Row(
                    children: [
                      IconButton(
                        key: const Key('setup-compact-retained-back'),
                        tooltip: 'Back',
                        onPressed: _wideBusy
                            ? null
                            : () => setState(
                                () => _retainInlineFormOnCompact = false,
                              ),
                        icon: Icon(Icons.arrow_back, color: palette.text),
                      ),
                      const SizedBox(width: 4),
                      Expanded(
                        child: Text(
                          title,
                          style: Theme.of(context).textTheme.titleMedium,
                        ),
                      ),
                      _buildThemeToggleButton(palette),
                    ],
                  ),
                ),
              ],
            ),
          ),
          Expanded(
            child: SafeArea(
              top: false,
              child: SingleChildScrollView(
                keyboardDismissBehavior:
                    ScrollViewKeyboardDismissBehavior.onDrag,
                padding: const EdgeInsets.fromLTRB(16, 8, 16, 24),
                child: Center(
                  child: ConstrainedBox(
                    constraints: const BoxConstraints(maxWidth: 560),
                    child: _buildActiveFormCard(
                      context,
                      activePath,
                      supportsRelay,
                      cardPadding: 16,
                    ),
                  ),
                ),
              ),
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildTabletopWorkbench(
    BuildContext context,
    BoxConstraints constraints,
    SetupFoldablePosture posture,
    double bottomInset,
  ) {
    final palette = AppColors.of(context);
    final supportsRelay = widget.authStorage is BlindRelayStorage;
    final activePath = _activePath ?? SetupPath.direct;
    final tightTop = posture.firstPaneExtent < 240;
    final availableBottom =
        constraints.maxHeight - posture.firstPaneExtent - posture.seamExtent;
    // When the soft keyboard crowds the bottom half below the minimum usable
    // height, collapse the top viewing pane instead of flipping render modes so
    // the focused EditableText stays mounted and keeps its IME connection.
    final collapseTopForIme =
        bottomInset > 0 &&
        availableBottom < SetupFoldablePosture.minBottomPaneHeight;

    final pathOptions = <Widget>[
      _SetupPathOption(
        optionKey: const Key('setup-rail-direct'),
        icon: Icons.link_rounded,
        iconColor: palette.violet,
        title: 'Direct URL & API key',
        dense: true,
        selected: activePath == SetupPath.direct,
        onTap: _wideBusy
            ? null
            : () => setState(() => _activePath = SetupPath.direct),
      ),
      _SetupPathOption(
        optionKey: const Key('settings-pair-this-device'),
        icon: Icons.phonelink_lock_outlined,
        iconColor: palette.brand,
        title: 'Pair this device',
        dense: true,
        selected: activePath == SetupPath.pair,
        onTap: _wideBusy
            ? null
            : () => setState(() => _activePath = SetupPath.pair),
      ),
      if (supportsRelay)
        _SetupPathOption(
          optionKey: const Key('setup-open-relay'),
          icon: Icons.vpn_lock_outlined,
          iconColor: palette.cyan,
          title: 'Private Relay',
          dense: true,
          selected: activePath == SetupPath.relay,
          onTap: _wideBusy
              ? null
              : () => setState(() => _activePath = SetupPath.relay),
        ),
    ];

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (!collapseTopForIme) ...[
          SizedBox(
            key: const Key('setup-posture-primary-pane'),
            height: posture.firstPaneExtent,
            child: SafeArea(
              bottom: false,
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  const ChromaticHairline(),
                  Expanded(
                    child: SingleChildScrollView(
                      padding: EdgeInsets.fromLTRB(
                        20,
                        tightTop ? 8 : 14,
                        20,
                        16,
                      ),
                      child: Center(
                        child: ConstrainedBox(
                          constraints: const BoxConstraints(maxWidth: 720),
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.stretch,
                            mainAxisSize: MainAxisSize.min,
                            children: [
                              Row(
                                crossAxisAlignment: CrossAxisAlignment.center,
                                children: [
                                  TuringMark(size: tightTop ? 36 : 44),
                                  const SizedBox(width: 12),
                                  Expanded(
                                    child: Column(
                                      crossAxisAlignment:
                                          CrossAxisAlignment.start,
                                      mainAxisSize: MainAxisSize.min,
                                      children: [
                                        Text(
                                          'Connect to your Turing hub',
                                          style: TextStyle(
                                            fontSize: tightTop ? 19 : 22,
                                            fontWeight: FontWeight.w700,
                                            letterSpacing: -0.3,
                                            height: 1.2,
                                            color: palette.text,
                                          ),
                                        ),
                                        const SizedBox(height: 2),
                                        Text(
                                          'Choose how this device connects to '
                                          'your private workspace.',
                                          style: TextStyle(
                                            fontSize: 13,
                                            height: 1.4,
                                            color: palette.textMuted,
                                          ),
                                        ),
                                      ],
                                    ),
                                  ),
                                  const SizedBox(width: 8),
                                  _buildThemeToggleButton(palette),
                                ],
                              ),
                              SizedBox(height: tightTop ? 12 : 16),
                              LayoutBuilder(
                                builder: (context, inner) {
                                  if (inner.maxWidth >= 560) {
                                    return Row(
                                      children: [
                                        for (
                                          var i = 0;
                                          i < pathOptions.length;
                                          i++
                                        ) ...[
                                          if (i > 0) const SizedBox(width: 8),
                                          Expanded(child: pathOptions[i]),
                                        ],
                                      ],
                                    );
                                  }
                                  return Wrap(
                                    spacing: 8,
                                    runSpacing: 8,
                                    children: pathOptions,
                                  );
                                },
                              ),
                            ],
                          ),
                        ),
                      ),
                    ),
                  ),
                ],
              ),
            ),
          ),
          SizedBox(
            key: const Key('setup-posture-hinge-gap'),
            height: posture.seamExtent,
          ),
        ],
        Expanded(
          key: const Key('setup-posture-secondary-pane'),
          child: SafeArea(
            top: collapseTopForIme,
            child: SingleChildScrollView(
              keyboardDismissBehavior: ScrollViewKeyboardDismissBehavior.onDrag,
              padding: const EdgeInsets.fromLTRB(20, 16, 20, 24),
              child: Center(
                child: ConstrainedBox(
                  constraints: const BoxConstraints(maxWidth: 640),
                  child: _buildActiveFormCard(
                    context,
                    activePath,
                    supportsRelay,
                    cardPadding: constraints.maxWidth < 460 ? 16 : 22,
                  ),
                ),
              ),
            ),
          ),
        ),
      ],
    );
  }
}

class _PathRow extends StatelessWidget {
  const _PathRow({
    required this.rowKey,
    required this.icon,
    required this.iconColor,
    required this.title,
    required this.subtitle,
    required this.onTap,
  });

  final Key rowKey;
  final IconData icon;
  final Color iconColor;
  final String title;
  final String subtitle;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    return InkWell(
      key: rowKey,
      onTap: onTap,
      borderRadius: BorderRadius.circular(12),
      child: ConstrainedBox(
        constraints: const BoxConstraints(minHeight: 64),
        child: Padding(
          padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 13),
          child: Row(
            children: [
              Icon(icon, size: 22, color: iconColor),
              const SizedBox(width: 14),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Text(
                      title,
                      style: TextStyle(
                        fontSize: 14.5,
                        fontWeight: FontWeight.w600,
                        color: palette.text,
                      ),
                    ),
                    const SizedBox(height: 2),
                    Text(
                      subtitle,
                      style: TextStyle(
                        fontSize: 12.5,
                        height: 1.35,
                        color: palette.textMuted,
                      ),
                    ),
                  ],
                ),
              ),
              const SizedBox(width: 8),
              Icon(Icons.chevron_right, size: 20, color: palette.textMuted),
            ],
          ),
        ),
      ),
    );
  }
}

class _SetupPathOption extends StatelessWidget {
  const _SetupPathOption({
    required this.optionKey,
    required this.icon,
    required this.iconColor,
    required this.title,
    required this.selected,
    required this.onTap,
    this.subtitle,
    this.dense = false,
  });

  final Key optionKey;
  final IconData icon;
  final Color iconColor;
  final String title;
  final String? subtitle;
  final bool dense;
  final bool selected;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    final selectedBg = Color.alphaBlend(
      palette.violet.withValues(alpha: palette.isDark ? 0.16 : 0.10),
      palette.surface,
    );
    return Semantics(
      button: true,
      selected: selected,
      child: Material(
        color: selected ? selectedBg : palette.surface,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(10),
          side: BorderSide(
            color: selected ? palette.brand : palette.border,
            width: 1.25,
          ),
        ),
        child: InkWell(
          key: optionKey,
          onTap: onTap == null
              ? null
              : () {
                  HapticFeedback.selectionClick();
                  onTap!();
                },
          borderRadius: BorderRadius.circular(10),
          child: ConstrainedBox(
            constraints: BoxConstraints(minHeight: dense ? 48 : 58),
            child: Padding(
              padding: dense
                  ? const EdgeInsets.symmetric(horizontal: 12, vertical: 10)
                  : const EdgeInsets.symmetric(horizontal: 14, vertical: 11),
              child: Row(
                mainAxisSize: dense ? MainAxisSize.min : MainAxisSize.max,
                children: [
                  Icon(icon, size: dense ? 18 : 20, color: iconColor),
                  SizedBox(width: dense ? 8 : 12),
                  Flexible(
                    fit: dense ? FlexFit.loose : FlexFit.tight,
                    child: subtitle == null
                        ? Text(
                            title,
                            maxLines: 2,
                            overflow: TextOverflow.ellipsis,
                            style: TextStyle(
                              fontSize: dense ? 13.5 : 14,
                              fontWeight: FontWeight.w600,
                              color: palette.text,
                            ),
                          )
                        : Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            mainAxisSize: MainAxisSize.min,
                            children: [
                              Text(
                                title,
                                style: TextStyle(
                                  fontSize: 14,
                                  fontWeight: FontWeight.w600,
                                  color: palette.text,
                                ),
                              ),
                              const SizedBox(height: 2),
                              Text(
                                subtitle!,
                                style: TextStyle(
                                  fontSize: 12,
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
    );
  }
}

/// Hosts [SetupRelayScreen] inside a single non-straddling pane whenever a
/// separating foldable hinge (book or tabletop) is present, while keeping the
/// wizard state mounted across posture and soft-keyboard transitions.
class _FoldableRelayRoute extends StatefulWidget {
  const _FoldableRelayRoute({required this.child});

  final Widget child;

  @override
  State<_FoldableRelayRoute> createState() => _FoldableRelayRouteState();
}

class _FoldableRelayRouteState extends State<_FoldableRelayRoute> {
  final GlobalKey _wizardKey = GlobalKey();

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    final displayFeatures = MediaQuery.displayFeaturesOf(context);
    final viewInsets = MediaQuery.viewInsetsOf(context);

    return LayoutBuilder(
      builder: (context, constraints) {
        // _FoldableRelayRoute wraps SetupRelayScreen's Scaffold, so
        // constraints.biggest already represents the full keyboard-excluded
        // route viewport.
        final posture = SetupFoldablePosture.resolve(
          displayFeatures: displayFeatures,
          viewportSize: constraints.biggest,
        );
        final wizard = KeyedSubtree(key: _wizardKey, child: widget.child);

        switch (posture.kind) {
          case SetupPostureKind.continuous:
            return wizard;
          case SetupPostureKind.book:
            final isRtl = Directionality.of(context) == TextDirection.rtl;
            final brandPane = SpiderVerseBackdrop(
              child: SafeArea(
                right: isRtl,
                left: !isRtl,
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    const ChromaticHairline(),
                    Expanded(
                      child: Center(
                        child: SingleChildScrollView(
                          padding: const EdgeInsets.all(24),
                          child: ConstrainedBox(
                            constraints: const BoxConstraints(maxWidth: 320),
                            child: Column(
                              mainAxisSize: MainAxisSize.min,
                              children: [
                                const TuringMark(size: 52),
                                const SizedBox(height: 16),
                                Text(
                                  'Private Relay',
                                  textAlign: TextAlign.center,
                                  style: TextStyle(
                                    fontSize: 22,
                                    fontWeight: FontWeight.w700,
                                    letterSpacing: -0.3,
                                    color: palette.text,
                                  ),
                                ),
                                const SizedBox(height: 8),
                                Text(
                                  'Reach your home hub without opening a '
                                  'public port. Envelopes stay sealed '
                                  'end-to-end with X25519 + AES-256-GCM.',
                                  textAlign: TextAlign.center,
                                  style: TextStyle(
                                    fontSize: 13.5,
                                    height: 1.5,
                                    color: palette.textMuted,
                                  ),
                                ),
                              ],
                            ),
                          ),
                        ),
                      ),
                    ),
                  ],
                ),
              ),
            );
            final wizardPane = KeyedSubtree(
              key: const Key('setup-relay-active-pane'),
              child: MediaQuery.removePadding(
                context: context,
                removeLeft: !isRtl,
                removeRight: isRtl,
                child: wizard,
              ),
            );
            return ColoredBox(
              color: palette.background,
              child: Row(
                textDirection: TextDirection.ltr,
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  SizedBox(
                    width: posture.firstPaneExtent,
                    child: isRtl ? wizardPane : brandPane,
                  ),
                  SizedBox(
                    key: const Key('setup-relay-hinge-gap'),
                    width: posture.seamExtent,
                  ),
                  Expanded(child: isRtl ? brandPane : wizardPane),
                ],
              ),
            );
          case SetupPostureKind.tabletop:
            final availableBottom =
                constraints.maxHeight -
                viewInsets.bottom -
                posture.firstPaneExtent -
                posture.seamExtent;
            final collapseTopForIme =
                viewInsets.bottom > 0 && availableBottom < 260;
            return ColoredBox(
              color: palette.background,
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  if (!collapseTopForIme) ...[
                    SizedBox(
                      height: posture.firstPaneExtent,
                      child: SpiderVerseBackdrop(
                        child: SafeArea(
                          bottom: false,
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.stretch,
                            children: [
                              const ChromaticHairline(),
                              Expanded(
                                child: Center(
                                  child: SingleChildScrollView(
                                    padding: const EdgeInsets.symmetric(
                                      horizontal: 24,
                                      vertical: 12,
                                    ),
                                    child: Row(
                                      mainAxisSize: MainAxisSize.min,
                                      children: [
                                        const TuringMark(size: 40),
                                        const SizedBox(width: 14),
                                        Flexible(
                                          child: Column(
                                            crossAxisAlignment:
                                                CrossAxisAlignment.start,
                                            mainAxisSize: MainAxisSize.min,
                                            children: [
                                              Text(
                                                'Private Relay',
                                                style: TextStyle(
                                                  fontSize: 20,
                                                  fontWeight: FontWeight.w700,
                                                  letterSpacing: -0.25,
                                                  color: palette.text,
                                                ),
                                              ),
                                              const SizedBox(height: 2),
                                              Text(
                                                'End-to-end encrypted relay '
                                                'setup without opening a port.',
                                                style: TextStyle(
                                                  fontSize: 13,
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
                            ],
                          ),
                        ),
                      ),
                    ),
                    SizedBox(
                      key: const Key('setup-relay-hinge-gap'),
                      height: posture.seamExtent,
                    ),
                  ],
                  Expanded(
                    key: const Key('setup-relay-active-pane'),
                    child: MediaQuery.removePadding(
                      context: context,
                      removeTop: !collapseTopForIme,
                      child: wizard,
                    ),
                  ),
                ],
              ),
            );
        }
      },
    );
  }
}
