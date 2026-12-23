"""Makes assets/sounds/music.json from songs.json, which measure.py wrote.
Nobody can listen to 400 songs for this, so a song gets its moods from its
album (the artists name those by mood), its title and what was measured.
  python3 -I choose.py <songs.json> <music.json>"""
import collections, json, re, sys, unicodedata, urllib.parse

ALBUM = {
    'positive attitude': 'fun upbeat', 'roller disco': 'groovy upbeat', 'robot dance': 'upbeat groovy',
    'to chill and stay awake': 'chill', 'chill for real': 'chill', 'lofi ambient': 'chill',
    'minimal ambient bounce': 'chill', 'melodies with a beat': 'groovy chill', 'instrumental r&b': 'groovy chill',
    'relaxing ukulele': 'warm chill', 'helice awesome dance': 'upbeat fun', "poupi's incredible": 'fun adventure',
    'animal summer': 'fun warm', "it's time for adventure": 'adventure', 'its time for adventure': 'adventure',
    'the adventure goes on': 'adventure', 'ultra person': 'adventure upbeat', 'game jam': 'adventure fun',
    'witchy': 'tense', 'tale is never forgotten': 'warm adventure', 'tale on the late': 'warm', 'binge watchers': 'groovy',
}
TITLE = {
    'tense': r'dark|battle|boss|fight|danger|evil|spook|ghost|creep|witch|curse|haunt|fear|scar|chase|war|villain|monster|nightmare|mystery|threat|escape',
    'sad': r'\bsad\b|cry|tear|alone|lonely|lost|goodbye|farewell|death|dead|\brain|miss(ing)? you|broken|sorrow|melanchol|end of',
    'fun': r'funny|happy|yippee|silly|party|smile|joy|joke|candy|banana|cat\b|dog|bouncy|holiday|beach|playful',
    'warm': r'home|friend|love|sunset|village|hope|memor|dream|ukulele|together|morning|hug',
    'chill': r'chill|calm|relax|sleep|rest|slow|soft|lake|cloud|breath|quiet',
    'upbeat': r'dance|run|speed|fast|energy|race|\bgo\b|jump|disco',
}
PER_MOOD, TOTAL = 20, 140


def slug(s):
    s = unicodedata.normalize('NFKD', s).encode('ascii', 'ignore').decode().lower()
    return re.sub(r'[^a-z0-9]+', '-', s).strip('-')


def moods(s):
    out = next((v.split() for k, v in ALBUM.items() if k in s['album'].lower()), [])
    by_title = [m for m, r in TITLE.items() if re.search(r, s['title'].lower())]
    if by_title and {'tense', 'sad'} & set(by_title):
        out = [m for m in out if m not in ('fun', 'warm', 'chill', 'upbeat')]
    out = by_title + [m for m in out if m not in by_title]
    slow = s['notes'] < 3 or s['pulse'] < 0.25
    if s['pulse'] > 0.6 and s['notes'] > 5 and 'sad' not in out and 'tense' not in out:
        out.append('upbeat')
    if slow and 'upbeat' in out and 'upbeat' not in by_title:
        out.remove('upbeat')
    if not out:
        out = ['chill' if slow else 'groovy' if s['pulse'] > 0.4 else 'warm']
    return list(dict.fromkeys(out))[:3]


songs = [s for s in json.load(open(sys.argv[1])).values() if 'lufs' in s]
good, seen = [], set()
for s in songs:
    title = re.sub(r'^\s*(\d+\s*[-.]\s*)', '', s['title']).strip()
    title = re.sub(r'^.* - Score \d+ - \d+ ', '', title)
    title = re.sub(r'\s+([!?])', r'\1', title)
    if s['len'] < 60 or s['dip'] > 9 or not -24 < s['lufs'] < -6 or not re.search(r'[A-Za-z]', title) or slug(title) in seen:
        continue
    seen.add(slug(title))
    artist = s['artist'].title() if s['artist'].islower() or s['artist'] == 'Loyalty freak music' else s['artist']
    s = dict(s, title=title)
    file = urllib.parse.quote(s['file'])
    good.append(dict(id=slug(title), title=title, artist=artist, album=s['album'].strip(), license='CC0',
                     page=f"https://archive.org/details/{s['item']}", url=f"https://archive.org/download/{s['item']}/{file}",
                     moods=moods(s), len=s['len'], bpm=s['bpm'], lufs=s['lufs'], steady=s['dip'] <= 3.5, dip=s['dip']))
# The steadiest of each mood: they sit best under a voice.
good.sort(key=lambda s: s['dip'])
have, keep = collections.Counter(), []
for s in good:
    if len(keep) < TOTAL and any(have[m] < PER_MOOD for m in s['moods'][:2]) or s['id'] == 'yippee':
        keep.append(s)
        have.update(s['moods'])
for s in keep:
    del s['dip']
keep.sort(key=lambda s: (s['moods'][0], s['title'].lower()))
json.dump(keep, open(sys.argv[2], 'w'), ensure_ascii=False, indent=1)
print(len(keep), 'songs', dict(have))
for s in keep:
    print(f"{s['moods']} {s['title']} | {s['album']} {s['bpm']} {s['lufs']}")
