"""Makes assets/fonts/MascutChunky-Regular.ttf from Coiny (OFL): Latin letters only, narrower, heavier, new K, V and W.

uv run --with fonttools --with skia-pathops python make.py Coiny-Regular.ttf MascutChunky-Regular.ttf 0.72 18 40
(width, letter spacing, extra weight)"""
import sys
from fontTools.ttLib import TTFont
from fontTools import subset
from fontTools.pens.ttGlyphPen import TTGlyphPen
from fontTools.pens.transformPen import TransformPen
src,dst,SX=sys.argv[1],sys.argv[2],float(sys.argv[3]); TR=int(sys.argv[4])
o=subset.Options(); o.layout_features=['kern']; o.name_IDs=['*']; o.notdef_outline=True; o.hinting=False; o.glyph_names=False
f=TTFont(src); s=subset.Subsetter(o); s.populate(unicodes=list(range(0x20,0x17f))+[0x2013,0x2014,0x2018,0x2019,0x201c,0x201d,0x2022,0x2026,0x20ac,0x20b9]); s.subset(f)
import pathops
B=float(sys.argv[5]); gs=f.getGlyphSet(); new={}; cm=f.getBestCmap(); HT=f['glyf'][cm[72]]; f['glyf'][cm[72]].recalcBounds(f['glyf']); CAP=HT.yMax; J=pathops
def drawn(ch):
    # Coiny's V, W and K are curly and read as other letters in a word: straight ones, in the same weight.
    P=pathops.Path(); W=214; h=W/2; top,bot=CAP-h,h
    L={'V':([[(0,top),(205,bot+8),(410,top)]],410),'W':([[(0,top),(150,bot+8),(300,top-60),(450,bot+8),(600,top)]],600),
       'K':([[(0,top),(0,bot)],[(330,top),(60,CAP*.5),(345,bot)]],345)}[ch]
    for line in L[0]:
        q=pathops.Path(); q.moveTo(*[c+(h if i==0 else 0) for i,c in enumerate(line[0])])
        for pt in line[1:]: q.lineTo(pt[0]+h,pt[1])
        q.stroke(W,J.LineCap.ROUND_CAP,J.LineJoin.ROUND_JOIN,4); q.convertConicsToQuads(); P=pathops.op(P,q,pathops.PathOp.UNION)
    P.convertConicsToQuads(); return P,L[1]+W
own={cm[ord(c)]:c for c in 'VWK'}
for n in f.getGlyphOrder():
    pen=TTGlyphPen(None); from fontTools.pens.recordingPen import DecomposingRecordingPen
    r=DecomposingRecordingPen(gs)
    if n in own:
        P,adv=drawn(own[n]); P.draw(r); f['hmtx'][n]=(adv+90,45)
        r2=DecomposingRecordingPen(gs); r.replay(TransformPen(r2,(1,0,0,1,45,0))); r=r2
    else:
        P=pathops.Path(); gs[n].draw(P.getPen(glyphSet=gs))
        if B and n!='.notdef':
            Q=pathops.Path(P); Q.stroke(B,J.LineCap.ROUND_CAP,J.LineJoin.ROUND_JOIN,4); Q.convertConicsToQuads(); P=pathops.op(P,Q,pathops.PathOp.UNION); P.convertConicsToQuads()
        P.draw(r)
    r.replay(TransformPen(pen,(SX,0,0,1,TR/2 if n!='.notdef' else 0,0))); new[n]=pen.glyph()
for n,g in new.items(): f['glyf'][n]=g
for n,(a,l) in list(f['hmtx'].metrics.items()):
    g=f['glyf'][n]; g.recalcBounds(f['glyf']); f['hmtx'][n]=(max(0,round(a*SX+TR)),getattr(g,'xMin',0) or 0)
if 'GPOS' in f:
    for lk in f['GPOS'].table.LookupList.Lookup:
        for st in lk.SubTable:
            st=getattr(st,'ExtSubTable',st)
            recs=[v for ps in getattr(st,'PairSet',None) or [] for v in ps.PairValueRecord]+[r for c in getattr(st,'Class1Record',None) or [] for r in c.Class2Record]
            for r in recs:
                for v in (r.Value1,r.Value2):
                    if v is not None:
                        for k in ('XAdvance','XPlacement'):
                            if getattr(v,k,None): setattr(v,k,round(getattr(v,k)*SX))
U=f['head'].unitsPerEm; cap=f['glyf']['H' if 'H' in f['glyf'].glyphs else f.getBestCmap()[72]].yMax
a,d=round(U*.95),-round(U*.25); h,w=f['hhea'],f['OS/2']; h.ascent=w.sTypoAscender=w.usWinAscent=a; h.descent=w.sTypoDescender=d; w.usWinDescent=-d; h.lineGap=w.sTypoLineGap=0; w.sCapHeight=cap
for r in f['name'].names:
    v={1:'Mascut Chunky',2:'Regular',3:'MascutChunky-1.0',4:'Mascut Chunky',6:'MascutChunky-Regular',16:'Mascut Chunky',10:'A narrower Latin version of Coiny by Marcelo Magalhaes, made for Mascut.'}.get(r.nameID)
    if v: r.string=v
f.flavor=None; f.save(dst); print(dst,'glyphs',len(f.getGlyphOrder()),'upem',U,'cap',cap)
