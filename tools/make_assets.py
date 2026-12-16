#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460) com PIL.

Cena: dashboard teal escuro com vidro, anéis de hábitos neon lima
fechando no GIF e cartões dos pilares. Valores reais da demo
(geral 70; sono 93, movimento 60, hidratação 60, vegetais 60,
prevenção 75).
"""
import math
import os

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(__file__), "..")
L, A = 820, 460
FUNDO = (4, 33, 31)
VIDRO = (10, 54, 50)
LIMA = (163, 230, 53)
TEXTO = (234, 255, 243)
SUAVE = (127, 200, 188)
PILARES = [("Sono", 93, LIMA), ("Movimento", 60, (45, 212, 191)),
           ("Hidratação", 60, (56, 189, 248)),
           ("Vegetais", 60, (132, 204, 22)),
           ("Prevenção", 75, (250, 204, 21))]


def fonte(tamanho, negrito=False):
    nome = "DejaVuSans-Bold.ttf" if negrito else "DejaVuSans.ttf"
    for pasta in ("/usr/share/fonts/truetype/dejavu/", "/usr/share/fonts/"):
        caminho = pasta + nome
        if os.path.exists(caminho):
            return ImageFont.truetype(caminho, tamanho)
    return ImageFont.load_default()


def cena(fase):
    img = Image.new("RGB", (L, A), FUNDO)
    dr = ImageDraw.Draw(img, "RGBA")
    dr.ellipse([520, -220, 980, 180], fill=(11, 79, 69, 170))
    dr.text((34, 24), "ARA 148 · Saúde Preventiva", font=fonte(29, True),
            fill=TEXTO)
    dr.text((34, 62), "sono, movimento e exames em linguagem simples",
            font=fonte(16), fill=SUAVE)
    # cartão-herói dos anéis
    dr.rounded_rectangle([34, 98, 400, 404], 22, fill=VIDRO + (220,),
                         outline=LIMA + (120,), width=2)
    cx, cy = 217, 226
    progresso = min(1.0, fase * 1.6)
    for i, (_, pontos, cor) in enumerate(PILARES):
        r = 104 - i * 19
        caixa = [cx - r, cy - r, cx + r, cy + r]
        dr.arc(caixa, 0, 360, fill=(255, 255, 255, 36), width=12)
        dr.arc(caixa, -90, -90 + 360 * pontos / 100 * progresso,
               fill=cor, width=12)
    dr.text((188, 198), "70", font=fonte(52, True), fill=LIMA)
    dr.text((168, 256), "geral / 100", font=fonte(15), fill=SUAVE)
    dr.text((118, 364), "bom caminho — um pilar por vez", font=fonte(15),
            fill=(190, 242, 100))
    # cartões dos pilares
    y = 98
    for titulo, pontos, cor in PILARES:
        dr.rounded_rectangle([424, y, 786, y + 52], 16, fill=VIDRO + (220,),
                             outline=cor + (120,), width=2)
        dr.text((444, y + 8), titulo, font=fonte(15), fill=SUAVE)
        dr.text((444, y + 26), str(pontos), font=fonte(21, True), fill=cor)
        dr.rounded_rectangle([540, y + 20, 760, y + 32], 6,
                             fill=(255, 255, 255, 36))
        dr.rounded_rectangle([540, y + 20, 540 + 220 * pontos / 100, y + 32],
                             6, fill=cor)
        y += 62
    dr.text((34, 424), "educacional, não diagnostica nem prescreve · "
            "127.0.0.1:1480", font=fonte(14), fill=(250, 204, 21))
    return img


def main():
    os.makedirs(os.path.join(RAIZ, "assets"), exist_ok=True)
    cena(1.0).save(os.path.join(RAIZ, "assets", "print.png"))
    quadros = [cena(i / 11) for i in range(12)]
    quadros[0].save(os.path.join(RAIZ, "assets", "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=140, loop=0)
    print("print.png e demo.gif gerados (820x460, 12 quadros)")


if __name__ == "__main__":
    main()
