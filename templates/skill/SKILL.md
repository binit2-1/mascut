---
name: mascut-video
description: Make a Fireship-style explainer video with the mascut CLI from a topic, script or rough recording. Use when asked to make, draft, edit, or render a mascut video, a short/reel explainer, or to work on plan.json in a mascut project.
---

# Mascut video

You draft the video, the human edits it, and `mascut learn` turns their corrections into lessons. Always follow
`references/style-guide.md` and `references/lessons.md`. Lessons override the style guide.
`references/format.md` describes the target format (pacing, scene and overlay types) studied from reference videos.

## Workflow

1. `mascut new <dir> --title "<title>" [--format vertical|landscape]`
2. Write `<dir>/script.txt`: voiceover first. Short sentences, one idea each, and a hook in the first sentence (see style guide). If the human gave you a rough recording, transcribe it (`mascut transcribe`) and tighten it into a script.
3. Narration: the human records `audio/narration.wav`, or runs `mascut voice <dir>` (ElevenLabs costs money, so ask first). Then run `mascut audio audio/narration.wav -o audio/narration.wav` to normalise it.
4. `mascut plan init <dir>`, then `mascut transcribe <dir>`, then `mascut plan sync <dir>`.
5. Replace every placeholder visual in `plan.json` with a real one (schema: `references/plan-schema.md`). Change only `visual`, `overlays`, `notes` and `commentary`. Never edit `start`/`end` by hand; re-run `plan sync`.
6. Media: search licensed sources first (`mascut assets search openverse|wikimedia|pexels|unsplash|giphy <query>`), then `mascut assets add <ref> --id <name>`. Never find or download URLs yourself: arbitrary URLs come only from the human.
7. `mascut plan validate <dir>`: fix every error, and fix or justify every warning.
8. `mascut plan freeze <dir>`: this saves your draft for the learning loop. Do it before the human starts editing.
9. `mascut render <dir>` (draft), then look at `renders/contact-sheet.png` and report anything off. `mascut preview <dir>` opens Studio for the human.
10. After the human's edits: `mascut learn <dir>`. The human approves each lesson. Never edit `lessons.md` or this file yourself.

## Hard rules

- `plan.json` is the source of truth. Never edit `build/`.
- Each visual lasts 1–5 s, and the first beat lands within 3.5 s.
- Every third-party clip needs the narrator's commentary over it (`"commentary": true`) and stays under 5 s.
- Using unverified assets (`--allow-unverified`) is always the human's explicit decision.
- Never publish or post anything. Never print or ask for API keys: they live in env vars.
