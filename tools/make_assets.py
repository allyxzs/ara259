"""Gera assets/print.png e assets/demo.gif (PIL), espelhando a UI real:
roxo neon arcade, membros por classe e calendário de raids fictício."""
from pathlib import Path
from PIL import Image, ImageDraw, ImageFont

RAIZ = Path(__file__).resolve().parents[1]
BG, CARTAO, ROXO, NEON, TEXTO, MUTED = ((18, 4, 31), (46, 16, 101), (168, 85, 247),
                                        (232, 121, 249), (245, 239, 255), (196, 181, 224))


def fonte(tamanho, negrito=False):
    caminho = ("/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if negrito
               else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf")
    try:
        return ImageFont.truetype(caminho, tamanho)
    except OSError:
        return ImageFont.load_default()


COLUNAS = [
    ("TANQUE", [("Tankilda", "nv 60 · 100%", True), ("Escudão", "nv 58 · 80%", True),
                ("MuralhaJr", "nv 55 · 60%", False)]),
    ("CURANDEIRO", [("CuraTudo", "nv 60 · 90%", True), ("BandAid", "nv 57 · 90%", True),
                    ("Poçãozinha", "nv 54 · 50%", False)]),
    ("SUPORTE", [("Buffinho", "nv 59 · 80%", True), ("TotemZé", "nv 52 · 40%", False)]),
    ("DANO", [("CritMestre", "nv 60 · 100%", True), ("FlechaCerta", "nv 59 · 90%", True),
              ("MagiaNegra", "nv 58 · 80%", True), ("AdagaVeloz", "nv 57 · 80%", True)]),
]


def quadro(colunas_visiveis=4):
    img = Image.new("RGB", (1200, 760), BG)
    d = ImageDraw.Draw(img)
    for y in range(0, 760, 48):
        d.line([0, y, 1200, y], fill=(38, 14, 66))
    d.text((48, 36), "ARA 259 · Games em Comunidade", font=fonte(38, True), fill=TEXTO)
    d.text((48, 88), "Guilda Pixel & Café (fictícia) — clãs, guildas e eventos",
           font=fonte(20), fill=MUTED)
    for i, (valor, rotulo) in enumerate([("14", "membros"), ("56,6", "nível médio"),
                                         ("73,6%", "presença média")]):
        x = 48 + i * 220
        d.rounded_rectangle([x, 130, x + 200, 232], 24, fill=CARTAO, outline=ROXO)
        d.text((x + 22, 146), valor, font=fonte(46, True), fill=NEON)
        d.text((x + 22, 202), rotulo, font=fonte(16), fill=MUTED)
    d.text((48, 262), "Membros por classe — party em neon", font=fonte(24, True), fill=TEXTO)
    for i, (classe, membros) in enumerate(COLUNAS[:colunas_visiveis]):
        x = 48 + i * 278
        d.text((x, 306), classe, font=fonte(19, True), fill=NEON)
        for j, (nick, meta, party) in enumerate(membros):
            y = 340 + j * 84
            d.rounded_rectangle([x, y, x + 258, y + 70], 14, fill=(24, 7, 51),
                                outline=NEON if party else ROXO, width=2 if party else 1)
            d.text((x + 14, y + 10), nick, font=fonte(18, True), fill=TEXTO)
            d.text((x + 14, y + 38), meta, font=fonte(15), fill=MUTED)
            if party:
                d.rounded_rectangle([x + 186, y + 10, x + 246, y + 34], 12, fill=NEON)
                d.text((x + 194, y + 14), "PARTY", font=fonte(13, True), fill=(27, 5, 51))
    d.rounded_rectangle([48, 676, 1152, 730], 18, fill=CARTAO, outline=ROXO)
    d.text((72, 690), "Raids: 17/12 treino · 18/12 Masmorra Roxa (pronta) · 21/12 final (7/10 aptos)",
           font=fonte(19), fill=TEXTO)
    return img


def main():
    (RAIZ / "assets").mkdir(exist_ok=True)
    quadro().save(RAIZ / "assets" / "print.png")
    quadros = [quadro(c) for c in (1, 2, 3, 4, 4)]
    quadros[0].save(RAIZ / "assets" / "demo.gif", save_all=True,
                    append_images=quadros[1:], duration=700, loop=0)
    print("assets/print.png e assets/demo.gif gerados")


if __name__ == "__main__":
    main()
