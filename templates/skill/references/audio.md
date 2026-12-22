# Audio

## Voice
- **Delivery:** about 210 wpm, deadpan, with no pause over 0.35 s. Trim breaths.
- **Loudness:** `mascut voice` and imports normalise to -14 LUFS, true peak ≤ -1 dBTP.
- **The robot voice** (`mascut voice --engine espeak`) is for checking timing only. A real voice is the human's job (record or import in the editor). Ask first before ElevenLabs, because it costs money.

## Music
Mascut has no sound effects: only voice and music.

`audio.music` is an optional asset id. It is mixed about 17 dB under the voice and ducked further while the voice speaks (a sidechain compressor). The final mix is normalised to -14 LUFS. Use only music the human owns or a royalty-free track.
