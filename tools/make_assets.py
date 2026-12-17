#!/usr/bin/env python3
"""Generate assets/print.png and assets/demo.gif (820x460) for ARA 1024.

Mirrors the real dark chamber UI: electric-blue accent, big AQI number,
24 h PM2.5 curve and emission sliders. The curve is recomputed with the
same deterministic model as the Go core. The GIF sweeps the demo
intervention (traffic -40%, biomass -60%) and the AQI falls 152 -> 117.
"""
import math
import os

from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(__file__), "..")
W, H = 820, 460
BG = (5, 11, 22)
PANEL = (13, 27, 48)
LINE = (38, 84, 124)
TXT = (230, 242, 255)
MUT = (143, 179, 217)
ACC = (56, 189, 248)
ACC2 = (37, 99, 235)
AMBER = (245, 158, 11)
WARN = (251, 191, 36)

F = "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
FB = "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf"


def font(size, bold=False):
    return ImageFont.truetype(FB if bold else F, size)


def gauss(h, c, w):
    d = (h - c) / w
    return math.exp(-d * d)


def curve(traffic, industry, biomass, wind, rain, inversion):
    dispersion = 0.35 + min(wind, 60) / 40.0
    washout = 1.0 / (1.0 + rain * 0.06)
    out = []
    for h in range(24):
        tf = 0.18 + 0.95 * gauss(h, 8, 1.6) + gauss(h, 18, 1.9) + 0.35 * gauss(h, 13, 3.5)
        ind = 1.0 if 6 <= h <= 18 else (0.75 if 18 < h < 22 else 0.55)
        bio = 0.25 + 1.05 * gauss(h, 20.5, 2.6) + 0.4 * gauss(h, 7, 2.0)
        inv = 1.0
        if inversion:
            inv = 1.65 if (h <= 9 or h >= 21) else (1.3 if h <= 12 else 1.12)
        emission = 0.45 * traffic * tf + 0.35 * industry * ind + 0.20 * biomass * bio
        out.append(round((4.0 + 0.55 * emission / dispersion * washout * inv) * 10) / 10)
    return out


BASE = curve(70, 45, 55, 6, 0, True)
INTERV = curve(42, 45, 22, 6, 0, True)


def aqi(pm):
    bands = [(0, 9, 0, 50), (9.1, 35.4, 51, 100), (35.5, 55.4, 101, 150),
             (55.5, 125.4, 151, 200), (125.5, 225.4, 201, 300)]
    for lo, hi, alo, ahi in bands:
        if pm <= hi:
            return round((ahi - alo) / (hi - lo) * (pm - lo) + alo)
    return 500


