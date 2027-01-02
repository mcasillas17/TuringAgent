import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../ui/widgets/spiderverse_backdrop.dart';
import '../../ui/widgets/turing_mark.dart';

/// Breakpoint separating compact phone / narrow windows from two-column wide
/// setup layouts. Matches `ResponsiveShell.compactBreakpoint`.
const double kSetupWideBreakpoint = 840;

/// Monospace style strictly for URLs, IDs, fingerprints, tokens, and JSON.
const TextStyle kSetupMonoStyle = TextStyle(
  fontFamily: 'Menlo',
  fontFamilyFallback: ['monospace'],
  fontSize: 13,
  height: 1.45,
);

/// True on handheld mobile operating systems (Android / iOS), independent of
/// window size (a narrow desktop window is not a phone, and a landscape phone
/// is not a desktop).
bool isMobilePlatform(TargetPlatform platform) =>
    platform == TargetPlatform.android || platform == TargetPlatform.iOS;

/// Sensible fallback device name when neither the user nor the pairing bundle
/// supplies one.
String defaultDeviceNameForPlatform(TargetPlatform platform) {
  return switch (platform) {
    TargetPlatform.android => 'Android device',
    TargetPlatform.iOS => 'iOS device',
    TargetPlatform.macOS => 'macOS desktop',
    TargetPlatform.linux => 'Linux desktop',
    TargetPlatform.windows => 'Windows desktop',
    TargetPlatform.fuchsia => 'Fuchsia device',
  };
}

/// Platform-aware initial value for a direct backend URL field. Mobile devices
/// never prefill `localhost` because loopback points at the phone itself.
String defaultDirectUrlForPlatform(TargetPlatform platform) =>
    isMobilePlatform(platform) ? '' : 'http://localhost:3000';

/// Platform-aware placeholder hint for a hub URL field.
String hubUrlHintForPlatform(TargetPlatform platform) =>
    isMobilePlatform(platform)
    ? 'https://turing.example:3000'
    : 'http://localhost:3000';

/// Sticky thumb-zone action dock anchored to the bottom of compact setup
/// screens, clearing system gesture bars via [SafeArea] and riding above the
/// Android/iOS soft keyboard cleanly.
class SetupBottomBar extends StatelessWidget {
  const SetupBottomBar({
    super.key,
    required this.primaryLabel,
    required this.onPrimaryPressed,
    this.primaryKey,
    this.primaryIcon,
    this.busy = false,
    this.busyLabel,
    this.secondaryAction,
    this.errorMessage,
    this.errorAction,
    this.caption,
    this.embedded = false,
  });

  final String primaryLabel;
  final VoidCallback? onPrimaryPressed;
  final Key? primaryKey;
  final IconData? primaryIcon;
  final bool busy;
  final String? busyLabel;
  final Widget? secondaryAction;
  final String? errorMessage;
  final Widget? errorAction;
  final String? caption;

  /// When `true`, renders cleanly inside a desktop surface card without an
  /// outer bottom-bar border or `SafeArea` bottom margin.
  final bool embedded;

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    final labelText = busy ? (busyLabel ?? primaryLabel) : primaryLabel;

    final primaryButton = FilledButton(
      key: primaryKey,
      onPressed: busy ? null : onPrimaryPressed,
      style: FilledButton.styleFrom(
        minimumSize: const Size.fromHeight(52),
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(10)),
      ),
      child: Row(
        mainAxisAlignment: MainAxisAlignment.center,
        mainAxisSize: MainAxisSize.min,
        children: [
          if (busy) ...[
            SizedBox.square(
              dimension: 16,
              child: CircularProgressIndicator(
                strokeWidth: 2,
                color: palette.textMuted,
              ),
            ),
            const SizedBox(width: 10),
          ] else if (primaryIcon != null) ...[
            Icon(primaryIcon, size: 18),
            const SizedBox(width: 8),
          ],
          Flexible(
            child: Text(
              labelText,
              overflow: TextOverflow.ellipsis,
            ),
          ),
        ],
      ),
    );

    final content = Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (errorMessage != null && errorMessage!.isNotEmpty) ...[
          SetupInlineBanner(
            message: errorMessage!,
            tone: SetupBannerTone.error,
            action: errorAction,
          ),
          const SizedBox(height: 12),
        ],
        if (embedded && secondaryAction != null)
          Wrap(
            spacing: 12,
            runSpacing: 8,
            alignment: WrapAlignment.spaceBetween,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              secondaryAction!,
              IntrinsicWidth(child: primaryButton),
            ],
          )
        else ...[
          if (secondaryAction != null) ...[
            secondaryAction!,
            const SizedBox(height: 8),
          ],
          primaryButton,
        ],
        if (caption != null && caption!.isNotEmpty) ...[
          const SizedBox(height: 8),
          Text(
            caption!,
            textAlign: embedded ? TextAlign.start : TextAlign.center,
            style: TextStyle(
              fontSize: 12,
              height: 1.4,
              color: palette.textMuted,
            ),
          ),
        ],
      ],
    );

    if (embedded) {
      return Padding(
        padding: const EdgeInsets.only(top: 16),
        child: content,
      );
    }

    return Material(
      color: palette.surface,
      child: DecoratedBox(
        decoration: BoxDecoration(
          border: Border(top: BorderSide(color: palette.border)),
        ),
        child: SafeArea(
          top: false,
          child: Padding(
            padding: const EdgeInsets.fromLTRB(20, 12, 20, 12),
            child: Center(
              heightFactor: 1,
              child: ConstrainedBox(
                constraints: const BoxConstraints(maxWidth: 560),
                child: content,
              ),
            ),
          ),
        ),
      ),
    );
  }
}

