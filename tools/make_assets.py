#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, offline, deterministic).

Reflects the real UI: dark violet glass dashboard, cyan/violet sound
waves, estimated-exposure meter (200% max daily dose in the demo).
"""
import math
import os
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
VIOLET = (167, 139, 250)
CYAN = (34, 211, 238)
PINK = (232, 121, 249)


def font(size, bold=False):
    p = "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
    if os.path.exists(p):
        return ImageFont.truetype(p, size)
    return ImageFont.load_default()


def frame(t=0.0):
    W, H = 1200, 750
    img = Image.new("RGB", (W, H), (13, 7, 33))
    d = ImageDraw.Draw(img, "RGBA")
    for y in range(H):
        d.line([(0, y), (W, y)], fill=(int(13 + 14 * y / H), int(7 + 8 * y / H), int(33 + 22 * y / H)))
    d.ellipse([-200, -240, 440, 300], fill=VIOLET + (60,))
    d.ellipse([840, 430, 1380, 920], fill=CYAN + (45,))
    # top pills
    d.rounded_rectangle([48, 36, 580, 92], 28, fill=(255, 255, 255, 18), outline=(255, 255, 255, 45))
    d.text((72, 50), "ARA 1140 · Hearing Companion", font=font(26, True), fill=(243, 239, 255))
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = 930 + i * 72
        d.rounded_rectangle([x, 36, x + 60, 92], 28, fill=VIOLET if i == 0 else (255, 255, 255, 20))
        d.text((x + 16, 52), lab, font=font(20, True), fill=(22, 10, 51) if i == 0 else (230, 222, 255))
    d.text((52, 118), "Estimated exposure meter — not a measurement", font=font(29, True), fill=(243, 239, 255))
    # hero panel
    d.rounded_rectangle([48, 180, 700, 690], 32, fill=(255, 255, 255, 16), outline=(255, 255, 255, 50), width=2)
    # sound waves (equalizer bars, violet -> cyan)
    cx, cy = 374, 330
    for i in range(36):
        x = 92 + i * 16
        h = 26 + abs(math.sin(i * 0.7 + t * 6)) * 120
        col = tuple(int(VIOLET[j] + (CYAN[j] - VIOLET[j]) * i / 35) for j in range(3))
        d.rounded_rectangle([x, cy - h / 2, x + 9, cy + h / 2], 5, fill=col + (235,))
    d.text((92, 440), "200.0%", font=font(76, True), fill=(255, 255, 255))
    d.text((380, 478), "max daily dose (est.)", font=font(24, True), fill=CYAN)
    d.text((92, 532), "2026-12-17 · Live music rehearsal · 94 dB est.", font=font(21), fill=(220, 210, 250))
    # meter gradient bar + needle animated toward 200/220
    x0, x1, y0, y1 = 92, 656, 600, 628
    for x in range(x0, x1):
        f = (x - x0) / (x1 - x0)
        if f < 0.5:
            col = tuple(int(CYAN[j] + (VIOLET[j] - CYAN[j]) * f * 2) for j in range(3))
        else:
            col = tuple(int(VIOLET[j] + (PINK[j] - VIOLET[j]) * (f - 0.5) * 2) for j in range(3))
        d.line([(x, y0), (x, y1)], fill=col + (255,))
    nx = x0 + (x1 - x0) * min(0.99, (0.55 + 0.36 * t))
    d.rounded_rectangle([nx - 3, y0 - 9, nx + 3, y1 + 9], 3, fill=(255, 255, 255))
    for lab, f in [("0%", 0), ("100%", 100 / 220), ("200%+", 0.93)]:
        d.text((x0 + (x1 - x0) * f, 640), lab, font=font(18), fill=(185, 168, 232))
    # side cards
    cards = [("AVG DAILY DOSE", "76.1%"), ("CARE CHECKLIST", "4 / 5"), ("TOP CONTRIBUTOR", "Live music")]
    for i, (lab, val) in enumerate(cards):
        y = 180 + i * 132
        d.rounded_rectangle([732, y, 1152, y + 112], 28, fill=(255, 255, 255, 18), outline=(255, 255, 255, 45))
        d.text((762, y + 18), lab, font=font(19, True), fill=VIOLET)
        d.text((762, y + 48), val, font=font(38, True), fill=(255, 255, 255))
    d.rounded_rectangle([732, 576, 1152, 690], 28, fill=(251, 113, 133, 40), outline=(251, 113, 133, 160), width=2)
    d.text((762, 594), "Sudden hearing loss", font=font(24, True), fill=(255, 220, 226))
    d.text((762, 630), "= urgent care", font=font(24, True), fill=(255, 220, 226))
    return img


def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(1.0).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame(i / 11) for i in range(12)]
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=140, loop=0)
    print("assets ok")


if __name__ == "__main__":
    main()
