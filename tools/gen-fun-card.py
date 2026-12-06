"""Renders the Fun-window joke into PNG cards.

The Fun window used to show a read-only TextEdit. It now shows a picture, so the
typography lives here, not in Go: punctuation, spacing and line breaks are fixed
at render time. Re-run this script and commit the PNGs when the text changes:

    python tools/gen-fun-card.py

Two variants are produced, both with the widget's aspect ratio:

    fun-card.png      416x190  (96 DPI, drawn 1:1)
    fun-card@2x.png   832x380  (192 DPI, drawn 1:1)

internal/ui picks whichever variant first covers the widget, so the text stays
pixel-crisp at 100% and 200% scaling and is only resampled at the fraction
scales in between.
"""

from __future__ import annotations

import pathlib

from PIL import Image, ImageDraw, ImageFont

CARD_W, CARD_H = 416, 190
RADIUS = 6
PAD_X, PAD_TOP = 20, 14
MAX_TEXT_W = CARD_W - 2 * PAD_X

FONT_DIR = pathlib.Path(r"C:\Windows\Fonts")
BODY = ("segoeui.ttf", 13)
BOLD = ("segoeuib.ttf", 13)
MONO = ("consola.ttf", 12.5)

TEXT = "#1a1a1a"
ADDRESS = "UQAF9v0sQRrfde0MBH1SMQ9VJYNvi9R5yf5DXEgAkJYd0X6v"

# (text, font, gap before the line in logical pixels)
LINES = [
    ("ВНИМАНИЕ! Ваш компьютер заражён вирусом pwdg.", BOLD, 0),
    ("Вирус ничего не крадёт — он просто очень хочет есть.", BODY, 8),
    ("Если вам не жалко разработчика, отправьте ему немного TON:", BODY, 0),
    (ADDRESS, MONO, 8),
    ("Клик по картинке копирует адрес в буфер обмена.", BODY, 10),
    ("Браузер не откроется: ссылок здесь нет.", BODY, 0),
]

ASSETS = pathlib.Path(__file__).resolve().parent.parent / "internal" / "ui" / "assets"


def load(name: str, size: float, scale: int) -> ImageFont.FreeTypeFont:
    return ImageFont.truetype(str(FONT_DIR / name), int(round(size * scale)))


def fits(text: str, font: ImageFont.FreeTypeFont, scale: int) -> bool:
    return font.getlength(text) <= MAX_TEXT_W * scale


def fitted_font(name: str, size: float, text: str, scale: int) -> ImageFont.FreeTypeFont:
    """Shrinks the font until the line fits the card's text column."""
    while size > 8:
        font = load(name, size, scale)
        if fits(text, font, scale):
            return font
        size -= 0.5
    return load(name, size, scale)


def render(scale: int) -> Image.Image:
    img = Image.new("RGBA", (CARD_W * scale, CARD_H * scale), (0, 0, 0, 0))
    draw = ImageDraw.Draw(img)

    draw.rounded_rectangle(
        (0, 0, CARD_W * scale - 1, CARD_H * scale - 1),
        radius=RADIUS * scale,
        fill=(255, 255, 255, 255),
        outline=(214, 214, 214, 255),
        width=max(1, 2 // scale),
    )

    y = PAD_TOP
    for text, (name, size), gap in LINES:
        y += gap
        font = fitted_font(name, size, text, scale)
        draw.text((PAD_X * scale, y * scale), text, font=font, fill=TEXT, anchor="la")
        y += 17

    if y > CARD_H - 30:
        raise SystemExit(f"text block ends at {y}, too close to the toast area")
    return img


def main() -> None:
    ASSETS.mkdir(parents=True, exist_ok=True)
    for scale, name in ((1, "fun-card.png"), (2, "fun-card@2x.png")):
        img = render(scale)
        out = ASSETS / name
        img.save(out, "PNG", optimize=True)
        print(f"wrote {out} ({img.width}x{img.height}, {out.stat().st_size} bytes)")


if __name__ == "__main__":
    main()
