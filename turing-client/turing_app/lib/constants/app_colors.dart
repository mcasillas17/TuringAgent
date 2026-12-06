import 'package:material_ui/material_ui.dart';

/// The palette is built for long sessions in a dim room, fusing TuringAgent's
/// local-first workbench discipline with Beyond the Spider-Verse's graphic
/// ink aesthetic: deep Void Ink surfaces stepped cleanly so depth reads
/// without visual clutter, electric Prowler Magenta for primary interactive
/// conviction, Dimensional Cyan for live streams and running execution,
/// Portal Emerald for local-only trust and completed work, Kinetic Amber for
/// approvals and remote egress, and Spider Crimson for failures and denials.
///
/// Dark is the primary design target and light ("Earth-65 print") is derived
/// from it with dedicated WCAG AA (>= 4.5:1) contrast pairs.
class AppColors {
  AppColors._();

  // --- BRAND (Prowler Magenta + Dimensional Cyan) ----------------------
  /// Electric Prowler magenta for dark-mode links, icons, and active accents.
  static const Color brand = Color(0xFFFF4D9D);
  static const Color brandMuted = Color(0xFF9C1053);

  /// Deepened Prowler magenta fill for primary buttons and badges where white
  /// text must exceed WCAG AA 4.5:1 contrast (5.58:1 dark, 6.02:1 light).
  static const Color darkBrandFill = Color(0xFFC8146A);
  static const Color lightBrand = Color(0xFFBF1264);
  static const Color lightBrandFill = Color(0xFFBF1264);

  /// Dimensional cyan accent for chromatic offsets, focus rings, links, and
  /// active/running execution states.
  static const Color cyan = Color(0xFF33E1FF);
  static const Color lightCyan = Color(0xFF006D87);

  // --- DARK (Earth-42 Void Ink — primary target) -----------------------
  static const Color darkBackground = Color(0xFF08090F);
  static const Color darkSurface = Color(0xFF10131E);
  static const Color darkRaised = Color(0xFF171C2B);
  static const Color darkBorder = Color(0xFF262D42);
  static const Color darkText = Color(0xFFF1F4FC);
  static const Color darkTextMuted = Color(0xFF9CA6C2);
  static const Color darkErrorContainer = Color(0xFF33101B);
  static const Color darkOnErrorContainer = Color(0xFFFFD0D9);

  // --- LIGHT (Earth-65 Print Paper) ------------------------------------
  static const Color lightBackground = Color(0xFFF6F5FB);
  static const Color lightSurface = Color(0xFFFFFFFF);
  static const Color lightRaised = Color(0xFFECEAF6);
  static const Color lightBorder = Color(0xFFD5D1E8);
  static const Color lightText = Color(0xFF10111A);
  static const Color lightTextMuted = Color(0xFF57566E);
  static const Color lightErrorContainer = Color(0xFFFDEBF0);
  static const Color lightOnErrorContainer = Color(0xFF7D1128);

  // --- SEMANTIC ---------------------------------------------------------
  // Used only where the colour means something; never decoration.
  // Static constants retain dark-mode values for callers that pass them as
  // semantic tokens; use AppPalette (AppColors.of(context)) when painting so
  // light mode receives its dedicated WCAG AA counterparts.
  static const Color running = cyan;
  static const Color success = Color(0xFF2CE5A8);
  static const Color warning = Color(0xFFFFB838);
  static const Color danger = Color(0xFFFF5C77);

  static const Color lightSuccess = Color(0xFF0C7350);
  static const Color lightWarning = Color(0xFF945800);
  static const Color lightDanger = Color(0xFFB81D38);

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
  final Color cyan;
  final Color success;
  final Color warning;
  final Color danger;
  final Color errorContainer;
  final Color onErrorContainer;

  bool get isDark => brightness == Brightness.dark;

  /// Maps a static [AppColors] semantic token to this palette's WCAG AA
  /// counterpart while passing through any custom colour untouched.
  Color resolveSemantic(Color color) {
    if (color == AppColors.brand) return brand;
    if (color == AppColors.running || color == AppColors.cyan) return cyan;
    if (color == AppColors.success) return success;
    if (color == AppColors.warning) return warning;
    if (color == AppColors.danger) return danger;
    return color;
  }
}
