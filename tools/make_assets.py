#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif do ARA 640 (torre de controle)."""
import math
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

ROOT = Path(__file__).resolve().parent.parent
ASSETS = ROOT / "assets"

FUNDO = (14, 34, 51)
ASFALTO = (46, 59, 69)
AMARELO = (255, 215, 94)
VERDE = (87, 217, 119)
CLARO = (234, 244, 251)
AZUL = (27, 111, 184)


def fonte(tam, negrito=False):
    nomes = [
        "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if negrito
        else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
        "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf",
    ]
    for nome in nomes:
        try:
            return ImageFont.truetype(nome, tam)
        except OSError:
            continue
    return ImageFont.load_default()


def desenhar_torre(d, x, y, angulo):
    d.rounded_rectangle([x, y, x + 150, y + 84], 12, fill=(23, 58, 85), outline=AMARELO, width=4)
    cx, cy, r = x + 75, y + 42, 32
    for rr in (r, r * 2 // 3, r // 3):
        d.ellipse([cx - rr, cy - rr, cx + rr, cy + rr], outline=VERDE, width=2)
    d.line([cx, cy, cx + r * math.cos(angulo), cy + r * math.sin(angulo)], fill=VERDE, width=4)
    d.polygon([(x + 48, y + 84), (x + 102, y + 84), (x + 122, y + 210), (x + 28, y + 210)], fill=(143, 169, 186))
    for i in range(4):
        yy = y + 104 + i * 28
        d.line([x + 44 - i * 3, yy, x + 106 + i * 3, yy], fill=(117, 144, 163), width=5)
    d.text((x + 22, y + 222), "TORRE 640", font=fonte(19, True), fill=AMARELO)


def desenhar_pista(d, x, y, larg, pessoa, cartas):
    d.text((x, y - 30), pessoa, font=fonte(21, True), fill=CLARO)
    d.rounded_rectangle([x, y, x + larg, y + 66], 8, fill=ASFALTO)
    for i in range(3):
        d.rectangle([x + 12, y + 8 + i * 20, x + 34, y + 18 + i * 20], fill=(244, 247, 249))
    for xx in range(x + 70, x + larg - 40, 58):
        d.rectangle([xx, y + 31, xx + 32, y + 36], fill=(244, 247, 249))
    cx = x + 70
    for assunto, selo, cor in cartas:
        w = 250
        d.rounded_rectangle([cx, y + 12, cx + w, y + 54], 18, fill=(253, 253, 248))
        d.polygon([(cx + 14, y + 33), (cx + 34, y + 22), (cx + 30, y + 33), (cx + 34, y + 44)], fill=AZUL)
        d.text((cx + 44, y + 18), assunto, font=fonte(16, True), fill=(23, 36, 46))
        d.rounded_rectangle([cx + w - 62, y + 20, cx + w - 10, y + 46], 10, fill=cor)
        d.text((cx + w - 54, y + 24), selo, font=fonte(14, True), fill=(23, 36, 46))
        cx += w + 18


PISTAS = [
    ("Beatriz", [("Contrato de prestação", "media", (223, 233, 239)),
                 ("Proposta de campanha", "media", (223, 233, 239))]),
    ("Marina", [("Sua fatura fechou", "media", (223, 233, 239)),
                ("URGENTE: fatura hoje", "alta", (246, 201, 192))]),
    ("Rafael", [("Erro ao finalizar compra", "alta", (246, 201, 192))]),
    ("Triagem", [("As 10 tendências do ano", "media", (223, 233, 239))]),
]


def cena(angulo, progresso):
    img = Image.new("RGB", (1180, 660), FUNDO)
    d = ImageDraw.Draw(img)
    desenhar_torre(d, 36, 60, angulo)
    d.text((230, 46), "ARA 640 · Roteador de E-mails", font=fonte(34, True), fill=CLARO)
    d.text((230, 92), "cada carta-avião pousa na pista da pessoa e pasta certas",
           font=fonte(19), fill=(185, 212, 232))
    y = 176
    for pessoa, cartas in PISTAS:
        desenhar_pista(d, 230, y, 910, pessoa, cartas)
        y += 112
    # avião-carta em aproximação, descendo conforme o progresso
    ax = 230 + int(760 * progresso)
    ay = 130 + int(70 * progresso)
    d.rounded_rectangle([ax, ay, ax + 190, ay + 40], 18, fill=(255, 250, 225), outline=AMARELO, width=3)
    d.polygon([(ax + 12, ay + 20), (ax + 32, ay + 9), (ax + 28, ay + 20), (ax + 32, ay + 31)], fill=AZUL)
    d.text((ax + 42, ay + 11), "nova carta", font=fonte(16, True), fill=(23, 36, 46))
    return img


def main():
    ASSETS.mkdir(exist_ok=True)
    cena(0.7, 0.45).save(ASSETS / "print.png")
    quadros = [cena(i * 0.55, i / 11) for i in range(12)]
    quadros[0].save(ASSETS / "demo.gif", save_all=True, append_images=quadros[1:],
                    duration=180, loop=0)
    print("assets gerados: print.png, demo.gif")


if __name__ == "__main__":
    main()
