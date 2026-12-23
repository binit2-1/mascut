import json,urllib.request,urllib.parse,re
from concurrent.futures import ThreadPoolExecutor
def J(u): return json.load(urllib.request.urlopen(u,timeout=40))
q='mediatype:audio AND creator:("Loyalty Freak Music" OR "HoliznaCC0" OR "Holizna" OR "Komiku" OR "Monplaisir" OR "Anonymous420" OR "Ketsa") AND licenseurl:*zero*'
r=J('https://archive.org/advancedsearch.php?'+urllib.parse.urlencode([('q',q),('fl[]','identifier'),('fl[]','title'),('fl[]','creator'),('fl[]','subject'),('rows',200),('output','json'),('sort[]','downloads desc')]))['response']
print(r['numFound'])
def one(d):
    try: m=J('https://archive.org/metadata/'+d['identifier'])
    except Exception as e: return []
    if 'zero' not in m['metadata'].get('licenseurl',''): return []
    o=[]
    for f in m['files']:
        if f['name'].lower().endswith('.mp3') and f.get('format') in('VBR MP3','128Kbps MP3','320Kbps MP3','MP3','256Kbps MP3','192Kbps MP3'):
            L=f.get('length','0'); L=sum(float(x)*60**i for i,x in enumerate(reversed(L.split(':')))) if L else 0
            if 60<=L<=420: o.append(dict(item=d['identifier'],file=f['name'],title=f.get('title') or f['name'],album=d['title'],artist=d['creator'] if isinstance(d['creator'],str) else d['creator'][0],subject=d.get('subject'),len=round(L),size=int(f['size'])))
    return o
with ThreadPoolExecutor(4) as p: T=[t for l in p.map(one,r['docs']) for t in l]
seen={};
for t in T: seen.setdefault((t['title'].lower(),t['len']),t)
T=list(seen.values()); json.dump(T,open('tracks.json','w'),indent=0); print(len(T))
import collections
for a,n in collections.Counter((t['artist'],t['album']) for t in T).most_common(): print(n,a)
