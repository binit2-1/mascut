# Study: how a fast explainer uses sound under a voice

Measured 2026-12-23 from two complete videos of the channel Manware (12:18 and 11:50, about 24 minutes).
A third video could not be downloaded, so it is not in the numbers.

How it was measured:
- the voice was separated from everything else, and every sudden rise in the rest was listed (249 of them);
- each one was compared with the picture before and after, the spoken words, and its frequency picture;
- drum hits of the music were thrown out. 104 real effects were left.

Nobody listened: type names come from length, pitch and what appears on screen. Learn when and how loud, never copy his sounds, songs, jokes or look.

## Numbers

| | Video 1 | Video 2 |
|---|---|---|
| Effects a minute, all | 4.4 | 4.3 |
| Effects a minute without section cards and slide changes | 3.1 | 3.0 |
| Time between two effects, median | 7 s | 11 s |
| Longest time without any | 78 s | 39 s |
| Busiest minute | 11 | 12 |
| Two within one second | 9 (one per item of a list) | 2 |
| Start while the voice speaks | 85 % | 90 % |
| Voice on air | 94 % | 86 % |
| Music under the voice, median | 26 dB lower | 37 dB lower |
| Pauses over 1 s where only music plays | 0 | 5 (2 to 4 s, at new chapters) |

Loudest moment of an effect, compared with the loud parts of the voice (median):

| what | when he uses it | loudness |
|---|---|---|
| short two-note chime | something good or a logo appears | -6 dB |
| soft pop | an arrow, a label, a small thing appears | -7 dB |
| dry click or key | one per line of a list, or typing | -11 dB |
| bell | thumbs up, a solved problem, a sparkle | -12 dB |
| buzzer | a red cross, "wrong" | -1 dB, once in 12 minutes |
| short thump | something lands or a wall is hit | -2 dB |
| deep boom, explosion | "it gets worse", a crash, a disaster | -8 dB |
| comedy sound (stretching, crying) | the character does something silly | -16 dB |
| the same card sound | each new chapter title | -19 dB |
| whoosh | slide changes | -3 dB: the part that sounds like everybody else. Mascut leaves it out. |

## What makes it work

1. **A sound belongs to a thing you see.** It starts in the same frame as the check mark, the cross or the explosion, on the word for it.
2. **Short on a word, long in a gap.** What plays under speech is mostly shorter than 0.4 s and quieter than the voice. Two-second sounds are booms he talks over at low level, or they stand alone.
3. **Most jokes have no sound.** About three effects a minute, and often half a minute without any. The picture and the voice do the work.
4. **Repeats mean something.** The same click for each item, the same card sound for each chapter. A new sound is a new joke.
5. **The music makes room.** It is so low that you only notice it in pauses. It stops for the strongest joke (52.9 s in video 2: 2.8 s of nothing but the gag) and changes at a new chapter.
6. **Loud is rare.** Two or three effects per video come near the voice.

## What Mascut takes from it

| rule | value |
|---|---|
| Effects a minute, whole video | at most 4, better 2 or 3 |
| In any 20 seconds | at most 3, except the same sound for the items of a list |
| Two different effects | never at the same time, 1 s apart or more |
| Under speech | up to 0.6 s, gain up to 0.5 |
| Longer than that | start it at the end of a sentence or in a pause, or keep it quiet (gain 0.2) |
| Music | 26 to 37 dB under the voice (`musicGain` about 0.07); `hush` before the strongest joke, once or twice per video |
| Whooshes | none |

`mascut plan validate` warns when a plan breaks these.

Our own choice, stricter than the source: he puts effects right on words. In Mascut the word stays free where possible, so the effect comes right after the word it belongs to.