enum SetupBannerTone { info, success, warning, error }

/// Flat tonal notice bar (zero nested bordered boxes) with accessible live
/// region announcements for errors and status confirmations.
class SetupInlineBanner extends StatelessWidget {
  const SetupInlineBanner({
    super.key,
    required this.message,
    required this.tone,
    this.icon,
    this.action,
  });

  final String message;
  final SetupBannerTone tone;
  final IconData? icon;
  final Widget? action;

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    final (bg, fg, defaultIcon) = switch (tone) {
      SetupBannerTone.error => (
        palette.errorContainer,
        palette.onErrorContainer,
        Icons.error_outline,
      ),
      SetupBannerTone.success => (
        Color.alphaBlend(palette.success.withValues(alpha: 0.14), palette.surface),
        palette.success,
        Icons.check_circle_outline,
      ),
      SetupBannerTone.warning => (
        Color.alphaBlend(palette.warning.withValues(alpha: 0.14), palette.surface),
        palette.warning,
        Icons.warning_amber_outlined,
      ),
      SetupBannerTone.info => (
        palette.raised,
        palette.text,
        Icons.info_outline,
      ),
    };

    return Semantics(
      liveRegion: tone == SetupBannerTone.error || tone == SetupBannerTone.success,
      container: true,
      child: Container(
        padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 10),
        decoration: BoxDecoration(
          color: bg,
          borderRadius: BorderRadius.circular(10),
        ),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          mainAxisSize: MainAxisSize.min,
          children: [
            Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Padding(
                  padding: const EdgeInsets.only(top: 1),
                  child: Icon(icon ?? defaultIcon, size: 17, color: fg),
                ),
                const SizedBox(width: 9),
                Expanded(
                  child: Text(
                    message,
                    style: TextStyle(
                      fontSize: 12.5,
                      height: 1.45,
                      fontWeight: tone == SetupBannerTone.success
                          ? FontWeight.w600
                          : FontWeight.w400,
                      color: fg,
                    ),
                  ),
                ),
              ],
            ),
            if (action != null) ...[
              const SizedBox(height: 6),
              Align(alignment: Alignment.centerLeft, child: action!),
            ],
          ],
        ),
      ),
    );
  }
}

/// Lays out a scrollable setup form with a keyboard-safe thumb-zone
/// [bottomBar] inside `Scaffold.body` so `resizeToAvoidBottomInset` lifts the
/// action bar and inline errors above Gboard/IME instead of burying them behind
/// `Scaffold.bottomNavigationBar`.
class SetupKeyboardSafeBody extends StatelessWidget {
  const SetupKeyboardSafeBody({
    super.key,
    required this.child,
    this.bottomBar,
    this.padding = const EdgeInsets.fromLTRB(20, 8, 20, 24),
    this.maxWidth = 560,
  });

  final Widget child;
  final Widget? bottomBar;
  final EdgeInsetsGeometry padding;
  final double maxWidth;

  @override
  Widget build(BuildContext context) {
    final bar = bottomBar;
    if (bar == null) {
      return SafeArea(
        top: false,
        child: SingleChildScrollView(
          keyboardDismissBehavior: ScrollViewKeyboardDismissBehavior.onDrag,
          padding: padding,
          child: Center(
            child: ConstrainedBox(
              constraints: BoxConstraints(maxWidth: maxWidth),
              child: child,
            ),
          ),
        ),
      );
    }

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Expanded(
          child: SafeArea(
            top: false,
            bottom: false,
            child: SingleChildScrollView(
              keyboardDismissBehavior: ScrollViewKeyboardDismissBehavior.onDrag,
              padding: padding,
              child: Center(
                child: ConstrainedBox(
                  constraints: BoxConstraints(maxWidth: maxWidth),
                  child: child,
                ),
              ),
            ),
          ),
        ),
        bar,
      ],
    );
  }
}

