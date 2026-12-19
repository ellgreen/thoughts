# Cuts the web icons from the two sticker tiles (1440px, so every size below
# divides it exactly and the box filter needs no resampling).
#
#   blender -b -P icons.py -- tile-light.png tile-dark.png ../../../ui
import base64, os, sys, tempfile

import bpy
import numpy as np

light_path, dark_path, ui = sys.argv[sys.argv.index("--") + 1:][:3]


def load(path):
    im = bpy.data.images.load(path)
    im.colorspace_settings.name = "Non-Color"
    n = im.size[0]
    return np.array(im.pixels[:], dtype=np.float32).reshape(n, n, 4)


def shrink(a, size):
    k = a.shape[0] // size
    return a.reshape(size, k, size, k, 4).mean((1, 3))


def save(a, path):
    n = a.shape[0]
    im = bpy.data.images.new(os.path.basename(path), n, n, alpha=True)
    im.colorspace_settings.name = "Non-Color"
    im.pixels[:] = a.ravel()
    im.filepath_raw = path
    im.file_format = "PNG"
    im.save()


light, dark = load(light_path), load(dark_path)
for n in (16, 32, 48):
    save(shrink(light, n), f"{ui}/public/favicon-{n}.png")
save(shrink(light, 180), f"{ui}/public/apple-touch-icon.png")
save(shrink(light, 96), f"{ui}/src/assets/mark.png")
save(shrink(dark, 96), f"{ui}/src/assets/mark-dark.png")

tmp = tempfile.mkdtemp()
data = {}
for name, a in (("light", light), ("dark", dark)):
    p = f"{tmp}/{name}.png"
    save(shrink(a, 96), p)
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
