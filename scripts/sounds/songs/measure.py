import json,subprocess,urllib.request,urllib.parse,numpy as np,os
from concurrent.futures import ThreadPoolExecutor
from scipy.signal import stft
A={'positive attitude !','melodies with a beat','roller disco dance dance','to chill and stay awake','lofi ambient songs !','chill for real !','robot dance !','game jam vol 1 !!!','minimal ambient bounce','witchy, batty, spooky, halloween in september !!','instrumental r&b beats to sing or rap on','you heard it somewhere!',"poupi's incredible adventures !",'helice awesome dance adventure !!','komiku animal summer music camp','tale on the late',"it's time for adventure! vol 2","komiku - it's time for adventure",'its time for adventure! vol 4',"komiku it's time for adventure volume 3",'komiku incredible kart game','the binge watchers','the adventure goes on, vol. 1','the adventure goes on, vol. 2','relaxing ukulele','free to use','little cat in the big wide space','a tale is never forgotten','the girl with the baseball bat','ultra person vol 1'}
T=[t for t in json.load(open('tracks.json')) if t['album'].lower() in A]
R=json.load(open('songs.json')) if os.path.exists('songs.json') else {}
sr=22050; key=lambda t:t['item']+'/'+t['file']
maj=np.array([6.35,2.23,3.48,2.33,4.38,4.09,2.52,5.19,2.39,3.66,2.29,2.88]);mi=np.array([6.33,2.68,3.52,5.38,2.6,3.53,2.54,4.75,3.98,2.69,3.34,3.17])
def one(t):
    if key(t) in R: return
    try:
        rate=t['size']/t['len']; a=int(t['size']*.2); b=int(min(t['size']-1,a+rate*34))
        q=urllib.request.Request('https://archive.org/download/'+t['item']+'/'+urllib.parse.quote(t['file']),headers={'Range':f'bytes={a}-{b}'})
        raw=urllib.request.urlopen(q,timeout=60).read()
        x=np.frombuffer(subprocess.run(['ffmpeg','-v','quiet','-i','-','-ac','1','-ar',str(sr),'-f','f32le','-'],input=raw,capture_output=True).stdout,'f4').astype(float)
        if len(x)<sr*20: return
        L=subprocess.run(['ffmpeg','-hide_banner','-nostats','-i','-','-af','ebur128','-f','null','-'],input=raw,capture_output=True,text=False).stderr.decode('utf8','ignore').split('Summary')[-1]
        lufs=float(L.split('I:')[1].split('LUFS')[0])
        e=20*np.log10(np.sqrt((x[:len(x)//8820*8820].reshape(-1,8820)**2).mean(1))+1e-6)
        fr,_,Z=stft(x,sr,nperseg=8192,noverlap=4096); P=abs(Z); k=(fr>100)&(fr<2500); pc=np.round(12*np.log2(fr[k]/440)+69).astype(int)%12; ch=np.array([P[k][pc==i].sum() for i in range(12)])
        M=max(np.corrcoef(np.roll(maj,i),ch)[0,1] for i in range(12))-max(np.corrcoef(np.roll(mi,i),ch)[0,1] for i in range(12))
        f2,_,Z2=stft(x,sr,nperseg=1024,noverlap=768); Q=abs(Z2)**2; sp=10*np.log10(Q[(f2>1000)&(f2<4000)].sum()/Q.sum())
        o=np.maximum(0,np.diff(np.log(Q+1e-6),axis=1)).mean(0); h=256/sr; o=o-o.mean(); on=((o[1:-1]>o[:-2])&(o[1:-1]>o[2:])&(o[1:-1]>o.std())).sum()/(len(x)/sr)
        ac=np.correlate(o,o,'full')[len(o)-1:]; l=np.arange(len(ac)); q=(l>60/170/h)&(l<60/75/h); bpm=60/(l[q][ac[q].argmax()]*h)
        R[key(t)]=dict(t,lufs=round(lufs,1),dip=round(float(np.median(e)-np.percentile(e,4)),1),major=round(float(M),2),notes=round(float(on),1),bpm=round(float(bpm)),speech=round(float(sp),1),pulse=round(float(ac[q].max()/ac[0]),2))
    except Exception as ex: print(key(t),str(ex)[:60],flush=True)
print(len(T),flush=True)
with ThreadPoolExecutor(5) as p:
    for i,_ in enumerate(p.map(one,T)):
        if i%25==0: json.dump(dict(R),open('songs.json','w')); print(i,len(R),flush=True)
json.dump(R,open('songs.json','w'))
