# Mascut: summary (2026-12-21)

## What works (verified on this machine: Fedora 44, CPU only)

- **One command, voice + script → checked MP4.** `mascut make` handles transcription (local whisper.cpp), alignment, beats, compile, render and the check, in about 12 s for a 16 s vertical short. Output: 1080×1920, -13.7 LUFS, -1.1 dBTP, with a contact sheet of one frame per beat. Landscape 1920×1080 also works.
- **Word-timed captions.** Script spelling with Whisper timing, so a misheard word ("moral" for "borrow") never reaches the screen. Two caption styles (pop, boxed).
- **Scenes.** Title, keyword, emoji, code (syntax-coloured, fitted to width, line reveal and highlight), image, clip and screen recording. Label and emoji overlays.
- **Validator.** Pacing, the hook, keyword length, code length, clip caps, commentary required on third-party clips, licence checks. Unverified media is an error in final renders unless you allow it. NC/ND licences raise warnings.
- **Assets with provenance.** Local library; Openverse and Wikimedia live-tested without keys; Pexels, Pixabay, Unsplash and Giphy behind env keys; your own files; URLs you paste (via yt-dlp, tagged `unverified, user-supplied`). Renders use only cached files. `credits.md` is generated.
- **Skill pack and learning loop.** `mascut skill install` writes SKILL.md, a style guide, the plan schema, lessons and examples. `mascut learn` diffs the agent's draft against your final, proposes lessons, and writes only what you approve, then commits to git. A lesson approved 3 times is proposed for SKILL.md. Golden examples act as regression tests.
- **Audio.** `mascut audio` cleans narration to -14 LUFS. `mascut voice` covers espeak (free) and ElevenLabs (asks before spending).
- **Thumbnails.**
- **Themes.** 8 themes (all four Catppuccin flavours, Gruvbox, Nord, Tokyo Night, Rose Pine), each passing a WCAG AA test.
- **Desktop app** (Wails v2 + React, Geist, Phosphor, pnpm, Biome). Project overview, caption picker (writes plan.json), lessons review, and an app theme switcher with live previews (the window background follows the theme).
- **Tests.** `make check` passes: gofmt, vet, Go tests for every package (validator, compiler golden files, diff and lessons, alignment, assets with fake HTTP, audio, GUI service), plus Biome.

## What doesn't, or wasn't tested

- Pexels, Pixabay, Unsplash and Giphy were not called live (no keys). ElevenLabs was not called (paid, no key). yt-dlp was not run on a URL, because only you may supply URLs.
- Espeak narration lands at about -15.3 LUFS on very spiky input, inside the check's window but not exactly -14.
- In the GUI, the native window launched and the screens were checked in a browser with real data. I did not click through the folder dialog or the Preview button by hand.
- No mascot (postponed by your call), no Tenor, no in-app timeline (HyperFrames Studio does preview and editing).

## How to run

See README.md. In short: `make build`, `mascut skill install videos`, then `mascut make narration.wav script.txt`. Desktop app: `make gui`.

## Skill pack contents (`.claude/skills/mascut-video/`)

`SKILL.md` (workflow: script → voice → plan → assets → validate → freeze → render → learn; rules; learned rules section), `references/style-guide.md`, `references/plan-schema.md`, `references/lessons.md` (approved lessons with counts), `examples/*.json` (golden plans). CLAUDE.md and AGENTS.md point Claude Code and Codex at it.

## Deviations from the brief

All 26 are in DECISIONS.md. The main ones:
- HyperFrames instead of Remotion (licence cost for teams).
- A stdlib CLI instead of Cobra.
- Wails v2 instead of v3 (v3 needs GTK4).
- Mascot postponed.
- Geist in the GUI, with video fonts set per plan.
- Openverse added.
- Giphy content is always treated as unverified.
- pnpm for the frontend.

## Risks

- **Copyright and fair use.** Third-party clips need commentary, and the validator enforces it. Content ID and strikes are still possible. Giphy and user URLs are never verified.
- **Provider terms.** Unsplash and Giphy attribution and API rules; yt-dlp may break site ToS. Read each before publishing commercially.
- **AI terms.** A Claude or Codex subscription is for personal use. If Mascut becomes a product, move to the API and check the commercial terms.
- **Engine.** HyperFrames is young; the version is pinned, and the plan JSON is engine-neutral so the renderer can be swapped.
- **GSAP licence** (vendored, free standard licence). Check it if this ships as a paid product.

## Next three things

1. Make one real video with your own voice and an agent, then run `mascut learn` on your edits. That's where the skill pack earns its keep.
2. Add API keys for Unsplash or Pexels and Giphy in `.env` and test those providers live (a few free calls).
3. Mascot support (the optional overlay layer is designed in PLAN.md), plus more caption styles and music ducking.

## Current editor direction

The desktop app has its own Studio timeline and program monitor. It uses Geist, supports local media import and placement, and aligns manual and CLI edits through a common project format. Chrome and FFmpeg produce the default MP4 export. Manual caption changes and agent proposals are available from the desktop app. See `PROGRESS.md` for what was tested and `PLAN.md` for the remaining desktop work.
