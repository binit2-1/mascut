# Screen recordings, zooms, clicks and a real voice: when and how

Learned while making finished videos, among them one in which Mascut films itself. Read this before you show a website, an app, an
editor, an article or a terminal, and before you work with a person's own recording. Options are in `assets.md`, `editing.md` and `audio.md`.

## The order of work

Do it in this order. Each step moves or replaces what the next one is placed on.

1. **Voice:** clean, shorten the pauses, replace unclear lines, then the shout (`editing.md`).
2. **Times:** read when every word is said, from `audio/transcript.json` and `mascut timeline`. Everything below lands on a word.
3. **Pictures:** write the shot list, film, look at each clip.
4. **Zooms:** camera points on the words.
5. **Click sounds:** `mascut sound clicks`, after the last change of the shots.
6. **Check:** frames, then the draft, then the finished file.

## Which picture for what

| The narration talks about | Show | How |
|---|---|---|
| using an app or a website | a recording of exactly that action | `capture web`, `project` or `app` |
| what an article or a page says | the page with that sentence marked | `capture web … --do 'mark "…"'` |
| a command | a real terminal, typed live, with its real output | `capture app` with their terminal, a neutral prompt (no name, no folders), large type |
| code | a clean code picture or the `code` shot, the smallest real snippet | at most about 12 lines |
| "it checks", "it fixes" | before, a red ring on the mistake, after | real pictures from the real work, never invented ones |
| something with no picture of its own | the narrator, a meme or a cutout | `character.md`, `memes.md` |

A recording has to prove something. If a still would say the same, use a still.

## Filming

- **Rehearse with `--shot` first** and look at it: is the right thing on the screen, is something private in it, is the text large enough?
- **One recording, one idea.** The page before, one to three actions, the result. 2 to 5 seconds in the cut.
- **Bring the page into the right state first.** A change must be visible: to show "angry", start from a happy face, not from an angry one.
- **Leave air:** `wait 0.8` after the last action, so the result can be read and there is something to trim.
- **Never two programs working on one project** while you film. One saves, and the other shows "the project changed" in the middle of the take.
- **Slow answers** (an AI, a build, a search) are waited for with `wait` (at most 20 each, several in a row) and then cut out: one shot until it is
  sent, the next from just before the result. Cut at the same camera position and nobody notices.
- **Watch the whole take** as a row of frames before you use it: menus really opened, no error bar, no half-loaded page, no private names.
- **An editor or player that plays** can be filmed while it plays: sound and video stay in time.

## A click lands on its word

The clip knows its clicks (`spots`: `at` in seconds of the clip). With the word's time from step 2, the start of the trim is:

```
trim start = time of the click in the clip − time of the word, counted from the start of the shot
```

Click at 5.87 s in the clip, the word "face" 0.78 s into the shot: `"trim": [5.09, …]`.

- Several clicks in one sentence rarely fit at once. Give each its own shot with its own trim, or film again with other `wait`s.
- **Keep the slide.** The pointer needs about half a second to travel. Start the shot before it sets off: the eye follows it to the button.
  A click that appears from nowhere is not understood.
- The result belongs on the word that names it: click on "pick", the angry face on "angry".
- Do not cut within 0.3 s after a click: the blue rays and the change have to be seen.

## Zooms

The camera has one job: show where to look, a moment before it matters.

**By itself:** a recording with clicks in a `screen`, `clip` or `footage` shot goes from click to click. Leave it alone if that shows everything.

**With your own `camera` points** when a click changes something elsewhere, when the shot is short, or when there is no click:

```json
"camera": [
  {"at": 0.02, "x": 53, "y": 33, "closer": 1.5, "dur": 0.02},
  {"at": 1.45, "x": 67, "y": 33, "closer": 1.5, "dur": 0.8}
]
```

- `at` is the moment of *arrival*. Arrive 0.1 to 0.3 s before the click or the word. `dur` is how long the move takes.
- The first point with `dur` 0.02 starts the shot already close. Use it for shots under 2 s: there is no time to travel.
- **How close:** 1.4 to 1.6 for a part of a window, 1.8 to 2.2 for one button or a text field. Over 2.2 it gets soft and people lose their way.
- **How fast:** 0.6 to 0.9 s for a move inside a fast sentence, 1.2 to 1.5 s when there is time. Below 0.5 s it feels like a jolt; then cut instead.
- **How often:** one move per idea. Hold still for at least 0.8 s after it. In, out, in again within three seconds makes people seasick.
- **Across, not out and in:** if the second place is near, go straight there at the same size.
- **Cause and effect in one picture:** choose `x`, `y` so that the button *and* what it changes are both visible, then move to the result.
- **Shots that follow on** from the same recording start where the last one ended: the same `x`, `y`, `closer`, with `dur` 0.02.
- The point is the middle of the view. Near an edge the picture stops at the edge, so 5 or 95 looks the same as about 25 or 75 at twice the size.
- **Stills** get `zoom: push`. A sheet full of detail is better as an `image` overlay on black: it does not drift, and its edge is not cut off.
- No zoom on a face that is talking, and none on a full terminal line that has to be read from its start. Follow the typing instead: a point left, a
  second one right, with the length of the typing between them.

