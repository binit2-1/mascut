import subprocess, sys
out = sys.argv[1]
S = {
 "whoosh": ("(random(0)*2-1)*pow(sin(PI*t/0.45),2)", 0.45, "bandpass=f=1400:width_type=o:w=2,highpass=f=300,volume=3"),
 "pop": ("sin(2*PI*(300+2400*exp(-t*70))*t)*exp(-t*30)", 0.14, ""),
 "glitch": ("(0.5*sgn(sin(2*PI*160*t))+0.5*(random(0)*2-1))*mod(floor(t*45),2)*exp(-t*4)", 0.22, "lowpass=f=6000"),
 "ding": ("(sin(2*PI*1320*t)*exp(-t*5)+0.45*sin(2*PI*2640*t)*exp(-t*9)+0.2*sin(2*PI*3960*t)*exp(-t*12))*0.6", 1.0, ""),
 "click": ("(random(0)*2-1)*exp(-t*350)", 0.04, "highpass=f=1500"),
 "boom": ("sin(2*PI*(42+90*exp(-t*9))*t)*exp(-t*2.6)+0.3*(random(0)*2-1)*exp(-t*14)", 1.3, "lowpass=f=900"),
 "riser": ("(0.6*sin(2*PI*(180+700*t*t)*t)+0.4*(random(0)*2-1))*t", 1.0, "bandpass=f=1800:width_type=o:w=3,afade=t=out:st=0.94:d=0.06"),
 "scratch": ("sin(2*PI*(260+220*sin(2*PI*6*t))*t)*0.5+0.5*(random(0)*2-1)*abs(sin(2*PI*6*t))", 0.4, "bandpass=f=900:width_type=o:w=2"),
 "typing": ("(random(0)*2-1)*exp(-mod(t,0.09)*320)", 0.55, "highpass=f=1200"),
 "cash": ("(sin(2*PI*2093*t)*exp(-t*6)+sin(2*PI*2637*t)*exp(-max(t-0.09,0)*6)*gte(t,0.09)+0.3*(random(0)*2-1)*exp(-t*60))*0.5", 0.9, ""),
}
for name, (expr, d, af) in S.items():
    chain = ",".join(x for x in [af, "alimiter=limit=0.6:level=0", "aformat=sample_fmts=s16:channel_layouts=mono"] if x)
    subprocess.run(["ffmpeg", "-v", "error", "-y", "-f", "lavfi", "-i", f"aevalsrc='{expr}':s=48000:d={d}",
                    "-t", str(d), "-af", chain, f"{out}/{name}.wav"], check=True, timeout=30)
    print(name, "ok")
