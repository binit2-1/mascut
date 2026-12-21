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

- **Desktop shell (NLE look):** Home is a full-window welcome screen. The work screens share a slim header with a Home button and text tabs (Edit, Preferences) underlined in blue. The default theme is Studio Dark: neutral greys on dark gutters, with one blue accent.
- **Home:** a left rail with a pill **New Project** (blue) and **Open Project...** (outlined), then Home, Recent Projects and Editor, then export folder, Preferences and version at the bottom. The main area has the title, a Quick Start strip, a Recent toolbar (grid/list, filter, Sort by, Filter by format), 16:9 poster cards with two metadata lines, and a status bar. Never add promo or advertising tiles.
- **New Project dialog:** a modal `<dialog>` with a General tab, Project Name, Project Location + Browse..., and Sequence Preset & Format (format, plus read-only resolution, aspect ratio and target platforms). Cancel / Create Project pills.
- **Editor:** a compact toolbar strip (title and size; Text, Sticker, Sound; Script & voice; Export). Below it, panels on dark gutters: **Source** | **Program** monitors on top, **Project** panel | **Tools** strip | **Timeline** underneath, and the **Inspector / Captions / Audio / Agent** stack on the right at full height. Panel headers read like tabs ("Program: title ≡", underlined), and the focused panel gets a blue border. Splitters remember sizes.
- **Monitors:** blue HH:MM:SS:FF timecode on the left, a Fit chip, duration on the right, a mini tick scrubber with a blue playhead, and centred transport buttons. The Source monitor shows the media picked in the Project panel; its Insert / Overlay buttons place it at the playhead.
- **Project panel:** a list with a colour label per kind (video blue, image lavender, audio green), a search box, an item count and Import (+). Double-click inserts a shot (or sets music, for audio). Drag to the timeline still works.
- **Captions** live in the editor's right panel, not in a separate workspace. Choosing a style applies it immediately.
- **Timeline:** a separate vertical Tools strip (select, razor, zoom in/out, fit). The panel has a large blue timecode, play and snap controls, then the ruler and tracks T1 Beats (drag their edges to retime), V2 Overlays (auto-stacked lanes), V1 Shots, A1 Voice (green waveform band), A2 Sounds. Track headers have a code chip (V1/A1 targeted in blue), a name, and an eye or speaker toggle. Clips are flat, with the name at the top-left. Colour = family: text magenta, code/diagram violet, images purple, footage blue, overlays pink, sounds green, beats grey.
- **Edits:** every gesture is one `plan.Edit` sent to Go; the UI never writes plan.json itself. Undo/redo are snapshots of plan.json, so an agent's change is one undo step. Text fields commit on blur/Enter, selects on change.
- **Keyboard (Premiere's keys):** Space play; J/K/L back-pause-play; ←/→ frame, Shift+←/→ second; ↑/↓ previous/next cut; Home/End; V select tool, C razor tool; Ctrl+K cut at the playhead; S snapping on/off (Shift while dragging overrides); Alt-drag duplicates; Shift/Ctrl-click multi-select, Ctrl+A all; Ctrl+C/X/V copy, cut, paste at the playhead; Del deletes; Alt+←/→ nudges the selection a frame (Shift: 10); M marker; = / - / \ zoom; Ctrl+Z / Ctrl+Shift+Z; Esc clears the selection. Right-click a block: Split here, Copy, Duplicate after, Delete, Add marker.
- **Program monitor:** click selects the topmost item (also on the timeline); drag moves an overlay (snaps to the frame centre, Alt overrides); the corner handle resizes; double-click edits text in place. Hover shows a dashed outline of what a click would select.
- **Tracks:** Overlays can be hidden and Sounds/Voice muted in the preview only (the export is unaffected). Markers sit on the ruler; their notes are for the agent too.
- **Agents use the same edits:** `mascut timeline`, `mascut edit`, `mascut frame` (skill `references/editing.md`).
- **New projects start in "Script & voice":** script → voice-over (import or robot voice) → sync. The preview works as soon as the script is saved (timing is estimated until sync).
- **Export:** goes to the default export folder if one is set, otherwise a save dialog asks every time.
- **One renderer:** the editor's preview mounts the same renderer the export uses, served by Go under `/studio/`. HyperFrames Studio is not used by the app.
- **Font:** Geist Sans for UI, Geist Mono for code and numbers (bundled locally, OFL-1.1).
- **Icons:** Phosphor (`@phosphor-icons/react`), regular weight at 16/20 px, bold only for active state.
- **Theming:** semantic CSS custom properties only (`--bg`, `--bg-elevated`, `--fg`, `--fg-muted`, `--accent`, `--border`, `--danger`, `--success`). One JSON file per theme in `themes/`. Components never reference palette names (`mauve`) directly.
- **Accessibility:** every theme passes WCAG AA (4.5:1 for body text, 3:1 for large text and UI), checked by a Go test. Keyboard reachable, with a visible focus ring.
- **Motion:** 120–200 ms transitions on hover and focus only. Respect `prefers-reduced-motion`.
- **State:** the GUI reads and writes the same files as the CLI (via Go bindings). It has no separate database.

### Professional workspace

- Use Geist for the interface and Geist Mono for timecode, video format, and technical metadata.
- Search and import in the media bin. Dropping an asset on the overlay lane creates an overlay. Other timeline drops create a shot. Use the Audio tab to select background music and adjust narration, music, and effects levels.
- Move the playhead directly from the preview clock. Rasterize the waveform independently and keep keyboard focus consistent when an edit refreshes the preview.
- Keep export preset selection next to Export. While exporting, display progress and a Cancel action. Give errors a visible dismissal control.
- Inspector timing fields use integer frames and convert to absolute project time. The caption editor uses seconds for individual word timing.
- The Agent panel sends the current plan, playhead time, selected references, and an optional rendered frame to a local provider CLI. Review each change and jump to its time before applying the batch.
- For supported text shots and overlays, show **Font family** in Inspector. Group bundled and project fonts in the picker, with **Add font** beside it. Captions have their own font control.
- Shared desktop controls use local shadcn/ui primitives with Mascut’s theme tokens and Geist fonts. The timeline ruler uses a horizontal resize cursor to indicate dragging in either direction.
