#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460) do ARA 928 com PIL.

Cena: terrário de vidro com criaturinhas pixeladas (pulando no GIF) e os
valores reais da demo (floresta, 60 criaturas, 40 gerações, seed 42:
melhor 0.886 -> 0.981, média 0.444 -> 0.948).
"""
import math
import os
import random

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(__file__), "..")
FONTE = "/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf"
FONTE_R = "/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf"
MONO = "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf"


def fonte(caminho, tamanho):
    return ImageFont.truetype(caminho, tamanho)


def criatura(d, x, y, escala, cor, olho_grande):
    """Pixel art 8x7: corpo, olhos e perninhas (igual à UI web)."""
    def px(col, lin, larg=1, alt=1, preench=cor):
        d.rectangle([x + col * escala, y + lin * escala,
                     x + (col + larg) * escala - 1, y + (lin + alt) * escala - 1],
                    fill=preench)
    px(1, 1, 6, 4)
    px(2, 0, 4, 1)
    px(1, 5, 1, 2)
    px(6, 5, 1, 2)
    px(3, 5, 1, 2)
    px(4, 5, 1, 2)
    olho = 2 if olho_grande else 1
    px(2, 2, olho, olho, (255, 255, 255))
    px(5, 2, olho, olho, (255, 255, 255))
    px(2, 2, 1, 1, (20, 36, 15))
    px(5, 2, 1, 1, (20, 36, 15))


def cena(quadro=0, total=12):
    img = Image.new("RGB", (820, 460), (11, 23, 16))
    d = ImageDraw.Draw(img, "RGBA")
    d.text((36, 24), "ARA 928 — Vida Artificial", font=fonte(FONTE, 27), fill=(205, 238, 184))
    d.text((36, 60), "criaturas digitais simuladas · terrário de vidro",
           font=fonte(FONTE_R, 15), fill=(157, 187, 146))

    # céu e chão dentro do terrário
    caixa = [60, 96, 760, 404]
    d.rounded_rectangle(caixa, 150, fill=(191, 227, 216))
    d.rectangle([60, 300, 760, 404], fill=(168, 201, 138))
    d.rectangle([60, 356, 760, 404], fill=(74, 56, 38))
    # sol
    d.ellipse([636, 122, 692, 178], fill=(242, 201, 76))
    d.ellipse([648, 134, 680, 166], fill=(255, 243, 176))
    # plantas simples
    rng = random.Random(928)
    for x in (110, 190, 610, 700):
        for k in range(5):
            ang = -90 + (k - 2) * 26
            x2 = x + int(46 * math.cos(math.radians(ang)))
            y2 = 356 + int(46 * math.sin(math.radians(ang)))
            d.line([x, 356, x2, y2], fill=(63, 122, 58), width=5)
            d.ellipse([x2 - 8, y2 - 8, x2 + 8, y2 + 8], fill=(95, 163, 84))
    d.ellipse([268, 330, 338, 362], fill=(139, 143, 133))
    d.ellipse([520, 338, 572, 362], fill=(139, 143, 133))

    # criaturinhas pixeladas pulando (fase por criatura)
    cores = [(95, 163, 84), (63, 140, 90), (143, 209, 79), (79, 174, 143),
             (120, 180, 70), (70, 150, 110)]
    for i in range(18):
        r = random.Random(1000 + i)
        x = 96 + r.random() * 600
        base_y = 300 + r.random() * 44
        escala = 3 + int(r.random() * 4)
        pulo = abs(math.sin(2 * math.pi * (quadro / total) + i * 1.3)) * 14
        criatura(d, int(x), int(base_y - pulo), escala,
                 cores[i % len(cores)], olho_grande=(i % 3 == 0))

    # vidro do terrário por cima
    d.rounded_rectangle(caixa, 150, outline=(159, 198, 184), width=4)
    d.line([150, 130, 196, 300], fill=(255, 255, 255, 90), width=16)
    d.rectangle([52, 400, 768, 416], fill=(90, 70, 50))
    d.text((410, 382), "geração 40 · ambiente floresta", font=fonte(MONO, 14),
           fill=(232, 220, 192), anchor="ma")

    d.text((60, 428), "melhor 0.886 → 0.981", font=fonte(MONO, 15), fill=(143, 209, 79))
    d.text((320, 428), "média 0.444 → 0.948", font=fonte(MONO, 15), fill=(79, 174, 143))
    d.text((560, 428), "60 criaturas · seed 42", font=fonte(MONO, 15), fill=(157, 187, 146))
    return img


def main():
    destino = os.path.join(RAIZ, "assets")
    os.makedirs(destino, exist_ok=True)
    cena(quadro=3).save(os.path.join(destino, "print.png"))
    quadros = [cena(quadro=i) for i in range(12)]
    quadros[0].save(os.path.join(destino, "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=140, loop=0)
    print("assets gerados: print.png, demo.gif (12 quadros)")


if __name__ == "__main__":
    main()
