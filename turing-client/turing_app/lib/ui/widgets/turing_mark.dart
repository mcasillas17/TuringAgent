import 'dart:math' as math;

import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';

/// Turing's geometric emblem: a faceted hexagonal dimensional portal with subtle
/// Spider-Verse anaglyph chromatic registration (Spider-Crimson & Rift Cyan
/// split edges) framing a central orchestrator core linked to three orbital
/// nodes (Rift Cyan, Prowler Magenta, and Electric Ultraviolet/Portal Emerald).
/// Pure vector geometry so it stays razor-sharp from 24px sidebar chrome to
/// 56px empty states in both themes.
class TuringMark extends StatelessWidget {
  const TuringMark({super.key, this.size = 24});

  final double size;

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    return ExcludeSemantics(
      child: SizedBox(
        width: size,
        height: size,
        child: CustomPaint(
          painter: _TuringMarkPainter(
            fill: palette.isDark ? palette.background : palette.surface,
            ink: palette.text,
            magenta: palette.brand,
            violet: palette.violet,
            cyan: palette.cyan,
            crimson: palette.danger,
            emerald: palette.success,
            isDark: palette.isDark,
          ),
        ),
      ),
    );
  }
}

class _TuringMarkPainter extends CustomPainter {
  const _TuringMarkPainter({
    required this.fill,
    required this.ink,
    required this.magenta,
    required this.violet,
    required this.cyan,
    required this.crimson,
    required this.emerald,
    required this.isDark,
  });

  final Color fill;
  final Color ink;
  final Color magenta;
  final Color violet;
  final Color cyan;
  final Color crimson;
  final Color emerald;
  final bool isDark;

  Path _hexagon(Offset center, double radius) {
    final path = Path();
    for (var i = 0; i < 6; i++) {
      // Pointy-top hexagon (-90 deg start) for crisp angular Spider-Verse
      // silhouette.
      final angle = -math.pi / 2 + i * (math.pi / 3);
      final point = Offset(
        center.dx + radius * math.cos(angle),
        center.dy + radius * math.sin(angle),
      );
      if (i == 0) {
        path.moveTo(point.dx, point.dy);
      } else {
        path.lineTo(point.dx, point.dy);
      }
    }
    path.close();
    return path;
  }

  @override
  void paint(Canvas canvas, Size size) {
    final center = Offset(size.width / 2, size.height / 2);
    final outerR = size.shortestSide * 0.45;
    final stroke = (size.shortestSide * 0.064).clamp(1.25, 2.4);
    final bounds = Rect.fromCircle(center: center, radius: outerR);

    // 1. Subtle outer ultraviolet-magenta portal aura on larger crests.
    if (size.shortestSide >= 36) {
      final aura = Paint()
        ..shader = RadialGradient(
          colors: [
            violet.withValues(alpha: isDark ? 0.24 : 0.14),
            magenta.withValues(alpha: isDark ? 0.14 : 0.08),
            cyan.withValues(alpha: isDark ? 0.06 : 0.04),
            Colors.transparent,
          ],
          stops: const [0.0, 0.42, 0.72, 1.0],
        ).createShader(Rect.fromCircle(center: center, radius: outerR * 1.24));
      canvas.drawCircle(center, outerR * 1.15, aura);
    }

    // 2. Crisp Beyond the Spider-Verse anaglyph registration split (Crimson
    // left-top / Rift Cyan right-bottom) seated directly behind the crest.
    final splitOffset = (size.shortestSide * 0.042).clamp(0.9, 2.4);
    final splitStroke = (stroke * 0.8).clamp(1.0, 1.8);
    canvas.drawPath(
      _hexagon(center.translate(-splitOffset, -splitOffset * 0.45), outerR),
      Paint()
        ..color = crimson.withValues(alpha: isDark ? 0.55 : 0.42)
        ..style = PaintingStyle.stroke
        ..strokeWidth = splitStroke
        ..strokeJoin = StrokeJoin.miter,
    );
    canvas.drawPath(
      _hexagon(center.translate(splitOffset, splitOffset * 0.45), outerR),
      Paint()
        ..color = cyan.withValues(alpha: isDark ? 0.55 : 0.42)
        ..style = PaintingStyle.stroke
        ..strokeWidth = splitStroke
        ..strokeJoin = StrokeJoin.miter,
    );

    // 3. Faceted hexagonal Void Ink crest + 4-voice dimensional border.
    final hex = _hexagon(center, outerR);
    canvas.drawPath(hex, Paint()..color = fill);
    canvas.drawPath(
      hex,
      Paint()
        ..shader = SweepGradient(
          colors: [magenta, violet, cyan, emerald, magenta],
        ).createShader(bounds)
        ..style = PaintingStyle.stroke
        ..strokeWidth = stroke
        ..strokeJoin = StrokeJoin.miter,
    );

    // 4. Inner dimensional portal ring broken into 3 clean arcs.
    final orbitR = outerR * 0.54;
    final orbitRect = Rect.fromCircle(center: center, radius: orbitR);
    final orbitPaint = Paint()
      ..color = ink.withValues(alpha: isDark ? 0.20 : 0.16)
      ..style = PaintingStyle.stroke
      ..strokeWidth = (stroke * 0.65).clamp(0.9, 1.5)
      ..strokeCap = StrokeCap.round;

    const arcAngles = [
      -math.pi / 2,
      -math.pi / 2 + 2 * math.pi / 3,
      -math.pi / 2 + 4 * math.pi / 3,
    ];
    for (final baseAngle in arcAngles) {
      canvas.drawArc(
        orbitRect,
        baseAngle + 0.34,
        (2 * math.pi / 3) - 0.68,
        false,
        orbitPaint,
      );
    }

    // 5. Three orchestrator spokes radiating 120° apart to colored agent nodes.
    final nodeColors = [cyan, magenta, emerald];
    final spokeWidth = (stroke * 0.72).clamp(1.0, 1.7);
    final nodeRadius = (size.shortestSide * 0.088).clamp(2.0, 4.4);

    for (var i = 0; i < 3; i++) {
      final angle = arcAngles[i];
      final nodeCenter = Offset(
        center.dx + orbitR * math.cos(angle),
        center.dy + orbitR * math.sin(angle),
      );
      canvas.drawLine(
        center,
        nodeCenter,
        Paint()
          ..color = nodeColors[i].withValues(alpha: isDark ? 0.80 : 0.84)
          ..strokeWidth = spokeWidth
          ..strokeCap = StrokeCap.round,
      );
      canvas.drawCircle(nodeCenter, nodeRadius, Paint()..color = nodeColors[i]);
    }

    // 6. Central Turing authority core (crisp diamond node).
    final coreR = (size.shortestSide * 0.135).clamp(2.9, 6.4);
    final corePath = Path()
      ..moveTo(center.dx, center.dy - coreR)
      ..lineTo(center.dx + coreR, center.dy)
      ..lineTo(center.dx, center.dy + coreR)
      ..lineTo(center.dx - coreR, center.dy)
      ..close();
    canvas.drawPath(corePath, Paint()..color = ink);
  }

  @override
  bool shouldRepaint(_TuringMarkPainter oldDelegate) =>
      oldDelegate.fill != fill ||
      oldDelegate.ink != ink ||
      oldDelegate.magenta != magenta ||
      oldDelegate.violet != violet ||
      oldDelegate.cyan != cyan ||
      oldDelegate.crimson != crimson ||
      oldDelegate.emerald != emerald ||
      oldDelegate.isDark != isDark;
}
