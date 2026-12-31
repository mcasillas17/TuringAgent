import 'dart:math' as math;
import 'dart:ui' as ui;

import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';

/// A razor-thin Beyond the Spider-Verse chromatic gradient hairline (Prowler
/// Magenta -> Electric Ultraviolet -> Dimensional Rift Cyan -> Portal Emerald)
/// anchoring the shell chrome without intruding on reading surfaces.
class ChromaticHairline extends StatelessWidget {
  const ChromaticHairline({super.key, this.height = 2.5});

  final double height;

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    return ExcludeSemantics(
      child: Container(
        height: height,
        decoration: BoxDecoration(
          gradient: LinearGradient(
            colors: [
              palette.brand,
              palette.violet,
              palette.cyan,
              palette.success,
            ],
            stops: const [0.0, 0.36, 0.72, 1.0],
          ),
        ),
      ),
    );
  }
}

/// Restrained Beyond the Spider-Verse atmospheric backdrop reserved exclusively
/// for calm empty canvases (no active chat / empty conversation): combines
/// radial dimensional perspective rays converging behind the focal crest,
/// tri-corner Cobalt/Ultraviolet/Magenta portal auras, faint concentric rift
/// rings, and dual-channel Ben-Day halftone stippling. Always non-interactive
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
    canvas.save();
    canvas.clipRect(Offset.zero & size);

    final center = Offset(size.width / 2, size.height * 0.44);
    final maxDim = math.max(size.width, size.height);
    final minDim = math.min(size.width, size.height);

    // 1. Tri-corner Beyond the Spider-Verse dimensional rift atmosphere:
    // Rift Cyan top-left, Electric Ultraviolet top-right, Prowler Magenta
    // bottom-right. Low-alpha so canvas luminance stays calm and AA-safe.
    final portalRadius = maxDim * 0.58;
    void paintAura(
      Offset origin,
      Color color,
      double darkAlpha,
      double lightAlpha,
    ) {
      final paint = Paint()
        ..shader = RadialGradient(
          colors: [
            color.withValues(alpha: palette.isDark ? darkAlpha : lightAlpha),
            color.withValues(alpha: 0),
          ],
        ).createShader(Rect.fromCircle(center: origin, radius: portalRadius));
      canvas.drawRect(Offset.zero & size, paint);
    }

    paintAura(
      Offset(size.width * 0.10, size.height * 0.10),
      palette.cyan,
      0.09,
      0.075,
    );
    paintAura(
      Offset(size.width * 0.88, size.height * 0.14),
      palette.violet,
      0.10,
      0.065,
    );
    paintAura(
      Offset(size.width * 0.84, size.height * 0.88),
      palette.brand,
      0.09,
      0.06,
    );

    // 2. Radial dimensional warp rays converging behind the focal crest —
    // each shaded along its own start->end axis so all four quadrants fade
    // identically.
    final innerClearR = math.max(56.0, minDim * 0.14);
    final outerRayR = maxDim * 0.85;
    const rayCount = 24;
    for (var i = 0; i < rayCount; i++) {
      final angle = (i / rayCount) * math.pi * 2 + 0.11;
      final start = Offset(
        center.dx + innerClearR * math.cos(angle),
        center.dy + innerClearR * math.sin(angle),
      );
      final end = Offset(
        center.dx + outerRayR * math.cos(angle),
        center.dy + outerRayR * math.sin(angle),
      );
      final rayColor = switch (i % 3) {
        0 => palette.cyan,
        1 => palette.violet,
        _ => palette.brand,
      };
      final baseAlpha = palette.isDark ? 0.065 : 0.055;
      final rayPaint = Paint()
        ..shader = ui.Gradient.linear(
          start,
          end,
          [
            rayColor.withValues(alpha: 0),
            rayColor.withValues(alpha: baseAlpha),
            rayColor.withValues(alpha: 0),
          ],
          const [0.0, 0.45, 1.0],
        )
        ..strokeWidth = i.isEven ? 1.1 : 0.85;
      canvas.drawLine(start, end, rayPaint);
    }

    // 3. Two faint dimensional rift rings around the focal core.
    final ringPaint = Paint()
      ..style = PaintingStyle.stroke
      ..strokeWidth = 1;
    for (final factor in const [0.24, 0.42]) {
      final radius = minDim * factor;
      if (radius < 48) continue;
      ringPaint.color = palette.violet.withValues(
        alpha: palette.isDark ? 0.08 : 0.07,
      );
      canvas.drawCircle(center, radius, ringPaint);
    }

    // 4. Delicate dual-channel Ben-Day halftone stipple fading radially from
    // behind the center focal emblem (Cyan left, Magenta/Ultraviolet right).
    final maxDotRadius = minDim * 0.36;
    if (maxDotRadius >= 40) {
      const spacing = 14.0;
      final startX = center.dx - maxDotRadius;
      final endX = center.dx + maxDotRadius;
      final startY = center.dy - maxDotRadius;
      final endY = center.dy + maxDotRadius;

      final dotPaint = Paint();

      for (var y = startY; y <= endY; y += spacing) {
        for (var x = startX; x <= endX; x += spacing) {
          final dx = x - center.dx;
          final dy = y - center.dy;
          final dist = math.sqrt(dx * dx + dy * dy);
          if (dist > maxDotRadius) continue;
          final falloff = 1.0 - (dist / maxDotRadius);
          final dotR = 0.65 + falloff * 1.15;
          final alpha = falloff * (palette.isDark ? 0.14 : 0.11);
          final color = dx < -spacing
              ? palette.cyan
              : dx > spacing
              ? palette.brand
              : palette.violet;
          dotPaint.color = color.withValues(alpha: alpha);
          canvas.drawCircle(Offset(x, y), dotR, dotPaint);
        }
      }
    }

    canvas.restore();
  }

  @override
  bool shouldRepaint(_SpiderVerseBackdropPainter oldDelegate) =>
      oldDelegate.palette.brightness != palette.brightness;
}
