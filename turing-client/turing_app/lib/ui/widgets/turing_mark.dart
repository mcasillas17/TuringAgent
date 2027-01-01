import 'dart:ui' as ui;

import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';

/// Turing's Sovereign Shutter emblem: six rotating bevelled shutter blades
/// forming a faceted hexagonal shield with Spider-Crimson port and Rift Cyan
/// starboard chromatic polarity, closing around a glowing Portal Emerald local
/// `T` core above a Solar Gold owner-consent sill.
///
/// Rendered directly from the canonical 128×128 vector geometry so it stays
/// razor-sharp from 16px chrome and 24px sidebar lockups to 56px empty states
/// in both Beyond Void (dark) and Earth-1610 Daylight (light) themes.
class TuringMark extends StatelessWidget {
  const TuringMark({super.key, this.size = 24, this.color});

  final double size;

  /// Optional single-ink override. When `null` (default), renders the full-color
  /// Sovereign Shutter emblem tuned for the active Dark/Light theme. When set,
  /// renders the 1-color silhouette in [color] for menu bars and stamps.
  final Color? color;

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    return ExcludeSemantics(
      child: SizedBox(
        width: size,
        height: size,
        child: CustomPaint(
          painter: _TuringMarkPainter(isDark: palette.isDark, color: color),
        ),
      ),
    );
  }
}

enum _Grad { crown, spin, port, starboard, optic }

class _PathSpec {
  const _PathSpec(this.polygons, {this.evenOdd = false});

  final List<List<Offset>> polygons;
  final bool evenOdd;

  Path buildPath() {
    final path = Path();
    if (evenOdd) {
      path.fillType = PathFillType.evenOdd;
    }
    for (final poly in polygons) {
      if (poly.isEmpty) continue;
      path.moveTo(poly.first.dx, poly.first.dy);
      for (var i = 1; i < poly.length; i++) {
        path.lineTo(poly[i].dx, poly[i].dy);
      }
      path.close();
    }
    return path;
  }
}

class _Facet {
  const _Facet.gradient(this.spec, this.gradient) : dark = null, light = null;

  const _Facet.solid(this.spec, {required this.dark, required this.light})
    : gradient = null;

  final _PathSpec spec;
  final _Grad? gradient;
  final Color? dark;
  final Color? light;
}

