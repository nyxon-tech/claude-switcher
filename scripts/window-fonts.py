#!/usr/bin/env python3
"""Makes the font files of the window, window/fonts, out of the Nyxon font and Blood's logo.

    pip install fonttools
    scripts/window-fonts.py <folder with Nyxon-Regular.ttf and the others> <blood.svg>

Nyxon joins Persian and Arabic letters with rules inside the font. Blood does not run those rules
on Windows and Linux, so window/rtl.blood picks the joined shapes itself, by their own Unicode
codes. Here the shapes Nyxon already has get those codes. Nothing in the font is redrawn.

Its lines are made closer too, with the capitals in the middle: a page of Persian needs the room
between them, the short lines of this window do not.

The logo becomes a font of one sign: sharp at every size, with no picture to load.
https://github.com/anomalyco/blood/blob/dev/docs/assets/blood.svg
"""
import re, sys
from pathlib import Path
from xml.etree import ElementTree

from fontTools.fontBuilder import FontBuilder
from fontTools.pens.t2CharStringPen import T2CharStringPen
from fontTools.pens.transformPen import TransformPen
from fontTools.svgLib.path import parse_path
from fontTools.ttLib import TTFont

ROOT = Path(__file__).resolve().parent.parent / "window"
OUT = ROOT / "fonts"
FACES = ("Regular", "Medium", "SemiBold", "Bold")
LINE = 1.21  # the height of a line, in the size of the letters
LAM_ALEF = {0x0622: 0xFEF5, 0x0623: 0xFEF7, 0x0625: 0xFEF9, 0x0627: 0xFEFB}


def letters():
    """The table in rtl.blood: a letter, the code of its first form, and how many forms it has."""
    row = r"Letter \{ is: (0x\w+), form: (0x\w+), forms: (\d) \}"
    found = re.findall(row, (ROOT / "rtl.blood").read_text(encoding="utf-8"))
    return [(int(a, 16), int(b, 16), int(n)) for a, b, n in found]


def substitutions(font, tag):
    gsub = font["GSUB"].table
    for record in gsub.FeatureList.FeatureRecord:
        if record.FeatureTag != tag:
            continue
        for index in record.Feature.LookupListIndex:
            for table in gsub.LookupList.Lookup[index].SubTable:
                yield getattr(table, "ExtSubTable", table)


def face(source, target):
    font = TTFont(source, recalcTimestamp=False)
    glyphs = font.getBestCmap()
    form = {tag: {} for tag in ("fina", "init", "medi")}
    for tag, table in form.items():
        for part in substitutions(font, tag):
            table.update(part.mapping)
    pairs = {}
    for part in substitutions(font, "rlig"):
        for first, ligatures in part.ligatures.items():
            for ligature in ligatures:
                pairs[(first, *ligature.Component)] = ligature.LigGlyph
    codes = {}
    for letter, code, forms in letters():
        name = glyphs[letter]
        for step, tag in enumerate(("", "fina", "init", "medi")[:forms]):
            codes[code + step] = form[tag][name] if tag else name
    lam = glyphs[0x0644]
    for alef, code in LAM_ALEF.items():
        after = form["fina"][glyphs[alef]]
        codes[code] = pairs[(form["init"][lam], after)]
        codes[code + 1] = pairs[(form["medi"][lam], after)]
    for table in font["cmap"].tables:
        if table.isUnicode():
            table.cmap.update(codes)
    size, capital = font["head"].unitsPerEm, font["OS/2"].sCapHeight
    up = round((LINE * size + capital) / 2)
    down = round(LINE * size) - up
    lines, more = font["hhea"], font["OS/2"]
    lines.ascent, lines.descent, lines.lineGap = up, -down, 0
    more.sTypoAscender, more.sTypoDescender, more.sTypoLineGap = up, -down, 0
    more.usWinAscent, more.usWinDescent = up, down
    font.save(target)


def logo(source, target):
    size = 1000
    svg = ElementTree.parse(source).getroot()
    left, top, width, height = map(float, svg.get("viewBox").split())
    k = size / height
    pen = T2CharStringPen(round(width * k), None)
    for path in svg.iter("{http://www.w3.org/2000/svg}path"):
        move = re.fullmatch(r"translate\((\S+) (\S+)\) scale\((\S+)\)", path.get("transform") or "translate(0 0) scale(1)")
        x, y, scale = map(float, move.groups())
        # Fonts count upwards from the line, pictures downwards from the top.
        parse_path(path.get("d"), TransformPen(pen, (scale * k, 0, 0, -scale * k, (x - left) * k, size - (y - top) * k)))
    new = FontBuilder(size, isTTF=False)
    new.setupGlyphOrder([".notdef", "blood"])
    new.setupCharacterMap({0xE000: "blood"})
    empty = T2CharStringPen(size, None).getCharString()
    new.setupCFF("Blood-Logo", {}, {".notdef": empty, "blood": pen.getCharString()}, {})
    new.setupHorizontalMetrics({".notdef": (size, 0), "blood": (round(width * k), 0)})
    new.setupHorizontalHeader(ascent=size, descent=0)
    new.setupNameTable({"familyName": "Blood Logo", "styleName": "Regular", "psName": "Blood-Logo",
                        "copyright": "The logo of Blood, https://github.com/anomalyco/blood, MIT License"})
    new.setupOS2(sTypoAscender=size, sTypoDescender=0, sTypoLineGap=0, usWinAscent=size, usWinDescent=0)
    new.setupPost()
    new.font["head"].created = new.font["head"].modified = 0
    new.font.recalcTimestamp = False
    new.save(target)
    print("logo: %.3f times as wide as it is tall" % (width / height))


if __name__ == "__main__":
    if len(sys.argv) != 3:
        sys.exit(__doc__)
    for name in FACES:
        face(Path(sys.argv[1]) / f"Nyxon-{name}.ttf", OUT / f"Nyxon-{name}.ttf")
    logo(sys.argv[2], OUT / "Blood-Logo.otf")
