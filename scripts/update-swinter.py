#!/usr/bin/env -S uv run --script
# /// script
# requires-python = ">=3.10"
# dependencies = ["fonttools==4.69.1"]
# ///
"""Build demo's sans, Swinter Display, from a Swinter checkout.

Swinter is an Inter fork (its `swinter` branch): Helvetica mode on by
default. Its static Inter Display (the display optical size) is built
with its own Makefile. That turns the features on through `ccmp`, which
a shaper applies; golang.org/x/image shapes nothing, so here they're
frozen into the cmap too, and the family renamed.

    scripts/update-swinter.py ~/path/to/inter   # on its swinter branch

Writes cmd/demo/fonts/SwinterDisplay-{Regular,Bold}.ttf and its license
as Swinter-OFL.txt. Then: go test ./cmd/demo, and look at a slide.
"""

import shutil
import subprocess
import sys
from pathlib import Path

from fontTools.ttLib import TTFont

FAMILY = "Swinter Display"

# Helvetica mode: alternate 1 (cv01), l with a tail (cv05), G with a
# spur (cv10), square punctuation (ss07) and quotes (ss08)
FEATURES = {"cv01", "cv05", "cv10", "ss07", "ss08"}

WEIGHTS = {"Regular": 400, "Bold": 700}

# fsSelection and macStyle bits
FS_BOLD, FS_REGULAR = 1 << 5, 1 << 6
MAC_BOLD = 1 << 0


# ---- Freezing ----


def substitutions(font: TTFont) -> list[dict[str, str]]:
    """The single substitutions FEATURES apply, one map per lookup,
    in lookup order. Other lookup types are named and skipped."""

    gsub = font["GSUB"].table
    indices = sorted({
        i
        for rec in gsub.FeatureList.FeatureRecord
        if rec.FeatureTag in FEATURES
        for i in rec.Feature.LookupListIndex
    })

    maps = []
    for i in indices:
        lookup = gsub.LookupList.Lookup[i]
        mapping = {}
        for sub in lookup.SubTable:
            if lookup.LookupType == 7:  # extension: the real one inside
                sub = sub.ExtSubTable
            if sub.LookupType == 1:
                mapping.update(sub.mapping)
            elif sub.LookupType == 3:  # alternates: the first
                mapping.update({g: alts[0] for g, alts in
                                sub.alternates.items()})
            else:
                print(f"lookup {i}: type {sub.LookupType} skipped",
                      file=sys.stderr)
        maps.append(mapping)
    return maps


def freeze(font: TTFont) -> int:
    """Point every cmap entry at its substituted glyph; returns how
    many changed."""

    maps = substitutions(font)
    changed = 0
    for table in font["cmap"].tables:
        if not table.isUnicode():
            continue
        for code, glyph in table.cmap.items():
            new = glyph
            for m in maps:
                new = m.get(new, new)
            if new != glyph:
                table.cmap[code] = new
                changed += 1
    return changed


# ---- Naming ----


def rename(font: TTFont, style: str) -> None:
    """Name the instance FAMILY STYLE, a plain RIBBI pair, so libass
    finds Bold by family and never mixes it up with an installed
    Swinter."""

    ps = FAMILY.replace(" ", "") + "-" + style
    names = {
        1: FAMILY,
        2: style,
        3: ps,
        4: f"{FAMILY} {style}",
        6: ps,
        16: FAMILY,
        17: style,
    }

    table = font["name"]
    for rec in list(table.names):
        if rec.nameID in (1, 2, 3, 4, 6, 16, 17, 25) \
                or rec.nameID > 255:  # axis and instance names
            table.removeNames(nameID=rec.nameID)
    for name_id, value in names.items():
        table.setName(value, name_id, 3, 1, 0x409)

    os2, head = font["OS/2"], font["head"]
    os2.usWeightClass = WEIGHTS[style]
    os2.fsSelection &= ~(FS_BOLD | FS_REGULAR)
    os2.fsSelection |= FS_BOLD if style == "Bold" else FS_REGULAR
    head.macStyle = MAC_BOLD if style == "Bold" else 0



# ---- Main ----


def main() -> None:
    if len(sys.argv) != 2:
        sys.exit("usage: update-swinter.py SWINTER_CHECKOUT")

    repo = Path(sys.argv[1]).expanduser().resolve()
    dest = Path(__file__).resolve().parent.parent / "cmd/demo/fonts"

    built = {s: f"build/fonts/static/InterDisplay-{s}.ttf" for s in WEIGHTS}
    subprocess.run(["make", *built.values()], cwd=repo, check=True)

    for style, path in built.items():
        font = TTFont(repo / path)
        changed = freeze(font)
        rename(font, style)

        out = dest / f"SwinterDisplay-{style}.ttf"
        font.save(out)
        print(f"{out.relative_to(dest.parent.parent.parent)}: "
              f"{changed} characters remapped")

    shutil.copy(repo / "LICENSE.txt", dest / "Swinter-OFL.txt")


if __name__ == "__main__":
    main()
