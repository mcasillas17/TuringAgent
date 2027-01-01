#!/usr/bin/env python3
"""Generate all TuringAgent platform icons from the canonical Sovereign Shutter SVG.

Run from the repository root or `turing-client/turing_app`:
    python3 turing-client/turing_app/tool/generate_icons.py

Requires `cairosvg` and `Pillow` (`pip install cairosvg pillow`).
"""

from __future__ import annotations

import io
import pathlib
import re
import sys

import cairosvg
from PIL import Image, ImageFilter


def _extract_svg_parts(svg_text: str) -> tuple[str, str]:
    defs_match = re.search(r"<defs>(.*?)</defs>", svg_text, re.S)
    defs_inner = defs_match.group(1) if defs_match else ""
    body_inner = re.sub(
        r"^<svg[^>]*>|<defs>.*?</defs>|</svg>$", "", svg_text, flags=re.S
    )
    return defs_inner, body_inner


def _make_fullbleed_tile_svg(
    defs_inner: str, body_inner: str, *, mark_scale: float = 0.76
) -> str:
    """Full-bleed 1024x1024 Beyond Void tile with subtle ambient light."""
    target_px = 1024.0 * mark_scale
    scale = target_px / 128.0
    tx = (1024.0 - 128.0 * scale) / 2.0
    ty = (1024.0 - 128.0 * scale) / 2.0 - (0.5 * scale)
    return f"""<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1024 1024" width="1024" height="1024">
  <defs>
    <radialGradient id="tile-bg" cx="34%" cy="22%" r="86%">
      <stop offset="0%" stop-color="#1A1F3F"/>
      <stop offset="48%" stop-color="#0D1021"/>
      <stop offset="100%" stop-color="#06070F"/>
    </radialGradient>
    <radialGradient id="tile-glow" cx="50%" cy="52%" r="44%">
      <stop offset="0%" stop-color="#9D5CFF" stop-opacity="0.22"/>
      <stop offset="55%" stop-color="#00E5FF" stop-opacity="0.06"/>
      <stop offset="100%" stop-color="#06070F" stop-opacity="0"/>
    </radialGradient>
    {defs_inner}
  </defs>
  <rect width="1024" height="1024" fill="url(#tile-bg)"/>
  <circle cx="512" cy="520" r="430" fill="url(#tile-glow)"/>
  <g transform="translate({tx:.3f} {ty:.3f}) scale({scale:.6f})">
    {body_inner}
  </g>
</svg>"""


def _make_squircle_svg(
    defs_inner: str,
    body_inner: str,
    *,
    mark_scale: float = 0.64,
    inset: int = 100,
    radius: int = 185,
) -> str:
    """Rounded Beyond Void tile inside a transparent 1024x1024 canvas."""
    tile_sz = 1024 - 2 * inset
    target_px = 1024.0 * mark_scale
    scale = target_px / 128.0
    tx = (1024.0 - 128.0 * scale) / 2.0
    ty = (1024.0 - 128.0 * scale) / 2.0 - (0.5 * scale)
    return f"""<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1024 1024" width="1024" height="1024">
  <defs>
    <radialGradient id="sq-bg" cx="32%" cy="20%" r="86%">
      <stop offset="0%" stop-color="#1D2347"/>
      <stop offset="48%" stop-color="#0E1226"/>
      <stop offset="100%" stop-color="#06070F"/>
    </radialGradient>
    <radialGradient id="sq-glow" cx="50%" cy="52%" r="42%">
      <stop offset="0%" stop-color="#9D5CFF" stop-opacity="0.24"/>
      <stop offset="58%" stop-color="#00E5FF" stop-opacity="0.06"/>
      <stop offset="100%" stop-color="#06070F" stop-opacity="0"/>
    </radialGradient>
    <linearGradient id="sq-rim" x1="0" y1="0" x2="1" y2="1">
      <stop offset="0%" stop-color="#FFFFFF" stop-opacity="0.22"/>
      <stop offset="50%" stop-color="#9D5CFF" stop-opacity="0.16"/>
      <stop offset="100%" stop-color="#00E5FF" stop-opacity="0.14"/>
    </linearGradient>
    <clipPath id="sq-clip">
      <rect x="{inset}" y="{inset}" width="{tile_sz}" height="{tile_sz}" rx="{radius}" ry="{radius}"/>
    </clipPath>
    {defs_inner}
  </defs>
  <g clip-path="url(#sq-clip)">
    <rect x="{inset}" y="{inset}" width="{tile_sz}" height="{tile_sz}" fill="url(#sq-bg)"/>
    <circle cx="512" cy="520" r="370" fill="url(#sq-glow)"/>
    <g transform="translate({tx:.3f} {ty:.3f}) scale({scale:.6f})">
      {body_inner}
    </g>
  </g>
  <rect x="{inset + 2}" y="{inset + 2}" width="{tile_sz - 4}" height="{tile_sz - 4}" rx="{radius - 2}" ry="{radius - 2}" fill="none" stroke="url(#sq-rim)" stroke-width="4"/>
</svg>"""


