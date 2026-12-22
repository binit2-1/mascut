# Collages, GIFs and cutouts

This is what makes a video look edited instead of like a slideshow. Counted in the first 90 seconds of
"Computers have 11 years left to learn how to count..." (2026-12-22): 22 hard cuts, but about 55 separate
arrivals, because most shots are built from pieces that land one by one on the words.

## What was on screen
| time | words | what was built |
|---|---|---|
| 0–5 s | "January 19th, 2038, at 3:14 AM" | black stage: the date writes on, slides up, a **walking alarm-clock GIF** pops in under it, then a red sticker with the exact time |
| 8–10 s | "Friday the 13th, 1901" | footage keeps running, a **cut-out masked Jason with flowers** slides in from the left, "FRIDAY 13TH", then "1901" bigger |
| 13–16 s | "two guys at Bell Labs" | a photo of an old terminal, the logo, then **two cut-out men** rise in front of it, one after the other |
| 18–20 s | "your microwave to your girlfriend's pacemaker" | a document stays in the middle; a **soft-edged photo** fades in on each side with a hand-drawn arrow |
| 25–27 s | "take advantage of it" | a **full-frame explosion** hides the cut to the hacker, a tilted red sticker lands |
| 34–36 s | "buying houses on a single income" | an old TV clip of a man jumping on his bed |
| 37–40 s | "Ken Thompson and Dennis Ritchie" | black stage: two **black-and-white cutouts**, each with a name tag, then a clock pops in between them |
| 41–44 s | "skip calendars altogether and just count" | archive photo with a soft edge, a calendar with a red X, then **Count von Count** |
| 81–83 s | "24 kilobytes to work with" today | black stage: an old chip with **weak Doge**, then a glowing PC with **buff Doge** |
| 87–89 s | "plenty of devices running 32-bit chips" | black stage: **eight cut-out gadgets** land one after another |

## The recipes
Use a different one each time. `plain` is the empty black stage; every piece is an overlay with its own `at`.

1. **Text sandwich.** `plain` + big `text` on top (y 18, size 130–190, typeface `comic`, color `cream`) + a GIF sticker in the middle (scale 26–34) + a red `sticker` below (y 82).
2. **Walk-on.** Footage or a photo keeps running, a cutout enters from the `left` or `right` at scale 38–55, and the words go on the free side.
3. **Line-up.** `plain` + one cutout per named person or thing (x 28 and 72, scale 34–42, style `bw`, enter `bottom`), a `sticker` with each name under it, then a prop between them.
4. **Versus.** Left: old, small, sad (weak Doge, scale 18). Right: new, huge, glowing (buff Doge, scale 42, enter `slam`).
5. **Pile-up.** `plain` + 5–8 cutouts for a list, 0.2–0.3 s apart, spread over the frame, tilted ±6–14°, enters `drop` and `pop`.
6. **Side notes.** A document or headline in the middle, `soft` pictures left and right, an `arrow` to each.
7. **Reaction corner.** Any shot + a moving cut-out reaction (`how: "moving"`) bottom right at scale 26–34, `at` the punchline.
8. **Cover the cut.** An explosion, fire or smoke GIF sticker at x 50, y 50, scale 110, 0.25 s before a cut, 0.5 s long.

## Motion rules
Adapted from LottieFiles' motion-design skill (MIT) to this pace.
- **On the word.** A piece lands exactly when its word starts, never before it. A joke lands on the last word.
- **One hero at a time.** The most important piece is the biggest and comes last or with `slam`. Leave 0.2 s before the next one.
- **Three layers.** Something arrives (primary), something small keeps moving (`move`: float, bob, wiggle), and the stage itself is calm.
- **Only one or two pieces keep moving.** Never put `move` on everything. GIFs already move: give them none.
- **Weight.** Heavy things `drop` or `slam`; light things `pop`; people walk in from a side or rise from the `bottom`; a wheel or coin may `spin`.
- **Leave faster than you arrive.** Use `exit` only when a piece leaves before its shot ends.
- **Keep apart.** Pieces may touch, but never cover a face, a word or a logo. Vary the size: one big, the rest clearly smaller.
- **Words are pieces too.** Put the two or three words that matter on screen as big `text` (size 130 or more) or a `sticker`. Never the whole sentence.
