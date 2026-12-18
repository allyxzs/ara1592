#!/usr/bin/env python3
"""Generate assets/print.png and assets/demo.gif (PIL, offline, deterministic)."""
import os
from PIL import Image, ImageDraw, ImageFont
ROOT=os.path.join(os.path.dirname(os.path.abspath(__file__)),"..")
PAL="#a78bfa"; TITLE="ARA 1592"; NAME="Arbitration Explainer"; SCORE=52
ITEMS=[('Seat and venue', 1200, True), ('Arbitration rules named', 0, True), ('Number of arbitrators', 3000, False), ('Language of proceedings', 800, False), ('Appeal limits explained', 0, True), ('Cost sharing between parties', 2500, False), ('Confidentiality', 0, True), ('Emergency relief carve-out', 1500, False)]
def rgb(h): return tuple(int(h[i:i+2],16) for i in (1,3,5))
def font(sz):
    for p in ("/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf","/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"):
        if os.path.exists(p): return ImageFont.truetype(p,sz)
    return ImageFont.load_default()
def frame(w,h,frac):
    img=Image.new("RGB",(w,h),(11,15,20)); d=ImageDraw.Draw(img); ac=rgb(PAL)
    d.ellipse([w-320,-180,w+120,260],fill=tuple(c//4 for c in ac))
    d.rounded_rectangle([36,30,w-36,h-30],26,fill=(22,29,38),outline=(70,82,96),width=2)
    d.text((64,54),TITLE,fill=ac,font=font(30)); d.text((64,96),NAME,fill=(232,237,242),font=font(34 if w>900 else 24))
    d.text((64,150),f"{int(SCORE*frac)}/100",fill=ac,font=font(72 if w>900 else 48))
    mx=max([i[1] for i in ITEMS]+[1]); y=250 if w>900 else 210; bh=34 if w>900 else 22
    for label,amt,done in ITEMS[:6]:
        d.text((64,y),label[:34],fill=(200,210,220),font=font(19 if w>900 else 14))
        bw=int((w-420)*amt/mx*frac); d.rounded_rectangle([64,y+24,64+max(bw,4),y+24+12],6,fill=ac if done else (110,120,132))
        y+=bh+14
    d.text((64,h-64),"EN · PT · ES   127.0.0.1:15920",fill=(150,163,180),font=font(18))
    return img
def main():
    os.makedirs(os.path.join(ROOT,"assets"),exist_ok=True)
    frame(1200,675,1.0).save(os.path.join(ROOT,"assets","print.png"))
    frames=[frame(720,405,(i+1)/8) for i in range(8)]
    frames[0].save(os.path.join(ROOT,"assets","demo.gif"),save_all=True,append_images=frames[1:],duration=180,loop=0)
if __name__=="__main__": main()