const List<_Facet> _colorFacetSpecs = [
  _Facet.gradient(
    _PathSpec([
      [Offset(8, 37), Offset(60.416, 10.792), Offset(75.547, 37)],
    ]),
    _Grad.crown,
  ),
  _Facet.solid(
    _PathSpec([
      [
        Offset(8, 37),
        Offset(60.416, 10.792),
        Offset(59.307, 15.371),
        Offset(21.85, 34.1),
      ],
    ]),
    dark: Color(0xFFF4F5FB),
    light: Color(0xFF9D5CFF),
  ),
  _Facet.solid(
    _PathSpec([
      [
        Offset(60.416, 10.792),
        Offset(75.547, 37),
        Offset(70.12, 34.1),
        Offset(59.307, 15.371),
      ],
    ]),
    dark: Color(0xFF9471DD),
    light: Color(0xFF372373),
  ),
  _Facet.solid(
    _PathSpec([
      [
        Offset(75.547, 37),
        Offset(8, 37),
        Offset(21.85, 34.1),
        Offset(70.12, 34.1),
      ],
    ]),
    dark: Color(0xFF7851CB),
    light: Color(0xFF3E238A),
  ),
  _Facet.gradient(
    _PathSpec([
      [Offset(64, 9), Offset(116.364, 35.182), Offset(95.317, 63.243)],
    ]),
    _Grad.crown,
  ),
  _Facet.solid(
    _PathSpec([
      [
        Offset(64, 9),
        Offset(116.364, 35.182),
        Offset(111.214, 36.632),
        Offset(71.974, 17.012),
      ],
    ]),
    dark: Color(0xFFEAE8F9),
    light: Color(0xFF8B5CD6),
  ),
  _Facet.solid(
    _PathSpec([
      [
        Offset(116.364, 35.182),
        Offset(95.317, 63.243),
        Offset(95.442, 57.66),
        Offset(111.214, 36.632),
      ],
    ]),
    dark: Color(0xFF5F3BB0),
    light: Color(0xFF211848),
  ),
  _Facet.solid(
    _PathSpec([
      [
        Offset(95.317, 63.243),
        Offset(64, 9),
        Offset(71.974, 17.012),
        Offset(95.442, 57.66),
      ],
    ]),
    dark: Color(0xFF7754C0),
    light: Color(0xFF311C6C),
  ),
  _Facet.gradient(
    _PathSpec([
      [Offset(120, 37), Offset(108.821, 91.033), Offset(80.43, 89.76)],
    ]),
    _Grad.starboard,
  ),
  _Facet.solid(
    _PathSpec([
      [
        Offset(120, 37),
        Offset(108.821, 91.033),
        Offset(103.113, 87.524),
        Offset(109.735, 55.52),
      ],
    ]),
    dark: Color(0xFF00E5FF),
    light: Color(0xFF007C91),
  ),
  _Facet.solid(
    _PathSpec([
      [
        Offset(108.821, 91.033),
        Offset(80.43, 89.76),
        Offset(86.297, 86.77),
        Offset(103.113, 87.524),
      ],
    ]),
    dark: Color(0xFF3F598C),
    light: Color(0xFF123A61),
  ),
  _Facet.solid(
    _PathSpec([
      [
        Offset(80.43, 89.76),
        Offset(120, 37),
        Offset(109.735, 55.52),
        Offset(86.297, 86.77),
      ],
    ]),
    dark: Color(0xFFBDDCFF),
    light: Color(0xFF558FC6),
  ),
  _Facet.gradient(
    _PathSpec([
      [
        Offset(108, 95),
        Offset(90.714, 106),
        Offset(59.196, 106),
        Offset(51.743, 92.479),
      ],
    ]),
    _Grad.spin,
  ),
  _Facet.solid(
    _PathSpec([
      [
        Offset(108, 95),
        Offset(90.714, 106),
        Offset(84.009, 106),
        Offset(97.474, 97.431),
      ],
    ]),
    dark: Color(0xFF6242BE),
    light: Color(0xFF271954),
  ),
  _Facet.solid(
    _PathSpec([
      [
        Offset(59.196, 106),
        Offset(51.743, 92.479),
        Offset(57.189, 95.626),
        Offset(62.907, 106),
      ],
    ]),
    dark: Color(0xFF503496),
    light: Color(0xFF0F1226),
  ),
  _Facet.solid(
    _PathSpec([
      [
        Offset(51.743, 92.479),
        Offset(108, 95),
        Offset(97.474, 97.431),
        Offset(57.189, 95.626),
      ],
    ]),
    dark: Color(0xFFD5C5FF),
    light: Color(0xFF946DE6),
  ),
  _Facet.solid(
    _PathSpec([
      [
        Offset(94.8, 103.4),
        Offset(90.714, 106),
        Offset(59.196, 106),
        Offset(57.763, 103.4),
      ],
    ]),
    dark: Color(0xFFB69BFF),
    light: Color(0xFF754DCF),
  ),
  _Facet.gradient(
    _PathSpec([
      [
        Offset(54.629, 106),
        Offset(37.286, 106),
        Offset(23.412, 97.171),
        Offset(35.183, 70.724),
      ],
    ]),
    _Grad.spin,
  ),
  _Facet.solid(
    _PathSpec([
      [
        Offset(37.286, 106),
        Offset(23.412, 97.171),
        Offset(27.664, 95.61),
        Offset(43.991, 106),
      ],
    ]),
    dark: Color(0xFF7950D0),
    light: Color(0xFF36206D),
  ),
  _Facet.solid(
    _PathSpec([
      [
        Offset(23.412, 97.171),
        Offset(35.183, 70.724),
        Offset(35.672, 77.618),
        Offset(27.664, 95.61),
      ],
    ]),
    dark: Color(0xFF513793),
    light: Color(0xFF281859),
  ),
  _Facet.solid(
    _PathSpec([
      [
        Offset(35.183, 70.724),
        Offset(54.629, 106),
        Offset(51.317, 106),
        Offset(35.672, 77.618),
      ],
    ]),
    dark: Color(0xFFBB98FF),
    light: Color(0xFF7D52CD),
  ),
  _Facet.solid(
    _PathSpec([
      [
        Offset(53.196, 103.4),
        Offset(54.629, 106),
        Offset(37.286, 106),
        Offset(33.2, 103.4),
      ],
    ]),
    dark: Color(0xFFB69BFF),
    light: Color(0xFF754DCF),
  ),
  _Facet.gradient(
    _PathSpec([
      [Offset(20, 95), Offset(8.828, 41), Offset(44.034, 41)],
    ]),
    _Grad.port,
  ),
  _Facet.solid(
    _PathSpec([
      [
        Offset(20, 95),
        Offset(8.828, 41),
        Offset(15.933, 44.25),
        Offset(23.384, 80.263),
      ],
    ]),
    dark: Color(0xFFFF3B5C),
    light: Color(0xFFC9183B),
  ),
  _Facet.solid(
    _PathSpec([
      [
        Offset(8.828, 41),
        Offset(44.034, 41),
        Offset(39.413, 44.25),
        Offset(15.933, 44.25),
      ],
    ]),
    dark: Color(0xFF89267D),
    light: Color(0xFF651541),
  ),
  _Facet.solid(
    _PathSpec([
      [
        Offset(44.034, 41),
        Offset(20, 95),
        Offset(23.384, 80.263),
        Offset(39.413, 44.25),
      ],
    ]),
    dark: Color(0xFFFF98D0),
    light: Color(0xFFA9428D),
  ),
  _Facet.gradient(
    _PathSpec([
      [
        Offset(77.625, 41.4),
        Offset(92.229, 66.694),
        Offset(75.399, 89.135),
        Offset(49.722, 87.984),
        Offset(37.669, 66.12),
        Offset(48.672, 41.4),
      ],
      [
        Offset(49, 49),
        Offset(79, 49),
        Offset(77, 59),
        Offset(70, 59),
        Offset(70, 76),
        Offset(64, 81),
        Offset(58, 76),
        Offset(58, 59),
        Offset(51, 59),
      ],
    ], evenOdd: true),
    _Grad.optic,
  ),
  _Facet.solid(
    _PathSpec([
      [
        Offset(48.672, 41.4),
        Offset(77.625, 41.4),
        Offset(76.24, 43.8),
        Offset(50.231, 43.8),
      ],
    ]),
    dark: Color(0xFFADFFE4),
    light: Color(0xFF00A87E),
  ),
  _Facet.solid(
    _PathSpec([
      [
        Offset(77.625, 41.4),
        Offset(92.229, 66.694),
        Offset(89.358, 66.522),
        Offset(76.24, 43.8),
      ],
    ]),
    dark: Color(0xFF81F9F7),
    light: Color(0xFF008F9A),
  ),
  _Facet.solid(
    _PathSpec([
      [
        Offset(92.229, 66.694),
        Offset(75.399, 89.135),
        Offset(74.24, 86.68),
        Offset(89.358, 66.522),
      ],
    ]),
    dark: Color(0xFF00BC8A),
    light: Color(0xFF006D53),
  ),
  _Facet.solid(
    _PathSpec([
      [
        Offset(75.399, 89.135),
        Offset(49.722, 87.984),
        Offset(51.174, 85.646),
        Offset(74.24, 86.68),
      ],
    ]),
    dark: Color(0xFF00BC8A),
    light: Color(0xFF006D53),
  ),
  _Facet.solid(
    _PathSpec([
      [
        Offset(49.722, 87.984),
        Offset(37.669, 66.12),
        Offset(40.347, 66.007),
        Offset(51.174, 85.646),
      ],
    ]),
    dark: Color(0xFF00BC8A),
    light: Color(0xFF006D53),
  ),
  _Facet.solid(
    _PathSpec([
      [
        Offset(43.571, 110),
        Offset(84.429, 110),
        Offset(68.714, 120),
        Offset(59.286, 120),
      ],
    ]),
    dark: Color(0xFFFFB020),
    light: Color(0xFFD98A00),
  ),
  _Facet.solid(
    _PathSpec([
      [
        Offset(43.571, 110),
        Offset(84.429, 110),
        Offset(73, 113),
        Offset(55, 113),
      ],
    ]),
    dark: Color(0xFFFFE499),
    light: Color(0xFFFFB020),
  ),
];

