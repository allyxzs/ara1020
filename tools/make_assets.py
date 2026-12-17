#!/usr/bin/env python3
"""Generate print.png, demo.gif and logo.svg (PIL, offline)."""
from PIL import Image, ImageDraw, ImageFont
import os
ROOT=os.path.join(os.path.dirname(os.path.abspath(__file__)),"..","assets")
os.makedirs(ROOT,exist_ok=True)
ACCENT="#67e8f9"; ACCENT2="#0ea5e9"; TITLE="ARA 1020"; NAME="Air Quality Monitor"
def font(s,b=False):
    for p in ["/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if b else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"]:
        try: return ImageFont.truetype(p,s)
        except Exception: pass
    return ImageFont.load_default()
def hx(c): return tuple(int(c[i:i+2],16) for i in (1,3,5))
def frame(w,h,step=1.0):
    img=Image.new("RGB",(w,h),(7,11,20)); d=ImageDraw.Draw(img,"RGBA")
    for i in range(14): d.ellipse([-200+i*30,-260+i*18,500,300],fill=hx(ACCENT)+(10,))
    d.rounded_rectangle([36,30,w-36,h-30],28,fill=(255,255,255,14),outline=(255,255,255,44),width=2)
    d.text((64,56),TITLE+"  "+NAME,font=font(34,True),fill=(232,238,247))
    d.text((64,104),"Station gauges for PM2.5, PM10, ozone and NO2 — with honest alerts.",font=font(19),fill=(169,183,201))
    labels={"gauges":["Riverside 62","Downtown 132","Hillcrest 88","Portside 158"],"trail":["Ventilate: caution","Filter: go","Exercise: avoid","Mask: go"],"gridmap":["Old Town 88","Industrial 161","Market 112","Botanical 39"],"matrix":["Smoke 7/10","Dust 4/10","Ozone 6/10","Traffic 8/10"]}["gauges"]
    vals=[62,132,88,158] if "gauges"!="matrix" else [70,40,60,80]
    cw=(w-160)//2
    for i,(lab,v) in enumerate(zip(labels,vals)):
        x=64+(i%2)*(cw+24); y=160+(i//2)*((h-260)//2)
        d.rounded_rectangle([x,y,x+cw,y+(h-300)//2],20,fill=(255,255,255,16),outline=hx(ACCENT)+(140,),width=2)
        d.text((x+22,y+20),lab,font=font(24,True),fill=(232,238,247))
        bw=int((cw-44)*min(1,v/170)*step)
        d.rounded_rectangle([x+22,y+76,x+cw-22,y+94],9,fill=(255,255,255,30))
        if bw>8: d.rounded_rectangle([x+22,y+76,x+22+bw,y+94],9,fill=hx(ACCENT))
        d.text((x+22,y+108),str(v),font=font(36,True),fill=hx(ACCENT))
    d.text((64,h-72),"EN / PT / ES  ·  127.0.0.1:10200  ·  local & private",font=font(18),fill=(169,183,201))
    return img
frame(1200,750).save(os.path.join(ROOT,"print.png"))
frames=[frame(800,500,0.25+0.15*i) for i in range(6)]
frames[0].save(os.path.join(ROOT,"demo.gif"),save_all=True,append_images=frames[1:],duration=450,loop=0)
logo=f'''<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 120 120"><rect width="120" height="120" rx="26" fill="#070b14"/><circle cx="60" cy="54" r="30" fill="none" stroke="{ACCENT}" stroke-width="7"/><path d="M34 84 Q60 62 86 84" fill="none" stroke="{ACCENT2}" stroke-width="7" stroke-linecap="round"/><text x="60" y="112" text-anchor="middle" font-family="sans-serif" font-size="15" font-weight="bold" fill="#e8eef7">1020</text></svg>'''
open(os.path.join(ROOT,"logo.svg"),"w").write(logo)
print("assets ok")