def _make_transparent_centered_svg(
    defs_inner: str, body_inner: str, *, mark_scale: float = 0.56
) -> str:
    """Transparent 1024x1024 canvas for Android adaptive foreground / monochrome layers."""
    target_px = 1024.0 * mark_scale
    scale = target_px / 128.0
    tx = (1024.0 - 128.0 * scale) / 2.0
    ty = (1024.0 - 128.0 * scale) / 2.0 - (0.5 * scale)
    return f"""<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1024 1024" width="1024" height="1024">
  <defs>{defs_inner}</defs>
  <g transform="translate({tx:.3f} {ty:.3f}) scale({scale:.6f})">
    {body_inner}
  </g>
</svg>"""


def _render_svg_png(svg_text: str, size: int, *, supersample: int = 2) -> Image.Image:
    render_sz = min(2048, max(size * supersample, size))
    png_bytes = cairosvg.svg2png(
        bytestring=svg_text.encode("utf-8"),
        output_width=render_sz,
        output_height=render_sz,
    )
    img = Image.open(io.BytesIO(png_bytes)).convert("RGBA")
    if render_sz != size:
        img = img.resize((size, size), Image.Resampling.LANCZOS)
    return img


def _render_macos_icon(defs_inner: str, body_inner: str, size: int) -> Image.Image:
    """macOS Big Sur / Sequoia HIG squircle with subtle drop shadow."""
    if size <= 32:
        sq_svg = _make_squircle_svg(
            defs_inner, body_inner, mark_scale=0.72, inset=56, radius=190
        )
        return _render_svg_png(sq_svg, size, supersample=4)
    sq_svg = _make_squircle_svg(
        defs_inner, body_inner, mark_scale=0.64, inset=100, radius=185
    )
    fg = _render_svg_png(sq_svg, 1024, supersample=1)
    alpha = fg.split()[3]
    shadow = Image.new("RGBA", (1024, 1024), (0, 0, 0, 0))
    shadow.paste(Image.new("RGBA", (1024, 1024), (0, 0, 0, 128)), (0, 18), alpha)
    shadow = shadow.filter(ImageFilter.GaussianBlur(radius=24))
    out = Image.alpha_composite(shadow, fg)
    if size != 1024:
        out = out.resize((size, size), Image.Resampling.LANCZOS)
    return out


