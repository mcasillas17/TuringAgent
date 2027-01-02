import 'dart:async';
import 'dart:math' as math;

import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../logic/theme_logic.dart';
import '../../models/blind_relay.dart';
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
import 'setup_relay_screen.dart';
import 'setup_widgets.dart';

enum _WideSetupTab { direct, pair, relay }

/// Native first-run setup experience shown by [TuringApp] before credentials
/// are stored.
///
/// - On compact viewports (`< 840dp`, including Pixel phones in portrait and
///   landscape): presents an edge-to-edge Beyond Void / Earth-1610 welcome
///   canvas with a single thumb-zone primary CTA and clean grouped Material 3
///   navigation rows into focused sub-flows (`Pair this device`, `Private
///   Relay`, `Direct URL & API key`).
/// - On wide viewports (`>= 840dp`, desktop and tablets): presents a calm
///   two-column workbench with left path rail and inline right panel.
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
  bool _contextLoaded = false;
  bool _wideBusy = false;
  String? _savedBackendUrl;
  TuringTlsConfig? _savedTlsConfig;
  BlindRelayConfig? _savedBlindRelay;
  _WideSetupTab? _wideTab;
  ({String title, String subtitle})? _confirmation;

  @override
  void initState() {
    super.initState();
    unawaited(_loadExistingSetupContext());
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    _wideTab ??= isMobilePlatform(Theme.of(context).platform)
        ? _WideSetupTab.pair
        : _WideSetupTab.direct;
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
    setState(() {
      _confirmation = (title: title, subtitle: subtitle);
    });
  }

  void _completeAfterConfirmation() {
    unawaited(Future<void>.value(widget.onSetupCompleted()));
  }

  Future<void> _openPairingFlow() async {
    HapticFeedback.selectionClick();
    final platform = Theme.of(context).platform;
    BlindRelayPublicIdentity? handedOffRelayHub;
    final credential = await showDevicePairingDialog(
      context,
      authStorage: widget.authStorage,
      initialBackendUrl: _initialMobileSafeHubUrl(platform),
      initialTlsConfig: _savedTlsConfig,
      activeRelayConfig: _savedBlindRelay,
      apiFactory: widget.pairingApiFactory,
      onRelayBundleDetected: widget.authStorage is BlindRelayStorage
          ? (hub) => handedOffRelayHub = hub
          : null,
    );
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
    final result = await Navigator.of(context).push<RelayWizardResult>(
      MaterialPageRoute<RelayWizardResult>(
        builder: (_) => SetupRelayScreen(
          storage: widget.authStorage as BlindRelayStorage,
          authStorage: widget.authStorage,
          pairingApiFactory: widget.pairingApiFactory,
          blindRelayClientFactory: widget.blindRelayClientFactory,
          initialHubIdentity: initialHubIdentity,
          continueToPairing: true,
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
    final platform = Theme.of(context).platform;
    final result = await Navigator.of(context).push<DirectConnectionResult>(
      MaterialPageRoute<DirectConnectionResult>(
        builder: (_) => SetupConnectionScreen(
          authStorage: widget.authStorage,
          initialBackendUrl: _initialMobileSafeHubUrl(platform),
          initialTlsConfig: _savedTlsConfig,
          testConnection: widget.testConnection,
          testConnectionWithTls: widget.testConnectionWithTls,
        ),
      ),
    );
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

    return LayoutBuilder(
      builder: (context, constraints) {
        if (constraints.maxWidth >= kSetupWideBreakpoint) {
          return _buildWideWorkbench(context, constraints);
        }
        return _buildCompactWelcome(context, constraints);
      },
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

    return Scaffold(
      backgroundColor: palette.background,
      body: SpiderVerseBackdrop(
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
                caption:
                    'Uses a one-time pairing bundle from your desktop hub.',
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
        ),
      ),
    );
  }

  Widget _buildWideWorkbench(BuildContext context, BoxConstraints constraints) {
    final palette = AppColors.of(context);
    final platform = Theme.of(context).platform;
    final supportsRelay = widget.authStorage is BlindRelayStorage;
    final activeTab = _wideTab ?? _WideSetupTab.direct;

    return Scaffold(
      backgroundColor: palette.background,
      body: SpiderVerseBackdrop(
        child: Column(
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
                            child: Column(
                              crossAxisAlignment: CrossAxisAlignment.start,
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
                                  'Your private AI workspace stays on your '
                                  'computer. Choose how this device connects.',
                                  style: TextStyle(
                                    fontSize: 13.5,
                                    height: 1.5,
                                    color: palette.textMuted,
                                  ),
                                ),
                                const SizedBox(height: 22),
                                _WideRailOption(
                                  optionKey: const Key('setup-rail-direct'),
                                  icon: Icons.link_rounded,
                                  iconColor: palette.violet,
                                  title: 'Direct URL & API key',
                                  subtitle: 'Local machine, Tailscale, or HTTPS',
                                  selected: activeTab == _WideSetupTab.direct,
                                  onTap: _wideBusy
                                      ? null
                                      : () => setState(
                                          () => _wideTab = _WideSetupTab.direct,
                                        ),
                                ),
                                const SizedBox(height: 8),
                                _WideRailOption(
                                  optionKey: const Key(
                                    'settings-pair-this-device',
                                  ),
                                  icon: Icons.phonelink_lock_outlined,
                                  iconColor: palette.brand,
                                  title: 'Pair this device',
                                  subtitle: 'One-time challenge & Ed25519 key',
                                  selected: activeTab == _WideSetupTab.pair,
                                  onTap: _wideBusy
                                      ? null
                                      : () => setState(
                                          () => _wideTab = _WideSetupTab.pair,
                                        ),
                                ),
                                if (supportsRelay) ...[
                                  const SizedBox(height: 8),
                                  _WideRailOption(
                                    optionKey: const Key('setup-open-relay'),
                                    icon: Icons.vpn_lock_outlined,
                                    iconColor: palette.cyan,
                                    title: 'Private Relay',
                                    subtitle:
                                        'End-to-end encrypted, no open port',
                                    selected: activeTab == _WideSetupTab.relay,
                                    onTap: _wideBusy
                                        ? null
                                        : () => setState(
                                            () =>
                                                _wideTab = _WideSetupTab.relay,
                                          ),
                                  ),
                                ],
                                const SizedBox(height: 24),
                                ValueListenableBuilder<ThemeMode>(
                                  valueListenable: ThemeLogic().mode,
                                  builder: (context, mode, _) {
                                    final isDark = mode == ThemeMode.dark;
                                    return OutlinedButton.icon(
                                      key: const Key('setup-theme-toggle'),
                                      onPressed: () {
                                        HapticFeedback.selectionClick();
                                        ThemeLogic().setThemeMode(
                                          isDark
                                              ? ThemeMode.light
                                              : ThemeMode.dark,
                                        );
                                      },
                                      icon: Icon(
                                        isDark
                                            ? Icons.light_mode_outlined
                                            : Icons.dark_mode_outlined,
                                        size: 17,
                                      ),
                                      label: Text(
                                        isDark ? 'Light mode' : 'Dark mode',
                                      ),
                                    );
                                  },
                                ),
                              ],
                            ),
                          ),
                          const SizedBox(width: 28),
                          Expanded(
                            child: SetupSurfaceGroup(
                              radius: 14,
                              padding: const EdgeInsets.all(24),
                              child: !_contextLoaded
                                  ? const Padding(
                                      padding: EdgeInsets.symmetric(
                                        vertical: 48,
                                      ),
                                      child: Center(
                                        child: TuringMark(size: 40),
                                      ),
                                    )
                                  : IndexedStack(
                                      index: switch (activeTab) {
                                        _WideSetupTab.direct => 0,
                                        _WideSetupTab.pair => 1,
                                        _WideSetupTab.relay => 2,
                                      },
                                      children: [
                                        SetupConnectionForm(
                                          authStorage: widget.authStorage,
                                          initialBackendUrl:
                                              _initialMobileSafeHubUrl(
                                                platform,
                                              ),
                                          initialTlsConfig: _savedTlsConfig,
                                          testConnection: widget.testConnection,
                                          testConnectionWithTls:
                                              widget.testConnectionWithTls,
                                          nestedInSurface: true,
                                          onSavingChanged: (busy) =>
                                              setState(() => _wideBusy = busy),
                                          onConnected: (res) =>
                                              _enterConfirmation(
                                                title: 'Connected to Turing',
                                                subtitle: _hostLabel(
                                                  res.backendUrl,
                                                ),
                                              ),
                                        ),
                                        DevicePairingDialog(
                                          authStorage: widget.authStorage,
                                          initialBackendUrl:
                                              _initialMobileSafeHubUrl(
                                                platform,
                                              ),
                                          initialTlsConfig: _savedTlsConfig,
                                          activeRelayConfig: _savedBlindRelay,
                                          apiFactory: widget.pairingApiFactory,
                                          presentation:
                                              DevicePairingPresentation
                                                  .embedded,
                                          onBusyChanged: (busy) =>
                                              setState(() => _wideBusy = busy),
                                          onRelayBundleDetected: supportsRelay
                                              ? (hub) => unawaited(
                                                  _openRelayWizard(
                                                    initialHubIdentity: hub,
                                                  ),
                                                )
                                              : null,
                                          onPaired: (credential) async {
                                            final url = await widget.authStorage
                                                .readBackendUrl();
                                            if (!mounted) return;
                                            final relay = _savedBlindRelay;
                                            _enterConfirmation(
                                              title:
                                                  'Paired as '
                                                  '${credential.device.displayName}',
                                              subtitle:
                                                  relay != null && relay.enabled
                                                  ? 'Via Private Relay · ${relay.hubId}'
                                                  : _hostLabel(url),
                                            );
                                          },
                                        ),
                                        Column(
                                          crossAxisAlignment:
                                              CrossAxisAlignment.stretch,
                                          mainAxisSize: MainAxisSize.min,
                                          children: [
                                            Text(
                                              'Private Relay',
                                              style: Theme.of(
                                                context,
                                              ).textTheme.headlineSmall,
                                            ),
                                            const SizedBox(height: 8),
                                            Text(
                                              'Connect to your home hub without '
                                              'opening a public port. Every '
                                              'request is sealed end-to-end with '
                                              'X25519 + AES-256-GCM and signed '
                                              'with Ed25519.',
                                              style: Theme.of(
                                                context,
                                              ).textTheme.bodySmall,
                                            ),
                                            if (_savedBlindRelay != null) ...[
                                              const SizedBox(height: 14),
                                              SetupInlineBanner(
                                                message:
                                                    'Configured for '
                                                    '${_savedBlindRelay!.hubId} '
                                                    '(${_savedBlindRelay!.enabled ? 'enabled' : 'disabled'}).',
                                                tone: SetupBannerTone.info,
                                                icon: Icons.vpn_lock_outlined,
                                              ),
                                            ],
                                            const SizedBox(height: 18),
                                            Align(
                                              alignment: Alignment.centerLeft,
                                              child: FilledButton.icon(
                                                key: const Key(
                                                  'setup-launch-relay',
                                                ),
                                                onPressed: _wideBusy
                                                    ? null
                                                    : _openRelayWizard,
                                                icon: const Icon(
                                                  Icons.vpn_lock_outlined,
                                                  size: 18,
                                                ),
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
        ),
      ),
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

class _WideRailOption extends StatelessWidget {
  const _WideRailOption({
    required this.optionKey,
    required this.icon,
    required this.iconColor,
    required this.title,
    required this.subtitle,
    required this.selected,
    required this.onTap,
  });

  final Key optionKey;
  final IconData icon;
  final Color iconColor;
  final String title;
  final String subtitle;
  final bool selected;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    return Semantics(
      button: true,
      selected: selected,
      child: Material(
        color: selected
            ? palette.violet.withValues(alpha: palette.isDark ? 0.16 : 0.10)
            : palette.surface,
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
            constraints: const BoxConstraints(minHeight: 58),
            child: Padding(
              padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 11),
              child: Row(
                children: [
                  Icon(icon, size: 20, color: iconColor),
                  const SizedBox(width: 12),
                  Expanded(
                    child: Column(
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
                          subtitle,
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
