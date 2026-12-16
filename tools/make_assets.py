#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460): playmat com cartas
em leque; o GIF levanta a carta rara do meio, como no hover da mesa."""
import math, os
from PIL import Image, ImageDraw, ImageFont

W, H = 820, 460
RAIZ = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))

def fonte(t, negrito=False):
    for c in ("/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf" if negrito
              else "/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf",
              "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"):
        if os.path.exists(c):
            return ImageFont.truetype(c, t)
    return ImageFont.load_default()

CARTAS = [
    ("Capitã do\nNevoeiro", "incomum", 4, "3/4", (127, 176, 105), "⚓"),
    ("Âncora de\nPrata", "incomum", 3, "2/5", (127, 176, 105), "⚓"),
    ("Sereia do\nPorto", "incomum", 5, "4/4", (127, 176, 105), "♪"),
    ("Leviatã de\nVidro", "rara", 7, "7/7", (232, 179, 75), "🐙"),
    ("Tempestade\nEngarrafada", "rara", 5, "5/3", (232, 179, 75), "ϟ"),
    ("A Maré que\nLembra", "mitica", 8, "8/8", (192, 57, 43), "🌊"),
]

def carta(nome, raridade, custo, pv, cor, simbolo):
    im = Image.new("RGBA", (170, 238), (0, 0, 0, 0))
    d = ImageDraw.Draw(im)
    d.rounded_rectangle([2, 2, 168, 236], 12, fill=(243, 233, 210), outline=(34, 26, 18), width=4)
    d.rectangle([12, 12, 158, 226], outline=cor, width=3)
    d.text((18, 16), nome, font=fonte(15, True), fill=(51, 36, 26))
    d.ellipse([132, 12, 160, 40], fill=(68, 88, 60), outline=(34, 26, 18), width=2)
    d.text((146, 26), str(custo), font=fonte(16, True), fill=(243, 233, 210), anchor="mm")
    d.rectangle([18, 58, 152, 140], fill=(46, 33, 24))
    d.polygon([(85, 66), (118, 99), (85, 132), (52, 99)], outline=cor, width=5)
    d.ellipse([73, 87, 97, 111], fill=cor)
    d.text((18, 148), f"criatura · {raridade}", font=fonte(12), fill=(107, 84, 62))
    d.rectangle([18, 168, 152, 206], fill=(255, 250, 240), outline=(201, 180, 138))
    d.text((26, 176), "eficiência na régua\nconfira no gráfico", font=fonte(11), fill=(51, 36, 26))
    d.rounded_rectangle([116, 208, 158, 230], 5, fill=(34, 26, 18))
    d.text((137, 219), pv, font=fonte(14, True), fill=(243, 233, 210), anchor="mm")
    d.polygon([(26, 214), (34, 222), (26, 230), (18, 222)], fill=cor, outline=(34, 26, 18))
    return im

def cena(quadro=0):
    im = Image.new("RGB", (W, H), (20, 16, 12))
    d = ImageDraw.Draw(im)
    d.rounded_rectangle([18, 14, W - 18, H - 14], 18, fill=(30, 51, 40), outline=(36, 22, 8), width=5)
    d.ellipse([W // 2 - 320, 60, W // 2 + 320, 430], fill=(46, 74, 58))
    d.text((42, 34), "Mesa de Cartas · ARA 878", font=fonte(26, True), fill=(243, 233, 210))
    d.text((W - 42, 40), "127.0.0.1:8780", font=fonte(14), fill=(188, 211, 194), anchor="ra")
    # leque: a carta do meio sobe conforme o quadro
    sobe = [0, 10, 24, 40, 52, 52, 40, 24, 10, 0][quadro % 10]
    for i, c in enumerate(CARTAS):
        ang = -30 + 12 * i
        img = carta(*c)
        if i == 3:
            img = img.resize((196, 274))
        rot = img.rotate(-ang if i != 3 else -ang * (1 - sobe / 70), expand=True, resample=Image.BICUBIC)
        x = int(W / 2 - rot.width / 2 + math.sin(math.radians(ang)) * 300)
        y = int(138 + abs(ang) * 1.05 - (sobe if i == 3 else 0))
        im.paste(rot, (x, y), rot)
    d.text((42, 72), "set Marés de Vidro · booster da semente 878 · régua de eficiência 2,2",
           font=fonte(14), fill=(188, 211, 194))
    return im

if __name__ == "__main__":
    os.makedirs(os.path.join(RAIZ, "assets"), exist_ok=True)
    cena(4).save(os.path.join(RAIZ, "assets", "print.png"))
    quadros = [cena(i) for i in range(10)]
    quadros[0].save(os.path.join(RAIZ, "assets", "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=240, loop=0)
    print("assets do ARA 878 gerados")
