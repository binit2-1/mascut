# Progress

## M0: Spike (done, 2026-12-21)

- Hand-built a HyperFrames 0.10.57 composition: espeak-ng narration (18.1 s), Whisper base.en word captions (51 words), Pip mascot with loudness-driven talk/idle swaps, blinks and bounce.
- `hyperframes lint`: 0 errors and 20 warnings. The warnings fed into the compiler design: stable ids, sub-compositions for the mascot and captions, `immediateRender:false`.
- Render: 1080x1920, 18.1 s, audio present, 1.4 MB, rendered in 6.6 s (draft quality).
- Frames checked at 3.0 s and 9.3 s: captions readable with the active word highlighted, and the mouth opens while talking.
- Loudness: -17.4 LUFS integrated, LRA 1.8. It should be normalised to about -14 LUFS for Shorts/Reels (→ `mascut audio`).
- Problems found: Whisper misheard "borrow" as "moral" (→ decision 7), and the caption band nearly touches the mascot (→ decision 12).
- Verdict: HyperFrames passes the spike. No fallback needed.

## M1 + M2: `mascut make`, plan, validator, compiler (done, 2026-12-21)

- `mascut make testdata/demo/narration.wav testdata/demo/script.txt` ran end to end in 12 s: transcribe → plan → sync → validate → build → render → check.
- Output: 1080x1920, 16.2 s, -13.7 LUFS integrated, -1.1 dBTP peak. `check` passed.
- The HyperFrames `lint` of a generated build: 0 errors, 0 warnings.
- I looked at the frames of every scene type: title, keyword, emoji, code (line reveal + highlight), overlay label. Captions are readable, the active word is highlighted, and "borrow" is now spelled right thanks to script alignment.
- Fixed while checking: neighbouring words collapsed around the highlighted word (stroke + scale) → real spaces + small margin + 1.06 scale. Code text was too small → sized to fit the longest line (44 px max).
- Tests: plan, align, captions, validate, compile (golden HTML, determinism, escaping, no hotlinks, custom fonts) and the build writer (hand-edit protection with backup).

## M3: Asset library and provenance (done, 2026-12-21)

- Live: `assets search openverse|wikimedia` works without keys. I added a Wikimedia SVG (CC BY 4.0) and an own screen recording (trimmed 1–4 s) and rendered both as scenes.
- Credits are generated in `renders/credits.md`, and provenance is copied into plan.assets automatically.
- Openverse search is limited to licenses that allow commercial use and modification. The validator warns on NC/ND.
- Not tested live (no keys on this machine): Giphy, Unsplash, Pexels, Pixabay. Their response parsing is covered by unit tests with a fake server (Giphy, Openverse). yt-dlp download of a URL is not tested live, because I only download URLs that you supply.
- Fixed while checking: small SVGs rendered tiny → images now fill the stage with `object-fit: contain`.
