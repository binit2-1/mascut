# Mascut: Plan

Mascut is a terminal-first toolkit that lets a coding agent (Claude Code or Codex) turn a topic or a rough
recording into a Fireship-style explainer video. The video has an original PNGTuber mascot, word-timed
captions, code and typography scenes and licensed or user-supplied media. A skill pack keeps the style
consistent and gets better as you correct the agent.

## 1. Goals and non-goals

**Goals**
- One command turns narration audio plus a script into a styled MP4 with captions and a mascot (`mascut make`).
- One editable source of truth: `plan.json`, an engine-neutral list of narration beats. The agent, the terminal and the GUI all edit it.
- A skill pack (`mascut skill install`) so every agent-made video follows the same style guide.
- A learning loop (`mascut learn`): it diffs the agent's draft against your final plan and proposes lessons. Nothing changes until you approve it.
- An asset library with provenance on every third-party file, a validator that warns about legal and pacing problems, and auto-generated credits.
- Small enough for one person to read: a Go CLI on the standard library, a few packages, and tests where logic lives.

**Non-goals**
- No AI video generation. No custom renderer. No scraping or auto-discovery of media from the web.
- Mascut never posts to YouTube, Instagram or anywhere else.
- ~~No timeline editor in the GUI.~~ Reversed on 2026-12-21: the app now has its own editor with a timeline (section 15).

## 2. What I read versus what I assumed (2026-12-21)

**Read or ran**
- HyperFrames 0.10.57 on npm (Apache-2.0, Node >= 22.19). I ran `init`, `lint`, `transcribe`, `render`, `doctor` and `--help`, and read its local agent skill. `transcribe` builds whisper.cpp locally on first use and writes word-level `transcript.json`.
- Remotion license page: free for companies of up to 3 people. A company license costs $25/seat/month or $0.01/render (minimum $100/month).
- Revideo: MIT, not archived, still committed to. Recent activity is unclear: npm 0.11.0 is from 2026-07.
- VideoFlow (videoflow.dev, ybouane/VideoFlow): Apache-2.0, JSON-first, Playwright renderer. Young, with no tagged releases.
- whisper.cpp README: `whisper-cli`, `-ml 1` for word timestamps, 16-bit WAV input.
- Wails v3.1.0: tagged "Latest" (not a pre-release) on 2026-11-01. Installed with `go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0`.

**Assumed, not verified**
- Wails v3 Linux needs webkit2gtk-4.1 dev headers. Checked at M7: wrong, v3 needs GTK4 + WebKitGTK 6.0, so the GUI uses Wails v2.
- GSAP's "standard no-charge license" allows commercial use and vendoring. Recommend a lawyer check (see section 11).
- Fireship's style comes from the brief's notes on a 2020 video. I didn't analyse newer videos frame by frame.

## 3. Engine decision

**Choice: HyperFrames, pinned to 0.10.57, with ffmpeg-only as the emergency fallback.**

- **HyperFrames:** Apache-2.0, HTML in and MP4 out, agent skills, built-in whisper.cpp transcription, Studio preview, a `check` gate and `snapshot` frames. M0 spike: an 18 s 1080x1920 render in 6.6 s. Risks: a young project with frequent releases and churn (handled by pinning), and a GSAP licensing nuance.
- **Remotion:** the most mature, but React-only and needs a paid company license once Wrenlyte has more than 3 people. A fallback only if HyperFrames dies.
- **Revideo:** MIT, but its momentum is unclear.
- **VideoFlow:** JSON-first fits our plan nicely, but it's too young to rely on.
- **ffmpeg-only:** no layout engine, so typography and code scenes would be painful. Fine for `mascut audio` and frame checks.

Because `plan.json` is engine-neutral, switching engines means writing a new compiler package (`internal/compile`). The plan, validator, assets and learning loop stay as they are.

## 4. Architecture

