import io, json, os, random, sys
import cairosvg, chess
from PIL import Image, ImageDraw, ImageFont, ImageFilter

PIECES = os.environ.get("PIECES", "/home/claude/dl/pieces")
OUT = sys.argv[1]
random.seed(int(sys.argv[2]) if len(sys.argv) > 2 else 7)

THEMES = [
    ("brown", (240, 217, 181), (181, 136, 99), (205, 210, 106, 140)),
    ("green", (235, 236, 208), (119, 149, 86), (245, 246, 130, 200)),
    ("blue", (222, 227, 230), (140, 162, 173), (155, 199, 0, 105)),
    ("grey", (200, 200, 200), (125, 125, 125), (255, 255, 80, 110)),
    ("purple", (239, 239, 239), (136, 119, 183), (120, 200, 255, 120)),
    ("wood", (226, 190, 140), (160, 110, 70), (255, 255, 100, 100)),
]
SETS = sorted(os.listdir(PIECES))
cache = {}


def piece_img(setname, sym, size):
    key = (setname, sym, size)
    if key not in cache:
        name = ("w" if sym.isupper() else "b") + sym.upper()
        png = cairosvg.svg2png(url=os.path.join(PIECES, setname, name + ".svg"), output_width=size, output_height=size)
        cache[key] = Image.open(io.BytesIO(png)).convert("RGBA")
    return cache[key]


def texture(img, amt):
    if amt <= 0:
        return img
    noise = Image.effect_noise(img.size, amt).convert("L")
    noise = noise.filter(ImageFilter.GaussianBlur(1.2)).resize(img.size)
    base = img.convert("RGB")
    r, g, b = base.split()
    from PIL import ImageChops
    off = noise.point(lambda v: v - 128)
    out = Image.merge("RGB", [ImageChops.add(c, noise, 1, -128) for c in (r, g, b)])
    return out


def render(board, setname, theme, cell, white_bottom, last, coords, dots, ss=2):
    _, light, dark, hl = theme
    S = int(round(cell * 8 * ss))
    img = Image.new("RGB", (S, S))
    d = ImageDraw.Draw(img, "RGBA")
    cs = S / 8
    for r in range(8):
        for c in range(8):
            sq = chess.square(c, 7 - r) if white_bottom else chess.square(7 - c, r)
            col = light if (r + c) % 2 == 0 else dark
            x0, y0 = int(round(c * cs)), int(round(r * cs))
            x1, y1 = int(round((c + 1) * cs)), int(round((r + 1) * cs))
            d.rectangle([x0, y0, x1 - 1, y1 - 1], fill=col)
            if last and sq in last:
                d.rectangle([x0, y0, x1 - 1, y1 - 1], fill=hl)
    if theme[0] == "wood":
        img = texture(img, 18)
        d = ImageDraw.Draw(img, "RGBA")
    if coords:
        try:
            font = ImageFont.truetype(os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "assets", "Inter-Bold.ttf"), int(cs * 0.2))
        except Exception:
            font = ImageFont.load_default()
        for i in range(8):
            r = i
            col = dark if (r + 0) % 2 == 0 else light
            rank = str(8 - r) if white_bottom else str(r + 1)
            d.text((cs * 0.05, r * cs + cs * 0.03), rank, fill=col, font=font)
            c = i
            col = dark if (7 + c) % 2 == 0 else light
            fl = "abcdefgh"[c] if white_bottom else "hgfedcba"[c]
            d.text(((c + 1) * cs - cs * 0.2, 8 * cs - cs * 0.27), fl, fill=col, font=font)
    psize = int(round(cs * 0.9))
    for r in range(8):
        for c in range(8):
            sq = chess.square(c, 7 - r) if white_bottom else chess.square(7 - c, r)
            p = board.piece_at(sq)
            x0, y0 = int(round(c * cs)), int(round(r * cs))
            if p:
                im = piece_img(setname, p.symbol(), psize)
                img.paste(im, (x0 + int((cs - psize) / 2), y0 + int((cs - psize) / 2)), im)
            elif dots and sq in dots:
                rr = cs * 0.15
                cx, cy = x0 + cs / 2, y0 + cs / 2
                d.ellipse([cx - rr, cy - rr, cx + rr, cy + rr], fill=(0, 0, 0, 40))
    return img.resize((S // ss, S // ss), Image.BOX)


def desktop(board_img, W=1500, H=950):
    bg = Image.new("RGB", (W, H), random.choice([(40, 40, 44), (236, 234, 230), (30, 30, 30), (250, 250, 250)]))
    d = ImageDraw.Draw(bg)
    for _ in range(12):
        x, y = random.randint(0, W - 200), random.randint(0, H - 100)
        w, h = random.randint(60, 400), random.randint(20, 300)
        d.rectangle([x, y, x + w, y + h], fill=tuple(random.randint(0, 255) for _ in range(3)), outline=(0, 0, 0))
    for _ in range(30):
        d.text((random.randint(0, W - 100), random.randint(0, H - 20)), "lorem ipsum 1. e4 e5", fill=(random.randint(0, 255),) * 3)
    bx = random.randint(0, W - board_img.width)
    by = random.randint(0, H - board_img.height)
    bg.paste(board_img, (bx, by))
    return bg, bx, by


def main():
    os.makedirs(OUT, exist_ok=True)
    truth = []
    idx = 0
    for setname in SETS:
        for theme in random.sample(THEMES, 2):
            cell = random.uniform(48, 104)
            wb = random.random() < 0.6
            coords = random.random() < 0.7
            b = chess.Board()
            img = render(b, setname, theme, cell, wb, None, coords, None)
            desk, bx, by = desktop(img)
            fn = f"{idx:03d}_{setname}_{theme[0]}_start.png"
            desk.save(os.path.join(OUT, fn))
            truth.append({"file": fn, "fen": b.board_fen(), "wb": wb, "start": True, "set": setname, "theme": theme[0], "group": idx})
            for k in range(6):
                for _ in range(random.randint(3, 9)):
                    if b.is_game_over():
                        break
                    mv = random.choice(list(b.legal_moves))
                    b.push(mv)
                last = [b.peek().from_square, b.peek().to_square] if b.move_stack else None
                dots = None
                if random.random() < 0.2:
                    dots = [m.to_square for m in list(b.legal_moves)[:3]]
                img = render(b, setname, theme, cell, wb, last, coords, dots)
                desk2 = desk.copy()
                desk2.paste(img, (bx, by))
                fn = f"{idx:03d}_{setname}_{theme[0]}_{k}.png"
                desk2.save(os.path.join(OUT, fn))
                truth.append({"file": fn, "fen": b.board_fen(), "wb": wb, "start": False, "set": setname, "theme": theme[0], "group": idx, "dots": dots is not None, "turn": "w" if b.turn else "b"})
            idx += 1
    json.dump(truth, open(os.path.join(OUT, "truth.json"), "w"), indent=1)


main()
