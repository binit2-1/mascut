# Motion

The renderer animates every built-in type for you. These are its defaults, which you can tune per shot. Write a custom GSAP scene only when no built-in type can show the idea.

## Built-in motion (matches the study)

| Effect | How | Values |
|---|---|---|
| Push-in on stills and footage | `zoom: "push"` (default) | 100→108 % over the shot, linear |
| Punch-in on a word | `zoom: "punch", "zoomAt": 1.2` | 100→118 % in 0.18 s, `power3.out` |
| Go to the clicks of a recording | automatic, or `camera` points | 100→180 % in 1.5 s, there just after the click; 1.2 s across to the next one; out in 1 s before a long wait |
| Element pop (stickers, cards, name tags) | automatic | from 0.6 scale, `back.out(2.2)`, 0.22 s, ±4° tilt |
| Slide-in (cutouts, cards, name tags) | `enter` | 0.25 s, `power3.out`, from just off-frame |
| Glitch cut | `transition: "glitch"` | 3 frames: RGB split 10–26 px, 6–9 horizontal bands shifted up to ±12 % |
| Bulge pop | `transition: "bulge"` | the new shot scales 0.2→1 with a rounded mask, 0.3 s, `back.out(1.6)` |
| Wipe | `transition: "wipe"` | a diagonal black or white bar, 0.25 s |
| Smear | `transition: "smear"` | horizontal motion blur plus skew, 0.35 s |
| Flash | `transition: "flash"` | white, 2 frames |
| Counter roll | `counter` | `power2.out` from `from` to `to` over 70 % of the shot |
| Diagram build | each item's `at` | fade and scale from 0.85 in 0.25 s; arrows draw in 0.3 s |
| Highlighter | `cards[].mark` | yellow sweep left to right, 0.4 s per phrase |

How to place a camera, how close and how fast: `recordings.md`.

**Guidelines:**
- **Pacing effects:** use one effect transition in about 5 cuts. More than that feels cheap.
- **Easing:** motion is snappy, never floaty. Use `out` eases for entrances; use `in` only for exits, which are rare because things are mostly cut away, not animated out.
- **Motion budget:** never animate two big things at once. A pop draws the eye, so give it 0.3 s before the next pop.

## Custom scenes (only when needed)
The rules for a custom GSAP scene:
- **Timeline:** build one paused timeline. The renderer seeks it frame by frame. Never use `setTimeout`, `requestAnimationFrame`, `Date.now()` or real randomness; use a seeded random.
- **Colours and fonts:** use only the theme colours (CSS variables) and the loaded fonts.
- **Layout:** lay out in % of the stage so every format works.
- **Easing:** use the eases in the table above. Durations are 0.15–0.4 s for UI, up to the whole shot for builds.
- **Scope:** keep it under about 80 lines. If it grows, it probably wants to be a `diagram` or `counter`.