```
 topic / rough recording / script
            │  (agent drafts beats using the skill pack)
            ▼
   ┌──────────────────┐   mascut voice (ElevenLabs | espeak-ng)
   │  video project   │◄─ mascut audio (loudnorm, de-ess, denoise)
   │  plan.json       │◄─ mascut transcribe (HyperFrames → whisper.cpp)
   │  plan.draft.json │◄─ mascut plan sync (beat timings from words)
   │  audio/, assets/ │◄─ mascut assets add/search (library + provenance)
   └────────┬─────────┘
            │ mascut plan validate (pacing, hook, provenance, credits)
            ▼
   internal/compile ──► build/ (HyperFrames project: index.html + compositions/)
            │                    │
            │                    ├─► mascut preview  (HyperFrames Studio)
            │                    └─► mascut render   (MP4) ─► mascut check (frames, loudness)
            ▼
   mascut learn: diff(plan.draft.json, plan.json) ─► proposed lessons ─► you approve ─► skill pack (git)
   GUI (Wails v2 + React): themes, caption picker, lessons review. It edits the same files.
```

## 5. JSON plan schema (v1)

The full schema is in `templates/skill/references/plan-schema.md`. Short form:

```json
{
  "version": 1,
  "title": "Rust ownership in 60 seconds",
  "format": "vertical",
  "theme": "catppuccin-mocha",
  "captions": { "style": "pop", "wordsPerLine": 3 },
  "mascot": { "id": "pip", "position": "bottom-right" },
  "audio": { "narration": "audio/narration.wav", "transcript": "audio/transcript.json" },
  "beats": [
    {
      "id": "hook",
      "text": "Rust promises memory safety without a garbage collector.",
      "start": 0.0, "end": 3.2,
      "visual": { "type": "keyword", "text": "NO GC?", "emoji": "🦀" }
    },
    {
      "id": "owner",
      "text": "Every value has exactly one owner.",
      "start": 3.2, "end": 5.1,
      "visual": { "type": "code", "lang": "rust", "code": "let s = String::from(\"hi\");\nlet t = s;", "reveal": "lines" },
      "mascot": { "reaction": "surprised" }
    },
    {
      "id": "meme",
      "text": "Simple, fast, and a little bit terrifying.",
      "start": 5.1, "end": 7.0,
      "visual": { "type": "clip", "asset": "this-is-fine", "trim": [0, 1.8] },
      "commentary": true
    }
  ]
}
```

- `start`/`end` come from `mascut plan sync`: each beat's text is matched to the Whisper word timings. You never type them.
- Visual types: `title`, `keyword`, `emoji`, `code`, `image`, `clip`, `screen`.
- `asset` refers to an entry in the project's `assets.json`, which records the source URL, license, author, fetch date, local path and the seconds used.

## 6. CLI commands

```
mascut make <narration.wav> <script.txt> [-o out.mp4] [--format vertical|landscape]   # M1 one-shot
mascut new <dir>                          # create a video project
mascut voice <dir> [--engine elevenlabs|espeak]   # TTS from script.txt (ElevenLabs needs ELEVENLABS_API_KEY)
mascut audio <in> -o <out> [--denoise]    # loudness normalisation (-14 LUFS), de-esser, optional noise cleanup
mascut transcribe <dir>                   # word timings (local whisper.cpp)
mascut plan init|sync|freeze|validate|credits <dir>
mascut build <dir>                        # plan.json → engine project in build/
mascut preview <dir>                      # opens HyperFrames Studio
mascut render <dir> [--quality draft|final]   # validate, build, render, check
mascut check <dir>                        # extract frames + loudness report
mascut thumbnail <dir> [--at 1.5]         # extra: thumbnail PNG
mascut assets add <url|provider:query> | search <query> | list
mascut skill install [dir]                # writes .claude/skills/mascut-video, CLAUDE.md, AGENTS.md
mascut learn <dir>                        # propose lessons; approve each one
mascut golden                             # run approved example plans through validate + compile (regression)
```

## 7. Captions and mascot

