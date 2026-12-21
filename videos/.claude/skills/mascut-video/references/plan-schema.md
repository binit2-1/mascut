# plan.json schema (version 1)

```jsonc
{
  "version": 1,
  "title": "Rust ownership in 60 seconds",
  "format": "vertical",                 // vertical 1080x1920 | landscape 1920x1080 | portrait 1080x1350 (4:5) | square 1080x1080
  "theme": "catppuccin-mocha",          // `mascut themes` lists them
  "fonts": {                            // optional; default Geist / Geist Mono
    "display": { "family": "Inter", "file": "fonts/Inter.woff2" }
  },
  "captions": { "enabled": true, "style": "pop", "wordsPerLine": 3 },
  "audio": {
    "narration": "audio/narration.wav",
    "transcript": "audio/transcript.json",
    "music": ""                          // optional asset id (licensed only)
  },
  "beats": [ /* see below */ ],
  "assets": { /* filled automatically from the library: provenance per asset id */ }
}
```

## Beat

```jsonc
{
  "id": "hook",                // unique, short, stable (learn diffs by id)
  "text": "Rust promises memory safety without a garbage collector.",
  "start": 0, "end": 3.2,      // set by `mascut plan sync`; never hand-edit
  "visual": { "type": "keyword", "text": "NO GC?", "emoji": "🦀" },
  "overlays": [ { "type": "label", "text": "really?", "at": 1.2 } ],
  "commentary": false,         // true when the narration comments on a third-party clip
  "notes": "free text, ignored by render"
}
```

## Visual types

| type    | fields |
|---------|--------|
| title   | `text`, `subtitle` |
| keyword | `text` (≤ 3 words), `emoji` |
| emoji   | `emoji`, `text` (label) |
| code    | `code`, `lang`, `highlight` (1-based lines), `reveal` ("lines" default, or "all") |
| image   | `asset` |
| clip    | `asset`, `trim` [from, to], `muted` (default true) |
| screen  | `asset` (your recording), `trim` |

## Overlays
`{ "type": "emoji" | "label", "text": "…", "at": seconds-into-beat }`

## Assets
Add media with `mascut assets add`, then reference it by id in `visual.asset`. Build copies the provenance into
`plan.assets`: `file`, `kind`, `source`, `sourceUrl`, `license`, `author`, `fetched`. Seconds used are computed.