const List<_PathSpec> _monoPathSpecs = [
  _PathSpec([
    [Offset(8, 37), Offset(58.086, 11.957), Offset(72.545, 37)],
  ]),
  _PathSpec([
    [Offset(64, 9), Offset(114, 34), Offset(93.904, 60.795)],
  ]),
  _PathSpec([
    [Offset(120, 37), Offset(109.354, 88.454), Offset(82.318, 87.242)],
  ]),
  _PathSpec([
    [
      Offset(108, 95),
      Offset(93.071, 104.5),
      Offset(61.338, 104.5),
      Offset(54.787, 92.615),
    ],
  ]),
  _PathSpec([
    [
      Offset(53.802, 104.5),
      Offset(34.929, 104.5),
      Offset(25.63, 98.583),
      Offset(36.757, 73.58),
    ],
  ]),
  _PathSpec([
    [Offset(20, 95), Offset(9.366, 43.6), Offset(42.876, 43.6)],
  ]),
  _PathSpec([
    [
      Offset(77.106, 42.3),
      Offset(91.153, 66.63),
      Offset(74.964, 88.214),
      Offset(50.266, 87.107),
      Offset(38.674, 66.078),
      Offset(49.256, 42.3),
    ],
    [
      Offset(49, 49),
      Offset(79, 49),
      Offset(77, 59),
      Offset(70, 59),
      Offset(70, 76),
      Offset(64, 81),
      Offset(58, 76),
      Offset(58, 59),
      Offset(51, 59),
    ],
  ], evenOdd: true),
  _PathSpec([
    [
      Offset(45.143, 111),
      Offset(82.857, 111),
      Offset(68.714, 120),
      Offset(59.286, 120),
    ],
  ]),
];

