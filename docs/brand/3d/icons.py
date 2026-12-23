# Cuts every web asset from the full-size renders in this folder:
#
#   blender -b -P icons.py -- . ../../../ui ..
#
# The transparent stickers (mark-cut*.png, wordmark*.png) give the favicons, the
# app's mark and wordmark and the README lockup. Only the touch icon uses a tile
# (mark.png), because iOS paints transparent icons black.
import base64, os, sys, tempfile

import bpy
import numpy as np

src, ui, brand = sys.argv[sys.argv.index("--") + 1:][:3]


def load(name):
    im = bpy.data.images.load(f"{src}/{name}")
    im.colorspace_settings.name = "Non-Color"
    w, h = im.size
    a = np.array(im.pixels[:], dtype=np.float32).reshape(h, w, 4)[::-1]
    a[..., :3] *= a[..., 3:]
    return a


def save(a, path, quality=90):
    a = a.copy()
    a[..., :3] /= np.maximum(a[..., 3:], 1e-6)
    h, w = a.shape[:2]
    im = bpy.data.images.new(os.path.basename(path), w, h, alpha=True)
    im.colorspace_settings.name = "Non-Color"
    im.pixels[:] = a[::-1].ravel()
    im.filepath_raw = path
    im.file_format = "WEBP" if path.endswith(".webp") else "PNG"
    im.save(quality=quality)


def weights(n_in, n_out):
    edges = np.linspace(0, n_in, n_out + 1)
    lo, hi = edges[:-1, None], edges[1:, None]
    i = np.arange(n_in)[None, :]
    return np.clip(np.minimum(hi, i + 1) - np.maximum(lo, i), 0, None) / (hi - lo)


def resize(a, w, h):
    return np.einsum("yi,ijc,xj->yxc", weights(a.shape[0], h), a, weights(a.shape[1], w), optimize=True)


def trim(a, square=False):
    ys, xs = np.nonzero(a[..., 3] > 0.004)
    a = a[ys.min():ys.max() + 1, xs.min():xs.max() + 1]
    if square:
        h, w = a.shape[:2]
        n = max(w, h)
        out = np.zeros((n, n, 4), np.float32)
        out[(n - h) // 2:(n - h) // 2 + h, (n - w) // 2:(n - w) // 2 + w] = a
        a = out
    return a


def width_of(a, w):
    return resize(a, w, round(a.shape[0] * w / a.shape[1]))


def lockup(mark, word, width):
    h = word.shape[0]
    mark = resize(mark, h, h)
    gap = round(h * 0.12)
    out = np.zeros((h, h + gap + word.shape[1], 4), np.float32)
    out[:, :h] = mark
    out[:, h + gap:] = word
    return width_of(out, width)


light, dark = (trim(load(f"mark-cut{s}.png"), square=True) for s in ("", "-dark"))
for n in (16, 32, 48):
    save(resize(light, n, n), f"{ui}/public/favicon-{n}.png")
save(resize(load("mark.png"), 180, 180), f"{ui}/public/apple-touch-icon.png")

tmp = tempfile.mkdtemp()
data = {}
for name, a in (("light", light), ("dark", dark)):
    p = f"{tmp}/{name}.png"
    save(resize(a, 96, 96), p)
    data[name] = base64.b64encode(open(p, "rb").read()).decode()

# Browsers that take an SVG favicon follow the system theme through its media
# query; Safari ignores SVG favicons and uses the PNGs.
with open(f"{ui}/public/favicon.svg", "w") as f:
    f.write(
        '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 96 96">'
        "<style>#d{display:none}@media (prefers-color-scheme:dark){#l{display:none}#d{display:inline}}</style>"
        f'<image id="l" width="96" height="96" href="data:image/png;base64,{data["light"]}"/>'
        f'<image id="d" width="96" height="96" href="data:image/png;base64,{data["dark"]}"/>'
        "</svg>\n"
    )

for suffix in ("", "-dark"):
    mark = trim(load(f"mark-cut{suffix}.png"), square=True)
    word = trim(load(f"wordmark{suffix}.png"))
    save(resize(mark, 128, 128), f"{ui}/src/assets/mark{suffix}.png")
    save(width_of(word, 320), f"{ui}/src/assets/wordmark{suffix}.webp")
    save(width_of(word, 1120), f"{ui}/src/assets/wordmark-lg{suffix}.webp")
    save(lockup(mark, word, 1200), f"{brand}/logo{suffix}.png")
