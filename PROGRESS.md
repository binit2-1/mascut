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

## M4: Skill pack (done, 2026-12-21)

- `mascut skill install ws` writes `.claude/skills/mascut-video/` (SKILL.md, references/style-guide.md, plan-schema.md, lessons.md, examples/rust-ownership.json) plus CLAUDE.md and AGENTS.md, then git-inits and commits the workspace.
- A second install keeps every existing file. `--upgrade` refreshes only the style guide and schema, never lessons, SKILL.md or examples (tested).
- `mascut golden ws`: the example validates and compiles (0 warnings).

## M5: Learning loop (done, 2026-12-21)

- Live run on the demo: I froze the draft, made 3 human-style edits (hook image→keyword, shorter keyword, added an overlay), then ran `mascut learn` in a real pseudo-terminal. It showed 3 changes and 3 lessons, each with a diff. I approved 2 and rejected 1, and saved a golden. lessons.md holds exactly the 2 approved lessons, and the workspace git has the commit "mascut learn rust: 2 lesson(s), 0 promotion(s), golden rust.json".
- Lessons approved 3 times are offered for promotion into SKILL.md (unit-tested). Re-running learn on the same draft/final pair is a no-op unless `--again`.
- `--propose --json` / `--apply keys` are there for agents and the GUI.
- Bug caught by tests: evidence for removed beats showed the visual type instead of the sentence. Fixed.

## M6: Audio, voice, scenes (done, 2026-12-21)

- `mascut audio`: highpass, optional denoise, optional pause tightening, de-esser, compressor + limiter, two-pass loudnorm. A clean synthetic tone lands within -14 ±1.5 (unit test). espeak's very peaky output reaches -14.4 to -15.3 LUFS. That's inside the check window, but I'm noting it.
- `mascut voice` with espeak works (free). ElevenLabs is implemented and unit-tested against a fake server (key redaction, request shape), but not called live: that spends credits, and no key is set.
- Code-reveal and typography scenes were built in M2. Landscape 1920x1080 render checked: the stage sits above a bottom caption band. Landscape code is bumped to 54 px.
- Extra: `mascut thumbnail` exports a frame.

## M7: Desktop GUI (done, 2026-12-21)

- Wails v2.17.4 + React 19 + Vite + TypeScript, Geist + Geist Mono, Phosphor icons, Biome (format + lint clean).
- `make gui` builds `gui/build/bin/mascut-gui` (9.4 MB). I launched it on this machine's Wayland desktop: the window opened and auto-reopened the demo project (screenshot checked).
- I checked the Style, Lessons and Settings screens in headless Chrome with bindings mocked from real `internal/gui` output, because I can't click inside a native Wayland window. That's how I found a crash: themes with no AA failures sent `null`, and the Style screen crashed. Fixed on both sides, with a test.
- 8 themes, all pass the WCAG AA test (Latte needed two colour swaps, decision 21).
- `internal/gui` tests: settings persist, style edits round-trip through plan.json, lessons are written only when approved.
- Not verified by hand: clicking through the native window (folder dialog, Preview button). These are covered only by the Go service tests.

## Final check (2026-12-21)

- README quick start run verbatim in a fresh folder: skill install → make → freeze → edit → validate → render → learn --propose → assets search → golden. All passed.
- Fixed during that run: Wikimedia search returned PDFs → non-visual files are filtered out.
- `make check`: gofmt, vet, all Go tests and the Biome check pass.

- Follow-up: the GUI theme switcher is for the app only (decision 27). Checked headlessly (Theme screen dark, Captions light) and in the native window launched in Catppuccin Latte: the background matches, with no dark flash.

## Fireship pass (2026-12-21)

