#!/usr/bin/env python3
"""Gera assets/demo.gif e assets/print.png (820x460) a partir da saída
real de `go run . demo`, desenhados como quadro-negro de academia antiga:
moldura de madeira, giz, séries riscadas e anilhas de ferro.

Uso: python3 tools/gerar_assets.py   (na raiz do repo; requer Pillow)
"""
import os
import random
import subprocess
import sys

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
W, H = 820, 460
QUADRO = (34, 48, 42)
MADEIRA = (107, 74, 47)
GIZ = (244, 241, 230)
GIZ_AMARELO = (242, 209, 107)
GIZ_ROSA = (240, 168, 184)
GIZ_MENTA = (168, 216, 185)
GIZ_FRACO = (174, 187, 168)


def fonte(nome, tamanho):
    caminhos = [
        f"/usr/share/fonts/truetype/dejavu/{nome}",
        f"/usr/share/fonts/truetype/liberation/{nome}",
    ]
    for c in caminhos:
        if os.path.exists(c):
            return ImageFont.truetype(c, tamanho)
    return ImageFont.load_default()


F_TITULO = fonte("DejaVuSans-Bold.ttf", 34)
F_SUB = fonte("DejaVuSans.ttf", 15)
F_MONO = fonte("DejaVuSansMono.ttf", 13)
F_MONO_B = fonte("DejaVuSansMono-Bold.ttf", 13)
F_CHIP = fonte("DejaVuSans-Bold.ttf", 16)


def linhas_da_demo():
    saida = subprocess.run(
        ["go", "run", ".", "demo"], cwd=RAIZ, capture_output=True, text=True, check=True
    ).stdout
    linhas = [l.rstrip() for l in saida.splitlines() if l.strip()]
    # escolhe as linhas-âncora da saída real, na ordem em que aparecem
    escolhidas = []
    for l in linhas:
        if (
            l.startswith("Quadro do treino")
            or "sessões ·" in l and "volume total" in l
            or "volume " in l and "1RM" in l
            or l.startswith("Volume semanal")
            or "2026-W45" in l
            or "2026-W50" in l
            or "média semanal" in l
            or l.startswith("Recordes")
            or l.startswith("Zonas")
        ):
            compacta = " ".join(l.split()).replace("sessões", "sess.").replace("carga máx", "máx")
            escolhidas.append(compacta[:92])
    return escolhidas[:12]


def base():
    img = Image.new("RGB", (W, H), MADEIRA)
    d = ImageDraw.Draw(img, "RGBA")
    # veio da madeira da moldura
    rng = random.Random(492)
    for _ in range(46):
        y = rng.randrange(H)
        d.line([(0, y), (W, y + rng.randrange(-6, 7))], fill=(90, 60, 36, 90), width=2)
    d.rounded_rectangle([14, 14, W - 14, H - 14], 4, fill=QUADRO)
    # manchas de giz apagado + poeira
    for (cx, cy, rx, ry) in [(150, 70, 130, 20), (620, 120, 160, 16), (380, 400, 200, 14)]:
        d.ellipse([cx - rx, cy - ry, cx + rx, cy + ry], fill=(255, 255, 255, 12))
    for _ in range(500):
        x, y = rng.randrange(20, W - 20), rng.randrange(20, H - 20)
        d.point((x, y), fill=(255, 255, 255, rng.randrange(10, 42)))
    return img


def halter(d, cx, cy, escala=1.0):
    d.line([(cx - 62 * escala, cy), (cx + 62 * escala, cy)], fill=GIZ, width=4)
    for lado in (-1, 1):
        for i, alt in enumerate([64, 46]):
            x = cx + lado * (38 + i * 15) * escala
            larg = 11 * escala
            d.rounded_rectangle(
                [x - larg / 2, cy - alt * escala / 2, x + larg / 2, cy + alt * escala / 2],
                3, outline=GIZ, width=3,
            )


