# The character

A drawn figure that tells the story as if the owner of the channel stood in the video. Mascut moves its
mouth to the sounds of the voice, makes it blink, and lets it land with a small bounce when the mood
changes. You choose when it is there, where, and in which mood. The measurements are in `character-study.md`.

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
| cannot believe it: once, for the one fact that is really shocking | `surprised` |
| objects, defends itself, rants | `angry` |
| gives up, has lost something of its own | `sad` |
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

## Rules
- **On screen 50 to 75 % of the time**, in stretches of 2 to 6 seconds, away for 1 to 3 seconds between them.
- **Away** when one word fills the frame, for a full-frame meme or photo, and while code, a table or a page has to be read.
- **Calm most of the time.** `surprised`, `sad` and `angry` together at most once every 20 seconds. Never from a
  cheerful mood straight to one of them in the same sentence.
- **A new mood on a new phrase**, on its first word: put the next overlay where the last one ends, with the same
  `x` and `scale`. 1 to 3 seconds each, never over 5, never under 0.6. No mood for more than half of the time.
- **Left by default**, with the content on its right. Change sides now and then, not in every shot.
- **Big and alone on a `plain` shot** (`x` 50, `scale` 45 to 55) for the hook, an opinion, a confession and the
  punchline: two to four times in a minute, each under 3 seconds, with at most one short text beside it.
- Keep stickers, cards and faces away from it. A name tag sits lower left, so put the character right then.
- It does not replace pictures: what is said is still shown beside it. But a change of mood counts as something new
  on screen, so a picture may stay longer when the character acts next to it.