- Study: three Code Report videos measured (median shot 2.0–2.6 s, ~210 wpm, glitch/bulge/smear on about 1 in 5 cuts); results in `templates/skill/references/fireship-study.md`.
- Skill pack rewritten (SKILL.md + 8 references), embedded and installed into every project.
- Renderer: kinetic, cutout, cards (tweet/headline/doc), diagram, counter, logo and footage shots; glitch, bulge, wipe, smear and flash transitions; push and punch zooms; stickers, name tags, arrows, pointers, image overlays; preview sound effects. Fixture of every type rendered and checked; two renders are identical frame for frame.
- Export: SFX cues mixed in, optional music bed ducked under the voice, loudness normalised to -14 LUFS.
- Asset tools: `assets logo | clip | shot | cutout | key` tested for real (Rust/C++/Go logos, a YouTube clip, the rust-lang.org page, a person cutout, a keyed green-screen clip that renders with transparency).
- Remake: `~/Downloads/rust-in-20-seconds-v2.mp4` (16 shots in 22 s, -14.9 LUFS). Project in `~/Videos/mascut/rust-in-20-seconds-v2`.
- Next: the hand-editable timeline in the editor (phase 6).

## Studio editor (2026-12-21, in progress; see PLAN.md section 15)

- Open project accepts a Mascut export (MP4 tagged with its project folder) or a plan.json.
- Edit engine: `plan.Apply` with move, trim, split, delete, insert, set (one field or several), edge; batches are all or nothing. Table tests for each.
- Editor: media panel, program monitor, Inspector, timeline with snapping to words/cuts/playhead, voice waveform, undo/redo, live reload of agent edits. Checked in headless Chrome against the Rust project: drag moved a sticker into the next beat and saved; selection opened the inspector.
- Agent tools: `mascut timeline [--at T] [--json]`, `mascut edit move|trim|split|delete|insert|set|edge|batch|undo`, `mascut frame --at …|--every N` (contact sheet). Tried on a copy of the Rust project: set, insert, move, batch, delete, two undos, bad field refused, 4-frame sheet in 1.7 s.
- Skill pack: new `references/editing.md`; SKILL.md, CLAUDE.md and AGENTS.md tell agents to edit with these tools after the first draft.
- Program monitor: click to select, drag overlays (centre snapping), resize handle, double-click text editing. Checked headlessly: a sticker moved to (32.2, 40.6), resized to 177 %, retitled.
- Premiere tools: V/C tools, Ctrl+K, multi-select, copy/cut/paste, Alt-drag duplicate, nudge, ↑/↓ cuts, J/K/L, markers (also `mascut edit mark|unmark`), track hide/mute, right-click menu. Checked headlessly: razor cut, two-item delete and paste, Alt-drag duplicate, marker.
- Fixed: the preview remounted on every frame (plan and doc were re-parsed each render), so Play stopped immediately. Playback now runs (2.5 s of real time = 2.5 s of video).
- Fixed: Play froze in the desktop app (Linux WebKitGTK cannot stream media from the wails:// scheme). Media now come from a loopback server and playback runs on the wall clock. Verified in Chrome; the native window is for you to confirm.
- Next: media panel (import, search tabs, drag to the timeline), then the agent chat.

## Professional editor checkpoint 1

- Commit `c9af0b9` adds the compact workspace, active-scene playback, local media import and placement, audio levels, edit revision checks, and draft/final cancellable exports.
- `make check` and the frontend TypeScript check passed. Native playback timing and export parity still require a fresh run.
- Corrected FFmpeg argument order when an export includes a music input.

## Professional editor checkpoint 2

- Added frame-based trim fields, caption word and timing corrections, cached preview proxies, media thumbnails, and the Agent proposal panel with first-draft and apply actions.
- Added regression tests for concurrent edits from the same revision and for generating an agent proposal without saving it. The provider test uses a fake executable.
- The Rust demo exported from Studio as 1920×1080 H.264 with AAC at 30 fps, 20.00 s and −14.3 LUFS. One comparison run took 22.55 s for Studio and 105.89 s for the HyperFrames fallback. HyperFrames reported two media readiness timeouts and produced −11.6 LUFS. Keep Studio as the default. This was a CLI workflow comparison, not a parity or repeatability benchmark.
- The initial native test exposed a playback reset during preview refreshes. The follow-up verification is recorded below.

## Professional editor verification

- Added optional rendered playhead frames to Codex and Claude Code proposals. The proposal preview includes the selected references, proposed actions and the project revision. Live authenticated provider sessions were not exercised.
- A separate Studio smoke export with a synthesized music bed succeeded at 1920×1080, 30 fps, H.264/AAC and 20.00 s. It measured −14.3 LUFS.
- Studio remains the default after the HyperFrames comparison. A repeated renderer benchmark with equivalent composition inputs, scrub and drag latency percentiles, and native audio-drift profiling remain open.
- Native Fedora/WebKitGTK smoke tests advanced the playhead by 1.4 s in 1.51 s on the Rust demo and 1.5 s in 1.52 s on the 60-second fixture. Adding a sticker during playback saved it while the playhead continued, and Undo restored the prior plan.
- Final verification passed with `make gui`, `make check`, and the frontend TypeScript check.

## Project font controls

- Inspector and Captions now offer bundled and imported font families. Add Font applies the selected TTF, OTF, WOFF, or WOFF2 file and copies it into the project.
- A regression test confirmed that preview and export resolve the project copy after the source file is removed. A Chrome frame comparison confirmed that assigning the imported face changes the rendered title. `make check`, TypeScript, and the native app build passed.

## App-wide shadcn controls

- Projects, Editor, Captions, and Settings use shared shadcn/ui controls with the existing Geist typography and theme tokens. Inspector, Audio, and Agent use shadcn Tabs. Timeline right-click actions use a shadcn Context Menu.
- The timeline ruler shows the horizontal double-arrow cursor and releases scrub state when the pointer is cancelled.
- Passed `make check`, TypeScript, and the native Wails build. Chrome verified the cursor, two-way scrubbing, the Add Marker context action, and panel tabs. Native Fedora playback advanced and paused on the Rust demo.

## Visible workspace redesign

- Moved navigation to a shared top bar, redesigned the Projects landing page and recent cards, grouped the editor toolbar, and added framed panels with distinct workspace surfaces.
- Reworked Captions as a two-column style-and-preview workspace and refreshed the theme gallery.
- Inspected the rebuilt browser layout, then verified the two-way scrub, timeline context action, and panel tabs. `make check`, TypeScript, the Wails build, and native play and pause passed.

## Smooth, simple editor (2026-12-22, in progress)

- Done: light scrubbing and edits, no sound effects, one-screen layout, Figma-style text, **← Projects**.
- Speed, demo project on one core, before → after: slow scrub 41 → 60 fps, fast scrub 33 → 60 fps, edit visible 1522 → 49 ms (measured before the new layout).
- Speed, 1.5-minute heavy project with the new layout: four cores 56–59 fps; one core about 29 fps on the first scrub, then 50 or more; edits 60 ms.
- 10-minute heavy project (1,250 items): safe (about 700 open files, 0.8–1 GB), playback 60 fps, edits about 0.1 s.
- Missed target: the first drag through a freshly opened 10-minute project stalls once for about 1.4 s.
- Exported frames match the version before this work (SSIM 0.999999, ten frames of the demo).
- Done after that: the AI chat with live thinking, account status, normal fields instead of JSON, and Create from audio (Home, chat, `mascut create`).
- Done after that: exact word timing, voice-led preview, collages, GIF stickers, moving cutouts, `mascut assets meme`, guides `collage.md` and `memes.md`.
- Done after the first export was reviewed: clean cutouts for objects, plan check before downloads, measured overlaps, words and logos on time, video from one line of text.
- Next: the one-minute test video, and feeding what it teaches back into the rules.

## The chat checks its work, an editor that feels familiar (2026-12-26)

- Done: rounds in the chat (look, check, correct), before and after, model picker with logos, narration limit in the style check.
- Done: CapCut's keys and list of shortcuts, select, blade and trim tools, pictures on clips, full screen, size under the video, details, loudness sliders, no blue borders.
- Next: change the video while the AI still works on it.
- In 0.8.0: pictures and clips of desktop apps and the screen from the chat, after a question; the switch for full access (236, 237). Checked with real questions: with the switch off, Claude, Codex and Antigravity could not read a secret file, with it on they could. OpenCode is not checked: its free models were used up. With the switch off, the AI can ask for files and commands for one request (239): a real Claude asked for a chart from a CSV file and did not ask for a colour.
- Checked: all modes of the interface check; the packages on fresh Ubuntu 22.04, Fedora 44 and Arch (install, a video, the window); the Windows installer in Wine, with WebView2 marked as present because Microsoft's setup for it does not run there.
- Chat against terminal, Claude Sonnet, three requests: the chat's results were at least as good (81 to 101 s against 94 to 127 s). The terminal could not read the skill's reference files in that test, so it is not a full comparison.
