#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, offline, deterministic)."""
import os, math
from PIL import Image, ImageDraw, ImageFont
ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
ACCENT = "#4ade80"; ACCENT2 = "#22c55e"; HERO = "calendar"
TITLE = "ARA 1560 · MEI Obligations Planner"
CARDS = [('Obligations calendar', ''), ('CAP USED', '76.4%'), ('REVENUE YTD', 'R$ 61,910'), ('OVERDUE', '1')]
def font(size, bold=False):
    p = "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
    return ImageFont.truetype(p, size) if os.path.exists(p) else ImageFont.load_default()
def hx(c): return tuple(int(c[i:i+2], 16) for i in (1, 3, 5))
def frame(t=0.0):
    W, H = 1200, 750
    img = Image.new("RGB", (W, H), (11, 15, 22)); d = ImageDraw.Draw(img, "RGBA")
    for y in range(H):
        d.line([(0, y), (W, y)], fill=(11+int(8*y/H), 15+int(10*y/H), 22+int(14*y/H)))
    d.ellipse([-180, -220, 420, 320], fill=hx(ACCENT)+(52,))
    d.ellipse([820, 420, 1360, 900], fill=hx(ACCENT2)+(42,))
    d.rounded_rectangle([48, 36, 700, 92], 28, fill=(255,255,255,18), outline=(255,255,255,45))
    d.text((72, 50), TITLE, font=font(25, True), fill=(241,245,249))
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = 930 + i*72
        d.rounded_rectangle([x, 36, x+60, 92], 28, fill=hx(ACCENT) if i == 0 else (255,255,255,20))
        d.text((x+16, 52), lab, font=font(20, True), fill=(11,15,22) if i == 0 else (226,232,240))
    d.text((52, 118), CARDS[0][0], font=font(30, True), fill=(241,245,249))
    d.rounded_rectangle([48, 180, 700, 690], 32, fill=(255,255,255,14), outline=(255,255,255,50), width=2)
    if HERO == "calendar":
        for i in range(12):
            x = 84 + (i % 4)*150; y = 230 + (i//4)*140
            d.rounded_rectangle([x, y, x+128, y+112], 16, fill=(255,255,255,16), outline=hx(ACCENT)+(200,), width=2)
            for s in range(4):
                d.rectangle([x+s*32, y, x+s*32+16, y+14], fill=hx(ACCENT) if s % 2 == 0 else (236,253,245))
            d.text((x+16, y+34), ["JAN","FEB","MAR","APR","MAY","JUN","JUL","AUG","SEP","OCT","NOV","DEC"][i], font=font(22, True), fill=(241,245,249))
            if i < 10 + int(2*t):
                d.ellipse([x+82, y+62, x+112, y+92], outline=hx(ACCENT), width=4)
                d.line([(x+89, y+77), (x+96, y+85), (x+106, y+69)], fill=hx(ACCENT), width=4)
    elif HERO == "contract":
        d.rounded_rectangle([150, 215, 520, 665], 10, fill=(248,250,252,255))
        d.text((190, 245), "SERVICE CONTRACT", font=font(26, True), fill=(15,23,42))
        for i in range(7):
            y = 300 + i*38
            d.rounded_rectangle([190, y, 190+int((240+40*math.sin(i))*min(1, t*1.4+0.25)), y+12], 6, fill=(148,163,184,255))
        d.line([(190, 600), (330, 600)], fill=(15,23,42), width=3)
        pts = [(195+i*4, 588+10*math.sin(i/3+t*5)) for i in range(32)]
        d.line(pts, fill=hx(ACCENT2), width=4)
        for i, lab in enumerate(["SCOPE", "FEE", "IP", "TERM"]):
            y = 240 + i*105
            d.rounded_rectangle([548, y, 676, y+78], 16, fill=(255,255,255,16), outline=hx(ACCENT)+(200,), width=2)
            d.text((566, y+24), lab, font=font(20, True), fill=(241,245,249))
    elif HERO == "buckets":
        vals = [0.25, 0.45, 0.65, 0.85, 1.0]; labs = ["NOW", "1-30", "31-60", "61-90", "90+"]
        for i, v in enumerate(vals):
            x = 92 + i*118; top = 250; bot = 640
            d.rounded_rectangle([x, top, x+92, bot], 16, outline=(255,255,255,90), width=3)
            h = int((bot-top-16)*v*(0.55+0.45*t))
            d.rounded_rectangle([x+8, bot-8-h, x+84, bot-8], 12, fill=hx(ACCENT) if i >= 3 else hx(ACCENT2))
            d.text((x+10, bot+14), labs[i], font=font(19, True), fill=(226,232,240))
    elif HERO == "stamps":
        labs = ["NOVA", "LUME", "ORBE", "VELA"]
        for i, lab in enumerate(labs):
            cx = 220 + (i % 2)*300; cy = 330 + (i//2)*220; r = 92
            d.ellipse([cx-r, cy-r, cx+r, cy+r], outline=hx(ACCENT) if i % 2 == 0 else hx(ACCENT2), width=6)
            d.ellipse([cx-r+16, cy-r+16, cx+r-16, cy+r-16], outline=(255,255,255,110), width=2)
            d.text((cx-42, cy-18), lab, font=font(30, True), fill=(241,245,249))
            d.text((cx-30, cy+22), str(55+i*13+int(4*t))+"%", font=font(24, True), fill=hx(ACCENT))
    else:
        labs = ["CC BY", "CC BY-SA", "CC BY-NC", "ALL RIGHTS"]
        for i, lab in enumerate(labs):
            x = 92 + (i % 2)*300; y = 235 + (i//2)*215
            d.rounded_rectangle([x, y, x+268, y+172], 22, fill=(255,255,255,16), outline=hx(ACCENT)+(210,), width=3)
            d.ellipse([x+24, y+24, x+76, y+76], outline=hx(ACCENT2), width=5)
            d.text((x+38, y+38), "c", font=font(26, True), fill=(241,245,249))
            d.text((x+92, y+36), lab, font=font(23, True), fill=(241,245,249))
            d.rounded_rectangle([x+24, y+112, x+244, y+132], 10, fill=(255,255,255,35))
            d.rounded_rectangle([x+24, y+112, x+24+int(220*(0.9-i*0.22)*(0.6+0.4*t)), y+132], 10, fill=hx(ACCENT))
    for i, (lab, val) in enumerate(CARDS[1:]):
        y = 180 + i*132
        d.rounded_rectangle([732, y, 1152, y+112], 28, fill=(255,255,255,16), outline=(255,255,255,45))
        d.text((762, y+18), lab, font=font(18, True), fill=hx(ACCENT))
        d.text((762, y+48), val, font=font(36, True), fill=(241,245,249))
    return img
def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(0.35).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame(i/11) for i in range(12)]
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True, append_images=frames[1:], duration=140, loop=0)
    print("assets ok")
if __name__ == "__main__":
    main()
