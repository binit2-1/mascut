"""Turns a flat cartoon PNG with black outlines into an SVG with named layers.

    python trace.py pose.png pose.svg

Needs Python with numpy and opencv-python-headless, and the program potrace.
Colours are fills at the bottom, then shading, then folds, and the black lines on
top, so nothing has gaps and every layer can be changed in Figma or Inkscape. The
layer "face" is the empty face: `mascut character build` draws the features inside it.
All pictures get the colours of PALETTE, so poses match when they are swapped.
It is made for a grey hoodie, dark hair and one skin colour: change PALETTE for others.
"""
import sys,subprocess,re,numpy as np,cv2
from concurrent.futures import ThreadPoolExecutor
cv2.setNumThreads(4)
PALETTE={'light':'#b0aeb9','dark':'#413b3e','mid':'#6d6b74','white':'#f6f6f6','skin':'#dca383'}  # what is written; `pal` below is what is looked for
src,out=sys.argv[1:3]; Z=4
o=cv2.imread(src,cv2.IMREAD_UNCHANGED); H0,W0=o.shape[:2]
ys,xs=np.where(o[...,3]>127); OX,OY=max(0,xs.min()-6),max(0,ys.min()-6)  # only the figure: the rest costs memory
o=o[OY:ys.max()+7,OX:xs.max()+7]; H,W=o.shape[:2]; al=o[...,3]
rgb=(o[...,2::-1]*(al[...,None]/255.)).astype(np.uint8)
up=cv2.resize(rgb,(W*Z,H*Z),interpolation=cv2.INTER_CUBIC)
def comps(m): return cv2.connectedComponentsWithStats(m.astype(np.uint8),connectivity=4)
def drop(m,a): n,l,s,_=comps(m); k=s[:,4]>=a*Z*Z; k[0]=False; return k[l]
A=cv2.resize(al,(W*Z,H*Z),interpolation=cv2.INTER_CUBIC)>127
A=drop(A,150); A=~drop(~A,30)
F=cv2.GaussianBlur(up,(0,0),1.3).astype(np.float32)/255
lab=cv2.cvtColor(F,cv2.COLOR_RGB2LAB); L=lab[...,0]
pal={'dark':(66,62,65),'mid':(107,105,113),'light':(177,175,185),'skin':(216,161,132),'white':(247,247,247)}
P={k:cv2.cvtColor(np.float32([[v]])/255,cv2.COLOR_RGB2LAB)[0,0] for k,v in pal.items()}
dist=lambda m:cv2.distanceTransform((~m).astype(np.uint8),cv2.DIST_L2,5)/Z   # picture pixels to m
def disc(r): r=int(round(r*Z)); return cv2.getStructuringElement(cv2.MORPH_ELLIPSE,(2*r+1,2*r+1))
cls=np.zeros(L.shape,np.int8); best=np.full(L.shape,1e9,np.float32)
for i,c in enumerate([P[k] for k in P]+[np.zeros(3,np.float32)]):
    d=((lab-c)**2).sum(-1); t=d<best; cls[t]=i; best[t]=d[t]
del best,d,t,F,lab,up; L=L.copy()
core={}
for i,k in enumerate(P):
    m=cv2.morphologyEx(((cls==i)&A).astype(np.uint8),cv2.MORPH_OPEN,disc(1.1))>0; core[k]=drop(m,12)
# a dark patch lying on light cloth is a fold, not hair or shirt
near=dist(core['light'])<3.2; n,l,s,_=comps(core['dark']); folds=np.zeros_like(A)
for i in range(1,n):
    x,y,w,h,_a=s[i]; q=slice(max(0,y-20),y+h+20),slice(max(0,x-20),x+w+20); m=l[q]==i
    if near[q][m].mean()>.3: core['dark'][q][m]=False
names=list(P); fill=np.zeros(L.shape,np.int8); best=np.full(L.shape,1e9,np.float32)
for i,k in enumerate(names):
    d=dist(core[k]); t=d<best; fill[t]=i; best[t]=d[t]
del best,d,t; T=np.array([P[k][0] for k in names])
black=(L<T[fill]/2)&(dist(L<11)<2.2)&A | (L<11)&A | (A&(dist(~A)<2.2)&(L<40))
black=drop(black,4)
cloth=(fill==names.index('light'))|(fill==names.index('mid')); db=dist(black)
def shade(m,far,least):   # without the soft rim that every black line has
    k=drop(m&(db>far),least); return m&(dist(k)<2.6)&A
