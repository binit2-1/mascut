"""Original synthesized backing and edit accents; no third-party audio."""
from pathlib import Path
import math, wave, array, random, json, subprocess, shutil
root=Path(__file__).resolve().parent
rate=48000
rng=random.Random(20)
beats=json.loads((root/'plan.json').read_text())['beats']
cuts=[b['start'] for b in beats][1:]
samples=array.array('h')
for i in range(rate*20):
 t=i/rate
 pulse=t%(60/112)
 note=[55,55,65.406,49][min(int(t/5),3)]
 bass=.014*math.sin(2*math.pi*note*t)*math.exp(-pulse*9)
 tick=.004*(rng.random()*2-1)*math.exp(-(t%(60/224))*100)
 sound=bass+tick
 for cut in cuts:
  d=t-cut
  if 0<=d<.13:
   sound+=.035*math.sin(2*math.pi*(145*d-270*d*d))*math.exp(-d*35)
 sound*=min(t/.08,1,max(0,(20-t)/.7))
 samples.append(int(max(-1,min(1,sound))*32767))
with wave.open(str(root/'audio/original-backing.wav'),'wb') as f:
 f.setnchannels(1);f.setsampwidth(2);f.setframerate(rate);f.writeframes(samples.tobytes())
dry=root/'audio/narration-dry.wav'
if not dry.exists():shutil.copy2(root/'audio/narration.wav',dry)
subprocess.run(['ffmpeg','-hide_banner','-loglevel','error','-y','-i',str(dry),'-i',str(root/'audio/original-backing.wav'),'-filter_complex','[0:a][1:a]amix=inputs=2:normalize=0,alimiter=limit=0.87:level=false:latency=true[out]','-map','[out]','-t','20',str(root/'audio/narration.wav')],check=True)
