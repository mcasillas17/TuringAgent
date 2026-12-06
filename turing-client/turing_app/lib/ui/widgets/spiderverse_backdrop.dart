import 'dart:math' as math;

import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';

/// A razor-thin 2px Spider-Verse chromatic gradient hairline (Prowler Magenta
/// -> Dimensional Cyan -> Portal Emerald) anchoring the shell chrome without
/// intruding on reading surfaces.
class ChromaticHairline extends StatelessWidget {
  const ChromaticHairline({super.key, this.height = 2});

  final double height;

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    return ExcludeSemantics(
      child: Container(
        height: height,
        decoration: BoxDecoration(
          gradient: LinearGradient(
            colors: [palette.brand, palette.cyan, palette.success],
          ),
        ),
      ),
    );
  }
}

/// Restrained Spider-Verse atmospheric backdrop reserved exclusively for calm
/// empty canvases (no active chat / empty conversation): combines a faint
/// architectural tile grid, dual corner portal glow, and radiating Ben-Day
/// halftone stippling around the center focal point. Always non-interactive
/// and low-alpha so foreground text keeps full WCAG AA contrast.
class SpiderVerseBackdrop extends StatelessWidget {
  const SpiderVerseBackdrop({super.key, required this.child});

  final Widget child;

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    return Stack(
      fit: StackFit.expand,
      children: [
        Positioned.fill(
          child: RepaintBoundary(
            child: IgnorePointer(
              child: ExcludeSemantics(
                child: CustomPaint(
                  painter: _SpiderVerseBackdropPainter(palette: palette),
                ),
              ),
            ),
          ),
        ),
        child,
      ],
    );
  }
}

class _SpiderVerseBackdropPainter extends CustomPainter {
  const _SpiderVerseBackdropPainter({required this.palette});

  final AppPalette palette;

  @override
  void paint(Canvas canvas, Size size) {
    if (size.isEmpty) return;

    // 1. Subtle architectural tile grid (echoing the cyan tile wall motif).
    final gridAlpha = palette.isDark ? 0.045 : 0.055;
    final gridPaint = Paint()
      ..color = palette.cyan.withValues(alpha: gridAlpha)
      ..strokeWidth = 1;
    const step = 48.0;
    for (var x = 0.0; x <= size.width; x += step) {
      canvas.drawLine(Offset(x, 0), Offset(x, size.height), gridPaint);
    }
    for (var y = 0.0; y <= size.height; y += step) {
      canvas.drawLine(Offset(0, y), Offset(size.width, y), gridPaint);
    }

    // 2. Restrained dual-corner portal atmosphere (cyan top-left, magenta
    // bottom-right). Kept low-alpha so canvas luminance barely shifts.
    final portalRadius = math.max(size.width, size.height) * 0.55;
    final cyanAura = Paint()
      ..shader =
          RadialGradient(
            colors: [
              palette.cyan.withValues(alpha: palette.isDark ? 0.08 : 0.07),
              palette.cyan.withValues(alpha: 0),
            ],
          ).createShader(
            Rect.fromCircle(
              center: Offset(size.width * 0.12, size.height * 0.12),
              radius: portalRadius,
            ),
          );
    canvas.drawRect(Offset.zero & size, cyanAura);

    final magentaAura = Paint()
      ..shader =
          RadialGradient(
            colors: [
              palette.brand.withValues(alpha: palette.isDark ? 0.09 : 0.06),
              palette.brand.withValues(alpha: 0),
            ],
          ).createShader(
            Rect.fromCircle(
              center: Offset(size.width * 0.88, size.height * 0.86),
              radius: portalRadius,
            ),
          );
    canvas.drawRect(Offset.zero & size, magentaAura);

    // 3. Delicate Ben-Day halftone stipple fading radially from behind the
    // center focal emblem.
    final center = Offset(size.width / 2, size.height / 2);
    final maxDotRadius = math.min(size.width, size.height) * 0.36;
    if (maxDotRadius < 40) return;

    const spacing = 14.0;
    final startX = center.dx - maxDotRadius;
    final endX = center.dx + maxDotRadius;
    final startY = center.dy - maxDotRadius;
    final endY = center.dy + maxDotRadius;

    final cyanDot = Paint();
    final magentaDot = Paint();

    for (var y = startY; y <= endY; y += spacing) {
      for (var x = startX; x <= endX; x += spacing) {
        final dx = x - center.dx;
        final dy = y - center.dy;
        final dist = math.sqrt(dx * dx + dy * dy);
        if (dist > maxDotRadius) continue;
        final falloff = 1.0 - (dist / maxDotRadius);
        final dotR = 0.7 + falloff * 1.15;
        final alpha = falloff * (palette.isDark ? 0.14 : 0.11);
        final paint = dx < 0 ? cyanDot : magentaDot;
        paint.color = (dx < 0 ? palette.cyan : palette.brand).withValues(
          alpha: alpha,
        );
        canvas.drawCircle(Offset(x, y), dotR, paint);
      }
    }
  }

  @override
  bool shouldRepaint(_SpiderVerseBackdropPainter oldDelegate) =>
      oldDelegate.palette.brightness != palette.brightness;
}
