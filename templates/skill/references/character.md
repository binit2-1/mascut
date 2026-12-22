# The character

A drawn figure that speaks the narration, as if the owner of the channel stood in the video. It has one
drawing per mood. Mascut moves its mouth to the voice, makes it blink, and lets it land with a small
bounce when the mood changes. You choose when it is there, where, and in which mood.

```jsonc
{ "type": "character", "mood": "explaining", "at": 1.2 }                       // lower right, until the shot ends
{ "type": "character", "mood": "pointing", "at": 0, "x": 21, "dur": 2.4 }      // lower left, arm towards the content
{ "type": "character", "mood": "surprised", "at": 0, "x": 50, "scale": 52 }    // big, over a plain shot
```

`x` is its middle, `scale` its width in % of the frame (32 is usual in a wide video, 62 in a tall one).
Leave `y` out: it stands on the lower edge. `flip: true` turns it to face the other way. `enter` is
`bottom` (default), `left`, `right` or `pop`.

| mood | for |
|---|---|
| `explaining` | saying how something is; the usual one |
| `pointing` | "look at this". The arm goes to the **right** of the picture. With the content on its left, set `flip` |
| `happy` | good news, being proud, "it just works" |
| `excited` | a launch, a record, a punchline that wins |
| `thinking` | a question, "but why?", before the answer |
| `unsure` | "nobody knows", a shrug, a weak excuse |
| `surprised` | a shocking number or turn |
| `sad` | a loss, a bug in production, something shut down |
| `angry` | a rant, a price rise, a bad decision |
| `neutral` | listening while a clip or a quote speaks |

Rules:
- **On screen 40 to 60% of the time**, in stretches of 2 to 6 seconds, then away for a few shots. Never all
  the time, and never over footage, a screenshot or a diagram that needs the whole frame.
- **The mood is what the sentence feels like**, not what it is about. A joke about a crash is `happy`.
- **Change the mood on a new phrase**, on its first word: put the next `character` overlay right where the
  last one ends, at the same `x` and `scale`. It swaps in place. No mood for longer than 5 seconds.
- **Big on a `plain` shot** (`x` 50, `scale` 45 to 55) for the hook, an opinion and the punchline: two to four
  times in a minute, each under 3 seconds, with at most one short text beside it.
- **Beside the content** in the other shots: it stands left or right, the pictures on the other side. Keep
  stickers, cards and faces away from it. A name tag sits lower left, so put the character right then.
- It counts as something new on screen when it comes or changes its mood, but it does not replace pictures:
  what is said is still shown.