/// Native Material 3 surface card built on [Material] (never an opaque
/// [Container] masking [InkWell] ripples or keyboard focus highlights).
class SetupSurfaceGroup extends StatelessWidget {
  const SetupSurfaceGroup({
    super.key,
    required this.child,
    this.borderless = false,
    this.borderColor,
    this.padding,
    this.radius = 12,
  });

  final Widget child;
  final bool borderless;
  final Color? borderColor;
  final EdgeInsetsGeometry? padding;
  final double radius;

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    return Material(
      color: borderless ? palette.raised : palette.surface,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(radius),
        side: borderless
            ? BorderSide.none
            : BorderSide(color: borderColor ?? palette.border, width: 1.25),
      ),
      clipBehavior: Clip.antiAlias,
      child: padding != null ? Padding(padding: padding!, child: child) : child,
    );
  }
}

/// Native Material 3 progressive-disclosure row (`>= 52dp` touch target) with
/// TalkBack expanded state semantics, reduced-motion-aware expansion, and zero
/// nested borders.
class SetupDisclosureTile extends StatelessWidget {
  const SetupDisclosureTile({
    super.key,
    required this.title,
    required this.icon,
    required this.expanded,
    required this.onToggle,
    required this.child,
    this.tileKey,
    this.iconColor,
    this.statusLabel,
    this.statusColor,
  });

  final String title;
  final IconData icon;
  final bool expanded;
  final VoidCallback onToggle;
  final Widget child;
  final Key? tileKey;
  final Color? iconColor;
  final String? statusLabel;
  final Color? statusColor;

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    final disableAnimations = MediaQuery.disableAnimationsOf(context);
    final duration = disableAnimations
        ? Duration.zero
        : const Duration(milliseconds: 200);

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      mainAxisSize: MainAxisSize.min,
      children: [
        Semantics(
          button: true,
          expanded: expanded,
          child: InkWell(
            key: tileKey,
            onTap: () {
              HapticFeedback.selectionClick();
              onToggle();
            },
            borderRadius: BorderRadius.circular(10),
            child: ConstrainedBox(
              constraints: const BoxConstraints(minHeight: 52),
              child: Padding(
                padding: const EdgeInsets.symmetric(
                  horizontal: 14,
                  vertical: 12,
                ),
                child: Row(
                  children: [
                    Icon(icon, size: 19, color: iconColor ?? palette.textMuted),
                    const SizedBox(width: 12),
                    Expanded(
                      child: Text(
                        title,
                        style: Theme.of(context).textTheme.titleSmall,
                      ),
                    ),
                    if (statusLabel != null && statusLabel!.isNotEmpty) ...[
                      const SizedBox(width: 8),
                      Text(
                        statusLabel!,
                        style: TextStyle(
                          fontSize: 12,
                          fontWeight: FontWeight.w600,
                          color: statusColor ?? palette.success,
                        ),
                      ),
                    ],
                    const SizedBox(width: 6),
                    AnimatedRotation(
                      turns: expanded ? 0.5 : 0,
                      duration: duration,
                      curve: Curves.easeOutCubic,
                      child: Icon(
                        Icons.expand_more,
                        size: 20,
                        color: palette.textMuted,
                      ),
                    ),
                  ],
                ),
              ),
            ),
          ),
        ),
        AnimatedSize(
          duration: duration,
          curve: Curves.easeOutCubic,
          alignment: Alignment.topCenter,
          child: expanded
              ? Padding(
                  padding: const EdgeInsets.fromLTRB(14, 0, 14, 14),
                  child: child,
                )
              : const SizedBox.shrink(),
        ),
      ],
    );
  }
}

/// Thin chromatic progress track for multi-step setup wizards.
class SetupStepProgressBar extends StatelessWidget {
  const SetupStepProgressBar({
    super.key,
    required this.step,
    required this.totalSteps,
  });

  final int step;
  final int totalSteps;

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    final fraction = (step / totalSteps).clamp(0.0, 1.0);
    final disableAnimations = MediaQuery.disableAnimationsOf(context);

