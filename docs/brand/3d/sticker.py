import bpy, numpy as np, sys
src, out, ground, ink = sys.argv[sys.argv.index("--")+1:][:4]
def hexrgb(h): return np.array([int(h[i:i+2],16)/255 for i in (0,2,4)], dtype=np.float32)
im = bpy.data.images.load(src); n = im.size[0]
px = np.array(im.pixels[:], dtype=np.float32).reshape(n, n, 4)
rgb, a = px[..., :3], px[..., 3]
def grow(mask, r):
    yy, xx = np.mgrid[:n, :n]
    k = (np.minimum(yy, n-yy)**2 + np.minimum(xx, n-xx)**2 <= r*r).astype(np.float32)
    return np.clip(np.fft.irfft2(np.fft.rfft2(mask) * np.fft.rfft2(k), s=mask.shape), 0, 1)
edge = grow(a, n * 0.024)[..., None]
drop = np.roll(edge, (-round(n*0.036), round(n*0.036)), axis=(0, 1))
c = hexrgb(ground) * (1 - drop) + hexrgb(ink) * drop
c = c * (1 - edge) + hexrgb(ink) * edge
c = c * (1 - a[..., None]) + rgb * a[..., None]
im.pixels = np.concatenate([c, np.ones((n, n, 1), np.float32)], -1).ravel()
im.filepath_raw = out; im.file_format = "PNG"; im.save()
