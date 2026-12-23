# Audio

## Voice
- **Delivery:** about 210 wpm, deadpan, with no pause over 0.35 s. Trim breaths.
- **Loudness:** `mascut voice` and imports normalise to -14 LUFS, true peak ≤ -1 dBTP.
- **The free voice** (`mascut voice`, engine `local`) runs on this computer and is good enough to publish. `--lang hi` reads Hindi. `mascut voice --list` shows the voices; choose one with `--voice-id`.
- **ElevenLabs and Sarvam** (`--engine elevenlabs`, `--engine sarvam`) cost money. Ask first, and never pass `--yes` on your own.
  "Use my voice": `mascut voice --list --engine sarvam` shows the voices the human cloned at Sarvam first, marked "your voice"; pass that id as `--voice-id`.
- **The robot voice** (`--engine espeak`) is for checking timing only.

## Music
Only when the human wants music. Then:

1. `mascut music search fun` (moods: fun, upbeat, groovy, chill, warm, adventure, tense, sad). Without a wish from the human, fun or chill
   fits most explainers. Prefer songs marked "steady": they have no quiet holes and also cover a little room noise.
2. `mascut music add <id> <dir>`. It downloads the song, sets its level about 30 dB under the voice and writes the credit. Do not turn it up
   to be noticed: people have to follow the words. `mascut music none <dir>` takes it out.
3. An audio file of the human works the same way: `mascut music add song.mp3 <dir>`.

Every song in the list may be used in any video, also a monetised one. `--web` searches further, only among licences that allow the same.
Never use a song from anywhere else unless the human gives you the file. In a video with `ownOnly` only their files are allowed.

## Sound effects
Only when the human asks for them. **A few well-placed sounds, never a wall of sound**: the voice and the pictures carry the video.

1. Read the sentences and mark the two or three strongest moments: a punchline, a fail, a reveal, a list being ticked off. About one in
   20 seconds, never more than 4 a minute. Most jokes get none.
2. `mascut sound search "wrong answer"` (or `mascut sound list`) for a sound that says the same as the picture at that moment.
3. `mascut sound add buzzer <dir> --word "exactly one mouth"` puts it right after these words. Use the last words of the sentence, so it
   lands in the pause. `--at 12.4` takes a time instead. A name, a file of the human, or a result of `--web` all work.
4. Read the warnings it prints and fix them: `--dur 0.6` shortens it, `--gain 0.18` makes it quiet enough to run under speech.
5. `--hush 1.5` stops the music from that moment: once per video, for the strongest joke.

No whooshes or swooshes. Not the same sound twice, except the items of one list. A sound never replaces a missing picture. The numbers
behind this are in `sound-study.md`. The human hears it in the end: name the sounds and their times in your report.

A file the human sends without saying what it is: `mascut sound add`, `mascut music add` and `mascut voice --from` are three different
things, so ask when the message does not make it clear.
