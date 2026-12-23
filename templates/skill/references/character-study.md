# Study: how a drawn narrator carries a video

Measured 2026-12-23 from the channel Green Code: "I Trained an LLM on 1.1M YouTube Videos" (16:18) and
"I Trained an LLM from Scratch" (14:08), both complete, and the first 3 minutes of "I Built an LLM from Scratch".

How it was measured:
- 10 frames a second, compared with each other; the figure was found by its skin colour, so its share is accurate to a few percent;
- local Whisper transcripts;
- three minutes of the first video read by eye, one frame a second, next to the words;
- two close-ups of the mouth, frame by frame.

Learn the grammar here. Never copy their character, logo, green look, wording or music.

## Numbers

| | 1.1M videos | From scratch | Built (3 min) |
|---|---|---|---|
| Words per minute | 199 | 196 | 198 |
| Visible changes a minute (a build counts once) | 37 | 35 | 44 |
| Time between changes, median | 1.3 s | 1.3 s | 1.1 s |
| Longer than 3 s without a change | 9 % | 11 % | 5 % |
| Narrator on screen | 70 % | 61 % | 78 % |
| One stretch with the narrator, median | 4.3 s | 4.2 s | 3.9 s |
| One stretch without, median | 2.1 s | 2.3 s | 1.8 s |
| Changes that are only the narrator | 13/min | 15/min | 29/min |
| Those start on a word (within 0.15 s) | 85 % | 87 % | 77 % |
| Face in the left / middle / right third | 65 / 21 / 13 % | 57 / 24 / 20 % | 71 / 22 / 7 % |

The opening is the fastest part. Pose changes keep long passages alive: the picture beside the narrator stays, the narrator changes.

## Which gestures, in 133 seconds with the narrator

| share | gesture | mood in Mascut |
|---|---|---|
| 31 % | one open hand towards the thing beside it | `explaining` |
| 17 % | hand at the chin | `thinking` |
| 11 % | pointing at the thing | `pointing` |
| 10 % | hand on the forehead or in the hair | `worried` |
| 10 % | index finger up | `idea` |
| 6 % | both hands open, relaxed | `open` |
| 5 % | fists up, grinning | `excited` |
| 3 % | fiddling with the fingers, embarrassed | `unsure` |
| 3 % | tired, shoulders hanging | `sad` |
| 2 % | shrug | `unsure` |
| 2 % | angry | `angry` |
| 1 % | hands in the air, shocked | `surprised` |

Shocked, sad and angry together: 6 %. Nobody cries. There are no question marks or lightning bolts around the figure.

## The rule behind it: the gesture is what the speaker does, not what the words are about

| words (shortened) | what the speaker does | gesture |
|---|---|---|
| "This is an LLM, and this is a YouTube video" | presents | open, explaining |
| "today we're going to train one from scratch" | announces, looks forward to it | excited |
| "You see, all these LLMs …" | starts an explanation | idea |
| "… costs millions of dollars" | winces at a price | worried |
| "But I've always wondered what would happen if" | wonders | idea, then thinking |
| "… and nothing else" | "that's it" | open |
| "my budget is a hundred dollars" | admits a weakness | worried |
| "I have no idea if this is even possible" | does not know | unsure |
| "but there's only one way to find out" | decides | idea, then excited |
| "However," | turns | gone: the word alone on black |
| "we have a few problems" | complains | worried, big, slowly closer |
| "there are two options. Option A …" | lists | explaining, then idea |
| "someone already did that" | shares a relief | explaining, smiling |
| "I don't know what that means" | does not know | unsure |
| "but we have everything you can imagine" | insists | idea |
| (quotes a hater) | mocks | explaining, leaning |
| "First of all, chillax" | objects | angry, face filling the frame |
| "that took me a whole day" | feels sorry for itself | unsure, then sad |

A price is not sad, a launch is not shocking, a date is nothing at all.

## Place and size
- It stands **left**, cut off at the hips, and the thing it talks about is on its **right**, where its open hand points.
- About a third of the frame wide beside content. It fills half the frame, in the middle, for an opinion, a confession or the end of a thought, often with nothing else on screen.
- One gesture lasts 1 to 3 s. A single one lasts over 4 s only while the picture moves slowly closer.
- It is gone for single words on black, for a meme or photo that fills the frame, and while a table, code or text has to be read.
- Now and then it leans in from an edge or hangs from the top. That is seasoning, about 1 appearance in 10.

## Mouth
- About seven drawn mouths: closed, teeth together, slightly open, open, wide open, small "o", bigger "o".
- Each is held for 2 to 3 frames at 30 a second (0.07 to 0.1 s), and often passes through a half-open one.
- Closed in every pause, also short ones between phrases.
- The mood bends all of them: the same sound is a grin in `excited` and pulled down in `worried`.
- Eyes and brows belong to the gesture and stay still while it talks.
Mascut does this by itself from the recording.

## Eyes and brows

Measured from the first 3 minutes of "1.1M YouTube Videos": every frame (5,400), of which 3,998 show the face; 119 expressions, ten of the changes looked at frame by frame.

**The brow cuts the eye.** This is the main trick. An eye is never made flatter as a whole. A lowered brow takes the top of the eye away along a straight edge; the iris keeps its shape and is cut with it. A brow that slants cuts at a slant. Cheeks do the same from below.

| what the speaker does | brows | eyes | mouth |
|---|---|---|---|
| tells, explains | high, nearly under the hair | big and round, at you | open smile |
| is smug, sceptical, jokes ("… and nothing else", "8 terabytes") | ONE flat and low, the other high | the one under the low brow cut off, the other round | slanted smile |
| admits a problem ("costs millions", "a few problems") | inner ends up | tops cut at a slant | pulled down, or teeth |
| objects ("first of all, chillax") | both down to the nose | inner upper corners cut off | square, teeth |
| looks forward ("Nice.", "Let's") | high | pushed up from below | wide grin |
| does not know | pressed, uneven | a little cut | pulled down |
| is tired or sorry for itself | outer ends down | tops cut, looking down and away from you | small, down |

The moods thinking, pointing, surprised and neutral had too few clear examples here. Their faces in Mascut are our own choice in the same grammar.

**What makes it feel like a person**
- **Expressions change often:** a median of 1.0 s each. Many are a new face on the same pose.
- **A change is a cut.** Pose and face are new from one frame to the next, on a word. No easing, no bounce.
- **Between changes everything but the mouth stands still.** Measured movement: none. The liveliness comes from the changes, not from swaying.
- **Faces are uneven.** One brow higher, a slanted mouth.
- It looks at **you**, and away only when it is unsure or tired.
- It comes **closer** for a confession, leans in from an edge or hangs from the top now and then.
- The things beside it keep moving (a number counts up) while it stands still.
- No blink was found in 124 s with the face. Mascut's rare blinks, the eyes that go to a thing just before the hand does, and the brow that lifts on a stressed word are our own additions.
