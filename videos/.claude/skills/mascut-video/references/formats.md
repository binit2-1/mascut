# Formats and safe zones

| format | size | for | captions by default |
|---|---|---|---|
| `landscape` | 1920×1080 | YouTube videos | off |
| `vertical` | 1080×1920 | Shorts, Reels, TikTok | on (word chunks) |
| `portrait` | 1080×1350 | Instagram feed | on |
| `square` | 1080×1080 | feed, LinkedIn | on |

Switch the format in the editor's size menu, or set `"format"` in plan.json. Layout and positions are in % of the frame, so a plan reflows, but always re-check the contact sheet after switching.

## 16:9
- **Content margin:** keep text and stickers 5 % in from the edges.
- **Name tags:** they sit bottom-left; keep faces out of that corner.

## 9:16 (the band layout)
- **Footage:** 16:9 footage becomes a full-width band in the middle (y 30–58 %) over a blurred, darkened copy of itself. The renderer does this automatically for landscape media in a vertical video.
- **Top 10 %:** keep it empty (platform UI).
- **Bottom 24 %:** keep it empty (captions and platform UI). Captions sit at y ≈ 71 %.
- **Right rail** (x > 89 %, y > 47 %): keep it empty (like and share buttons).
- **Stickers:** put them above the band (y 12–22 %) or just below it (y 60–66 %).
- **First frame:** never black. Open on a picture with the first words as a big sticker.
- **Ending:** end on a payoff line, or a loop back to the first frame.

## 4:5 and 1:1
These are like 9:16 but shorter. Media fills the frame (cropped to centre) and captions sit at y ≈ 78 %.