def chips_series(d, riscadas):
    """Séries do primeiro supino da demo, riscadas ao completar."""
    series = ["8 × 60 kg", "8 × 60 kg", "7 × 60 kg"]
    x = 44
    d.text((x, 96), "supino de segunda:", font=F_SUB, fill=GIZ_FRACO)
    x += 150
    for i, s in enumerate(series):
        larg = 104
        cor = GIZ_MENTA if i < riscadas else GIZ
        d.rounded_rectangle([x, 90, x + larg, 120], 14, outline=cor, width=2)
        d.text((x + larg / 2, 105), s, font=F_CHIP, fill=cor, anchor="mm")
        if i < riscadas:
            d.line([(x + 6, 112), (x + larg - 6, 98)], fill=GIZ_MENTA, width=3)
        x += larg + 14


def barra(d, anilhas):
    """Barra de 20 kg com as anilhas (pares) penduradas."""
    cy = 414
    d.line([(70, cy), (560, cy)], fill=(154, 162, 166), width=7)
    ordenadas = sorted(anilhas, reverse=True)
    for lado, x0 in ((-1, 252), (1, 378)):
        x = x0
        for p in ordenadas:
            alt = 30 + p * 2.2
            larg = 9 + p * 0.5
            rx = x if lado > 0 else x - larg
            d.rounded_rectangle([rx, cy - alt / 2, rx + larg, cy + alt / 2], 3,
                                fill=(44, 49, 52), outline=(18, 21, 23), width=2)
            x += lado * (larg + 3)
        d.rectangle([x if lado > 0 else x - 9, cy - 13, (x + 9) if lado > 0 else x, cy + 13],
                    fill=(110, 118, 123))
    total = 20 + 2 * sum(anilhas)
    rotulo = f"barra: {total:g} kg".replace(".", ",")
    d.text((592, cy), rotulo, font=F_CHIP, fill=GIZ_AMARELO, anchor="lm")


def quadro(linhas, visiveis, riscadas, anilhas):
    img = base()
    d = ImageDraw.Draw(img, "RGBA")
    d.text((42, 34), "492 Treino", font=F_TITULO, fill=GIZ)
    d.text((42, 74), "o quadro-negro da academia — demo de 6 semanas", font=F_SUB, fill=GIZ_FRACO)
    halter(d, 712, 52, 0.82)
    chips_series(d, riscadas)
    y = 140
    for i, l in enumerate(linhas[:visiveis]):
        cor = GIZ
        if l.startswith("Volume semanal"):
            cor = GIZ_ROSA
        elif "1RM" in l and "volume" in l:
            cor = GIZ
        elif l.startswith("Recordes") or l.startswith("Zonas"):
            cor = GIZ_AMARELO
        elif "volume total" in l:
            cor = GIZ_MENTA
        d.text((44, y), l, font=F_MONO_B if cor != GIZ else F_MONO, fill=cor)
        y += 20
    barra(d, anilhas)
    # bandeja com gizes
    d.rectangle([14, H - 26, W - 14, H - 14], fill=(93, 65, 38))
    for i, cor in enumerate([GIZ, GIZ_AMARELO, GIZ_ROSA]):
        x = 60 + i * 76
        d.rounded_rectangle([x, H - 23, x + 52, H - 16], 4, fill=cor)
    return img


def main():
    linhas = linhas_da_demo()
    if len(linhas) < 8:
        print("saída da demo inesperada:", linhas, file=sys.stderr)
        return 1
    etapas_anilhas = [[], [20], [20, 10], [20, 10, 5], [20, 10, 5, 2.5]]
    frames = []
    total = len(linhas)
    # 1) risca as séries  2) escreve as linhas  3) monta a barra
    for r in range(4):
        frames.append(quadro(linhas, 0, r, []))
    for v in range(1, total + 1):
        frames.append(quadro(linhas, v, 3, []))
    for anilhas in etapas_anilhas[1:]:
        frames.append(quadro(linhas, total, 3, anilhas))
    frames.append(frames[-1].copy())
    frames.append(frames[-1].copy())

    os.makedirs(os.path.join(RAIZ, "assets"), exist_ok=True)
    gif = os.path.join(RAIZ, "assets", "demo.gif")
    frames[0].save(
        gif, save_all=True, append_images=frames[1:], duration=340, loop=0, optimize=True
    )
    print_png = os.path.join(RAIZ, "assets", "print.png")
    frames[-1].save(print_png)
    print(f"{gif}: {len(frames)} quadros {W}x{H}")
    print(f"{print_png}: {W}x{H}")
    for l in linhas:
        print(" ", l)
    return 0


if __name__ == "__main__":
    sys.exit(main())
