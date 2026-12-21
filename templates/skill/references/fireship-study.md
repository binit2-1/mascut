# Study: what a Fireship "Code Report" is made of

Measured 2026-12-21 from three December 2026 uploads (5:36–6:05 each, 1280×720 at 23.976 fps):
- "Computers have 11 years left to learn how to count..."
- "Jensen's worst month just got even worse..."
- "OpenAI just crashed Anthropic's trillion-dollar party..."

The measurements are:
- frame differences from ffmpeg `scene` (threshold 0.12, merged within 0.25 s);
- contact sheets every 3 s;
- 4 fps strips of two stretches;
- local Whisper transcripts.

They agree with open-edits' independent study (107 cuts in 340 s, median 2.2 s).

Learn the grammar here; never copy their assets, the "Code Report" name, their title card or their voice.

## Numbers

| | 2038 video | Nvidia video | OpenAI video |
|---|---|---|---|
| Visual changes | 115 | 96 | 111 |
| Median shot | 2.5 s | 2.6 s | 2.0 s |
| Shots > 3 s | 41 % | 44 % | 32 % |
| Shots > 5 s | 20 % | 23 % | 15 % |
| Longest | 33 s (counter/diagram build) | 36 s (diagram build) | 21 s |
| Words per minute | 215 | 211 | 209 |
| Pauses > 0.35 s | 0 | 0 | 0 |

So, in rules:
- **Cuts:** a new picture about every 2–2.5 s.
- **Long shots:** a shot over 5 s is allowed only when something inside it keeps building. That means:
  - a diagram;
  - a counter;
  - a highlighter sweep;
  - cards stacking.
- **Element changes:** an overlay change (sticker, arrow, hand pointer, highlight) lands about every 1–1.5 s, even inside one shot.
- **On-camera presenter:** never. Burned-in captions: none in 16:9.

## Hooks (first sentence, verbatim pattern)
- A date or time plus an absurd consequence: "On January 19th, 2038, at 3:14 AM, … computers will think it's Friday the 13th, 1901."
- "Yesterday, while you were [relatable dev chore], [big name] was [scandal]."
- "Last week, it looked like it was so over for X. … But behind the scenes …"

Then comes the news in one run-on sentence, then "In today's video, we'll find out why …, why …, and why …" (three promises).

## Structure of one video (the same in all three)
1. **Cold open (0:00–1:00):**
   - a kinetic text card on black ("YESTERDAY...", "LAST WEEK...", a date and time);
   - then rapid evidence: headlines, footage of the people involved, memes;
   - "In today's video..." lands around 0:20–0:25 with the promise.
2. **Title card about 0:57–1:03:** show name and the date in red, scaling in with a light sweep, under 2 s.
3. **Context and history:**
   - year stamps;
   - name tags on archive photos;
   - document highlights.
4. **How it works:** one long built diagram (20–35 s), animated step by step. Examples:
   - data blocks flowing into a GPU box;
   - a 32-bit counter filling up and turning red.
5. **The news in detail:**
   - benchmark tables with highlight boxes and a hand-pointer emoji;
   - stacked tweet cards;
   - price stickers.
6. **Sponsor segment, then an outro of a few seconds.**

## Device catalogue (with an example timestamp)
- **Kinetic text on black.**
  - Huge condensed caps with a white glitch, VHS or slice transition.
  - Examples: "JANUARY 19TH, 2038...", "TO MAKE MATTERS WORSE...", "THAT'S".
- **Full-bleed real footage** of the exact person, place or thing said, often with a slow push-in.
  - Examples: Ken Thompson and Dennis Ritchie at a PDP-11; Jensen at a hearing; a guitar solo.
- **Literal stock clip for an idea.**
  - Examples: a hooded hacker typing ("GET TIME-PWNED" sticker); a man in a plane seat.
- **Article and document card** (white, black text) with a **yellow highlighter** on the key clause. It slides or bulges in, and sometimes a hand 👉 emoji or a big red curved arrow points at it.
- **Stacked headline and tweet cards.**
  - 2–4 cards overlapping with a slight tilt.
  - Each tweet keeps its avatar, handle, X mark and stats row.
- **Name tag:** red block, white condensed caps, bottom left of a person ("KEN THOMPSON", "DARIO AMODEI").
- **Cutouts, background removed:**
  - a person, product, chip, cat meme or bodybuilder doge slides or pops in over another shot;
  - often a meme face composited onto real footage (a meme horse head on a real horse);
  - chips floating in a group with a slight tilt.
- **Meme cut-ins:**
  - full frame for 0.5–1.5 s (Pikachu, a screaming horse, Doge/Cheems, a kid reaction);
  - or a meme as a sticker on the current shot.
- **Logos:** a real logo, large, often with a wordmark (NVIDIA vs Huawei, CANN). Sometimes a logo is placed comically on a photo, like a logo on a potato.
- **Data shots:**
  - pixel-font labels with blocks and grids on black;
  - number cards ("86,454 VERTICES" counting up, "28 BONES");
  - spec comparison tables ("RUBIN vs 950DT");
  - year stamps ("2024", "AUG 2013") in a pixel or condensed font.
- **Comic and hand-drawn panels:** xkcd-style frames and doodle reaction images.
- **Stickers on shots:**
  - red block ("A FLOP?", "$40 OUT");
  - yellow price or label ("COST PER TASK");
  - outline stamp ("HAHA NICE");
  - comic word ("T.M.B.Bs").

## Motion and transitions (seen at 4 fps)
- **Hard cuts are the default.** About 1 cut in 5 uses an effect:
  - **Bulge/fisheye pop:** the next card blows out of the centre with barrel distortion (about 0.25 s).
  - **Ink or liquid smear:** about 0.5 s, between two real images.
  - **Glitch:** RGB split and horizontal band slices, 2–3 frames.
  - **Diagonal wipe**, white or black (about 0.25 s).
- **Inside a shot:**
  - elements pop in with overshoot;
  - counters roll;
  - diagram parts slide in on a beat;
  - stills get a slow push.

  Nothing stays perfectly still for more than about 1.5 s.

## Type and colour
- **Background:** near-black (#0d0d0f). Accents: red (#e6243a), yellow highlight (#ffd400 on text, #f7a458 for orange), green and cyan for diagram blocks, purple frames.
- **Fonts:**
  - heavy condensed caps (Anton/Oswald-like) for stickers and name tags;
  - a chunky comic display (Bangers / Luckiest Guy-like) for kinetic words;
  - a pixel font (Press Start 2P-like) for labels, years and diagram captions.
- **Text:** stickers carry a thick black stroke when they sit on footage.

## Titles (channel page, Dec 2026)
- A lowercase sentence that ends in "...", 5–9 words.
- The structure is a teaser with tension: "X just did Y...", "Computers have 11 years left to learn how to count...".
- Typical length is 4:30–6:30.
