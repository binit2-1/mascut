# Design patterns

These are the rules the code and the UI follow. If you add something that breaks a rule, change the rule here first and record why in DECISIONS.md.

## Code architecture

1. **One source of truth.** `plan.json` holds the editable state of a video. Everything else is either an input (audio, transcript, assets) or derived from the plan (`build/`, renders, credits). Derived files are never hand-edited.
2. **Pipeline of pure steps.** Each step is a function from files to files: `sync(plan, transcript) → plan`, `validate(plan) → []Issue`, `compile(plan, …) → project files`. Side effects (running ffmpeg or HyperFrames, network calls) live at the edges in `internal/run` and the CLI, so the core stays testable.
3. **Engine-neutral core, engine-specific edge.** `internal/plan`, `validate`, `captions`, `mascot`, `assets`, `learn` know nothing about HTML. Only `internal/compile/hyperframes` does. Swapping engines means adding one package.
4. **Small packages, one job each.** A package fits on a few screens. Use plain structs and functions, no interfaces until a second implementation exists, and no global state.
5. **Errors are values with advice.** User-facing errors say what went wrong and what to run next (`run "mascut transcribe ." first`).
6. **Deterministic output.** No wall-clock time or randomness in compiled projects. The same plan gives the same bytes, so golden tests stay stable. Fetch dates are recorded only at `assets add` time.
7. **Human approval for anything that teaches or publishes.** The learning loop proposes and the human approves. No command writes to the skill pack or posts anywhere without an explicit yes.
8. **Secrets only from the environment.** Mascut reads env vars (`ELEVENLABS_API_KEY`, `PEXELS_API_KEY`, …) and `.env.example` documents them. Keys are never logged, printed or stored in plans.
9. **Provenance travels with media.** Every third-party file has a manifest entry. Render reads only the local cache.
10. **Tests where logic lives.** Table-driven Go tests for validators, timing, diffing and compile output (golden files under `testdata/`, updated with `-update`).

## Video design (what the skill pack teaches)

- **Voice first:** the timeline is built from narration beats. Each visual lasts 1–5 s.
- **The hook (first 3 s, extra care in the first 60 s):** a bold keyword card or provocative question, no logo intro.
- **Hierarchy:** one idea per visual. Huge type (≥ 96 px on 1080-wide), at most 6 words on screen besides captions.
- **Layout zones (vertical 1080x1920):** visual stage 0–1100 px, caption band 1150–1450 px, mascot zone bottom-right below 1450 px. Landscape uses a left stage, bottom captions and a mascot at the bottom-right corner.
- **Captions:** 3 words per line, active word highlighted with the theme accent, thick dark stroke for readability on any background.
- **Motion:** fast and snappy (0.15–0.3 s ease-out entrances). No slow fades. The mascot bounces only while talking.
- **Colour:** everything comes from the theme palette. No hard-coded colours in scenes.

## GUI design

- **Desktop shell (NLE look):** Home is a full-window welcome screen. The editor and Preferences each have a top bar with **← Projects**. The default theme is Studio Dark: neutral greys on dark gutters, with one blue accent.
- **Home:** a left rail with a pill **New Project** (blue) and **Open Project...** (outlined), then Home, Recent Projects and Editor, then export folder, Preferences and version at the bottom. The main area has the title, a Quick Start strip, a Recent toolbar (grid/list, filter, Sort by, Filter by format), 16:9 poster cards with two metadata lines, and a status bar. Never add promo or advertising tiles.
- **New Project dialog:** a modal `<dialog>` with a General tab, Project Name, Project Location + Browse..., and Sequence Preset & Format (format, plus read-only resolution, aspect ratio and target platforms). Cancel / Create Project pills.
- **Editor (one screen, CapCut-like):** the test for every control is "do I know what to click without learning it?". Top bar: **← Projects** on the left, title and saved state in the middle, shortcuts, publish kit and **Export** on the right (its arrow holds the quick draft). Left: labelled tabs **Media, Text, Stickers, Captions, Audio, AI**; one click on a tile puts it on the video at the playhead. Middle: the video, and under it the time, start, play and end, the size of the video, safe areas and full screen. Right: the settings of what is selected, or details of the video. Bottom: the timeline with undo, redo, select, blade, **Split**, trim to the playhead, delete, marker, snapping and a zoom slider.
- **Settings panel:** the few common controls first, the rest folded under **More**. For text: font, weight, size, alignment, colour.
- **Text:** a free layer on its own row. It never cuts or covers a clip. Adding it puts the cursor in it.
- **On the video:** Figma's border: drag to move, corners resize, sides set the wrap width, the round handle rotates (Shift: 15° steps), double-click types in place, arrow keys nudge after a click on the video (Shift: bigger). Pink guides snap to the centre, edges and other items; Alt turns snapping off. While dragging, only styles change; letting go is one edit.
- **Lists in the settings panel** (cards, boxes, arrows): one row per entry, opened to change it, with a bin to remove it and an **Add** button below. Never a code box.
- **Timeline:** rows Script, Text, Stickers, Video, Voice, each with its icon. A clip shows the icon of its kind and its name; on the Video row also a strip of its small picture. Each item takes the first free row in time order, so items never cover each other. Colour = family: text shots magenta, text layers blue, code/diagram violet, images purple, footage blue, stickers pink, script grey.
- **Drawing cost:** in the timeline use plain borders and square corners. Inner shadows and rounded clipping there cost a third of the frame rate on one slow core. Never show an original photo as a thumbnail, and never blur at full size in the preview.
- **Voice picker** (Create, Script & voice): service, language, voice, play button in one row, and one line below with the price or "Free". A missing key is a plain note, not an error.
- **Find online** (Media tab): search runs on Enter. Results first, notes about sources below them. A click adds at the playhead; stickers go on top. Every result names its author, GIPHY results say "Powered by GIPHY", web results say "License unknown".
- **Connections** (Preferences): one row per service with what it gives, what it costs, and its key. A saved key is never shown again.
- **Edits:** every gesture is one `plan.Edit` sent to Go; the UI never writes plan.json itself. Undo/redo are snapshots of plan.json, so an agent's change is one undo step. Text fields commit on blur/Enter, selects on change.
- **Keyboard (keys of CapCut and Premiere):** the whole list is in `ShortcutsDialog.tsx`, opened with `?` or from the top bar. A key that both have for the same thing works both ways: Ctrl+B or Ctrl+K split, A or V select, B or C blade, N or S snapping. Right-click a block: Split here, Copy, Duplicate after, Delete, Add marker. A new key goes into the list too.
- **Agents use the same edits:** `mascut timeline`, `mascut edit`, `mascut frame` (skill `references/editing.md`).
- **New projects start in "Script & voice":** script → voice-over (import or robot voice) → sync. The preview works as soon as the script is saved (timing is estimated until sync).
- **Export:** goes to the default export folder if one is set, otherwise a save dialog asks every time.
- **One renderer:** the editor's preview mounts the same renderer the export uses, served by Go under `/studio/`. HyperFrames Studio is not used by the app.
- **Font:** Geist Sans for UI, Geist Mono for code and numbers (bundled locally, OFL-1.1).
- **Icons:** Phosphor (`@phosphor-icons/react`), regular weight at 16/20 px, bold only for active state.
- **Theming:** semantic CSS custom properties only (`--bg`, `--bg-elevated`, `--fg`, `--fg-muted`, `--accent`, `--border`, `--danger`, `--success`). One JSON file per theme in `themes/`. Components never reference palette names (`mauve`) directly.
- **Windows (`np-dialog`)** start without padding; each one sets its own, 20–24 px.
- **AI marks:** `AiLogo` finds the logo by the name of the agent or model. Use it wherever an AI is named in a list.
- **Accessibility:** every theme passes WCAG AA (4.5:1 for body text, 3:1 for large text and UI), checked by a Go test. Keyboard reachable, with a visible focus ring.
- **Motion:** 120–200 ms transitions on hover and focus only. Respect `prefers-reduced-motion`.
- **State:** the GUI reads and writes the same files as the CLI (via Go bindings). It has no separate database.

