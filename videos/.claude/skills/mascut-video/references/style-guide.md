# Mascut style guide (Fireship-style explainers)

## Voice and script
- Voiceover first: the timeline is built from narration beats, and a beat is one sentence.
- Sentences are short (under 14 words): punchy, a little irreverent, technically precise.
- **Hook (beat 1, ≤ 3.5 s):** a bold claim, a surprising fact or a question. No greetings, no "in this video".
- **First 60 seconds:** the fastest pacing in the video (beats ≤ 4 s). The setup gets the most editing effort.
- Structure: hook → what it is → why it exists → how it works (code) → gotcha → punchline.
- End on a joke or a one-line takeaway, not "like and subscribe".

## Visuals (one idea per beat)
- `keyword`: the default. At most 3 words, ALL CAPS, plus an optional emoji. Use it for claims and names.
- `title`: the opening or a section card only.
- `emoji`: reactions and emotions ("🤔 but how?", "💀", "🔥 fast").
- `code`: whenever you explain how. At most 8 lines, and only the lines that matter. Use `highlight` for the line you talk about. Code reveals line by line by default.
- `image`: logos, diagrams, people (licensed sources only).
- `clip`: memes and reaction GIFs (Giphy) or short clips. Keep them under 5 s, with commentary over them, as a punchline and not filler.
- `screen`: the human's own screen recordings for demos.
- Overlays: a `label` sticker for jokes or asides ("not a bug, a feature"), or an `emoji` pop on a strong word.
- Vary visuals: never three beats in a row of the same type, except code walkthroughs.
- Contrast: avoid dark logos on dark themes. Pick a light variant or use a keyword card.

## Pacing rules (the validator enforces them)
- Each visual stays 1–5 s on screen. Split longer sentences into two beats or add a visual change.
- Pauses are short: tighten the narration rather than holding a visual on silence.
- Review before the final render: run `mascut render` (draft), look at the contact sheet, then `--quality final`.

## Media and legal
- Licensed sources first: Openverse, Wikimedia, Pexels, Pixabay, Unsplash. Then Giphy for memes (unverified).
- Every asset carries provenance (Mascut records it), and credits go in the video description (`renders/credits.md`).
- Avoid NC (non-commercial) and ND (no-derivatives) licenses: this is a company channel.
- No full songs, no long movie scenes, no third-party audio unless the human decides.
