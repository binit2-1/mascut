# The character

A drawn figure that tells the story as if the owner of the channel stood in the video. Mascut moves its
mouth to the sounds of the voice, makes it blink, and changes its pose when the mood changes. You choose when it is there, where, and in which mood. The measurements are in `character-study.md`.

```jsonc
{ "type": "character", "mood": "explaining", "at": 1.2, "x": 21 }              // lower left, hand towards the content on its right
{ "type": "character", "mood": "idea", "at": 3.1, "x": 21 }                    // same place: it only changes its mood
{ "type": "character", "mood": "worried", "at": 0, "x": 50, "scale": 50 }      // big, over a plain shot
```

`x` is its middle (21 when left out), `scale` its width in % of the frame (32 is usual in a wide video, 62 in
a tall one). Leave `y` out: it stands on the lower edge. `flip: true` turns it round: use it when it stands on
the right, so its hand still points to the content. `enter` is `bottom` (default), `left`, `right` or `pop`.

## Mood: what is the speaker DOING with these words?
Not what the words are about. Ask "with which gesture would a person say this to a friend?"

| the speaker … | mood |
|---|---|
| tells, describes, shows something beside it; the usual one | `explaining` |
| presents, "there it is", "that's all", takes it easy | `open` |
| names one exact thing you can see beside it | `pointing` |
| makes a point, "but", "you see", "first", "only one way" | `idea` |
| wonders, "what if", weighs options | `thinking` |
| has a problem, winces at a price or a bug, confesses | `worried` |
| does not know, is embarrassed, makes a weak excuse | `unsure` |
| announces something it looks forward to, cheers | `excited` |
| is content, sums up a good end, is smug | `happy` |
| shows off something of its own that worked | `proud`: blushing cheeks, sparkling eyes |
| cannot believe it: once, for the one fact that is really shocking | `surprised` |
| objects, defends itself, rants | `angry` |
| gives up, has lost something of its own | `sad` |
| expected more, is tired of it, "again?" | `disappointed`: bags under the eyes, a grey forehead |
| is worn out: the tenth retry, 3 a.m., a meeting that never ends | `tired`: heavy lids, wrinkles, tongue out |
| exaggerates its misery as a joke | `crying`: streams of tears, white eyes |
| says nothing while a clip or quote speaks | `neutral` |

Real mistakes from a draft, and what is right:

| sentence | wrong, because it acts out the topic | right |
|---|---|---|
| "In May 1995, Brendan Eich built the first prototype in ten days." | `surprised` at a date | `open`, then `idea` on "in ten days" |
| "You've spent longer picking a framework." | `happy`, thumb up | `idea`: a tease |
| "That ruled out Scheme, Python and Perl." | `sad`, crying about languages | `explaining`: it is telling |
| "He delivered Mocha, Scheme wearing a Java costume." | `excited`, arms up | `open`: here it is |
| "The catch?" | – | `thinking` |
| "typeof null still returns object." | `surprised` | `worried`: here we go again |

## The face: what makes it a person

`"face"` changes the face for one moment, on top of the mood. Leave out what the mood should decide.

```jsonc
{ "type": "character", "mood": "neutral", "at": 1.4, "x": 57, "y": 77, "scale": 78, "face": { "brows": "right-up", "mouth": "smirk" } }
{ "type": "character", "mood": "neutral", "at": 0.8, "face": { "eyes": "squint", "brows": "down", "gaze": "content", "mouth": "flat" } }
```

| field | words |
|---|---|
| `brows` | `up`, `down`, `left-up`, `right-up`, `worried`, `angry` |
| `eyes` | `wide`, `squint`, `half`, `closed`, `happy` (laughing), `blank` (white, for crying) |
| `gaze` | `viewer`, `content` (the thing beside it), `up`, `down`, `away` |
| `mouth` | `smile`, `smirk`, `flat`, `frown` |
| `mark` | `anger`, `gloom`, `bags`, `tears`, `tear`, `blush`, `sparkle`, `weary`, `tongue`, `none` |

