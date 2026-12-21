# Audio

## Voice
- **Delivery:** about 210 wpm, deadpan, with no pause over 0.35 s. Trim breaths.
- **Loudness:** `mascut voice` and imports normalise to -14 LUFS, true peak ≤ -1 dBTP.
- **The robot voice** (`mascut voice --engine espeak`) is for checking timing only. A real voice is the human's job (record or import in the editor). Ask first before ElevenLabs, because it costs money.

## Sound effects (`beat.sfx`)
The bundled sounds were made by Mascut, so there are no licence issues. With `audio.autoSfx: true` (the default):
- every effect transition gets a `whoosh` (a `glitch` transition gets `glitch`);
- every sticker, name tag and image overlay gets a `pop`.

Add these by hand where they fit:

| Sound | Where |
|---|---|
| `boom` | the big reveal, a number that matters |
| `ding` | a correct answer, "and it works" |
| `scratch` | a hard left-turn joke, "wait, what?" |
| `click` / `typing` | a code or terminal shot appearing |
| `cash` | prices, money, revenue |
| `riser` | the 0.5 s before a title card or a reveal |

Keep it sparse: at most 1 hand-placed sound every 3–4 s, and never on top of a key word.

## Music
`audio.music` is an optional asset id. It is mixed about 17 dB under the voice and ducked further while the voice speaks (a sidechain compressor). The final mix is normalised to -14 LUFS. Use only music the human owns or a royalty-free track.
