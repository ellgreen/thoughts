# blender -b -P wordmark.py -- light|dark ../wordmark.svg out.png 2400
import bpy, math, re, sys
from mathutils import Vector, kdtree

args = sys.argv[sys.argv.index("--") + 1:]
theme, svg, out, width = args[0], args[1], args[2], int(args[3]) if len(args) > 3 else 2400

COLOURS = {
    "light": dict(pink="FF46A6", blue="2971C6"),
    "dark": dict(pink="FF46A6", blue="67AAED"),
}[theme]
SCALE = 1 / 100


def linear(h):
    c = [int(h[i:i + 2], 16) / 255 for i in (0, 2, 4)]
    return [x / 12.92 if x <= 0.04045 else ((x + 0.055) / 1.055) ** 2.4 for x in c]


def material(name, h, rough=0.55):
    m = bpy.data.materials.new(name)
    m.use_nodes = True
    b = m.node_tree.nodes["Principled BSDF"]
    b.inputs["Base Color"].default_value = (*linear(h), 1)
    b.inputs["Roughness"].default_value = rough
    return m


def glyph_loops(fill):
    """The wordmark SVG's path for one ink, flattened into closed loops (M, L, Q and Z only)."""
    text = open(svg).read()
    m = re.search(r'translate\(([-\d.]+) ([-\d.]+)\)"><path fill="#' + fill.lower() + r'" d="([^"]+)"', text)
    tx, ty, d = float(m[1]), float(m[2]), m[3]
    loops, cur, pos = [], [], (0, 0)
    for cmd, nums in re.findall(r"([MLQZ])([^MLQZ]*)", d):
        v = [float(x) for x in re.findall(r"-?\d*\.?\d+", nums)]
        if cmd == "M":
            cur = [(v[0], v[1])]
        elif cmd == "L":
            cur.append((v[0], v[1]))
        elif cmd == "Q":
            (x0, y0), (cx, cy), (x1, y1) = pos, (v[0], v[1]), (v[2], v[3])
            for i in range(1, 7):
                t = i / 6
                cur.append(((1 - t) ** 2 * x0 + 2 * (1 - t) * t * cx + t * t * x1,
                            (1 - t) ** 2 * y0 + 2 * (1 - t) * t * cy + t * t * y1))
        elif cmd == "Z":
            dedup = [p for i, p in enumerate(cur) if i == 0 or math.dist(p, cur[i - 1]) > 1e-3]
            loops.append([((x + tx) * SCALE, -(y + ty) * SCALE) for x, y in dedup])
        if cur:
            pos = cur[-1]
    return loops


bpy.ops.wm.read_factory_settings(use_empty=True)
scene = bpy.context.scene


def puff(name, loops, z, lift):
    cu = bpy.data.curves.new(name, "CURVE")
    cu.dimensions = "2D"
    cu.fill_mode = "BOTH"
    cu.extrude = 0.03
    cu.bevel_depth = 0.02
    cu.bevel_resolution = 6
    for loop in loops:
        sp = cu.splines.new("POLY")
        sp.points.add(len(loop) - 1)
        sp.use_cyclic_u = True
        for p, (x, y) in zip(sp.points, loop):
            p.co = (x, y, 0, 1)
    ob = bpy.data.objects.new(name, cu)
    scene.collection.objects.link(ob)
    ob.location.z = z
    bpy.context.view_layer.objects.active = ob
    ob.select_set(True)
    bpy.ops.object.convert(target="MESH")
    rm = ob.modifiers.new("remesh", "REMESH")
    rm.mode = "VOXEL"
    rm.voxel_size = 0.004
    bpy.ops.object.modifier_apply(modifier="remesh")
    ob.select_set(False)

    rim = [p for loop in loops for a, b in zip(loop, loop[1:] + loop[:1])
           for p in (Vector(a).lerp(Vector(b), i / max(1, int(math.dist(a, b) / 0.003))) for i in range(max(1, int(math.dist(a, b) / 0.003))))]
    tree = kdtree.KDTree(len(rim))
    for i, p in enumerate(rim):
        tree.insert((p.x, p.y, 0), i)
    tree.balance()
    for v in ob.data.vertices:
        if v.co.z > 0:
            _, _, dist = tree.find((v.co.x, v.co.y, 0))
            t = min(1, dist / 0.11)
            v.co.z += lift * (1 - (1 - t) ** 2.2)
    sm = ob.modifiers.new("smooth", "SMOOTH")
    sm.iterations = 10
    bpy.context.view_layer.objects.active = ob
    bpy.ops.object.modifier_apply(modifier="smooth")
    for p in ob.data.polygons:
        p.use_smooth = True
    return ob


pink = puff("pink", glyph_loops(COLOURS["pink"]), 0.0, 0.07)
blue = puff("blue", glyph_loops(COLOURS["blue"]), 0.12, 0.07)
pink.data.materials.append(material("pink", COLOURS["pink"]))
blue.data.materials.append(material("blue", COLOURS["blue"]))

lo = Vector((min(v.co.x for v in pink.data.vertices), min(v.co.y for v in pink.data.vertices)))
hi = Vector((max(v.co.x for v in blue.data.vertices), max(v.co.y for v in blue.data.vertices)))
centre = (lo + hi) / 2

light_from = Vector((-0.55, 0.5, 1))
sun_data = bpy.data.lights.new("sun", "SUN")
sun_data.energy = 3.2
sun_data.angle = math.radians(14)
sun = bpy.data.objects.new("sun", sun_data)
sun.rotation_euler = (-light_from).to_track_quat("-Z", "Y").to_euler()
scene.collection.objects.link(sun)

world = bpy.data.worlds.new("w")
world.use_nodes = True
bg = world.node_tree.nodes["Background"]
bg.inputs["Color"].default_value = (0.92, 0.95, 1, 1)
bg.inputs["Strength"].default_value = 0.8
scene.world = world

TILT = math.radians(18)
cam_data = bpy.data.cameras.new("cam")
cam_data.type = "ORTHO"
cam_data.ortho_scale = (hi.x - lo.x) * 1.12
cam = bpy.data.objects.new("cam", cam_data)
cam.rotation_euler = (TILT, 0, 0)
cam.location = Vector((centre.x, centre.y, 0.1)) + Vector((0, -math.sin(TILT), math.cos(TILT))) * 8
scene.collection.objects.link(cam)
scene.camera = cam

scene.render.engine = "CYCLES"
scene.cycles.samples = 128
scene.cycles.use_denoising = True
scene.render.film_transparent = True
scene.render.resolution_x = width
scene.render.resolution_y = round(width * (hi.y - lo.y) * 1.5 / cam_data.ortho_scale)
scene.view_settings.view_transform = "Standard"
scene.render.image_settings.file_format = "PNG"
scene.render.image_settings.color_mode = "RGBA"
scene.render.filepath = out
bpy.ops.render.render(write_still=True)
