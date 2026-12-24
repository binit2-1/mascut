# /// script
# dependencies = ["pillow", "fonttools", "brotli"]
# ///
"""Draws public/og.png (the picture shown when the site is shared) and public/icon.png.

Run from web/: uv run scripts/og.py
"""

import io
from pathlib import Path

from fontTools.ttLib import TTFont
from PIL import Image, ImageDraw, ImageFont

root = Path(__file__).resolve().parent.parent
public = root / "public"


def face(name: str, size: int) -> ImageFont.FreeTypeFont:
    font = TTFont(root / "src/fonts" / f"{name}.woff2")
    font.flavor = None
    out = io.BytesIO()
    font.save(out)
    out.seek(0)
    return ImageFont.truetype(out, size)


card = Image.new("RGB", (1200, 630), "#111113")
draw = ImageDraw.Draw(card)
mark = Image.open(public / "mark.webp").convert("RGBA")
mark = mark.resize((round(mark.width * 64 / mark.height), 64), Image.LANCZOS)
card.paste(mark, (76, 72), mark)
draw.text((76 + mark.width + 20, 104), "Mascut", font=face("geist", 38), fill="#f4f4f5", anchor="lm")
draw.text((72, 206), "Fast, funny\nexplainer videos\nfrom an idea.", font=face("fraunces-light", 86), fill="#f4f4f5", spacing=8)
draw.text((76, 536), "Free for Windows and Linux", font=face("geist", 30), fill="#a6a6ae")
milo = Image.open(public / "milo/idea.webp").convert("RGBA")
milo = milo.resize((round(milo.width * 540 / milo.height), 540), Image.LANCZOS)
card.paste(milo, (1200 - milo.width - 20, 630 - 540), milo)
card.save(public / "og.png", optimize=True)

app = Image.open(root.parent / "gui/build/appicon.png").convert("RGBA")
app.resize((180, 180), Image.LANCZOS).save(public / "icon.png", optimize=True)