final List<Path> _colorPaths = List<Path>.unmodifiable(
  _colorFacetSpecs.map((f) => f.spec.buildPath()),
);

final List<Path> _monoPaths = List<Path>.unmodifiable(
  _monoPathSpecs.map((s) => s.buildPath()),
);

Map<_Grad, ui.Shader> _buildShaders({required bool isDark}) => isDark
    ? <_Grad, ui.Shader>{
        _Grad.crown: ui.Gradient.linear(
          const Offset(30, 11),
          const Offset(93, 57),
          const [Color(0xFFF3EDFF), Color(0xFFC6A8FF), Color(0xFF9D5CFF)],
          const [0, 0.42, 1],
        ),
        _Grad.spin: ui.Gradient.linear(
          const Offset(33, 61),
          const Offset(90, 113),
          const [Color(0xFFBF9AFF), Color(0xFF9D5CFF), Color(0xFF7952E3)],
          const [0, 0.5, 1],
        ),
        _Grad.port: ui.Gradient.linear(
          const Offset(13, 56),
          const Offset(43, 67),
          const [Color(0xFFE6198E), Color(0xFFBB50FA), Color(0xFF935AFB)],
          const [0, 0.56, 1],
        ),
        _Grad.starboard: ui.Gradient.linear(
          const Offset(115, 76),
          const Offset(88, 59),
          const [Color(0xFF48CFFF), Color(0xFF7699FF), Color(0xFF9D5CFF)],
          const [0, 0.51, 1],
        ),
        _Grad.optic: ui.Gradient.linear(
          const Offset(52, 86),
          const Offset(80, 44),
          const [Color(0xFF00D68F), Color(0xFF37F3BF), Color(0xFF00E5FF)],
          const [0, 0.52, 1],
        ),
      }
    : <_Grad, ui.Shader>{
        _Grad.crown: ui.Gradient.linear(
          const Offset(30, 11),
          const Offset(93, 57),
          const [Color(0xFF9063E6), Color(0xFF643AC4), Color(0xFF542AA5)],
          const [0, 0.42, 1],
        ),
        _Grad.spin: ui.Gradient.linear(
          const Offset(33, 61),
          const Offset(90, 113),
          const [Color(0xFF754BDB), Color(0xFF542AA5), Color(0xFF322167)],
          const [0, 0.5, 1],
        ),
        _Grad.port: ui.Gradient.linear(
          const Offset(13, 56),
          const Offset(43, 67),
          const [Color(0xFFA40E61), Color(0xFF732EAB), Color(0xFF43278A)],
          const [0, 0.56, 1],
        ),
        _Grad.starboard: ui.Gradient.linear(
          const Offset(115, 76),
          const Offset(88, 59),
          const [Color(0xFF00889B), Color(0xFF3C55AE), Color(0xFF542AA5)],
          const [0, 0.51, 1],
        ),
        _Grad.optic: ui.Gradient.linear(
          const Offset(52, 86),
          const Offset(80, 44),
          const [Color(0xFF008057), Color(0xFF007955), Color(0xFF007C91)],
          const [0, 0.52, 1],
        ),
      };

final Map<_Grad, ui.Shader> _darkShaders = _buildShaders(isDark: true);
final Map<_Grad, ui.Shader> _lightShaders = _buildShaders(isDark: false);

class _TuringMarkPainter extends CustomPainter {
  const _TuringMarkPainter({required this.isDark, this.color});

  static const double _viewBox = 128.0;

  final bool isDark;
  final Color? color;

  @override
  void paint(Canvas canvas, Size size) {
    final side = size.shortestSide;
    if (side <= 0) return;
    final scale = side / _viewBox;
    final dx = (size.width - side) / 2;
    final dy = (size.height - side) / 2;

    canvas.save();
    canvas.translate(dx, dy);
    canvas.scale(scale, scale);

    final monoColor = color;
    if (monoColor != null) {
      final paint = Paint()..color = monoColor;
      for (final path in _monoPaths) {
        canvas.drawPath(path, paint);
      }
      canvas.restore();
      return;
    }

    final shaders = isDark ? _darkShaders : _lightShaders;
    final paint = Paint();
    for (var i = 0; i < _colorFacetSpecs.length; i++) {
      final facet = _colorFacetSpecs[i];
      final grad = facet.gradient;
      if (grad != null) {
        paint
          ..shader = shaders[grad]
          ..color = const Color(0xFFFFFFFF);
      } else {
        paint
          ..shader = null
          ..color = isDark ? facet.dark! : facet.light!;
      }
      canvas.drawPath(_colorPaths[i], paint);
    }

    canvas.restore();
  }

  @override
  bool shouldRepaint(_TuringMarkPainter oldDelegate) =>
      oldDelegate.color != color ||
      (color == null && oldDelegate.isDark != isDark);
}
