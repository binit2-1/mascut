---
name: mascut-video
description: Make or edit a fast, meme-dense tech explainer in the Fireship "Code Report" style with the mascut CLI. Covers the script, voice-over, shot list, sourcing real footage, logos, memes and cutouts, writing plan.json, and rendering 16:9 YouTube or 9:16 Shorts/Reels. Also videos told by a drawn talking character (Milo or the user's own) with moods and lip-sync. Use whenever asked to make, draft, edit, retime or render a video, short or reel with mascut or in this style, from an idea, a script or a recording, or to change plan.json in a mascut project.
---

# Mascut video

You draft the video, the human edits it in the Mascut editor (timeline + preview), and `mascut learn` turns their
corrections into lessons. **Lessons in `references/lessons.md` override everything else here.**

The target look is measured, not guessed: read `references/fireship-study.md` once per session.

## Make a video: the short way

**Is there a video already?** "Add", "continue", "make it longer", "now explain…", "here is the next recording": then the human wants more of the *same*
project, not a new one. Use `mascut extend` (below). Only a separate video gets a folder of its own.

`mascut create` does the whole job: script, voice, plan of shots, real pictures, style check, corrections. Use it
unless the human wants to build the video by hand. `mascut` is on the PATH; if it is not, ask the human to run
`make install` in the Mascut project.

1. **Know what you were given.** Pick one start; write the project into a new folder, `~/Videos/<short-name>` if the human named none:
   - an idea: `mascut create --idea "why Go has no exceptions, in 30 seconds, funny" <dir>`
   - a finished script: `mascut create --script script.txt <dir>`
   - a recording: `mascut create narration.wav <dir>`
2. **Add what the human asked for**, and nothing they did not:
   - `--character NAME`: a drawn narrator. `mascut character list` shows the saved ones, `mascut character sample` adds Milo,
     `mascut character new drawing.svg` makes one from the human's drawing (2 to 4 minutes, once).
     A PNG or JPEG is one flat piece, so only the whole body moves: `mascut character draw picture.png` draws it again from pieces that can move.
     No drawing? `mascut character draw "a tired robot in a green hoodie"` draws one (1 to 2 minutes). Show it to the human, change it with
     `mascut character draw <file.svg> "bigger glasses"`, then `mascut character new <file.svg> --name NAME`.
     `mascut character build <folder>` makes one that acts with its brows, eyes and gaze, from several poses and one face (below).
   - `--background black` (or `#rrggbb`, or a picture or video file) instead of the faint grid.
   - `--own-media`: nothing from the internet: no memes, GIFs, photos, logos or clips, only text, code, diagrams, numbers and
     the character. For "no memes", "raw video", "no external media". Mascut also understands these words inside `--idea` and
     `--change`. If they only dislike memes but want real photos, do not use it: write that into the idea.
   - `--sounds`: a few sound effects at the strongest jokes and reveals. `--music fun` (or chill, upbeat, groovy, warm, adventure, tense, sad,
     or an audio file): quiet music under the voice. Leave both out unless the human wants them (`audio.md`).
   - `--format vertical` for Shorts and Reels. `--lang hi` for Hindi. `--source URL` for a page it must be built on.
   - `--with codex` when you are Codex, `--with antigravity` when you are Antigravity, `--with opencode` when you are OpenCode, so that
     the planning runs on the same account. `mascut agents` lists what is here and signed in.
3. **Plan first:** add `--plan-only`. It takes 2 to 5 minutes and stops before anything is downloaded. Read `<dir>/storyboard.md` next to the
   narration: does every picture show what is said, and does the character's mood fit what the speaker is *doing*
   (`character.md`)? Fix with `mascut create --resume <dir> --change "what should be different"`. If the human wants to
   approve it, show it to them now. `--change` changes the shots and moods, not the spoken words: for other words or
   another length, save the new text and start again in a new folder with `--script` (about 3.3 words a second).
4. **Make it:** `mascut create --resume <dir> --yes`. This takes 5 to 15 minutes for a minute of video.
   Wait for it: run it in the background only if you are told when it ends, and otherwise with the longest timeout you have.
   One video at a time on one computer: two at once can use up its memory. If it was cut off, the same `--resume` command carries on where it stopped.
5. **Look:** `mascut frame <dir> --every 2`, open the picture, and fix single things with `mascut edit` (`editing.md`).
6. **Export:** `mascut render <dir> --quality final -o <dir>/<name>.mp4`. If it refuses because of pictures nobody has cleared, tell the human
   which ones and let them decide about `--allow-unverified`.
7. **What goes next to it**, when they want to publish: `mascut thumbnail <dir>` makes three thumbnails, `mascut publish-kit <dir>` writes titles,
   description, tags and subtitles into `<dir>/publish/`. Look at the thumbnails; to change one, `mascut edit <dir>/publish/thumbnail-2 …` like any
   project, then `mascut thumbnail <dir> --refresh`. Without an AI: `--words "2 TO 4 WORDS"`.
8. **Report** the path of the MP4, what is unverified in the credits, and anything that still looks wrong. Never publish it.

## More of the same video

`mascut extend <dir> "what comes next, in 30 seconds"` writes, reads, plans and builds a new part in the project and joins it in. It knows what was
said and shown before and after, uses the same voice, look and character, and leaves everything else as it is.
- Where: at the end, or `--after b05` (`mascut timeline <dir>` shows the sentences), or `--after start`.
- From the human's own recording: `--audio part.mp3`. If the video is read by a person, ask for one: a machine's voice in the middle stands out.
  From finished words: `--script part.txt`. How long: `--seconds 40`, or "to 3 minutes" in the text.
- `--plan-only`, then `--resume --change "..."`, then `--resume --yes`, exactly as with `create`. `--media`, `--source` and `--sounds` work too.
- Asked for ideas? Read `script.txt` and offer two to four scenes in one line each, with their place and length. Extend only when the human has chosen.
- "Take it out again" is `mascut edit undo --dir <dir>` right after it.

**Long videos.** There is no limit in Mascut: over 100 seconds it writes in chapters and works in parts of about a minute. It takes 10 to 20 minutes and
about the tokens of one short video for each minute, so tell the human before you start ten minutes of video, and offer to begin with the first two.
Everything finished is kept. After a limit, an error or a restart: `mascut create --resume <dir> --yes` (or `mascut extend <dir> --resume --yes`).

**In a sandbox** (Codex, or Claude Code with one): `mascut create`, `render` and `frame` start an AI, Chrome and FFmpeg and use the network, so
ask to run them outside of the sandbox. "Could not answer" or a Chrome that does not start means you are still inside. Do not write a
storyboard yourself instead: say what is blocked.

Free by default: the voice runs on this computer. Ask before `--engine elevenlabs` or `sarvam`, because they cost money.

## A character that acts with its face

`mascut character build <folder> [--name N]` needs no AI and takes a second. Run it again after every change to the files.

```
poses/palm.svg …   one drawing per pose. Each has a layer (id) "face": the empty skin of the face.
                   Whatever has to lie over the face (hair, a hand, outlines) comes after that layer.
face.svg           one face, with these layers:
                   browL browR · eyeL-top eyeL-bottom eyeR-top eyeR-bottom (the lid lines, as open strokes)
                   irisL irisR (drawn whole, also what the lid hides) · pupilL pupilR
                   mouth-smile-open …: smile | flat | frown, then closed slight open wide teeth round pucker lip
figure.json        optional: { "name": "…", "poses": { "palm": { "move": [7,2], "face": [669,362,212,0] } },
                   "moods": { "sad": { "body": "pockets", "look": {…} } } }
```

- L and R are sides of the picture. `face` is [middle x, middle y, width, degrees] in the pose's coordinates; `move` lines the bodies up
  so the figure does not jump between poses (align something that never moves, such as a zip or collar).
- Names of poses that find their moods by themselves: `palm` `open` `pointing` `finger` `pockets` `fists` `chin` `forehead` `shrug` `shock`;
  a pose named after a mood is used for that mood. Missing mouths are replaced by the nearest one, so start with closed, open, wide and round.
- Then look at the sheet it prints, at full size: brows hidden by hair, a mouth on the jaw, a face too far to one side. Correct `figure.json`.
- `mascut character use <name> <project>` puts a saved character into a project you build by hand.
- Only have a flat PNG of each pose? `scripts/trace-pose` in the Mascut project turns one into layers.

## By hand (copy this checklist and tick it off)

```
- [ ] 1. Script      → references/script.md
- [ ] 2. Voice + sync
- [ ] 3. Shot list   → references/shots.md
- [ ] 4. Assets      → references/assets.md
- [ ] 5. plan.json   → references/plan-schema.md (+ motion.md, audio.md, formats.md)
- [ ] 6. Validate, look (`mascut frame`), fix with `mascut edit` (loop until clean)
- [ ] 7. Freeze and hand over
```

Read `collage.md` before planning shots and `memes.md` before choosing any meme or GIF.
A website, app, article, terminal or a person's own voice in the video? Read `recordings.md` first: when to zoom, how a click lands on its word, when to clean a voice.
`mascut capture web|project|app|screen` films a website, the person's own project, a program or their screen, with clicks and typing; `mascut media` keeps their own pictures and clips (both in `assets.md`).
`mascut assets meme "<name>"` shows GIFs and transparent stickers on one lettered sheet; `mascut assets cutout <id>` removes a background, also from moving clips.
A project with its own talking character (an asset of kind `character`)? Read `character.md` too.

1. **Script.** `mascut new <dir> --title "…" --format landscape|vertical|portrait|square`. Write `<dir>/script.txt`
   by the formula in `script.md` (about 210 wpm, a hook in the first sentence, a joke every 10–15 s).
2. **Voice and sync.** If the human sends a recording, run `mascut plan init <dir>` and then `mascut voice <dir> --from <file>`: it cleans, transcribes and syncs in one go, also for a finished video (see "A person's own voice" in `editing.md`). Add `--shorten-pauses` for a fast video. One angry line can be shouted with `--line b33 --shout 3`. Otherwise run `mascut voice <dir>`. It is free and runs on this computer; ask first before ElevenLabs or Sarvam, because they cost money. Then run `mascut plan init <dir> && mascut transcribe <dir> && mascut plan sync <dir>`. Every beat now has real start and end times.
3. **Shot list.** Before touching JSON, write the table from `shots.md` in `notes.md`. Every row is: time | exact words | what is on screen | source. A new picture lands every 2–2.5 s (1.5 s for 9:16), and an element changes every 1–1.5 s. Reject any row where the screen does not show what the words say.
4. **Assets.** Fetch real things: footage of the actual person or product, real logos, real headlines, memes, cutouts. Use `mascut assets search|add|logo|clip|shot|cutout|key` (see `assets.md`). Then look at every file you fetched, because a wrong logo or a blurry face ruins the shot.
5. **plan.json.** For each beat:
   - fill `visual`, then `shots` (extra cuts inside the beat);
   - add `overlays` (stickers, name tags, arrows, pointers, cutouts, free `text`);
   - set `transition` on about 1 cut in 5.

   Change only these fields plus `notes` and `commentary`. Never hand-edit `start` or `end`, except on beats the human has `locked`.
6. **Check.**
   - Run `mascut plan validate <dir>`. Fix every error, and fix or justify every warning.
   - Look with `mascut frame <dir> --every 2` (seconds, not minutes) and fix with `mascut edit`
     (`references/editing.md`). Render (`mascut render <dir>`, then open `renders/contact-sheet.png`) only at the end.
     In every look, check four things:
     - text is readable on a phone;
     - nothing covers a face;
     - nothing sits in a safe zone;
     - there are no two similar shots in a row.
   - Fix and render again.
7. **Hand over.** Run `mascut plan freeze <dir>` before the human edits. After their edits, run `mascut learn <dir>`. The human approves each lesson.

## Hard rules
- **Literal visuals.** The picture shows what the sentence says: a named person is real footage or a real photo of them, and a named product is its real logo or UI. A logo alone on black is a last resort (at most 1 shot in 8).
- **No dead air on screen.** Nothing may stay static for more than 1.5 s (1.2 s for 9:16). A long shot must keep building: diagram parts, counters, cards stacking, a highlighter sweep.
- **One long build per video.** Make one diagram or counter of 15–35 s for the "how it works" part, animated step by step.
- **No presenter on camera**, except the project's own drawn character (`character.md`). Add no captions in 16:9. Use word-chunk captions in 9:16 (on by default).
- **Short third-party clips.** Any third-party clip stays under 5 s per shot with narration over it (`"commentary": true`). `credits.md` records every source.
- **Never copy the channel.** Never copy Fireship's name, title card, logo, music or catchphrases. Copy the grammar, not the brand.
- **`plan.json` is the source of truth.** Never edit `build/`, `lessons.md` or this file.
- **After the first draft, change the video with `mascut edit`**, not by rewriting plan.json. The human may be
  watching in the editor, and each command is a checked change they can undo (`references/editing.md`).
- **Never publish or post anything.** Never print or ask for API keys: they live in env vars.

## References
- `references/fireship-study.md`: the measurements, structure and device catalogue this skill is built from.
- `references/script.md`: hook, structure, the 7-step explanation, jokes, words per minute.
- `references/shots.md`: the shot list, device catalogue and budgets per minute.
- `references/collage.md`: how to fill a shot with cutouts, stickers and cards.
- `references/memes.md`: choosing memes and GIFs.
- `references/character.md`: the talking character: which mood for which sentence, where it stands, how often it is seen.
- `references/character-study.md`: the measurements behind it: pace, gestures and mouth of a channel with a drawn narrator.
- `references/assets.md`: where to get footage, logos, memes, photos, screenshots, cutouts and chroma key.
- `references/plan-schema.md`: every field of plan.json.
- `references/editing.md`: `mascut timeline`, `mascut edit` and `mascut frame`: see, change and look at the video.
- `references/recordings.md`: **when and how** for screen recordings: filming, clicks on the word, zooms, click sounds, marked articles, cleaning a voice, the last check.
- `references/motion.md`: zooms, transitions, pops, and custom GSAP scenes.
- `references/examples.md`: finished sentences from good videos, as JSON. Read it before writing shots yourself.
- `references/audio.md`: voice, music that any video may use, sound effects, loudness.
- `references/sound-study.md`: the measurements behind the sound rules: how many, how loud, and when.
- `references/formats.md`: sizes, safe zones, captions per format.
- `references/lessons.md`: the human's approved corrections (these win).
- `examples/`: complete plans for a 16:9 video and a 9:16 short.
