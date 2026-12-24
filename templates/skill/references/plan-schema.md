# plan.json

```jsonc
{
  "version": 2,
  "title": "Rust in 20 seconds",
  "format": "landscape",          // landscape 1920x1080 | vertical 1080x1920 | portrait 1080x1350 | square 1080x1080
  "theme": "newsroom",            // `mascut themes`; newsroom = near-black with red and yellow accents
  "captions": { "enabled": false, "style": "pop", "wordsPerLine": 3 },   // default: off for landscape, on for vertical
  "audio": {
    "narration": "audio/narration.wav",
    "transcript": "audio/transcript.json",
    "music": ""                  // optional asset id; ducked under the voice automatically
  },
  "beats": [ /* below */ ],
  "assets": { /* provenance per asset id, filled by `mascut assets use` */ }
}
```

`"ownOnly": true` means that nothing in the video may come from the internet. The check refuses such files, quoted
headlines and posts. Draw the idea instead, or ask the person for a file of their own.

## Beat (one narrated sentence)

```jsonc
{
  "id": "b03",
  "text": "Ken Thompson and Dennis Ritchie had to teach Unix what time it was.",
  "start": 12.4, "end": 15.9,     // from `mascut plan sync`; never edit unless "locked": true
  "locked": false,                // true = hand-timed in the editor; sync keeps these times
  "visual": { "type": "image", "asset": "ken-dennis-pdp11", "zoom": "push" },
  "shots": [                      // more cuts inside this beat, `at` = seconds into the beat
    { "at": 1.8, "visual": { "type": "footage", "asset": "pdp11-tape", "transition": "glitch" } }
  ],
  "overlays": [
    { "type": "nametag", "text": "KEN THOMPSON", "at": 0.2 },
    { "type": "sticker", "text": "1971", "style": "pixel", "x": 82, "y": 18, "at": 0.6 }
  ],
  "sounds": [                     // optional, few: see audio.md
    { "at": 2.4, "asset": "sfx-buzzer", "gain": 0.35, "dur": 0.6, "hush": 0 }
  ],
  "voices": 3,                    // only written by `mascut voice --line b33 --shout 3`: never set it yourself, the sound would not change
  "commentary": false,            // true when the narration talks over a third-party clip
  "notes": "free text"
}
```

## Visual types (`visual` and every `shots[].visual`)

| type | fields | use for |
|---|---|---|
| `kinetic` | `text` (≤ 5 words), `font`: comic \| condensed \| pixel | Cold-open words on black ("YESTERDAY...") |
| `title` | `text`, `subtitle` (a date) | Your show's title card, once |
| `footage` | `asset` (video), `trim` [from, to], `muted` (default true) | Real footage of the thing being said |
| `image` | `asset` | Photos, screenshots, comics |
| `clip` | `asset`, `trim`, `muted` | Full-frame meme or reaction cut-in (0.5–1.5 s) |
| `cutout` | `asset` (transparent PNG/WebM), `bg` (optional asset behind it), `enter`: left \| right \| bottom \| pop | A person, product or meme walking over a scene |
| `cards` | `cards`: [Card…] (1–4), each with its own `at` | Tweets, headlines and doc highlights stacking up |
| `diagram` | `title`, `items`: [Item…], `arrows`: [Arrow…] | The one long "how it works" build |
| `counter` | `text` (label), `from`, `to`, `decimals`, `prefix`, `suffix` | Numbers that roll ("95,415 VERTICES") |
| `logo` | `asset` (from `mascut assets logo`), `text` (name), `vs` (second logo asset) | Product or company stings and X-vs-Y |
| `code` | `code`, `lang`, `highlight` [lines], `reveal`: lines \| all | ≤ 8 lines, one highlighted |
| `keyword` | `text` (≤ 3 words), `emoji` | Fallback only; prefer a real picture |
| `emoji` | `emoji`, `text` | Fallback only |
| `plain` | – | An empty black stage. Put 2–5 `image`, `text` and `sticker` overlays on it (`collage.md`) |
| `screen` | `asset`, `trim` | The human's own screen recording |

`image`, `footage`, `clip` and `screen` can go close: **`focusX`**, **`focusY`** (the point that matters, in % of the picture from the left and the top) and **`closer`** (1 to 6, how many times bigger). With any of them the picture fills the frame. Use them for a tall or crowded screenshot, on the part the words are about.

Fields every visual takes:
- **`zoom`:** one of the following.
  - `push`: a slow 100→108 % push; the default for image, footage and cutout.
  - `punch`: a fast 100→118 % at `zoomAt` seconds.
  - `out`;
  - `clicks`: the camera goes softly from click to click of a recording. Recordings with clicks do this by themselves in `screen`, `clip` and `footage` shots; `none` switches it off.
- **`camera`:** your own way through the picture, instead of `zoom`: `[{"at":1.2,"x":30,"y":40,"closer":1.8},{"at":4,"x":50,"y":50,"closer":1}]`. At `at` seconds into the shot the camera has arrived, looking at `x`, `y` (% of the frame), `closer` times as big (1 is everything, 1.5 to 2.2 is usual). It sets off about 1.5 s before; `dur` changes that.
- **`transition`:** how this shot cuts in. One of `cut` (default), `glitch`, `bulge`, `wipe`, `smear` or `flash`. Use an effect on about 1 cut in 5.

**Card:**

```jsonc
{ "style": "tweet",    "name": "Theo", "handle": "@t3dotgg", "avatar": "theo-avatar", "text": "…", "stats": true, "at": 0 }
{ "style": "headline", "outlet": "REUTERS", "title": "Nvidia halts China shipments…", "text": "dek line", "at": 0.8 }
{ "style": "doc",      "title": "Wikipedia: Year 2038 problem", "text": "paragraph…", "mark": ["phrase to highlight"], "at": 1.6 }
```

