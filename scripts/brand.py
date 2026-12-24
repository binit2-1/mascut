#!/usr/bin/env python3
"""Makes every size of the Mascut logo from the two originals.

usage: scripts/brand.py <mark.png with a clear background> <logo with text, black on white.png>
Needs Pillow, numpy, potrace and ImageMagick. Run it again only when the logo changes.
"""
import re, subprocess, sys, tempfile
from pathlib import Path

import numpy as np
from PIL import Image, ImageDraw, ImageFilter

root = Path(__file__).resolve().parent.parent
brand, app = root / "docs/brand", root / "gui/frontend/src/brand"
for d in (brand, app):
    d.mkdir(parents=True, exist_ok=True)

# The mark: faint specks around it go, what is nearly solid becomes solid.
a = np.array(Image.open(sys.argv[1]).convert("RGBA")).astype(float)
a[..., 3] = np.clip((a[..., 3] - 24) / (245 - 24), 0, 1) * 255
mark = Image.fromarray(a.astype("uint8"))
mark = mark.crop(Image.fromarray((a[..., 3] > 8).astype("uint8") * 255).getbbox())


def fit(im, w, h):
    k = min(w / im.width, h / im.height)
    return im.resize((round(im.width * k), round(im.height * k)), Image.LANCZOS)


# The word: right of the mark in the original, traced so it can have any size and colour.
whole = Image.open(sys.argv[2]).convert("L")
ink = np.array(whole) < 128
cols = np.where(ink.any(0))[0]
gap = max(range(1, len(cols)), key=lambda i: cols[i] - cols[i - 1])
left, right = (cols[0], cols[gap - 1] + 1), (cols[gap], cols[-1] + 1)
rows = np.where(ink[:, right[0]:right[1]].any(1))[0]
mrows = np.where(ink[:, left[0]:left[1]].any(1))[0]
word = whole.crop((right[0] - 2, rows[0] - 2, right[1] + 2, rows[-1] + 3))
with tempfile.TemporaryDirectory() as t:
    big = word.resize((word.width * 8, word.height * 8), Image.LANCZOS).point(lambda v: 0 if v < 128 else 255).convert("1")
    big.save(f"{t}/w.bmp")
    subprocess.run(["potrace", "-s", "-t", "20", "-a", "1.1", "-O", "0.6", "-o", f"{t}/w.svg", f"{t}/w.bmp"], check=True)
    svg = Path(f"{t}/w.svg").read_text()
box = re.search(r'viewBox="([^"]+)"', svg)[1]
turn = re.search(r'<g transform="([^"]+)"', svg, re.S)[1].replace("\n", " ")
paths = "".join(f'<path d="{" ".join(d.split())}"/>' for d in re.findall(r'<path d="([^"]+)"', svg))
(app / "word.svg").write_text(f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="{box}"><title>Mascut</title><g transform="{turn}">{paths}</g></svg>\n')

fit(mark, 160, 160).save(app / "mark.webp", quality=90, method=6)
fit(mark, 512, 512).save(brand / "mark.png", optimize=True)

# Both together, with the spacing of the original, on a clear background.
small = fit(mark, 400, 400)
k = small.height / (mrows[-1] - mrows[0] + 1)
size = (round(word.width * k), round(word.height * k))
for name, colour in (("logo.png", "#000000"), ("logo-dark.png", "#ffffff")):
    with tempfile.TemporaryDirectory() as t:
        Path(f"{t}/w.svg").write_text((app / "word.svg").read_text().replace("<g ", f'<g fill="{colour}" ', 1))
        subprocess.run(["magick", "-background", "none", "-density", "72", f"{t}/w.svg", "-resize", f"{size[0]}x{size[1]}!", f"PNG32:{t}/w.png"], check=True)
        text = Image.open(f"{t}/w.png").convert("RGBA")
    x = round((right[0] - 2 - left[0]) * k)
    top = min(rows[0] - 2, mrows[0])
    out = Image.new("RGBA", (x + text.width, round((max(rows[-1] + 3, mrows[-1] + 1) - top) * k)))
    out.alpha_composite(small, (0, round((mrows[0] - top) * k)))
    out.alpha_composite(text, (x, round((rows[0] - 2 - top) * k)))
    fit(out, 1200, 1200).save(brand / name, optimize=True)


# The app icon: a light tile, because the dark mark would drown on a dark taskbar.
def icon(s, fill=0.78, margin=0.04):
    n = 4 * s
    im, m = Image.new("RGBA", (n, n)), round(n * margin)
    ImageDraw.Draw(im).rounded_rectangle((m, m, n - m - 1, n - m - 1), round(n * 0.22), fill="#f6f4ef")
    inner = fit(mark, (n - 2 * m) * fill, (n - 2 * m) * fill)
    im.alpha_composite(inner, ((n - inner.width) // 2, (n - inner.height) // 2))
    im = im.resize((s, s), Image.LANCZOS)
    return im.filter(ImageFilter.UnsharpMask(0.6, 60, 0)) if s <= 48 else im


icon(1024).save(root / "gui/build/appicon.png", optimize=True)
sizes = [16, 20, 24, 32, 40, 48, 64, 128, 256]
icons = [icon(s, 0.9, 0) if s <= 32 else icon(s) for s in sizes]
icons[-1].save(root / "gui/build/windows/icon.ico", sizes=[(s, s) for s in sizes], append_images=icons[:-1])

# The left side of the Windows installer.
side = Image.new("RGB", (164, 314), "#f6f4ef")
m = fit(mark, 128, 150)
side.paste(m, ((164 - m.width) // 2, 60), m)
with tempfile.TemporaryDirectory() as t:
    subprocess.run(["magick", "-background", "none", "-density", "72", str(app / "word.svg"), "-resize", "118x", f"PNG32:{t}/w.png"], check=True)
    w = Image.open(f"{t}/w.png").convert("RGBA")
side.paste(w, ((164 - w.width) // 2, 236), w)
side.save(root / "gui/build/windows/installer/left.bmp")
