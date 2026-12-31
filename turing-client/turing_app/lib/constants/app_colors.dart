import 'package:material_ui/material_ui.dart';

/// The palette is built for long sessions in a dim room, fusing TuringAgent's
/// local-first workbench discipline with Spider-Man: Beyond the Spider-Verse's
/// chromatic ink aesthetic: deep Beyond Void cobalt-indigo surfaces stepped
/// cleanly without visual clutter, electric Prowler Magenta for primary
/// interactive conviction, Electric Ultraviolet for dimensional structure and
/// specialist/memory accents, Dimensional Rift Cyan for live streams and focus,
/// Portal Emerald for local-only trust and completion, Solar Gold for
/// approvals and remote egress, and Miles Spider-Crimson for failures, denials,
/// and anaglyph registration splits.
///
/// Dark ("Beyond Void") is the primary target and light ("Earth-1610 Daylight
/// Print") is derived from the luminous sky-lavender poster palette with
/// dedicated WCAG AA (>= 4.5:1) contrast pairs.
class AppColors {
  AppColors._();

  // --- BRAND (Prowler Magenta + Electric Ultraviolet + Rift Cyan) -------
  /// Electric Prowler magenta for dark-mode icons, active accents, and badges.
  static const Color brand = Color(0xFFFF48C4);
  static const Color brandMuted = Color(0xFF9A0C63);

  /// Deepened Prowler magenta fill for primary buttons and badges where white
  /// text must exceed WCAG AA 4.5:1 contrast (5.40:1 dark, 6.22:1 light).
  static const Color darkBrandFill = Color(0xFFC91282);
  static const Color lightBrand = Color(0xFFB81077);
  static const Color lightBrandFill = Color(0xFFB81077);

  /// Electric Ultraviolet for dimensional chrome, specialist identity, memory
  /// accents, and the Magenta -> Ultraviolet -> Cyan portal ramp.
  static const Color violet = Color(0xFFA678FF);
  static const Color lightViolet = Color(0xFF6628D6);

  /// Dimensional Rift cyan accent for chromatic offsets, focus rings, links,
  /// and active/running execution states.
  static const Color cyan = Color(0xFF24E5FF);
  static const Color lightCyan = Color(0xFF006A8C);

  // --- DARK (Beyond Void — primary target) ------------------------------
  static const Color darkBackground = Color(0xFF06070F);
  static const Color darkSurface = Color(0xFF0D1021);
  static const Color darkRaised = Color(0xFF161A33);
  static const Color darkBorder = Color(0xFF283054);
  static const Color darkText = Color(0xFFF2F4FF);
  static const Color darkTextMuted = Color(0xFF9EA9CC);
  static const Color darkErrorContainer = Color(0xFF340F1D);
  static const Color darkOnErrorContainer = Color(0xFFFFD2DC);

  // --- LIGHT (Earth-1610 Daylight Print) --------------------------------
  static const Color lightBackground = Color(0xFFF4F3FC);
  static const Color lightSurface = Color(0xFFFFFFFF);
  static const Color lightRaised = Color(0xFFEAE8F9);
  static const Color lightBorder = Color(0xFFCFCBE8);
  static const Color lightText = Color(0xFF0D0E1B);
  static const Color lightTextMuted = Color(0xFF53526E);
  static const Color lightErrorContainer = Color(0xFFFDEBF0);
  static const Color lightOnErrorContainer = Color(0xFF7B1028);

  // --- SEMANTIC ---------------------------------------------------------
  // Used only where the colour means something; never decoration.
  // Static constants retain dark-mode values for callers that pass them as
  // semantic tokens; use AppPalette (AppColors.of(context)) when painting so
  // light mode receives its dedicated WCAG AA counterparts.
  static const Color running = cyan;
  static const Color success = Color(0xFF22E3A6);
  static const Color warning = Color(0xFFFFC42E);
  static const Color danger = Color(0xFFFF4D6A);

  static const Color lightSuccess = Color(0xFF0A704E);
  static const Color lightWarning = Color(0xFF915600);
  static const Color lightDanger = Color(0xFFBE1534);

  /// Resolves a palette for the current brightness so widgets never branch on
  /// `isDark` themselves.
  static AppPalette of(BuildContext context) =>
      Theme.of(context).brightness == Brightness.dark
      ? const AppPalette.dark()
      : const AppPalette.light();
}

/// The colours a widget actually needs, already resolved for the active theme.
class AppPalette {
  const AppPalette({
    required this.brightness,
    required this.background,
    required this.surface,
    required this.raised,
    required this.border,
    required this.text,
    required this.textMuted,
    required this.brand,
    required this.brandFill,
    required this.onBrand,
    required this.violet,
    required this.cyan,
    required this.success,
    required this.warning,
    required this.danger,
    required this.errorContainer,
    required this.onErrorContainer,
  });

  const AppPalette.dark()
    : brightness = Brightness.dark,
      background = AppColors.darkBackground,
      surface = AppColors.darkSurface,
      raised = AppColors.darkRaised,
      border = AppColors.darkBorder,
      text = AppColors.darkText,
      textMuted = AppColors.darkTextMuted,
      brand = AppColors.brand,
      brandFill = AppColors.darkBrandFill,
      onBrand = Colors.white,
      violet = AppColors.violet,
      cyan = AppColors.cyan,
      success = AppColors.success,
      warning = AppColors.warning,
      danger = AppColors.danger,
      errorContainer = AppColors.darkErrorContainer,
      onErrorContainer = AppColors.darkOnErrorContainer;

  const AppPalette.light()
    : brightness = Brightness.light,
      background = AppColors.lightBackground,
      surface = AppColors.lightSurface,
      raised = AppColors.lightRaised,
      border = AppColors.lightBorder,
      text = AppColors.lightText,
      textMuted = AppColors.lightTextMuted,
      brand = AppColors.lightBrand,
      brandFill = AppColors.lightBrandFill,
      onBrand = Colors.white,
      violet = AppColors.lightViolet,
      cyan = AppColors.lightCyan,
      success = AppColors.lightSuccess,
      warning = AppColors.lightWarning,
      danger = AppColors.lightDanger,
      errorContainer = AppColors.lightErrorContainer,
      onErrorContainer = AppColors.lightOnErrorContainer;

  final Brightness brightness;
  final Color background;
  final Color surface;
  final Color raised;
  final Color border;
  final Color text;
  final Color textMuted;
  final Color brand;
  final Color brandFill;
  final Color onBrand;
  final Color violet;
  final Color cyan;
  final Color success;
  final Color warning;
  final Color danger;
  final Color errorContainer;
  final Color onErrorContainer;

  bool get isDark => brightness == Brightness.dark;

  /// Opaque ultraviolet-tinted surface for user prompt bubbles so shadows
  /// underneath never muddy the bubble's hue.
  Color get userBubbleFill => Color.alphaBlend(
    violet.withValues(alpha: isDark ? 0.22 : 0.12),
    surface,
  );

  /// Maps a static [AppColors] semantic token to this palette's WCAG AA
  /// counterpart while passing through any custom colour untouched.
  Color resolveSemantic(Color color) {
    if (color == AppColors.brand) return brand;
    if (color == AppColors.violet) return violet;
    if (color == AppColors.running || color == AppColors.cyan) return cyan;
    if (color == AppColors.success) return success;
    if (color == AppColors.warning) return warning;
    if (color == AppColors.danger) return danger;
    return color;
  }
}
