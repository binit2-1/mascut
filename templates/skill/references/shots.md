# Shot list and device budget

## Write the shot list first
In `notes.md`, before editing plan.json:

| time | exact words | on screen | source |
|---|---|---|---|
| 0.0–1.4 | "On January 19th, 2038," | kinetic "JANUARY 19TH, 2038..." on black, glitch in | – |
| 1.4–3.1 | "at 3:14 AM UTC," | alarm-clock cutout pops in, red sticker "03:14:07 UTC" | `assets cutout` of a clock photo |
| 3.1–5.0 | "computers will think it's 1901" | footage of a server room, sticker "1901" (pixel) | `assets clip ytsearch:"server room"` |

**Check each row:** does the picture show what the words say? If the words name a person, product, company, place or document, the shot is that real thing. Otherwise rewrite the row.

**Would a viewer who only hears this sentence know why they see this?** A link you must explain is a wrong picture. Real mistake:
"my budget is a hundred dollars" showed the GitHub page of nanochat, because its tagline says "$100". Nobody had named nanochat, and the
part on screen did not even say $100. Right: the narrator looking worried, an empty wallet, and "$100" landing on the words.
The same goes for a replacement when a picture cannot be found: "this is a YouTube video" lost its clip and got a portrait of a YouTube
founder. Right: any YouTube video that is recognisable as one, playing, with the logo or a label that says so.
Show a web page only where the narration talks about it or what it reports, with the matching words readable on screen.

## Pace

| | 16:9 long | 9:16 short |
|---|---|---|
| New picture (cut) | every 2–2.5 s (median) | every 1.5 s |
| Something changes on screen | every 1–1.5 s | every 1–1.2 s |
| Longest static | 1.5 s | 1.2 s |
| Effect transitions | about 1 cut in 5 | about 1 in 4 |
| Long builds (>5 s) | 15–20 % of shots, and only if building | one, ≤ 8 s |

**With a character** (`character.md`) the figures above still hold, but its change of mood counts as a change: beside it a picture may stay 3–4 s while the character makes two or three gestures. Expect about 35 visible changes a minute, a third of them only the character.

A beat (sentence) longer than about 2.5 s gets extra `shots`. A shot longer than about 1.5 s gets an overlay change (sticker, pointer, arrow, highlight).

## Device catalogue: what to use when
Budgets are per minute of a long video. Scale them down for shorts.

- **Kinetic words on black** (`kinetic`). Use for the very first shot, and for "TO MAKE MATTERS WORSE..." pivots. About 2 per video.
- **Real footage** (`footage`). Use for people doing things, products in use, places and events. This is the default whenever the words describe an action. 6–10 a minute.
- **Real photos** (`image` + `zoom: push`). Use for named people, archive history and objects. Put a name tag on the first appearance of every person. 4–8 a minute.
- **Evidence cards** (`cards`). Use for any claim that comes from a source: tweets, headlines, docs, changelogs. Stack 2–3. Highlight the exact phrase being read with `mark`, and add a 👉 `pointer` or `arrow` at it. 3–6 a minute.
- **Cutouts** (`cutout`, or an `image` overlay of a transparent asset). Use for a person, product or meme sliding over another shot. This is the "composited" look that makes it feel edited, not slideshowed. 2–4 a minute.
- **Meme cut-in** (`clip`, full frame 0.5–1.5 s, or an `image` overlay). Use for a reaction to the line just said: disbelief, pain, flex. About 1 every 15 s. It must fit the joke. A random meme is worse than none.
- **Logo sting** (`logo`). Use when a product or company is named for the first time, or for X-vs-Y. Never more than 1 shot in 8.
- **Counter** (`counter`). Use for any big number, year or date. Numbers roll; they don't just appear.
- **Diagram build** (`diagram`). Use for the "how it works" section, once, 15–35 s, with a new item or arrow every 1–1.5 s. The labels use pixel style, 30 px or more at 1080p, so they are readable on a phone.
- **Code** (`code`). Use for the smallest real snippet with one line highlighted, next to a reaction if possible.
- **Stickers on footage.** Use for jokes, prices, years and verdicts ("A FLOP?", "$40", "HAHA NICE"). 3–6 a minute. Never cover a face.

## Variety
- Never two shots of the same type in a row, except cards stacking and diagram steps.
- Alternate dark (cards on black, diagram) and bright (footage, photos) shots.
- Put the meme right after the line it reacts to (the beat ends, the meme lands, the next beat starts).

## Before you write JSON
Count the cuts. For 20 s there are at least 9 shots; for 60 s, at least 25. If there are fewer, split shots.
