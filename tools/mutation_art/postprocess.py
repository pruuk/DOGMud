"""Downscale generated 1024px images to game-ready PNGs.

Two modes, one script (the mutation emblems and the touch deck glyphs share it).

Mutation emblems (default, unchanged):
  python tools/mutation_art/postprocess.py <in_dir> [--out-dir DIR]
  In-dir: raw 1024x1024 PNGs named <mutationid>.png from image-gen.
  Out:    _datafiles/html/public/static/images/mutations/<mutationid>.png

Glyph icons (plan 3e, #779): ink cut, 64px, id-named from a manifest:
  python tools/mutation_art/postprocess.py --cut ink --size 64 \
      --manifest tools/spell_art/manifest.yaml --src <dir of img_*.png> \
      --out-dir _datafiles/html/public/static/images
  Each manifest icon id (for example spells/heal) is written to
  <out-dir>/<id>.png, from the source image whose id ends in `source`.

--cut none keeps the image as is (opaque, resized). --cut ink turns darkness
into alpha (dark umber ink on transparent), crops to the ink, pads 8% of the
longer side on every edge and centres it in a square before the final resize.
"""
import argparse
import pathlib

import yaml
from PIL import Image

DEFAULT_OUT = pathlib.Path("_datafiles/html/public/static/images/mutations")
SIZE = 256
INK = (26, 18, 6)
INK_PAD = 0.08
INK_PRE = 256  # the source is brought to this size before the cut


def ink(img: Image.Image) -> Image.Image:
    """Darkness to alpha: v>150 clear, v<70 solid, linear between."""
    g = img.convert("L")
    alpha = g.point(lambda v: 0 if v > 150 else (255 if v < 70 else int((150 - v) * 255 / 80)))
    out = Image.new("RGBA", img.size, INK + (0,))
    out.putalpha(alpha)
    return out


def ink_cut(img: Image.Image, size: int) -> Image.Image:
    img = img.convert("RGB").resize((INK_PRE, INK_PRE), Image.LANCZOS)
    cut = ink(img)
    bbox = cut.getbbox()
    if bbox:
        cut = cut.crop(bbox)
    side = max(cut.size)
    pad = int(side * INK_PAD)
    sq = Image.new("RGBA", (side + 2 * pad, side + 2 * pad), (0, 0, 0, 0))
    sq.paste(cut, ((sq.width - cut.width) // 2, (sq.height - cut.height) // 2))
    return sq.resize((size, size), Image.LANCZOS)


def process(img: Image.Image, cut: str, size: int) -> Image.Image:
    if cut == "ink":
        return ink_cut(img, size)
    img = img.convert("RGB")  # solid-tint bg: no alpha needed
    return img.resize((size, size), Image.LANCZOS)


def main() -> None:
    ap = argparse.ArgumentParser()
    ap.add_argument("in_dir", type=pathlib.Path, nargs="?")
    ap.add_argument("--out-dir", "--out", dest="out_dir", type=pathlib.Path, default=DEFAULT_OUT)
    ap.add_argument("--cut", choices=("none", "ink"), default="none")
    ap.add_argument("--size", type=int, default=SIZE)
    ap.add_argument("--manifest", type=pathlib.Path, help="icon manifest (id + source per entry)")
    ap.add_argument("--src", type=pathlib.Path, help="folder of generated img_*.png (with --manifest)")
    args = ap.parse_args()
    args.out_dir.mkdir(parents=True, exist_ok=True)

    if args.manifest:
        if not args.src:
            ap.error("--manifest needs --src")
        files = {p.stem: p for p in args.src.glob("img_*.png")}
        entries = yaml.safe_load(args.manifest.read_text(encoding="utf-8"))["icons"]
        for e in entries:
            src = files[e["source"]]
            dst = args.out_dir / (e["id"] + ".png")
            dst.parent.mkdir(parents=True, exist_ok=True)
            process(Image.open(src), args.cut, args.size).save(dst, optimize=True)
        print(f"postprocessed {len(entries)} icons -> {args.out_dir}")
        return

    if not args.in_dir:
        ap.error("in_dir is required without --manifest")
    count = 0
    for src in sorted(args.in_dir.glob("*.png")):
        process(Image.open(src), args.cut, args.size).save(args.out_dir / src.name, optimize=True)
        count += 1
    print(f"postprocessed {count} emblems -> {args.out_dir}")


if __name__ == "__main__":
    main()
