#!/usr/bin/env python3
"""Generate the simple RootlessTune app icon (no external assets needed besides Pillow)."""
from PIL import Image, ImageDraw

SIZE = 512
img = Image.new("RGBA", (SIZE, SIZE), (0, 0, 0, 0))
px = img.load()

# Rounded square with vertical gradient.
radius = 96
top = (37, 99, 235)
bottom = (16, 185, 129)
for y in range(SIZE):
    t = y / (SIZE - 1)
    r = int(top[0] + (bottom[0] - top[0]) * t)
    g = int(top[1] + (bottom[1] - top[1]) * t)
    b = int(top[2] + (bottom[2] - top[2]) * t)
    for x in range(SIZE):
        dx = max(radius - x, 0, x - (SIZE - 1 - radius))
        dy = max(radius - y, 0, y - (SIZE - 1 - radius))
        if dx * dx + dy * dy <= radius * radius:
            px[x, y] = (r, g, b, 255)

d = ImageDraw.Draw(img)
# White check mark.
w = 44
d.line([(150, 270), (228, 348), (372, 176)], fill=(255, 255, 255, 255), width=w, joint="curve")
for p in [(150, 270), (228, 348), (372, 176)]:
    d.ellipse([p[0] - w // 2, p[1] - w // 2, p[0] + w // 2, p[1] + w // 2], fill=(255, 255, 255, 255))

sizes = [16, 24, 32, 48, 64, 128, 256]
img.save("assets/app.ico", format="ICO", sizes=[(s, s) for s in sizes])
img.resize((256, 256), Image.LANCZOS).save("assets/app.png")
print("wrote assets/app.ico and assets/app.png")