## Click sounds

- `mascut sound clicks <dir>` puts one on every click that is *seen*, on the frame where the rays start.
- Use it whenever a pointer is on the screen. A click you see but do not hear feels dead.
- Run it again after the shots changed. If a script of yours writes `plan.json` again, run it after that every time.
- No typing sound under a voice. One click per press, never on a cut.
- They stand clear of the voice without being turned up. Check the first one if somebody starts to speak on the same frame.

## An article

1. Find the sentence that says it. A page without it is the wrong page.
2. `mark` that sentence, or the headline: at most two lines, the words exactly as on the page.
3. Close enough to read on a phone (`closer` 1.5 or more), the marked line in the upper half.
4. The marker starts on the word and is done when the sentence ends. Hold the finished mark for half a second.
5. Nothing covers the line: a narrator or sticker stands in a lower corner, small. Write the address into the credits.

## A person's voice: when to do what

| You hear | Do |
|---|---|
| a phone recording, a bit of room | `mascut voice <dir> --from file`: it cleans by itself |
| still an echo or a hum afterwards | the same with `--clean strong`, from the **original** file |
| a studio microphone, or a file that was mixed already | `--clean off`: cleaning takes life out of good sound |
| gaps between sentences | `--shorten-pauses`. Write `...` in the script where the silence is the joke |
| one word nobody understands, or a slip ("four... fifty-four") | first try to save the take (below), then ask for that line again: `--line b08` |
| tapping, a chair, a cough in a gap | record the line again. The pause tool can take a loud noise for speech and leave the gap |
| one outburst ("I am angry!") | `--line b33 --shout 3`, last |
| a small mistake that sounds human | leave it. Ad-libs and a laugh are better than the script |

**One sentence in another voice is heard at once.** A cloned or computer voice between real sentences sounds like another room, even when the words
and the loudness are right. Viewers notice it more than a small mistake. So, in this order:

1. **Save the take.** Very often only a false start is in the way. Look at the loudness of that second in steps of 0.03 s, cut the extra
   syllable out in the gaps around it, and join the ends with a 10 to 15 ms crossfade. Transcribe the result: it has to say the right words.
2. Take the sentence from the narration that was **cleaned already**, and put it back with `--line b49 --clean off`. Cut from the raw recording it would
   sound different from its neighbours.
3. Ask the person to say that one sentence again: same phone, same room, same distance.
4. A cloned voice only if none of this works and they agree. Then whole paragraphs, not one sentence, and tell them where it is.

- Never clean twice, and never clean a voice made by a computer.
- After cleaning, listen to the first words of a sentence: strong cleaning eats quiet beginnings.
- Loudness is set by Mascut (about −14 LUFS, peak at or under −1 dBTP). Do not turn anything up to be louder than that.
- Music stays about 30 dB under the voice.

## Looks that work

- One background for the whole video. On plain black, recolour a meme with a white background or show it as a cutout; a white box jumps out.
- Use the famous version of a meme. A home-made version of a joke everybody knows is weaker.
- A person, channel or product that is named gets its own real picture. Look at it at full size: the first search result is often somebody else.
- **The hard cut is the joke:** something grand on the first half of the sentence, something small on the word that takes it back. No transition.
- A thing that draws itself (a tick, an arrow, a ring) needs 0.5 to 0.8 s. Start it early enough to be finished before the cut.
- A long stretch of screen recordings needs a face, a meme or a big word every 5 to 8 seconds.
- Claims about others stay fair and measured: show the command and its real output, and a small line saying how it was measured.

## The check before you call it finished

1. `mascut frame <dir> --at …` with **one frame for each sentence**, taken in the middle. Does the picture say what the words say?
2. For each click three frames: just before, on it, 0.3 s later. Pointer on the button, rays seen, result seen.
3. Black or empty moments. One or two frames before something pops in are fine; half a second is a hole.
4. The cuts: nothing half drawn, no text cut off, nobody covered.
5. The voice, once from start to end without pictures: does any sentence come from another room, louder, duller or closer than the one before?
6. Export a draft and look at **that file** too. Then the final export, and the same look once more.
7. Tell the person what you could not judge. You cannot hear whether a joke lands: ask them to watch once with sound.
8. Say which pictures, clips and songs belong to others. `credits.md` does not know where the person's own files came from: add those lines by hand.
