# Editing the timeline (the tools the editor uses)

The human may have the project open in the Mascut editor while you work. Change an
existing video with these commands, not by rewriting plan.json, so that every change is:
- **checked:** an edit that would break the build is refused, and nothing is saved;
- **one undo step:** the human can press Ctrl+Z on your change, or you can run `mascut edit undo`;
- **live:** the editor reloads within a quarter of a second and the human sees it happen.

Write plan.json directly only for the first draft (workflow step 5). Use these commands for everything after that.

## See what is there

```
mascut timeline <dir>            # beats with their words, and every item with its ref and times
mascut timeline <dir> --at 6.2   # only what is on screen at 6.2 s
mascut timeline <dir> --json     # for scripts
mascut frame <dir> --at 6.2                # render that frame (PNG), then read it
mascut frame <dir> --at 2,6.2,11           # several → one labelled contact sheet
mascut frame <dir> --every 2               # the whole video, a frame every 2 s
```

`mascut frame` uses the export's renderer, so the frame is exactly what the video will show.
It takes about a second, against a minute or more for a full render. Look after every
visual change; the human will.

## Refs

A ref names a beat (`b03`) or an item inside it: `b03:shot:1`, `b03:overlay:0`.
Shot 0 is the beat's main visual. Indices change when items are added or removed in that
beat, so run `mascut timeline` again after inserts and deletes instead of guessing.

## Change things

All times are **seconds from the start of the video**, not from the start of the beat.
Add `--dir <dir>` (default: the current folder).

| Goal | Command |
|---|---|
| Move a sticker, shot or sound | `mascut edit move b02:overlay:0 --to 5.5` |
| Make a shot or overlay shorter or longer | `mascut edit trim b02:shot:1 --end 6.8` |
| Add a cut | `mascut edit split --at 3.3`, then `set` the new shot |
| Remove items | `mascut edit delete b02:overlay:1` |
| Add a sticker | `mascut edit insert overlay --at 3.2 type=sticker text="one owner" style=red` |
| Add a sound effect after a word | `mascut sound add buzzer --word "one mouth"` (then `move`, `trim`, `set`, `delete b03:sound:0` like an overlay) |
| Change the music | `mascut music add yippee`, `mascut music none` |
| Add a shot (it overwrites what was there) | `mascut edit insert shot --at 5 --end 6.4 type=image asset=ferris` |
| Change fields | `mascut edit set b01:shot:2 type=kinetic text="it fights you" transition=glitch` |
| Remove a field | `mascut edit set b01:shot:2 zoom=null` |
| Move a sentence boundary | `mascut edit edge b03 --at 9.1` (locks both beats: sync keeps your timing) |
| Several changes as one undo step | `mascut edit batch edits.json` (a JSON array; see `mascut edit -h`) |
| Leave a note at a time | `mascut edit mark --at 9.1 "the cut here feels late"` |
| Remove a note | `mascut edit unmark 0` |
| Take back your last change | `mascut edit undo` |

Values in `key=value` are read as JSON when they parse (`y=20`, `muted=false`,
`highlight=[2,3]`, `trim=[1.5,3]`) and as text otherwise. Fields and types are those in
`plan-schema.md`: unknown fields are refused, so read the error and fix the name.

Shots fill their beat end to end, with no gaps. Moving or inserting a shot overwrites what
was under it, and a split's second half keeps playing the clip from where it was.
Overlays and sounds move into whichever beat holds their new start.

## A person's own voice

Use this whenever someone sends a recording of the narration. Two commands do all of it. Do not clean
with FFmpeg yourself, do not place pictures again, and do not make a new plan.

| They recorded | Command |
|---|---|
| The whole script | `mascut voice <dir> --from recording.mp4` |
| Only one sentence | `mascut voice <dir> --from line.mp4 --line b08` |
| One sentence with other words | the same, with `--text "The new words."` |

The first one cleans the sound (echo, noise, boxy tone), finds every word, takes out sentences that were
not said, and moves pictures, cuts and faces with their words. Then:

1. Read what it prints. `Taken out` names dropped sentences. `Please listen` names words that may be
   unclear: tell the person the line and the time, and offer to replace only that line. Names are often
   flagged although they are fine.
2. Run `mascut render <dir>`.
3. Look at a frame on each key word. Fix a mood only where the new voice says the line with another feeling.
   Redraw a picture only if it shows the old voice, such as a sound wave.

If they still hear the room, use `--clean strong` on the original file, never on a cleaned one. It can
sound a little thin. `mascut edit undo` brings the old voice back. If a recording is refused because it does not say
the script, ask which words are right before you change anything. Find ids with `mascut timeline <dir>`.

### Shorter pauses

People leave gaps to breathe and to read the next line. For a fast video take them out right after the
recording, before you place pictures:

```sh
mascut voice <dir> --from recording.mp4 --shorten-pauses   # both at once
mascut voice <dir> --shorten-pauses                        # a voice that is already in the video
```

Pictures, faces, sounds and captions move along, and no word is touched. A pause inside a sentence becomes
0.14 s, after a sentence 0.26 s, and after `...` 0.55 s. So write `...` in the script where the silence is the
joke ("The honored one... Sorry."). By hand: Audio > Shorten the pauses in the voice.

### A shout: the same voice on top of itself

One angry sentence gets far stronger when copies of the same voice lie over each other, a little lower and
higher and a few hundredths of a second apart:

```sh
mascut voice <dir> --line b33 --shout 3    # 2 to 4 voices; 1 makes it normal again
```

- Give the outburst a beat of its own, and only the words that are shouted ("And now I'm angry!").
- Draw it as big as it sounds: mood `angry`, then two or three quick cuts closer on the stressed word (scale 60,
  then 80, then 110 and more, 0.15 to 0.2 s apart), `"move": "shake"`, and a dark red `backdrop` on the shot.
- Come back at once: the next line in the normal voice with a calm face. That contrast is the joke.
- At most once in a minute, and never for a sentence that explains something: words get harder to follow.
- Last step: record, shorten the pauses and replace lines first. A new recording takes the shout away.

By hand: click the sentence on the timeline, then Voice > Shout.

Tips for the person: 15 to 20 cm from the phone, a room with soft things in it, fan off, and send the file as
a document.

## Markers

`mascut timeline` lists markers first. The human drops them on the timeline (M) to point at a
moment, often with a note ("too slow here"). Treat a marker with a note as a request, and
remove it (`unmark`) once you have dealt with it. Leave your own marker when you want the
human to look at something you were unsure about.

## Etiquette when the human is editing too

- Run `mascut timeline` right before you edit: the human may have changed things since you last looked.
- Never undo the human's work to make room for yours. If a beat is `locked` (hand-timed), keep its times.
- Make one focused change per command (or one `batch`) and say what you changed, with refs and times,
  so the human can find it on the timeline.
