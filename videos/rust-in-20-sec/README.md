# Rust in 20 seconds

20.00 seconds · 1920×1080 · 16:9 · 30 fps · H.264/AAC MP4.

Made with Mascut. Edit `plan.json`; narration text is in `script.txt`.
The free eSpeak mechanical voice is paced to the timeline. `produce_audio.py`
recreates the original quiet electronic backing and cut accents.

Visual reference: [Fireship, Rust in 100 Seconds](https://www.youtube.com/watch?v=5C_HPTJg5ek)
and Mascut’s reference-format notes: short narration beats, hard cuts, large
keywords, code close-ups, narrated reaction memes. Original script and voice.

Media: Kevin Ache / Unsplash; GIPHY This Is Fine and office rage reactions.
Full provenance is in `plan.json` and `renders/credits.md`. User explicitly
approved the GIPHY assets; underlying third-party rights remain unverified.

To render again from the repository root:

```sh
bin/mascut render videos/rust-in-20-sec --quality final --allow-unverified
```
