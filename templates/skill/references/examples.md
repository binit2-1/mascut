# Finished sentences to learn from

Six sentences from good videos, as they were in plan.json. Copy how they are built, never their pictures or jokes.
What they share: something lands on nearly every important word, the pieces are big, nothing covers anything else, and each has one idea.

**A comparison becomes a visual pun.** "Python feeds your key to a hash function, which spits out a number." (3.2 s, one stage, five things land)

```json
{"id":"b05","visual":{"type":"plain"},"overlays":[
 {"type":"image","asset":"@pythonlogo","at":0,"x":16,"y":24,"scale":17,"enter":"pop"},
 {"type":"image","asset":"@key","at":0.76,"x":20,"y":66,"rot":-12,"scale":18,"enter":"left","move":"wiggle"},
 {"type":"image","asset":"@grinder","at":1.22,"x":50,"y":52,"scale":34,"enter":"drop"},
 {"type":"arrow","at":2.04,"x":66,"y":44,"tx":75,"ty":50,"color":"yellow"},
 {"type":"text","text":"42","at":2.64,"x":84,"y":54,"size":170,"color":"yellow","typeface":"comic","enter":"slam"}],
 "notes":"The hash function is a meat grinder: key in, number out."}
```

**A real place, then the joke.** "That number picks a bucket, and your value is inside." (2.8 s, the cut is on "your value")

```json
{"id":"b06","visual":{"type":"image","asset":"@bucketrow","zoom":"push"},
 "shots":[{"at":1.16,"visual":{"type":"clip","asset":"@catbucket"}}],
 "overlays":[
 {"type":"sticker","text":"#42","style":"price","at":0.24,"dur":0.92,"x":50,"y":18,"rot":-5},
 {"type":"arrow","at":0.8,"dur":0.36,"x":50,"y":28,"tx":51,"ty":61,"color":"red"},
 {"type":"sticker","text":"YOUR VALUE","style":"yellow","at":1.5,"x":74,"y":38,"rot":-6}],
 "notes":"The value in the bucket is a kitten."}
```

**A person and a product.** "In 2013, Docker arrived to ship your setup in a container." (3.6 s: the person, the logo, the thing itself with something falling on it)

```json
{"id":"b06","visual":{"type":"footage","asset":"@dockerdebut","zoom":"push"},
 "shots":[{"at":1.26,"visual":{"type":"logo","asset":"@dockerlogo","text":"Docker","transition":"bulge"}},
          {"at":1.98,"visual":{"type":"image","asset":"@containership","zoom":"push"}}],
 "overlays":[
 {"type":"nametag","text":"SOLOMON HYKES","at":0,"dur":1.26},
 {"type":"sticker","text":"2013","style":"pixel","at":0.6,"dur":0.66,"x":80,"y":18,"scale":150},
 {"type":"image","asset":"@desktop","at":2.32,"dur":1.32,"x":46,"y":42,"rot":-6,"scale":28,"enter":"drop"},
 {"type":"sticker","text":"PROBLEM SOLVED?","style":"yellow","at":2.84,"dur":0.8,"x":78,"y":14,"rot":4}],
 "notes":"A desktop PC falls onto the container ship on the word setup."}
```

**The same thing three times, then the meme that says it.** "Now it's broken on every machine, identically." (2.2 s, the clip lands on "identically")

```json
{"id":"b07","visual":{"type":"plain"},"shots":[{"at":1.62,"visual":{"type":"clip","asset":"@spiderman"}}],
 "overlays":[
 {"type":"sticker","text":"FIXED!","style":"starburst","at":0.12,"dur":1.5,"x":50,"y":19,"rot":-5,"scale":130},
 {"type":"image","asset":"@brokenpc","at":0.34,"dur":1.28,"x":20,"y":63,"scale":42,"enter":"drop"},
 {"type":"image","asset":"@brokenpc","at":0.76,"dur":0.86,"x":50,"y":63,"scale":42,"enter":"drop"},
 {"type":"image","asset":"@brokenpc","at":1.22,"dur":0.4,"x":80,"y":63,"scale":42,"enter":"drop"}]}
```

**A quote from a real page.** "Tiny differences set the server on fire." (2.4 s, the exact sentence from the page, then the picture of the joke)

```json
{"id":"b05","visual":{"type":"cards","cards":[{"style":"doc","title":"The Twelve-Factor App: Dev/prod parity","text":"Differences between backing services mean that tiny incompatibilities crop up, causing code that worked and passed tests in development or staging to fail in production.","mark":["tiny incompatibilities"]}]},
 "shots":[{"at":1.2,"visual":{"type":"image","asset":"@serverroom","zoom":"push","transition":"glitch"}}],
 "overlays":[
 {"type":"pointer","text":"👈","at":0.3,"dur":0.9,"x":88,"y":50},
 {"type":"image","asset":"@fire","at":1.7,"x":50,"y":76,"scale":62,"enter":"bottom"}],
 "notes":"https://12factor.net/dev-prod-parity"}
```

**How something works.** "The browser asks the cache first. Only on a miss does it wake the database." (6 s, a new part on each word)

```json
{"id":"b04","visual":{"type":"diagram","title":"WHO GETS ASKED?",
 "items":[{"id":"b","text":"BROWSER","x":14,"y":50,"w":20,"h":22,"color":"cream","kind":"box","at":0.2},
          {"id":"c","text":"CACHE","x":50,"y":28,"w":20,"h":22,"color":"green","kind":"box","at":1.1},
          {"id":"d","text":"DATABASE","x":86,"y":50,"w":20,"h":22,"color":"red","kind":"box","at":4.4}],
 "arrows":[{"from":"b","to":"c","color":"white","at":1.6},{"from":"c","to":"d","color":"red","at":3.9}]},
 "overlays":[{"type":"sticker","text":"MISS","style":"red","at":3.1,"x":50,"y":60,"rot":-5},
             {"type":"image","asset":"@sleepycat","at":4.9,"x":86,"y":78,"scale":16,"enter":"pop"}]}
```

## Pictures for them

```json
{"key":"grinder","show":"an old hand-cranked meat grinder, whole, nothing else","how":"cutout","query":"meat grinder","alts":["hand crank meat mincer","manual food grinder"],"else":{"show":"a toaster","how":"cutout","query":"toaster"}}
{"key":"catbucket","show":"a kitten looking out of a bucket","how":"meme","query":"cat in bucket","alts":["kitten bucket","cat in box"],"else":{"show":"a cat jumping into a box","how":"meme","query":"cat box jump"}}
{"key":"dockerdebut","show":"Solomon Hykes on stage showing Docker in 2013","how":"footage","query":"Solomon Hykes PyCon 2013 docker","alts":["The future of Linux containers PyCon","Solomon Hykes docker talk"]}
```
