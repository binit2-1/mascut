# The format: fast, meme-heavy tech explainers

Studied on 2026-12-21 from the first 60–90 s of five videos: Fireship (2 Code Reports, 1 vertical short) and bigboxSWE (2 videos). The notes describe editing patterns only. Never copy a channel's branding, intro card, logo or voice.

## Pacing
- A new visual every 1.5–3 s. In 45 frames sampled 2 s apart, almost no two in a row match.
- Talking-head time is close to zero. Narration runs over a stream of visuals.
- The cold open comes before any intro: a dramatic claim, then "In today's video…", then a short title card (under 1.5 s).

## Visual types, from most to least common
1. **Stock footage or a still, full bleed, with one bold phrase on it.** Heavy condensed display type (all caps for Fireship, lowercase rounded for bigboxSWE), a thick dark stroke, centred, at most 4 words.
2. **Reaction GIF or meme cut-in.** Full frame for under 1 s, or as a sticker over the current visual (an anime character over a Wikipedia page, a puppet over a calendar).
3. **Evidence screenshots.** A headline, tweet, HN post, Wikipedia paragraph or GitHub README, often in a pile of overlapping cards that slide in one by one. Often a highlighter mark on the key phrase or a hand-drawn arrow pointing at it.
4. **Name tags.** A red box with white condensed caps under a person's photo ("KEN THOMPSON").
5. **Big kinetic numbers and data.** A counter ticking up ("1971-01-01 00:00:04"), a progress bar filling and turning red, a monospace label.
6. **Code.** A short snippet (≤ 8 lines) on dark, often beside a reaction image. It is rarely full screen for long.
7. **Then/Now and side by side.** The screen splits into two halves with labels.
8. **Logo stings.** A language or company logo, centred, with a quoted word under it ("disliked").

## Motion
- Hard cuts, with no crossfades.
- Punch-in: a slow 100→110 % zoom on stills (Ken Burns), and quick zoom-blur whips between screenshots.
- Pop-in: text and stickers scale from 80 % to 100 % in about 150 ms, sometimes tilted ±8°.
- Sticker shake or wiggle for emphasis.

## Captions
- Shorts (9:16) use keyword captions: 1–4 words at a time, mid-screen, huge.
- Landscape videos show no running captions. On-screen text is a hand-picked phrase, not a transcript.

## Layout
- 16:9: full-bleed media. Text is centred or in the top third, inside 5 % safe margins.
- 9:16: the stage fills the frame, and keywords sit in the middle third, above the platform UI zone at the bottom.
- Backgrounds are near-black (#111) with one accent colour (red for Fireship). Everything else comes from the theme.

## Audio
- Narration is fast (about 180–200 wpm) and dry, with a joke every 10–15 s.
- Quiet background music. Short sound-effect hits on meme cut-ins (whoosh, record scratch, bonk).

## What Mascut needs for this
- Scenes: `media` (full bleed with a phrase and an optional zoom), `stack` (screenshots piling up), `split` (then/now), `counter`, and `logo`. The existing `title`, `keyword`, `code`, `image` and `clip` scenes stay.
- Overlays: `sticker` (a GIF or image at a position, with pop-in and wiggle), `nametag`, `arrow`, `highlight`, and `sfx`.
- Motion options on any scene: `zoom` (`in`, `out`, `whip`) and `tilt`.