A **mark** is a sign of the feeling as comics draw it: a throbbing red vein, a grey forehead, bags under the eyes,
streams of tears, one tear, pink cheeks, stars in the eyes, a drained and wrinkled face, the tongue out. `angry`, `disappointed`, `crying`, `proud` and `tired` bring their own;
`"mark"` puts one on any other mood (`explaining` with `anger` is a friendly voice that is about to snap) and `none`
takes them away. A mark is loud: at most one every 20 seconds, on the word that causes it, for 1 to 2 seconds.

Left and right are sides of the picture, before `flip`. A character built from poses and a face
(`mascut character build`) can do all of this. One made from a single drawing, such as Milo, can do it roughly,
but it cannot look around.

| what the speaker does | mood | face |
|---|---|---|
| teases, is ironic, corrects itself ("well … the drawn version") | `open`, `happy` | `brows` right-up, `mouth` smirk |
| doubts, distrusts a result | `unsure`, `neutral` | `eyes` squint, `gaze` content |
| looks closely at code or a chart | `neutral` | `eyes` squint, `brows` down, `gaze` content |
| hesitates before the truth | `explaining` | `gaze` away, `brows` worried, `mouth` flat |
| is about to show something | `explaining` | `gaze` content |
| lands the punchline | the mood it has | `gaze` viewer, one brow up |
| panics | `surprised`, then `worried`, each bigger than the one before | `eyes` wide |

How to make it feel human (measured, see "Eyes and brows" in `character-study.md`):
- **Change the face more often than the pose**, about once a second in a lively passage: the same mood with another
  `face` is a new expression. Between changes it stands still; do not add movement.
- **A change is a cut on a word.** Mascut does not ease it. Its eyes go to the next thing just before the pose follows,
  and a stressed word lifts its brows; that happens by itself.
- **Uneven beats mirrored.** One brow up says more than two.
- **Use the size.** Small beside the content (`scale` 40 to 46), half the frame for a line of its own (50 to 55), the
  face filling the frame for a confession, a panic or one raised brow (`scale` 75 to 80, `x` 57, `y` 77). Two sizes of
  the same feeling right after each other read as escalation.
- **Lean in** from an edge (`enter` left, `rot` 7) at most once or twice in 30 seconds.
- **Write it as speech.** Short sentences, a pause before the joke ("Well…", "Creepy, right?"), laughing at itself.
- **Leave the face alone** in about half of the moments. A mood already has one.

Mistakes to avoid: a face that acts out the topic instead of the speaker's attitude; `closed` eyes for longer than half
a second; `angry` brows on a smiling mood, unless it is mischief; a face change without a word that causes it.

## Rules
- **On screen 50 to 75 % of the time**, in stretches of 2 to 6 seconds, away for 1 to 3 seconds between them.
- **Away** when one word fills the frame, for a full-frame meme or photo, and while code, a table or a page has to be read.
- **One real outburst.** For a line like "And now I'm angry!" stack the voice too: `mascut voice <dir> --line b33 --shout 3` ("A shout" in `editing.md`).
- **Calm most of the time.** `surprised`, `sad`, `angry`, `disappointed`, `crying` and `tired` together at most once every 20 seconds. Never from a
  cheerful mood straight to one of them in the same sentence.
- **A new mood on a new phrase**, on its first word: put the next overlay where the last one ends, with the same
  `x` and `scale`. 1 to 3 seconds each, never over 5, never under 0.6. No mood for more than half of the time.
- **Left by default**, with the content on its right. Change sides now and then, not in every shot.
- **Big and alone on a `plain` shot** (`x` 50, `scale` 45 to 55) for the hook, an opinion, a confession and the
  punchline: two to four times in a minute, each under 3 seconds, with at most one short text beside it.
- Keep stickers, cards and faces away from it. A name tag sits lower left, so put the character right then.
- It does not replace pictures: what is said is still shown beside it. But a change of mood counts as something new
  on screen, so a picture may stay longer when the character acts next to it.
