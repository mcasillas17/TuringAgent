import 'dart:math' as math;

import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';

/// Turing's geometric emblem: a faceted hexagonal dimensional portal framing a
/// central orchestrator core linked to three orbital nodes (Prowler Magenta,
/// Dimensional Cyan, and Portal Emerald — representing specialists, live tools,
/// and local-first trust). Pure vector geometry so it stays razor-sharp from
/// 24px sidebar chrome to 52px empty states in both themes.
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
            cyan: palette.cyan,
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
    required this.cyan,
    required this.emerald,
    required this.isDark,
  });

  final Color fill;
  final Color ink;
  final Color magenta;
  final Color cyan;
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
    final outerR = size.shortestSide * 0.47;
    final stroke = (size.shortestSide * 0.062).clamp(1.25, 2.4);
    final bounds = Rect.fromCircle(center: center, radius: outerR);

    // 1. Subtle outer portal glow on larger crests (empty states).
    if (size.shortestSide >= 36) {
      final aura = Paint()
        ..shader = RadialGradient(
          colors: [
            magenta.withValues(alpha: isDark ? 0.22 : 0.14),
            cyan.withValues(alpha: isDark ? 0.10 : 0.06),
            Colors.transparent,
          ],
          stops: const [0.0, 0.55, 1.0],
        ).createShader(Rect.fromCircle(center: center, radius: outerR * 1.15));
      canvas.drawCircle(center, outerR * 1.05, aura);
    }

    // 2. Faceted hexagonal Void Ink crest + tri-color dimensional border.
    final hex = _hexagon(center, outerR);
    canvas.drawPath(hex, Paint()..color = fill);
    canvas.drawPath(
      hex,
      Paint()
        ..shader = SweepGradient(
          colors: [magenta, cyan, emerald, magenta],
        ).createShader(bounds)
        ..style = PaintingStyle.stroke
        ..strokeWidth = stroke
        ..strokeJoin = StrokeJoin.miter,
    );

    // 3. Subtle inner dimensional portal ring (broken into 3 clean arcs).
    final orbitR = outerR * 0.54;
    final orbitRect = Rect.fromCircle(center: center, radius: orbitR);
    final orbitPaint = Paint()
      ..color = ink.withValues(alpha: isDark ? 0.18 : 0.14)
      ..style = PaintingStyle.stroke
      ..strokeWidth = (stroke * 0.65).clamp(0.9, 1.5)
      ..strokeCap = StrokeCap.round;

    const arcAngles = [-math.pi / 2, -math.pi / 2 + 2 * math.pi / 3, -math.pi / 2 + 4 * math.pi / 3];
    for (final baseAngle in arcAngles) {
      canvas.drawArc(
        orbitRect,
        baseAngle + 0.34,
        (2 * math.pi / 3) - 0.68,
        false,
        orbitPaint,
      );
    }

    // 4. Three orchestrator spokes radiating 120° apart to colored agent nodes.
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
          ..color = nodeColors[i].withValues(alpha: isDark ? 0.75 : 0.80)
          ..strokeWidth = spokeWidth
          ..strokeCap = StrokeCap.round,
      );
      canvas.drawCircle(nodeCenter, nodeRadius, Paint()..color = nodeColors[i]);
    }

    // 5. Central Turing authority core (crisp diamond/core node).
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
      oldDelegate.cyan != cyan ||
      oldDelegate.emerald != emerald ||
      oldDelegate.isDark != isDark;
}