def main() -> int:
    app_dir = pathlib.Path(__file__).resolve().parent.parent
    icon_dir = app_dir / "assets" / "icon"
    svg_path = icon_dir / "sovereign_shutter_dark.svg"
    mono_svg_path = icon_dir / "sovereign_shutter_mono.svg"
    if not svg_path.is_file() or not mono_svg_path.is_file():
        print(f"Missing canonical SVG under {icon_dir}", file=sys.stderr)
        return 1

    defs_inner, body_inner = _extract_svg_parts(svg_path.read_text(encoding="utf-8"))
    mono_defs, mono_body = _extract_svg_parts(
        mono_svg_path.read_text(encoding="utf-8").replace("currentColor", "#FFFFFF")
    )

    # 1. Master 1024x1024 opaque RGB asset
    master_svg = _make_fullbleed_tile_svg(defs_inner, body_inner, mark_scale=0.76)
    _render_svg_png(master_svg, 1024, supersample=2).convert("RGB").save(
        icon_dir / "app_icon.png", "PNG", optimize=True
    )

    # 2. iOS AppIcon.appiconset (21 opaque RGB PNGs per App Store requirements)
    ios_dir = app_dir / "ios" / "Runner" / "Assets.xcassets" / "AppIcon.appiconset"
    ios_targets = [
        ("Icon-App-20x20@1x.png", 20),
        ("Icon-App-20x20@2x.png", 40),
        ("Icon-App-20x20@3x.png", 60),
        ("Icon-App-29x29@1x.png", 29),
        ("Icon-App-29x29@2x.png", 58),
        ("Icon-App-29x29@3x.png", 87),
        ("Icon-App-40x40@1x.png", 40),
        ("Icon-App-40x40@2x.png", 80),
        ("Icon-App-40x40@3x.png", 120),
        ("Icon-App-50x50@1x.png", 50),
        ("Icon-App-50x50@2x.png", 100),
        ("Icon-App-57x57@1x.png", 57),
        ("Icon-App-57x57@2x.png", 114),
        ("Icon-App-60x60@2x.png", 120),
        ("Icon-App-60x60@3x.png", 180),
        ("Icon-App-72x72@1x.png", 72),
        ("Icon-App-72x72@2x.png", 144),
        ("Icon-App-76x76@1x.png", 76),
        ("Icon-App-76x76@2x.png", 152),
        ("Icon-App-83.5x83.5@2x.png", 167),
        ("Icon-App-1024x1024@1x.png", 1024),
    ]
    for fname, sz in ios_targets:
        _render_svg_png(
            master_svg, sz, supersample=4 if sz < 256 else 2
        ).convert("RGB").save(ios_dir / fname, "PNG", optimize=True)

    # 3. macOS AppIcon.appiconset (7 HIG squircle RGBA PNGs)
    macos_dir = app_dir / "macos" / "Runner" / "Assets.xcassets" / "AppIcon.appiconset"
    for sz in (16, 32, 64, 128, 256, 512, 1024):
        _render_macos_icon(defs_inner, body_inner, sz).save(
            macos_dir / f"app_icon_{sz}.png", "PNG", optimize=True
        )

    # 4. Android mipmap-* legacy icons (API < 26) + adaptive 108dp foreground &
    # Android 13+ Material You monochrome layers (API 26+ via mipmap-anydpi-v26).
    android_svg = _make_fullbleed_tile_svg(defs_inner, body_inner, mark_scale=0.72)
    adaptive_fg_svg = _make_transparent_centered_svg(
        defs_inner, body_inner, mark_scale=0.56
    )
    adaptive_mono_svg = _make_transparent_centered_svg(
        mono_defs, mono_body, mark_scale=0.54
    )
    for bucket, legacy_sz, adaptive_sz in (
        ("mipmap-mdpi", 48, 108),
        ("mipmap-hdpi", 72, 162),
        ("mipmap-xhdpi", 96, 216),
        ("mipmap-xxhdpi", 144, 324),
        ("mipmap-xxxhdpi", 192, 432),
    ):
        res_dir = app_dir / "android" / "app" / "src" / "main" / "res" / bucket
        legacy_im = _render_svg_png(android_svg, legacy_sz, supersample=4).convert("RGBA")
        for fname in ("launcher_icon.png", "ic_launcher.png"):
            legacy_im.save(res_dir / fname, "PNG", optimize=True)
        _render_svg_png(adaptive_fg_svg, adaptive_sz, supersample=3).save(
            res_dir / "launcher_icon_foreground.png", "PNG", optimize=True
        )
        _render_svg_png(adaptive_mono_svg, adaptive_sz, supersample=3).save(
            res_dir / "launcher_icon_monochrome.png", "PNG", optimize=True
        )

    # 5. Web icons: dark rounded-tile favicon (high contrast on both light & dark tabs),
    # standard PWA icons, and safe-zone maskable icons.
    badge_tile_svg = _make_squircle_svg(
        defs_inner, body_inner, mark_scale=0.76, inset=32, radius=190
    )
    _render_svg_png(badge_tile_svg, 32, supersample=4).save(
        app_dir / "web" / "favicon.png", "PNG", optimize=True
    )
    for sz in (192, 512):
        _render_svg_png(master_svg, sz, supersample=3).convert("RGB").save(
            app_dir / "web" / "icons" / f"Icon-{sz}.png", "PNG", optimize=True
        )
    maskable_svg = _make_fullbleed_tile_svg(defs_inner, body_inner, mark_scale=0.62)
    for sz in (192, 512):
        _render_svg_png(maskable_svg, sz, supersample=3).convert("RGBA").save(
            app_dir / "web" / "icons" / f"Icon-maskable-{sz}.png", "PNG", optimize=True
        )

    # 6. Windows multi-resolution ICO (consistent dark rounded tile across all 4 layers)
    win_svg = _make_squircle_svg(
        defs_inner, body_inner, mark_scale=0.74, inset=44, radius=185
    )
    win_sizes = [(256, 256), (48, 48), (32, 32), (16, 16)]
    win_layers = [
        _render_svg_png(win_svg, sz, supersample=4 if sz >= 32 else 8)
        for sz, _ in win_sizes
    ]
    win_layers[0].save(
        app_dir / "windows" / "runner" / "resources" / "app_icon.ico",
        format="ICO",
        sizes=win_sizes,
        append_images=win_layers[1:],
    )

    print("Generated all 54 PNG icons + Windows multi-size ICO cleanly.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