- **Captions:** words come from Whisper. When a script exists, the word *text* comes from the script and only the timing from Whisper (the spike showed "borrow" heard as "moral"). Lines hold 3 words (configurable) and the active word is highlighted. Styles live in `themes/captions/*.json` and reuse the theme palettes. Captions sit in a fixed safe band, and the mascot has its own safe zone, so they never overlap.
- **Mascot (optional, off by default):** when you add a character, it is a PNGTuber sprite set (`idle`, `talk`, `idle-blink`, `talk-blink`, plus optional reactions) described by `mascot.json`. Go reads the narration WAV, computes RMS loudness per 1/30 s frame and bakes talk/idle switches and bounces into the timeline at compile time. Blinks run on a fixed schedule, so renders are deterministic. No mascot ships by default. Pip in `testdata/` exists only to test this path.

## 8. Skill pack and learning loop

- `mascut skill install` writes `.claude/skills/mascut-video/SKILL.md` (short), `references/{style-guide,plan-schema,lessons}.md` and `examples/*.json`, plus `CLAUDE.md` and `AGENTS.md` that point Codex and Claude at the same files.
- When the agent finishes a draft, `mascut plan freeze` copies `plan.json` to `plan.draft.json`. You then edit `plan.json`.
- `mascut learn` diffs the draft against the final plan by beat id: text edits, visual-type changes, retimings, removed and added beats. It turns each pattern into a candidate lesson ("Prefer keyword cards over title cards in the hook") with evidence, and you approve or reject each one (y/n). Approved lessons are appended to `lessons.md` with a count, and Mascut runs `git commit` in the skill directory.
- A lesson approved 3 times is proposed for promotion into `SKILL.md`. That also needs your approval.
- Approved final plans can be saved to `examples/`. `mascut golden` validates and compiles every example, so a skill or compiler change that breaks one shows up.

## 9. Verification approach

- Go unit tests for plan parsing, the validator, timing sync, caption grouping, the mascot loudness track, the compiler (golden HTML snapshots), assets, and the learn diff and lessons logic.
- After each milestone: render a sample, run `hyperframes check`, extract frames at fixed timestamps, look at them (captions readable, mascot not covered), and measure integrated loudness. Results go in PROGRESS.md.

## 10. Milestones

- **M0:** spike (done). Hand-built 18 s video with the placeholder mascot and Whisper captions.
- **M1:** `mascut make`: audio plus script to MP4.
- **M2:** plan schema, validator, sync, compiler, `build`/`render`/`check`.
- **M3:** asset library with provenance, credits, licensed provider search, and yt-dlp for user URLs.
- **M4:** skill pack install.
- **M5:** `mascut learn` and golden examples.
- **M6:** `mascut audio`, code-reveal and typography scenes, `voice` (ElevenLabs and espeak).
- **M7:** Wails v2 GUI: themes, caption picker, lessons review. Geist font, Phosphor icons. (Mascut decided v2 over v3; see DECISIONS 23. Mascot postponed; see DECISIONS 15.)

## 11. Legal and platform risk (not legal advice; have a lawyer review before commercial use)

- **Copyright and fair use:** commentary, criticism and education can count as fair use (US) or fair dealing (UK/India). It's decided case by case and isn't a licence. Short clips with your own commentary over them are safer. Full songs, long scenes and clips used as decoration are risky. The validator enforces caps (5 s default per third-party clip, commentary required, no audio-only music beds from unverified sources) and generates credits.
- **Licensed sources:** each provider has its own terms. Giphy and Tenor require attribution and API terms, and their content can still contain third-party IP. Pexels, Pixabay and Unsplash are free to use but restrict some uses (e.g. selling unaltered copies; Unsplash API rules on hotlinking and attribution). Wikimedia Commons is per-file (CC BY / BY-SA need attribution, and SA can impose share-alike). Mascut stores each file's license and author.
- **Downloading from YouTube or Instagram** with yt-dlp breaks those platforms' terms of service, even when the use itself might be fair. Mascut does it only for URLs you supply, tags the file `license: unverified, user-supplied`, and never discovers URLs itself.
- **Strike risk:** on a company YouTube or Instagram account, three copyright strikes can take down the channel. Content ID claims can demonetise or block a video. Using unverified assets is always your explicit decision: the validator blocks `render --quality final` unless you pass `--allow-unverified`.
- **GSAP:** the standard no-charge license allows commercial use, but it isn't OSI open source and has a clause against competing with Webflow's tools. Check it if Mascut becomes a product.
- **AI terms:** a Claude Pro/Max or ChatGPT subscription driving Claude Code or Codex is fine for your own use. If Mascut becomes a product, or the app itself calls an LLM, use the Anthropic or OpenAI API under commercial terms, and check the ElevenLabs plan's commercial-use rights and voice-cloning consent rules.

