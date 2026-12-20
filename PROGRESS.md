# Progress

## M0: Spike (done, 2026-12-21)

- Hand-built a HyperFrames 0.10.57 composition: espeak-ng narration (18.1 s), Whisper base.en word captions (51 words), Pip mascot with loudness-driven talk/idle swaps, blinks and bounce.
- `hyperframes lint`: 0 errors and 20 warnings. The warnings fed into the compiler design: stable ids, sub-compositions for the mascot and captions, `immediateRender:false`.
- Render: 1080x1920, 18.1 s, audio present, 1.4 MB, rendered in 6.6 s (draft quality).
- Frames checked at 3.0 s and 9.3 s: captions readable with the active word highlighted, and the mouth opens while talking.
- Loudness: -17.4 LUFS integrated, LRA 1.8. It should be normalised to about -14 LUFS for Shorts/Reels (→ `mascut audio`).
- Problems found: Whisper misheard "borrow" as "moral" (→ decision 7), and the caption band nearly touches the mascot (→ decision 12).
- Verdict: HyperFrames passes the spike. No fallback needed.