def scene(t):
    """t=0 base day, t=1 intervention fully applied."""
    img = Image.new("RGB", (W, H), BG)
    d = ImageDraw.Draw(img, "RGBA")
    for i in range(160):  # electric-blue glow, top right
        d.ellipse([W - 260 - i, -190 - i, W + 120 + i, 190 + i],
                  outline=(37, 99, 235, max(0, 26 - i // 7)))
    d.text((28, 20), "ARA 1024", font=font(26, True), fill=ACC)
    d.text((172, 24), "· Air Quality Lab", font=font(20, True), fill=TXT)
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = 648 + i * 52
        d.rounded_rectangle([x, 18, x + 44, 46], 14,
                            fill=ACC2 if i == 0 else PANEL, outline=LINE)
        d.text((x + 11, 24), lab, font=font(14, i == 0), fill=TXT if i == 0 else MUT)
    # hero card
    d.rounded_rectangle([24, 62, 540, 404], 20, fill=PANEL, outline=LINE)
    cur = [b + (i - b) * t for b, i in zip(BASE, INTERV)]
    mean = sum(cur) / 24
    d.text((48, 80), "AQI · 24 H MEAN", font=font(13, True), fill=MUT)
    d.text((46, 100), str(aqi(mean)), font=font(84, True), fill=ACC)
    cat = "Unhealthy" if aqi(mean) > 150 else "Unhealthy for sensitive groups"
    cx = 62 + d.textlength(str(aqi(mean)), font=font(84, True))
    d.rounded_rectangle([cx, 128, cx + 32 + d.textlength(cat, font=font(15, True)), 160], 16,
                        fill=(56, 189, 248, 34), outline=LINE)
    d.text((cx + 16, 135), cat, font=font(15, True), fill=TXT)
    d.text((48, 196), f"Mean {mean:.1f} µg/m³    Peak {max(cur):.1f} µg/m³ at {cur.index(max(cur))}h",
           font=font(15), fill=MUT)
    # curve
    x0, x1, y0, y1 = 72, 516, 232, 372
    maxy = 120.0
    X = lambda h: x0 + (x1 - x0) * h / 23
    Y = lambda v: y1 - (y1 - y0) * v / maxy
    for v in range(0, 121, 40):
        d.line([x0, Y(v), x1, Y(v)], fill=(143, 179, 217, 60))
        d.text((34, Y(v) - 8), str(v), font=font(12), fill=MUT)
    for h in range(0, 24, 4):
        d.text((X(h) - 10, y1 + 8), f"{h}h", font=font(12), fill=MUT)
    for x in range(int(x0), int(x1), 14):  # dashed 35.4 threshold
        d.line([x, Y(35.4), min(x + 8, x1), Y(35.4)], fill=WARN, width=2)
    d.text((x0 + 6, Y(35.4) - 20), "35.4 µg/m³", font=font(12), fill=WARN)
    d.line([(X(h), Y(BASE[h])) for h in range(24)], fill=AMBER, width=3, joint="curve")
    pts = [(X(h), Y(cur[h])) for h in range(24)]
    d.polygon(pts + [(x1, y1), (x0, y1)], fill=(56, 189, 248, 46))
    d.line(pts, fill=ACC, width=4, joint="curve")
    pk = cur.index(max(cur))
    d.ellipse([X(pk) - 6, Y(cur[pk]) - 6, X(pk) + 6, Y(cur[pk]) + 6], fill=TXT, outline=ACC, width=3)
    # controls card
    d.rounded_rectangle([556, 62, 796, 404], 20, fill=PANEL, outline=LINE)
    d.text((578, 80), "Presets", font=font(15, True), fill=TXT)
    sliders = [("Traffic emissions", 70 - 28 * t), ("Industry emissions", 45),
               ("Biomass burning", 55 - 33 * t), ("Wind (km/h)", 6), ("Rain (mm/day)", 0)]
    y = 118
    for label, val in sliders:
        top = 60 if "Wind" in label or "Rain" in label else 100
        d.text((578, y), label, font=font(13), fill=MUT)
        d.text((748, y), str(round(val)), font=font(13, True), fill=TXT)
        d.rounded_rectangle([578, y + 22, 774, y + 28], 3, fill=(5, 11, 22), outline=LINE)
        d.rounded_rectangle([578, y + 22, 578 + 196 * val / top, y + 28], 3, fill=ACC)
        d.ellipse([578 + 196 * val / top - 7, y + 18, 578 + 196 * val / top + 7, y + 32],
                  fill=TXT, outline=ACC, width=2)
        y += 52
    d.text((578, y + 2), "Thermal inversion", font=font(13), fill=MUT)
    d.text((726, y + 2), "on", font=font(13, True), fill=ACC)
    d.text((28, 424), "Local & private · 127.0.0.1:10240 · no cloud, no telemetry",
           font=font(13), fill=MUT)
    return img


def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    scene(0.0).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [scene(i / 23) for i in range(24)] + [scene(1.0)] * 6 + [scene(0.0)] * 4
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=110, loop=0)
    print("assets/print.png + assets/demo.gif")


if __name__ == "__main__":
    main()