Avatars and footage of real people must be real photos of them. Never invent a post and attribute it to a real person.

**Diagram:**

```jsonc
"items":  [ { "id": "data", "text": "YOUR DATA", "x": 12, "y": 45, "w": 18, "h": 25, "color": "green", "kind": "box", "at": 0.0 },
            { "id": "gpu",  "text": "GPU",       "x": 70, "y": 45, "w": 18, "h": 25, "color": "cyan",  "kind": "box", "at": 0.6 } ],
"arrows": [ { "from": "data", "to": "gpu", "at": 1.4, "color": "white" } ]
```

- Positions are the % of the frame where the item's centre sits.
- `kind`: `box` (outlined box with a label), `grid` (a box filled with coloured cells), `label` (text only).
- Colours: `red`, `green`, `cyan`, `purple`, `orange`, `yellow`, `cream`, `white`.
- `at`: when the item appears, in seconds from the shot's start. A diagram needs a new item or arrow every 1–1.5 s.

## Overlays (on top of whatever shot is showing)

Common fields:
- `at`: seconds into the beat;
- `dur`: seconds; the default is until the beat ends;
- `x`, `y`: % of the frame, measured to the centre;
- `rot`: degrees;
- `scale`: for `image`, its width as a % of the frame; for `sticker`, `label`, `emoji` and `pointer`, its size in % (100 = normal).

How it moves (`image` and `text`; `sticker` takes `move` and `exit`):
- `enter`: pop (default), left, right, top, bottom, drop (falls and bounces), slam (from huge), spin, fade, none;
- `move`: float, bob, wiggle, shake, spin or grow while it is there. Leave it out for GIFs;
- `exit`: pop, left, right, top, bottom or fade, just before it ends. Empty = cut away.

| type | fields | look |
|---|---|---|
| `sticker` | `text`, `style`: red \| yellow \| stamp \| comic \| pixel \| starburst \| price \| white | Bold text sticker with an overshoot pop |
| `text` | `text`, `x`, `y`, `size` (px on a 1080-wide frame), `w` (wrap width %), `weight`, `align`, `color`, `outline`, `fill`, `rot`, `typeface`, `enter` (none, pop, fade, left, right, bottom) | Free text anywhere, no box unless `fill` is set |
| `nametag` | `text` | Red block, white condensed caps, bottom-left |
| `arrow` | `x`, `y` (tail), `tx`, `ty` (head), `color` | Hand-drawn curved arrow that draws itself |
| `pointer` | `x`, `y`, `text` (emoji, default 👉) | Pointing hand that nudges toward a spot |
| `image` | `asset`, `x`, `y`, `scale`, `rot`, `style`: bw \| outline \| glow \| soft, `enter`, `move`, `exit` | A cutout, GIF sticker, moving character or photo over the shot |
| `emoji` | `text` | A big emoji pop |
| `label` | `text` | The old white label (prefer `sticker`) |
| `character` | `asset`, `face` (brows, eyes, gaze, mouth, mark; see `character.md`), `mood`: explaining \| open \| pointing \| idea \| happy \| excited \| thinking \| unsure \| worried \| surprised \| sad \| angry \| neutral \| proud \| disappointed \| crying \| tired, `x`, `y`, `scale` (width in %), `flip`, `enter`, `exit` | The project's own talking figure, only when it has one (`character.md`). Its mouth follows the narration. Two in a row with the same asset swap mood in place |

## Assets
Reference media by id. `mascut assets use <id> <dir>` copies its provenance into `plan.assets`, and `credits.md` lists every source at render.

### Background

`background` is what shows behind every shot that leaves the stage empty: `{"color": "#000000"}`, or
`{"asset": "id", "dim": 0.3}` for a picture or looping video, made darker by `dim` (0 to 0.9). Omit it for
the usual tinted grid. A visual's `backdrop` takes the same value for that shot only; `{"color": "grid"}`
brings the grid back there. On a light background the words on it turn dark by themselves.

### Manual caption and audio adjustments

- `captions.words` is an optional array of `{text, start, end}` entries in video seconds. It overrides
  automatic caption words in preview and export. Omit it to use aligned narration captions.
- `captions.style`: `pop` (white, thick dark edge), `boxed` (on a box) or `chunky` (one cream word at a time in rounded capitals, the look of
  fast tech Shorts). `chunky` brings its own face; use `"typeface":"chunky"`, color `#f6f1d9` on labels so that they match, and
  `fill` `#ee1c3a` with color `#0e0c0d` for one title box. Dark plain background: `#0e0c0d`.
- `sounds` of a beat are sound effects: `at` in seconds from the start of the beat, an audio `asset`, `gain` 0 to 1 (0.35 when left
  out), `dur` to cut it short, `hush` for how long the music stops from there (also without an asset). Add them with
  `mascut sound add`, which copies the file into the project and finds the time of a word.
- `audio.narrationGain` and `audio.musicGain` are optional linear gains from
  0 (mute) to 1. Omit them to use the default mix.

### Project typefaces

`fonts.library` maps a stable key to a `{family, file}` entry. `visual.typeface`, `overlay.typeface`
and `captions.typeface` select one of these keys or a bundled face such as `geist`, `geist-mono`,
`condensed`, `comic`, `comic2`, `chunky`, or `pixel`. The existing kinetic `font` field still controls its
default lettering preset when no explicit typeface is set.
