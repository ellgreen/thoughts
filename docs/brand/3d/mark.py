import bpy, math, sys
from mathutils import Vector

args = sys.argv[sys.argv.index("--") + 1:]
theme, out, size = args[0], args[1], int(args[2]) if len(args) > 2 else 1024

COLOURS = {
    "light": dict(pink="FF46A6", blue="2971C6", over="291F81"),
    "dark": dict(pink="FF46A6", blue="67AAED", over="FFC1F9"),
}[theme]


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


bpy.ops.wm.read_factory_settings(use_empty=True)
scene = bpy.context.scene


def outline(cx, cy, rx, ry, a_from, a_to, tip, n=160):
    span = (a_to - a_from) % 360
    pts = [(cx + rx * math.cos(math.radians(a_from + span * i / n)),
            cy + ry * math.sin(math.radians(a_from + span * i / n))) for i in range(n + 1)]
    pts.append(tip)
    return [((x - 30) / 20, -(y - 26) / 20) for x, y in pts]


def inside(p, poly):
    x, y = p
    hit = False
    for (x1, y1), (x2, y2) in zip(poly, poly[1:] + poly[:1]):
        if (y1 > y) != (y2 > y) and x < x1 + (y - y1) * (x2 - x1) / (y2 - y1):
            hit = not hit
    return hit


def edge_distance(p, poly):
    px, py = p
    best = 1e9
    for (x1, y1), (x2, y2) in zip(poly, poly[1:] + poly[:1]):
        dx, dy = x2 - x1, y2 - y1
        t = max(0, min(1, ((px - x1) * dx + (py - y1) * dy) / (dx * dx + dy * dy or 1)))
        best = min(best, math.hypot(px - x1 - t * dx, py - y1 - t * dy))
    return best


def puff(name, pts, z, depth):
    cu = bpy.data.curves.new(name, "CURVE")
    cu.dimensions = "2D"
    cu.fill_mode = "BOTH"
    cu.extrude = depth
    cu.bevel_depth = 0.06
    cu.bevel_resolution = 8
    cu.resolution_u = 12
    sp = cu.splines.new("BEZIER")
    sp.bezier_points.add(len(pts) - 1)
    sp.use_cyclic_u = True
    for bp, (x, y) in zip(sp.bezier_points, pts):
        bp.co = (x, y, 0)
        bp.handle_left_type = bp.handle_right_type = "AUTO"
    for bp in (sp.bezier_points[-1], sp.bezier_points[0], sp.bezier_points[-2]):
        bp.handle_left_type = bp.handle_right_type = "VECTOR"
    ob = bpy.data.objects.new(name, cu)
    scene.collection.objects.link(ob)
    ob.location.z = z
    bpy.context.view_layer.objects.active = ob
    ob.select_set(True)
    bpy.ops.object.convert(target="MESH")
    rm = ob.modifiers.new("remesh", "REMESH")
    rm.mode = "VOXEL"
    rm.voxel_size = 0.012
    bpy.ops.object.modifier_apply(modifier="remesh")
    ob.select_set(False)
    # Inflate the top from the rim inwards, so it reads as a soft pillow.
    for v in ob.data.vertices:
        if v.co.z > 0:
            t = min(1, edge_distance((v.co.x, v.co.y), pts) / 0.7)
            v.co.z += 0.22 * (1 - (1 - t) ** 2.2)
    sm = ob.modifiers.new("smooth", "SMOOTH")
    sm.iterations = 12
    bpy.context.view_layer.objects.active = ob
    bpy.ops.object.modifier_apply(modifier="smooth")
    for p in ob.data.polygons:
        p.use_smooth = True
    return ob


pink_pts = outline(24, 22, 18, 16, 131.7, 109, (9, 42))
blue_pts = outline(37, 28, 17, 15, 71.9, 50.6, (50, 47))

pink = puff("pink", pink_pts, 0.0, 0.07)
blue = puff("blue", blue_pts, 0.34, 0.07)
pink.data.materials.append(material("pink", COLOURS["pink"]))

# The overprint: a signed distance to the pink outline, thresholded in the
# shader, so the boundary stays smooth across the remeshed faces.
blue_mat = material("blue", COLOURS["blue"])
blue.data.materials.append(blue_mat)
attr = blue.data.attributes.new("over", "FLOAT", "POINT")
for v in blue.data.vertices:
    p = (v.co.x, v.co.y)
    d = edge_distance(p, pink_pts)
    attr.data[v.index].value = (d if inside(p, pink_pts) else -d) if v.co.z > 0 else -1
nt = blue_mat.node_tree
a = nt.nodes.new("ShaderNodeAttribute")
a.attribute_name = "over"
step = nt.nodes.new("ShaderNodeMath")
step.operation = "GREATER_THAN"
step.inputs[1].default_value = 0.0
mix = nt.nodes.new("ShaderNodeMix")
mix.data_type = "RGBA"
mix.inputs[6].default_value = (*linear(COLOURS["blue"]), 1)
mix.inputs[7].default_value = (*linear(COLOURS["over"]), 1)
nt.links.new(a.outputs["Fac"], step.inputs[0])
nt.links.new(step.outputs[0], mix.inputs[0])
nt.links.new(mix.outputs[2], nt.nodes["Principled BSDF"].inputs["Base Color"])

group = bpy.data.objects.new("mark", None)
scene.collection.objects.link(group)
for ob in (pink, blue):
    ob.parent = group
group.rotation_euler = (0, 0, math.radians(-6))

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

TILT = math.radians(26)
cam_data = bpy.data.cameras.new("cam")
cam_data.type = "ORTHO"
cam_data.ortho_scale = 3.0
cam = bpy.data.objects.new("cam", cam_data)
cam.rotation_euler = (TILT, 0, 0)
cam.location = Vector((0, -math.sin(TILT), math.cos(TILT))) * 8
scene.collection.objects.link(cam)
scene.camera = cam

scene.render.engine = "CYCLES"
scene.cycles.samples = 128
scene.cycles.use_denoising = True
scene.render.film_transparent = True
scene.render.resolution_x = scene.render.resolution_y = size
scene.view_settings.view_transform = "Standard"
scene.render.image_settings.file_format = "PNG"
scene.render.image_settings.color_mode = "RGBA"
scene.render.filepath = out
bpy.ops.render.render(write_still=True)
