# Decisions

This file records every deviation from the brief, and every default I picked without asking, with one line of reason each. Newest last.

| # | Date | Decision | Reason |
|---|------|----------|--------|
| 1 | 2026-12-21 | Defaults: Linux (Fedora), CPU-only, English, vertical 1080x1920 first plus a `--format landscape` 16:9 option. | Read from this machine (Iris Xe, 16 cores, 15 GB RAM), so no question round was needed. |
| 2 | 2026-12-21 | Engine: HyperFrames, pinned to 0.10.57, run through `npx` with `HYPERFRAMES_NO_TELEMETRY=1` and `DO_NOT_TRACK=1`. | The spike passed (18 s render in 6.6 s). Pinning stops upstream churn, and usage telemetry stays off unless you opt in. |
| 3 | 2026-12-21 | Local Whisper runs through `hyperframes transcribe --engine whisper --model base.en` and not a separate whisper.cpp install. | It is the same whisper.cpp, built locally in `~/.cache/hyperframes`, with word timings and no sudo. Mascut needs one less install step. |
| 4 | 2026-12-21 | GUI uses Wails v3.1.0, not v2. | v3 became stable ("Latest", not a pre-release) on 2026-11-01, and it is the supported future. The local wails skill still calls it alpha, which is out of date. |
| 5 | 2026-12-21 | The CLI uses Go's standard library (`flag` plus a small dispatcher) and not Cobra. | Zero dependencies and easy to read. The command tree is small. |
| 6 | 2026-12-21 | GSAP is vendored into the generated project instead of loaded from a CDN. | Renders must use only local files (the brief's no-hotlinking rule) and stay deterministic offline. |
| 7 | 2026-12-21 | Caption text comes from the script when one exists; Whisper supplies only the timings. | In the spike, Whisper heard "borrow checker" as "moral checker". Wrong captions on a tech video look bad. |
| 8 | 2026-12-21 | Mascot lip-sync loudness is computed in Go at compile time and baked into the timeline. | Deterministic renders, no browser audio analysis, and easy to unit-test. |
| 9 | 2026-12-21 | Test narration comes from local `espeak-ng`, not ElevenLabs. | It is free. ElevenLabs is supported (`mascut voice --engine elevenlabs`), but I don't spend credits without asking. |
| 10 | 2026-12-21 | No React timeline component in the GUI. | HyperFrames Studio already has a timeline, and the brief says the GUI covers only what Studio lacks. This also avoids the licence question. |
| 11 | 2026-12-21 | HyperFrames Studio is a preview, and `build/` is generated output. Edits round-trip through `plan.json`. Studio-side edits to `build/` are detected by hash and are never silently overwritten. | Two-way sync between HTML and JSON would be fragile and hard for one person to maintain. One source of truth matches decision 3 of the brief. |
| 12 | 2026-12-21 | The mascot has a safe zone, and captions sit in a fixed band above it. | In the spike the caption band nearly touched the mascot. |
| 13 | 2026-12-21 | The mascot is optional and off by default. Videos render without one. `--mascot <dir>` or `plan.mascot` turns on any user-supplied talking character (sprites + `mascot.json`). Pip moved to `testdata/` as a test fixture only. | Your instruction: a talking character is added per video only when wanted, not shipped as a default. |
| 14 | 2026-12-21 | GSAP 3.15.0 and Geist (Sans + Mono, variable woff2, OFL-1.1) are vendored in `assets/`. | Offline, deterministic renders, and one typeface across the videos and the GUI. |
| 15 | 2026-12-21 | The mascot is postponed to a later milestone and removed from the plan schema and compiler for now. Videos focus on Fireship-style scenes. | Your instruction. The loudness-sprite design stays in PLAN.md for later. |
| 16 | 2026-12-21 | Formatters: `gofmt` for Go and Biome (format + lint) for the GUI's TS/React, run by `make fmt` / `make check`. | You asked for a formatter. Biome is one fast dependency instead of Prettier + ESLint. |
| 17 | 2026-12-21 | Geist is the GUI font. Video fonts are set per plan (`fonts.display/body/mono`, optional project font files) and default to the bundled Geist. | You add your own video fonts. |
| 18 | 2026-12-21 | The asset providers call the official APIs directly (Giphy, Unsplash, Pexels, Pixabay with env keys; Wikimedia Commons and Openverse need no key). The ClawLink `giphy` skill is installed for agents (gitignored) but is not used by Mascut. | No third-party broker holding tokens, and fewer moving parts. The `serpdownloaders/skills` repo returned 404, so it could not be installed. |
| 19 | 2026-12-21 | Giphy assets are tagged `GIPHY API Terms; underlying content unverified` and count as unverified (warning on draft renders, `--allow-unverified` needed for final). | GIFs on Giphy often contain film/TV clips that GIPHY's terms do not clear for reuse in your videos. |
| 20 | 2026-12-21 | Added Openverse (CC-licensed images, no key) as a licensed source. Tenor is not implemented yet. | Openverse is free and keyless, with clear licenses. Tenor needs a Google Cloud API key and duplicates Giphy for memes. |
| 21 | 2026-12-21 | Catppuccin Latte maps `success` to teal and `highlight` to maroon instead of green and yellow. | Green (2.96:1) and yellow (2.31:1) fail WCAG AA 3:1 on Latte's base. The contrast test caught it. |
| 22 | 2026-12-21 | The GUI uses Go bindings to the same `internal/` packages as the CLI and adds no separate state store. Theme choice persists in `~/.config/mascut/gui.json`. | One implementation, so GUI and CLI cannot drift. |
| 23 | 2026-12-21 | GUI back to Wails v2 (2.17.4), built with `-tags webkit2_41`. Replaces decision 4. | Wails v3.1.0 on Linux needs GTK4 + WebKitGTK 6.0. The GTK3 + webkit2gtk-4.1 packages you installed are what v2 uses, so no second sudo install is needed. v2 is the long-stable line. |
| 24 | 2026-12-21 | The GUI is in the main Go module (`gui/`, no separate go.mod) and calls `internal/gui`. | Go only allows `internal/` imports inside one module. This keeps GUI and CLI on the same code. |
| 25 | 2026-12-21 | No mascot picker in the GUI yet. | The mascot is postponed (decision 15). |
| 26 | 2026-12-21 | The GUI frontend uses pnpm (pinned via `packageManager`); Wails' install, build and dev steps call pnpm. | Your choice. Faster installs, a strict node_modules. HyperFrames still runs through `npx`, because the engine pin lives in Go. |
