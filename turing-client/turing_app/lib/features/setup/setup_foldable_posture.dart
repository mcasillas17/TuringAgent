import 'dart:math' as math;
import 'dart:ui' show DisplayFeature, DisplayFeatureState, DisplayFeatureType;

import 'package:material_ui/material_ui.dart';

/// Resolved physical posture for [SetupFlowScreen] derived from
/// `MediaQuery.displayFeaturesOf(context)` and the live viewport bounds.
enum SetupPostureKind {
  /// No separating hinge or half-opened fold splits the viewport.
  continuous,

  /// Vertical physical hinge or half-opened vertical fold (book posture).
  /// Panes sit strictly left and right of the vertical hinge seam.
  book,

  /// Horizontal physical hinge or half-opened horizontal fold (tabletop
  /// posture). Viewing/navigation content sits strictly above the fold seam
  /// and the active form sits strictly below.
  tabletop,
}

/// Immutable foldable hinge geometry for laying out two-pane setup surfaces
/// without any widget straddling a physical hinge or half-opened fold seam.
class SetupFoldablePosture {
  const SetupFoldablePosture._({
    required this.kind,
    required this.firstPaneExtent,
    required this.seamExtent,
    required this.secondPaneExtent,
  });

  const SetupFoldablePosture.continuous()
    : this._(
        kind: SetupPostureKind.continuous,
        firstPaneExtent: 0,
        seamExtent: 0,
        secondPaneExtent: 0,
      );

  /// Minimum width of each vertical pane in book posture so text fields,
  /// buttons, and touch targets remain readable without horizontal overflow.
  static const double minVerticalPaneWidth = 260;

  /// Minimum height of the top viewing/path pane in tabletop posture.
  static const double minTopPaneHeight = 180;

  /// Minimum height of the bottom interactive pane in tabletop posture. When
  /// the soft keyboard shrinks the remaining bottom space below this threshold,
  /// the tabletop layout collapses its top viewing pane while keeping the
  /// focused form mounted.
  static const double minBottomPaneHeight = 200;

  final SetupPostureKind kind;

  /// Exact width of the left pane ([SetupPostureKind.book]) or height of the
  /// top pane ([SetupPostureKind.tabletop]).
  final double firstPaneExtent;

  /// Exact width or height of the physical hinge seam (`0` for zero-thickness
  /// flexible folds).
  final double seamExtent;

  /// Exact width of the right pane ([SetupPostureKind.book]) or height of the
  /// bottom pane ([SetupPostureKind.tabletop]).
  final double secondPaneExtent;

  bool get isSplit => kind != SetupPostureKind.continuous;

  /// Resolves the active foldable posture for [viewportSize] (which should
  /// exclude transient IME bottom insets so opening the soft keyboard does not
  /// flip posture or unmount focused text fields) from [displayFeatures].
  ///
  /// Follows Android Jetpack WindowManager `FoldingFeature.isSeparating`
  /// semantics:
  /// - [DisplayFeatureType.hinge] always separates (flat or half-opened)
  ///   because a physical hinge gap occludes content.
  /// - [DisplayFeatureType.fold] separates only when
  ///   [DisplayFeatureState.postureHalfOpened] (book or tabletop posture); a
  ///   flat flexible screen renders as a continuous surface.
  /// - [DisplayFeatureType.cutout] and [DisplayFeatureType.unknown] are
  ///   ignored.
  static SetupFoldablePosture resolve({
    required List<DisplayFeature> displayFeatures,
    required Size viewportSize,
  }) {
    final width = viewportSize.width;
    final height = viewportSize.height;
    if (!width.isFinite || !height.isFinite || width <= 0 || height <= 0) {
      return const SetupFoldablePosture.continuous();
    }

    SetupFoldablePosture? best;
    double bestMinPane = -1;

    for (final feature in displayFeatures) {
      final isSeparating = switch (feature.type) {
        DisplayFeatureType.hinge => true,
        DisplayFeatureType.fold =>
          feature.state == DisplayFeatureState.postureHalfOpened,
        _ => false,
      };
      if (!isSeparating) continue;

      final bounds = feature.bounds;
      if (!bounds.left.isFinite ||
          !bounds.top.isFinite ||
          !bounds.right.isFinite ||
          !bounds.bottom.isFinite) {
        continue;
      }
      if (bounds.right < bounds.left || bounds.bottom < bounds.top) continue;
      // Note: Do NOT check bounds.isEmpty — zero-thickness DisplayFeatureType.fold
      // rects legitimately have width == 0 (vertical) or height == 0 (horizontal).
      if (bounds.width <= 0 && bounds.height <= 0) continue;

      if (bounds.height > bounds.width) {
        // Vertical seam (book posture).
        final overlapTop = math.max(0.0, bounds.top);
        final overlapBottom = math.min(height, bounds.bottom);
        final overlapHeight = overlapBottom - overlapTop;
        if (overlapHeight < height * 0.5) continue;
        if (bounds.left <= 0 || bounds.right >= width) continue;

        final leftWidth = bounds.left;
        final seamWidth = math.max(0.0, bounds.width);
        final rightWidth = width - bounds.right;
        if (leftWidth < minVerticalPaneWidth ||
            rightWidth < minVerticalPaneWidth) {
          continue;
        }
        final minPane = math.min(leftWidth, rightWidth);
        if (minPane > bestMinPane) {
          bestMinPane = minPane;
          best = SetupFoldablePosture._(
            kind: SetupPostureKind.book,
            firstPaneExtent: leftWidth,
            seamExtent: seamWidth,
            secondPaneExtent: rightWidth,
          );
        }
      } else if (bounds.width > bounds.height) {
        // Horizontal seam (tabletop posture).
        final overlapLeft = math.max(0.0, bounds.left);
        final overlapRight = math.min(width, bounds.right);
        final overlapWidth = overlapRight - overlapLeft;
        if (overlapWidth < width * 0.5) continue;
        if (bounds.top <= 0 || bounds.bottom >= height) continue;

        final topHeight = bounds.top;
        final seamHeight = math.max(0.0, bounds.height);
        final bottomHeight = height - bounds.bottom;
        if (topHeight < minTopPaneHeight ||
            bottomHeight < minBottomPaneHeight) {
          continue;
        }
        final minPane = math.min(topHeight, bottomHeight);
        if (minPane > bestMinPane) {
          bestMinPane = minPane;
          best = SetupFoldablePosture._(
            kind: SetupPostureKind.tabletop,
            firstPaneExtent: topHeight,
            seamExtent: seamHeight,
            secondPaneExtent: bottomHeight,
          );
        }
      }
    }

    return best ?? const SetupFoldablePosture.continuous();
  }
}
