#!/usr/bin/env -S uv run --script
# /// script
# dependencies = ["fonttools", "brotli"]
# ///
"""Makes the site's small font files from the @fontsource packages.

usage: uv run scripts/fonts.py   (only after changing a font or its settings)

The serif is one fixed cut of Fraunces: light, soft, without its quirky
letters. All three keep only the characters an English page needs.
"""
from pathlib import Path

from fontTools import subset
from fontTools.ttLib import TTFont
from fontTools.varLib import instancer

web = Path(__file__).resolve().parent.parent
pkg = web / "node_modules/@fontsource-variable"
out = web / "src/fonts"
LATIN = "".join(map(chr, range(0x20, 0x7F))) + "\u00a0©·×“”‘’–—…→←↑↓"
FONTS = {
    "fraunces-light": ("fraunces/files/fraunces-latin-full-normal.woff2", dict(wght=330, opsz=24, SOFT=60, WONK=0), LATIN),
    "geist": ("geist/files/geist-latin-wght-normal.woff2", dict(wght=(400, 600)), LATIN),
    "geist-mono": ("geist-mono/files/geist-mono-latin-wght-normal.woff2", dict(wght=(400, 500)), LATIN),
}
for name, (src, axes, text) in FONTS.items():
    font = TTFont(pkg / src)
    s = subset.Subsetter(subset.Options(layout_features=["*"]))
    s.populate(text=text)
    s.subset(font)
    font = instancer.instantiateVariableFont(font, axes)
    font.flavor = "woff2"
    font.save(out / f"{name}.woff2")
    print(name, (out / f"{name}.woff2").stat().st_size)
