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

A ref names a beat (`b03`) or an item inside it: `b03:shot:1`, `b03:overlay:0`, `b03:sfx:2`.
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
| Remove items | `mascut edit delete b02:overlay:1 b02:sfx:0` |
| Add a sticker | `mascut edit insert overlay --at 3.2 type=sticker text="one owner" style=red` |
| Add a shot (it overwrites what was there) | `mascut edit insert shot --at 5 --end 6.4 type=image asset=ferris` |
| Add a sound effect | `mascut edit insert sfx --at 2 sound=whoosh` |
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
