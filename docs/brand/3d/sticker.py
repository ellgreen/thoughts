import bpy, numpy as np, sys
args = sys.argv[sys.argv.index("--")+1:]
src, out, ground, ink = args[:4]
drop_ink = args[4] if len(args) > 4 else ink
def hexrgb(h): return np.array([int(h[i:i+2],16)/255 for i in (0,2,4)], dtype=np.float32)
im = bpy.data.images.load(src); w, h = im.size
px = np.array(im.pixels[:], dtype=np.float32).reshape(h, w, 4)
rgb, a = px[..., :3], px[..., 3]
n = min(w, h)
def grow(mask, r):
    yy, xx = np.mgrid[:h, :w]
    k = (np.minimum(yy, h-yy)**2 + np.minimum(xx, w-xx)**2 <= r*r).astype(np.float32)
    return np.clip(np.fft.irfft2(np.fft.rfft2(mask) * np.fft.rfft2(k), s=mask.shape), 0, 1)
edge = grow(a, n * 0.024)[..., None]
drop = np.roll(edge, (-round(n*0.036), round(n*0.036)), axis=(0, 1))
# "none" leaves the ground transparent, so the sticker sits on whatever paper the page has.
if ground == "none":
    c = hexrgb(drop_ink) * drop
    alpha = drop
else:
    c = hexrgb(ground) * (1 - drop) + hexrgb(drop_ink) * drop
    alpha = np.ones_like(drop)
c = c * (1 - edge) + hexrgb(ink) * edge
alpha = alpha * (1 - edge) + edge
c = c * (1 - a[..., None]) + rgb * a[..., None]
alpha = alpha * (1 - a[..., None]) + a[..., None]
if ground == "none":
    c = c / np.maximum(alpha, 1e-6)
im.pixels = np.concatenate([c, alpha], -1).ravel()
im.filepath_raw = out; im.file_format = "PNG"; im.save()