## 12. Risks

- HyperFrames churn could break the compiler → pin the version, keep golden tests, and keep the engine-neutral plan.
- Whisper on CPU is slower with larger models → default to base.en (17 s audio in about 60 s including first build; later runs are faster) and allow `--model`.
- The GUI is optional; the CLI does everything.
- The learning loop could propose noisy lessons → a human approves every one, with evidence shown, and nothing runs unattended.

## 13. Test plan

- `go test ./...` covers the validator, compiler, sync, captions, mascot track, assets, learn and themes (WCAG contrast).
- Golden: every approved example in `examples/` must validate and compile.
- End to end: `mascut make testdata/narration.wav testdata/script.txt`, then ffprobe the dimensions and duration, extract frames, and run ebur128 loudness.

## 14. Open questions (for you, no rush)

- Which narration voice and ElevenLabs plan? (Needed before paid generation.)
- Mascot: do you want to commission or draw a final character? Pip is a placeholder.
- Target platform first: Shorts/Reels (9:16) or YouTube (16:9)? Both are supported, but the style guide is tuned for 9:16.

## 15. Studio editor: by hand or by agent (approved 2026-12-21)

Goal: an editor that looks and works like Remocn Studio, with a Premiere-style timeline. You can edit a Fireship-style
video by hand, or by asking your own Claude Code or Codex, whichever is quicker. plan.json stays the
source of truth; agents may add custom GSAP scenes when the built-in types are not enough.

| Phase | What | Status |
|---|---|---|
| 1 | Edit engine in Go (`plan.Apply`: move, trim, split, delete, insert, set, edge), checked saves, live reload, undo/redo | done |
| 2 | Own timeline component: beats, shots, overlay lanes, sounds, voice waveform with words, snapping, keyboard | done (first pass) |
| 2b | Agent tools: `mascut timeline`, `mascut edit …`, `mascut frame`, history + `mascut edit undo`, skill `references/editing.md` | done |
| 3 | Program monitor: click to select, drag and scale overlays, edit text in place; inspector per type | done |
| 4 | Premiere-style timeline tools: select/razor, multi-select, copy/paste/duplicate, J/K/L, markers, nudge, track hide/mute, right-click menu | done (no ripple delete: the narration sets the length) |
| 5 | Media panel: import, Library, Giphy, Unsplash, Pexels, Openverse, Logos, Clip, Web page; drag onto the timeline | |
| 6 | Agent chat pane (claude / codex stream-json, sessions, stop, element and snapshot chips), custom scenes | |
| 7 | Export dialog with presets, command palette (Ctrl+K), docs | |

Every phase ships with Go tests, tsc + Biome, a headless screenshot of the editor, and a small commit.

## 16. Professional desktop release

1. Workspace and responsive playback. Compact Geist interface, native WebKitGTK playback, and a timeline clock that does not invalidate the workspace every frame.
2. Manual workflows. Local media import and placement, editing and audio controls, caption corrections, and preview proxies. Use project revisions to coordinate desktop and CLI edits.
3. Delivery. Draft/final MP4, progress and cancellation, and temporary outputs. Keep Studio as the default. The initial Rust demo comparison found media-readiness warnings in the HyperFrames fallback and a longer export time. Use a repeated same-composition benchmark before reconsidering an engine switch.
4. Agent workflows. Run local coding-agent CLIs, show proposed plan changes, and apply an approved batch through the same editor.