    return ExcludeSemantics(
      child: SizedBox(
        width: double.infinity,
        height: 3,
        child: LayoutBuilder(
          builder: (context, constraints) {
            return Stack(
              alignment: AlignmentDirectional.centerStart,
              children: [
                Positioned.fill(
                  child: ColoredBox(
                    color: palette.border.withValues(alpha: 0.65),
                  ),
                ),
                AnimatedContainer(
                  key: const Key('setup-step-progress-fill'),
                  duration: disableAnimations
                      ? Duration.zero
                      : const Duration(milliseconds: 240),
                  curve: Curves.easeOutCubic,
                  width: constraints.maxWidth * fraction,
                  height: 3,
                  decoration: BoxDecoration(
                    gradient: LinearGradient(
                      colors: [palette.brand, palette.violet, palette.cyan],
                    ),
                  ),
                ),
              ],
            );
          },
        ),
      ),
    );
  }
}

/// Brief, animation-controller-driven Emerald confirmation beat before entering
/// the configured shell. Completes deterministically in widget tests via
/// `pumpAndSettle` and short-circuits immediately when `disableAnimations` is
/// enabled.
class SetupConfirmationView extends StatefulWidget {
  const SetupConfirmationView({
    super.key,
    required this.title,
    required this.subtitle,
    required this.onFinished,
  });

  final String title;
  final String subtitle;
  final VoidCallback onFinished;

  @override
  State<SetupConfirmationView> createState() => _SetupConfirmationViewState();
}

class _SetupConfirmationViewState extends State<SetupConfirmationView>
    with SingleTickerProviderStateMixin {
  late final AnimationController _controller;
  bool _completed = false;
  bool _started = false;

  @override
  void initState() {
    super.initState();
    _controller = AnimationController(
      vsync: this,
      duration: const Duration(milliseconds: 520),
    );
    _controller.addStatusListener((status) {
      if (status == AnimationStatus.completed) {
        _finishOnce();
      }
    });
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_started) return;
    _started = true;
    HapticFeedback.heavyImpact();
    if (MediaQuery.disableAnimationsOf(context)) {
      WidgetsBinding.instance.addPostFrameCallback((_) => _finishOnce());
    } else {
      _controller.forward();
    }
  }

  void _finishOnce() {
    if (_completed || !mounted) return;
    _completed = true;
    widget.onFinished();
  }

  @override
  void dispose() {
    _controller.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    final fade = CurvedAnimation(
      parent: _controller,
      curve: const Interval(0.0, 0.5, curve: Curves.easeOutCubic),
    );
    final scale = Tween<double>(begin: 0.92, end: 1.0).animate(
      CurvedAnimation(
        parent: _controller,
        curve: const Interval(0.0, 0.5, curve: Curves.easeOutCubic),
      ),
    );

    final confirmationBody = Padding(
      key: const Key('setup-confirmation-content'),
      padding: const EdgeInsets.all(28),
      child: FadeTransition(
        opacity: fade,
        child: ScaleTransition(
          scale: scale,
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              const TuringMark(size: 56),
              const SizedBox(height: 16),
              Icon(
                Icons.check_circle_rounded,
                size: 28,
                color: palette.success,
              ),
              const SizedBox(height: 12),
              Semantics(
                liveRegion: true,
                container: true,
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Text(
                      widget.title,
                      textAlign: TextAlign.center,
                      style: TextStyle(
                        fontSize: 20,
                        fontWeight: FontWeight.w700,
                        letterSpacing: -0.25,
                        color: palette.text,
                      ),
                    ),
                    if (widget.subtitle.isNotEmpty) ...[
                      const SizedBox(height: 6),
                      Text(
                        widget.subtitle,
                        textAlign: TextAlign.center,
                        style: TextStyle(
                          fontSize: 13.5,
                          color: palette.textMuted,
                        ),
                      ),
                    ],
                  ],
                ),
              ),
            ],
          ),
        ),
      ),
    );

    final isRtl = Directionality.of(context) == TextDirection.rtl;
    return Scaffold(
      backgroundColor: palette.background,
      body: SpiderVerseBackdrop(
        child: DisplayFeatureSubScreen(
          // Anchor in the right sub-screen (LTR) / left sub-screen (RTL) for
          // vertical hinges, and the top viewing sub-screen (dy = 0) for
          // horizontal tabletop folds.
          anchorPoint: isRtl ? Offset.zero : const Offset(double.maxFinite, 0),
          child: SafeArea(
            child: Center(
              child: SingleChildScrollView(child: confirmationBody),
            ),
          ),
        ),
      ),
    );
  }
}
