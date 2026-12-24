<h1>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/brand/logo-dark.png">
    <img src="docs/brand/logo.png" alt="Mascut" width="360">
  </picture>
</h1>

<p>
  <a href="https://github.com/binit2-1/mascut/releases/latest/download/mascut-launch.mp4">
    <img src="docs/video/preview.webp" alt="In the Mascut editor: a click on the narrator's face, the mood changes from happy to angry, and undo takes it back" width="800">
  </a>
  <br>
  <b><a href="https://github.com/binit2-1/mascut/releases/latest/download/mascut-launch.mp4">▶ Watch the video (1:48, with sound)</a></b>: Mascut explained in a video it edited itself.
</p>

A terminal-first toolkit that lets a coding agent (Claude Code, Codex, Antigravity, OpenCode or another) make Fireship-style explainer videos:
voiceover-first beats, word-timed captions, keyword/emoji/code/media scenes, licensed media with provenance, and
a skill pack that learns from your corrections. Mascut Studio previews and renders the same animated scenes. Export uses Chrome and FFmpeg. Transcription uses local whisper.cpp. [HyperFrames](https://github.com/heygen-com/hyperframes) (pinned 0.10.57) is also available as a legacy renderer.

## Install

**[Step by step for Windows, Ubuntu, Fedora and Arch](INSTALL.md)**, including how to connect your AI. In short:

- **Windows 10/11:** open `Mascut-<version>-windows-setup.exe`. It is not signed yet: **More info**, **Run anyway**.
- **Ubuntu 22.04+:** `sudo apt install ./mascut_<version>_amd64.deb`, and Google Chrome.
- **Fedora:** turn on [RPM Fusion](https://rpmfusion.org), then `sudo dnf install --allowerasing ./mascut-<version>-1.x86_64.rpm`, and Chromium or Google Chrome.
- **Arch:** `sudo pacman -U mascut-<version>-1-x86_64.pkg.tar.zst`, and Chromium or Google Chrome.

### Build it yourself

You need Go 1.26+, Node.js 22.19+, pnpm and ffmpeg; for the app also [Wails](https://wails.io) and the GTK 3 and WebKitGTK 4.1 headers.

```bash
make build            # → bin/mascut   (make install also copies it to ~/.local/bin, with the skill)
make gui              # → gui/build/bin/mascut-gui
make dist             # → dist/: all four files above (needs podman; the version is in gui/wails.json)
```

Without the packages, the first transcription builds whisper.cpp through HyperFrames (needs Node.js and a C++ compiler).
`MASCUT_CHROME` can set the browser's path.

API keys (all optional) go in the app under **Preferences, Connections**, or in env vars or a gitignored `.env`;
see `.env.example`. Never paste them into chat.

## Quick start (these exact steps were run on 2026-12-21)

```bash
# 1. A workspace for your videos, with the skill pack the agent reads (git-versioned).
mascut skill install videos
cd videos

# 2. One command: narration + script → checked MP4 (uses the demo files in this repo).
mascut make ../testdata/demo/narration.wav ../testdata/demo/script.txt --dir rust-demo --title "Rust in 20 seconds"
#    → rust-demo/renders/rust-in-20-seconds.mp4, contact-sheet.png (one frame per beat), credits.md

# 3. The agent's draft is frozen before you edit, so Mascut can learn from your changes.
mascut plan freeze rust-demo
#    ...edit rust-demo/plan.json (or use the GUI)...
mascut plan validate rust-demo
mascut render rust-demo
mascut learn rust-demo            # approve or reject each proposed lesson (y/N)

# 4. Media from licensed sources (Openverse and Wikimedia need no key).
mascut assets search wikimedia "Rust programming language logo"
mascut assets add "wikimedia:File:Rust programming language black logo.svg" --id rust-logo
#    then use it in a beat: "visual": { "type": "image", "asset": "rust-logo" }

# 5. Regression check of approved example plans.
mascut golden .
```

**A video grows like code in a project.** Open it and write in the **AI** panel "now show what happens when two of them write at once", or ask it to suggest scenes, or drop
your next recording there. The new part gets the same voice, look and character and goes into the same video, at the end or after the sentence you name; everything that was
there stays as it is, and one undo takes it out. The film button above the timeline does the same without asking an AI for ideas. From the terminal: `mascut extend`.

**As long as you like.** Anything over about 100 seconds is written in chapters and made in parts of about a minute, so the limit is your computer's disk and your AI plan, not
Mascut. Count on 10 to 20 minutes of work for each minute of video. If the AI reaches its limit or the computer is switched off, **Carry on** in the editor (or `--resume`)
goes on with the first part that is not finished.

In the editor, right-click a picture, clip, sticker, sentence or the music and choose **Ask AI**: only that part changes.
Under **Characters** on the home screen, describe your own character or upload a drawing of it, and look at its moods; then choose it under **Told by** when you create a video, or add it by hand from **Stickers**.

With an agent, from any folder: run `make install` once. It puts `mascut` in `~/.local/bin` and the skill where Claude Code,
Codex and other agents look for it (`mascut skill install --global`). Then ask for "a 30-second video about Go channels, told by Milo".

Or open the `videos` folder in your agent and ask for a video ("make a 30-second short about
Go channels"). CLAUDE.md / AGENTS.md point it at `.claude/skills/mascut-video/SKILL.md`, which walks it through
script → narration → plan → assets → validate → freeze → render.

## Commands

| Command | What it does |
|---|---|
| `mascut create <audio> <dir>` | A whole first draft from only a recording (`--with claude`, `codex`, `antigravity` or `opencode`, `--resume <dir>`) |
| `mascut extend <dir> "what comes next"` | Adds a part to a finished video: script, same voice, pictures. `--audio part.mp3` is your own recording of it, `--script part.txt` your own words, `--after b05` or `--after start` the place, `--seconds 40` the length. Stops at the script and the plan for your approval like `create`; `--resume` carries on |
| `mascut agents` | Which AI agents are here and signed in; `models <agent>` and `use <agent> --main M --quick M` choose their models |
| `mascut create --idea "..." <dir>` | The same from a line of text. It is built on pages Mascut has opened (news articles, official documentation, repositories, papers), listed in `sources.md`; it asks for a link when it finds none (`--source URL` gives one up front). `--background` sets what is behind everything: `black`, `#rrggbb`, or a picture or video file. It stops twice for your approval, at the script and at the plan of shots, before anything is spent or downloaded (`--yes` skips that; `--plan-only` stops at the plan, and `--resume <dir> --change "..."` changes it). `--character NAME` has a saved character tell it |
| `mascut character new --describe "a tired robot in a green hoodie"` | Your own character without a drawing: the AI draws it, then gives it its moods. `mascut character draw "..."` only draws it, and `draw <file.svg> "bigger glasses"` changes the drawing, until you like it |
| `mascut character new <drawing.svg>` | The same from a drawing of your own: the AI gives it seventeen moods (explaining, idea, worried, proud, crying, …) and its mouth follows the sounds of the voice ([Rhubarb Lip Sync](https://github.com/DanielSWolf/rhubarb-lip-sync), fetched once). A PNG or JPEG works too, but only its whole body moves; `mascut character draw picture.png` draws it again from pieces that can move and lets you look at it first (`--redraw` does both in one go). Also `list`, `sample`, `redo <name> <mood> "arms higher"`, `remove` |
| `mascut character build <folder>` | A character that acts with its face: several poses without a face, plus one face with separate brows, lids, irises and mouths, all SVG. It raises one brow, squints, looks at the thing beside it, and every mood gets its own pose and look. Change a file and build again; no AI needed. `mascut character use <name> <project>` adds a character to a project |
| `mascut new <dir>` | Create a project (plan.json, script.txt, audio/, fonts/) |
| `mascut make <audio> <script>` | Narration + script → MP4 in one go |
| `mascut voice [dir]` | Narration from script.txt. `--engine local` (default, free), `elevenlabs` or `sarvam` (ask before spending), `espeak`. `--lang en\|hi`, `--voice-id`, `--list`. Voices you cloned at Sarvam are listed first |
| `mascut create ... --own-media` | Nothing from the internet: no memes, photos, logos or clips. Writing "no memes" in the idea does the same |
| `mascut voice [dir] --from recording.mp4` | Your own voice: cleans echo, noise and a boxy sound (`--clean natural\|strong\|off`), then moves every picture and face with its word. `--line b08` replaces only one sentence |
| `mascut voice [dir] --shorten-pauses` | Takes too long pauses out of the voice; pictures and faces move along. Also together with `--from` |
| `mascut voice [dir] --line b08 --shout 3` | One sentence as a shout: the same voice two to four times on top of itself. `--shout 1` is normal again |
| `mascut sound list\|search\|add` | Sound effects: 32 in the library (all CC0), your own files (`keep`), or free ones online (`--web`). `mascut sound add buzzer --word "one mouth"` puts one right after a spoken word. `mascut plan validate` warns when there are too many, too loud, or two at once |
| `mascut music search\|add` | Over 100 songs by mood that any video may use, set about 30 dB under the voice; or your own file |
| `mascut create ... --sounds --music fun` | A first draft with a few sound effects and quiet music |
| `mascut audio <in> -o <out>` | Clean narration: -14 LUFS, de-esser, compressor, `--denoise`, `--tighten 0.6` |
| `mascut transcribe [dir]` | Word timings with local whisper.cpp |
| `mascut plan init\|sync\|freeze\|validate\|credits` | Work with plan.json |
| `mascut build` / `preview` / `render` / `check` | Compile, open HyperFrames Studio, render + check frames and loudness |
| `mascut create ... --media <file or folder>` | Your own pictures and clips, placed where the words are about them. `--use "login.png=when I talk about signing in"` says when, `--private` keeps them from the AI |
| `mascut media add\|list\|look\|note` | Your own files in a project, and what is known about them |
| `mascut capture web\|project\|app\|screen` | Films a website, your own project, a program or your screen for the video, with clicks and typing (`--do`); `mark "words"` runs a yellow marker over a line of an article |
| `mascut assets providers\|search\|add\|list\|use` | Local media library with provenance |
| `mascut create --script text.txt <dir>` | The same from a finished script, read aloud as it is |
| `mascut skill install [ws]`, `mascut golden [ws]` | Skill pack (`--global` for every folder, `--upgrade` refreshes the guides), regression check |
| `mascut learn [dir]` | Lessons from your corrections (`--propose --json`, `--apply keys` for agents/GUI) |
| `mascut publish-kit [dir]` | What goes next to the video: 3 titles, a description with chapters and credits, tags and a subtitle file, in `publish/`. Posts nothing. `--change "funnier titles"`, or edit `kit.json` and `--refresh` |
| `mascut thumbnail [dir]` | Three thumbnails in `publish/`: big words, your character with a strong face, one picture. Each is a small project you can open in the editor. `--words "IT SAID NO"` needs no AI, `--picture FILE`, `--character NAME`, `--refresh` after an edit. `--at 1.5` saves a frame of the exported video instead |
| `mascut themes` | List themes and caption styles |

## Desktop app (optional)

Fedora needs `sudo dnf install webkit2gtk4.1-devel gtk3-devel` and the Wails CLI
(`go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.4`). The frontend uses pnpm (`corepack enable` or `npm i -g pnpm`). Then:

```bash
make gui                       # → gui/build/bin/mascut-gui
./gui/build/bin/mascut-gui
```

Open a project or create one through **Projects**. In **Editor**, use **Script & voice** to draft the
narration, choose the voice that reads it, and align the beats. Import local media in **Media**, or use **Find online**
to search photos, GIFs, stickers and videos and add one at the playhead. Use **Inspector** for the selected element, **Audio** for levels, sound effects and music by mood,
and **Captions** for style, word corrections, and timing. The export controls offer Draft and Final MP4 quality and let you
cancel an in-progress render. Drop files anywhere: pictures and clips go into **Media**; for an audio file Mascut asks whether it is your voice, music or a
sound effect. On the start screen a dropped recording starts a new video, and over the AI chat it joins your message
("play this when I say panic"). In **AI**, choose one of the agents on your computer, then
request edits or a first visual draft. You can attach the frame at the playhead. Review the proposal
before applying it as one undoable edit. **Publish kit**, next to Export, makes three thumbnails, titles, a description with credits, tags and
subtitles for you to copy; **Edit** opens a thumbnail in the editor, and it is drawn again when you come back.

Select a title, kinetic text, code shot, or text overlay and use **Inspector → Font family**.
**Add font** imports and immediately applies a TTF, OTF, WOFF, or WOFF2 file. Imported fonts are
available from the same dropdown throughout the project. Use **Captions → Font family** to change
the caption font. Mascut copies imported files into the project's `fonts/` folder for preview and export.

## Versions

[RELEASING.md](RELEASING.md) says when which number changes and what is checked before a release.

## Development

```bash
make check     # gofmt check, go vet, go test, Biome check on the GUI
make fmt       # gofmt + Biome format
make golden-update   # after an intended change to compiler output
```

The desktop UI uses local shadcn components under `gui/frontend/src/components/ui`.
Run `pnpm dlx shadcn@latest add <component>` from `gui/frontend` to add another component.

Read `PLAN.md` (design), `DESIGNS.md` (patterns to follow), `DECISIONS.md` (every deviation from the brief, with reasons),
`PROGRESS.md` (what was verified per milestone) and `SUMMARY.md`.