### Professional workspace

- Use Geist for the interface and Geist Mono for timecode, video format, and technical metadata.
- Search and import in the media bin. Dropping an asset on the overlay lane creates an overlay. Other timeline drops create a shot. Use the Audio tab to select background music and adjust narration and music levels.
- Move the playhead directly from the preview clock. Rasterize the waveform independently and keep keyboard focus consistent when an edit refreshes the preview.
- Keep export preset selection next to Export. While exporting, display progress and a Cancel action. Give errors a visible dismissal control.
- Inspector timing fields use integer frames and convert to absolute project time. The caption editor uses seconds for individual word timing.
- **AI chat:** your messages in a grey bubble on the right, answers as plain text on the left, the typing box at the bottom with the round send button inside it. While it works, "Thinking" shimmers above a line of steps; when it answers, they fold into "Thought for 12s". Changes come with small pictures of before and after, are listed in plain words with their time (click to jump there), and have one **Apply** button. Never show JSON. The **+** holds everything that can be added, with words.
- Before the AI takes a picture of an app or the screen, a card above the typing box asks: what, what it does there, who sees it. Allow, or Don't allow.
- When a request needs files or commands, the same card asks "Let Claude use your computer for this request?", with the AI's own words in quotes, and says that the permission covers more than those words.
- **Full access** is in the + menu and opens a window that says what it means. While it is on, an amber line with a shield stands in the typing box, and its cross turns it off. What the AI runs then stands among its steps, with a terminal icon.
- The chat sends the current plan, playhead time, selected items, earlier messages and an optional frame to the AI installed on this computer.
- **Create from audio:** one dialog: choose a recording, a shape, an AI. Then the same line of steps shows the draft being made.
- For supported text shots and overlays, show the font first in the settings panel. Group bundled and project fonts in the picker, with **Add font** beside it. Captions have their own font control.
- Shared desktop controls use local shadcn/ui primitives with Mascut’s theme tokens and Geist fonts. The timeline ruler uses a horizontal resize cursor to indicate dragging in either direction.

## Website (`web/`)

- **Page:** `#111113`, tiles `#19191c`, text `#f4f4f5` and `#a6a6ae`, blue `#2f7df6`. Always dark. No shadows; thin outlines (`rgb(255 255 255 / 0.1)`) around recordings.
- **Type:** Fraunces Light for headlines, Geist for text, Geist Mono for every digit (a font face that holds only digits stands first in each list).
- **Icons:** white Phosphor glyphs, filled, on a glossy rounded tile. Each feature has a colour of its own.
- **Order:** hero with the README video, two large cards (the draft, the changes), feature grid, install, questions, download.
- **Recordings:** made with `mascut capture web` from a demo project, silent, loaded only when they are near the screen. Each has a still and a sentence that says what it shows.
- **Motion:** Torph for words that change, Stageshow for the three drawn scenes, both quiet with reduced motion. The hero preview can be paused.
- **Phones:** one column, targets at least 44 px high for main actions, nothing wider than the screen.