midL=(T[2]+T[1])/2
islight=dist(core['light'])<9
mids=shade((L<midL)&~black&cloth,1.5,3); darks=shade((L<36)&~black&cloth&islight,1.3,3)
# large inside-of-hood areas are fills of their own; everything goes under the lines
def path(m,sm=1.3,turd=40):
    ys=np.where(m.any(1))[0]
    if not len(ys): return ''
    xs=np.where(m.any(0))[0]; y0,x0=max(0,ys[0]-8),max(0,xs[0]-8)
    c=np.pad(m[y0:ys[-1]+9,x0:xs[-1]+9],6); c=cv2.GaussianBlur(c.astype(np.float32),(0,0),sm)>.5; h,w=c.shape
    pbm=b'P4\n%d %d\n'%(w,h)+np.packbits(c,axis=1).tobytes()
    s=subprocess.run(['potrace','-b','svg','--flat','-t',str(turd),'-a','1.1','-O','0.5','-u','10'],input=pbm,capture_output=True,check=True).stdout.decode()
    X,Y=(x0-6)/Z+OX,(y0-6)/Z+OY; res=[]; i=0; cmd=''; tok=re.findall(r'[MmLlCcZz]|-?\d+',' '.join(re.findall(r'<path d="([^"]+)"',s)))
    f=lambda v:('%.2f'%v).rstrip('0').rstrip('.')
    while i<len(tok):
        if tok[i].isalpha():
            cmd=tok[i]; i+=1; res.append(cmd)
            if cmd in'Zz': continue
        k=6 if cmd in'Cc' else 2; v=list(map(int,tok[i:i+k])); i+=k
        res.append(' '.join(f((X+v[j]/10/Z) if cmd.isupper() and j%2==0 else (Y+(h-v[j]/10)/Z) if cmd.isupper() else v[j]/10/Z*(1 if j%2==0 else -1)) for j in range(k)))
    return ' '.join(res)
found=[]; jobs=[]; n,l,s,c=comps(A&~black)
for i in range(1,n):
    x,y,w,h,a=s[i]
    if a<18*Z*Z: continue
    q=slice(max(0,y-16),y+h+16),slice(max(0,x-16),x+w+16); m=l[q]==i
    kind=max(names,key=lambda k:(core[k][q]&m).sum()); own=core[kind][q]&m; cx,cy=c[i]/Z+[OX,OY]
    colour=PALETTE[kind]; g=np.zeros_like(A); g[q]=m
    g=(cv2.dilate(g.astype(np.uint8),disc(.9))>0)&(g|black)
    found.append([kind,cx,cy,a/Z/Z,colour,g])
face=max((f for f in found if f[0]=='skin' and f[2]<520),key=lambda f:f[3])
for f in found:
    kind,cx,cy,a,colour,g=f
    part={'skin':'neck' if abs(cx-face[1])<110 and 480<cy<620 and a>2500 else 'hands','dark':'hair' if cy<450 else 'shirt','mid':'hood-inside','white':'laces'}.get(kind) or ('zip' if cy>600 and a<6000 and abs(cx-face[1])<60 else 'hoodie')
    if f is face: part='face'
    if part=='shirt': colour='#36343a'
    if part=='zip' and a<1500: colour='#c1bfc6'
    jobs.append((part,colour,g,40)); print(part,round(cx),round(cy),round(a))
hair=np.zeros_like(A)
for g in [j[2] for j in jobs if j[0]=='hair']: hair|=g
hl=cv2.morphologyEx(((L>np.median(L[hair&(db>2.5)])+4.8)&hair&(db>2.5)).astype(np.uint8),cv2.MORPH_OPEN,disc(1))>0
hl=drop(hl,300)
big=np.zeros_like(A)
for g in [j[2] for j in jobs if j[0]=='hood-inside']: big|=g
mids&=~(big|hair); darks&=~hair; darks=cv2.morphologyEx(darks.astype(np.uint8),cv2.MORPH_CLOSE,disc(1.4))>0; soft=cv2.morphologyEx((black|darks).astype(np.uint8),cv2.MORPH_CLOSE,disc(2))>0; darks|=soft&~black&cloth&(L<48)&~hair&~big&(dist(darks)<4); under=(dist(mids|darks)<1.2)&black; ud=(dist(darks)<1.0)&black
if hl.any(): jobs.append(('hair','#5c5254',hl,400))
jobs+= [('shading','#69676f',mids|darks|under,60),('folds','#434245',darks|ud,60),('lines','#020202',black,60)]
SM={'shading':2.6,'folds':3.2,'lines':1.5}
jobs.insert(0,('silhouette','#020202',A,400))
with ThreadPoolExecutor(3) as ex: ps=list(ex.map(lambda j:path(j[2],SM.get(j[0],1.5),j[3]),jobs))
order=[]; 
for j in jobs:
    if j[0] not in order: order.append(j[0])
order=sorted(order,key=lambda k:[None,'face','hair','hands','lines'].index(k) if k in ('face','hair','hands','lines') else 0)  # what comes after the face covers it
body='\n'.join('<g id="%s">%s</g>'%(k,''.join('<path fill="%s" fill-rule="evenodd" d="%s"/>'%(j[1],p) for j,p in zip(jobs,ps) if j[0]==k and p)) for k in order)
open(out,'w').write(f'<svg xmlns="http://www.w3.org/2000/svg" width="{W0}" height="{H0}" viewBox="0 0 {W0} {H0}">\n{body}\n</svg>\n')
import resource; print('peak MB',resource.getrusage(resource.RUSAGE_SELF).ru_maxrss//1024)
