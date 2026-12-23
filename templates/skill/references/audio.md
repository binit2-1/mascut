# Audio

## Voice
- **Delivery:** about 210 wpm, deadpan, with no pause over 0.35 s. Trim breaths.
- **Loudness:** `mascut voice` and imports normalise to -14 LUFS, true peak ≤ -1 dBTP.
- **The free voice** (`mascut voice`, engine `local`) runs on this computer and is good enough to publish. `--lang hi` reads Hindi. `mascut voice --list` shows the voices; choose one with `--voice-id`.
- **ElevenLabs and Sarvam** (`--engine elevenlabs`, `--engine sarvam`) cost money. Ask first, and never pass `--yes` on your own.
  "Use my voice": `mascut voice --list --engine sarvam` shows the voices the human cloned at Sarvam first, marked "your voice"; pass that id as `--voice-id`.
- **The robot voice** (`--engine espeak`) is for checking timing only.

## Music
Mascut has no sound effects: only voice and music.

`audio.music` is an optional asset id. It is mixed about 17 dB under the voice and ducked further while the voice speaks (a sidechain compressor). The final mix is normalised to -14 LUFS. Use only music the human owns or a royalty-free track.
