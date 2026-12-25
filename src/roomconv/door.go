package roomconv

import (
	"fmt"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"game/b3d"
	"game/xmesh"
)

// Model is a converted prop.
type Model struct {
	GLB       []byte
	Collision []byte            // all parts as one mesh, Kaiju collides only with the first
	Textures  map[string][]byte // files for the folder "textures" beside the GLB
	Warnings  []string

	lo, hi [3]float32
}

// Bounds are the corners of the box around the model.
func (m Model) Bounds() (lo, hi [3]float32) { return m.lo, m.hi }

// Door holds the parts of the standard door. A door has one frame, two leaves
// back to back and a button on each side.
// The gate is the big door of the containment chambers.
type Door struct{ Leaf, Frame, Button, CardReader, GateLeft, GateRight, ElevatorLeaf Model }

// ConvertDoor reads the door from GFX/map and scales it like CreateDoor.
// Textures in the folder replace win over the originals, it may be empty.
func ConvertDoor(dir, replace string) (d Door, err error) {
	textures := []string{dir}
	if replace != "" {
		textures = []string{replace, dir}
	}
	room := func([3]float32) [3]float32 { return [3]float32{Scale, Scale, Scale} }
	gate := func([3]float32) [3]float32 { return [3]float32{55 * Scale, 55 * Scale, 55 * Scale} }
	for _, m := range []struct {
		out   *Model
		file  string
		scale func(size [3]float32) [3]float32
	}{
		{&d.Leaf, "Door01.x", func(s [3]float32) [3]float32 {
			return [3]float32{204 * Scale / s[0], 312 * Scale / s[1], 16 * Scale / s[2]}
		}},
		{&d.Frame, "DoorFrame.x", room},
		{&d.Button, "Button.x", func([3]float32) [3]float32 { return [3]float32{.03, .03, .03} }},
		{&d.CardReader, "ButtonKeycard.x", func([3]float32) [3]float32 { return [3]float32{.03, .03, .03} }},
		{&d.GateLeft, "ContDoorLeft.x", gate},
		{&d.GateRight, "ContDoorRight.x", gate},
		{&d.ElevatorLeaf, "elevatordoor.b3d", room},
	} {
		if *m.out, err = convertModel(dir, m.file, m.scale, textures...); err != nil {
			return d, fmt.Errorf("%s: %w", m.file, err)
		}
	}
	return d, nil
}

// ConvertProp reads a model and scales it from room units, times size.
func ConvertProp(dir, file string, size float32, texDirs ...string) (Model, error) {
	return convertModel(dir, file, func([3]float32) [3]float32 {
		return [3]float32{size * Scale, size * Scale, size * Scale}
	}, texDirs...)
}

func convertModel(dir, file string, scale func(size [3]float32) [3]float32, texDirs ...string) (Model, error) {
	found, ok := FindTexture(dir, file) // rooms spell some names differently
	if !ok {
		return Model{}, fmt.Errorf("%s: %w", filepath.Join(dir, file), os.ErrNotExist)
	}
	data, err := os.ReadFile(found)
	if err != nil {
		return Model{}, err
	}
	var parts []xmesh.Part
	if strings.EqualFold(path.Ext(file), ".b3d") {
		parts, err = b3d.Read(data)
	} else {
		parts, err = xmesh.Read(string(data))
	}
	if err != nil {
		return Model{}, err
	}
	var all [][3]float32
	for _, p := range parts {
		for _, v := range p.Verts {
			all = append(all, v.Pos)
		}
	}
	lo, hi := bounds(all)
	by := scale([3]float32{hi[0] - lo[0], hi[1] - lo[1], hi[2] - lo[2]})
	var out glb
	var solid solidMesh
	mats := materials{glb: &out, dirs: texDirs, byKey: map[string]int{}}
	all = all[:0]
	for i, p := range parts {
		n := len(p.Verts)
		pos, normal, uv := make([][3]float32, n), make([][3]float32, n), make([][2]float32, n)
		for j, v := range p.Verts {
			// Z is mirrored like in Pos.
			pos[j] = [3]float32{v.Pos[0] * by[0], v.Pos[1] * by[1], -v.Pos[2] * by[2]}
			normal[j] = unit([3]float64{float64(v.Normal[0] / by[0]), float64(v.Normal[1] / by[1]), float64(-v.Normal[2] / by[2])})
			uv[j] = v.UV
		}
		normal = trustedNormals(pos, convertTris(p.Tris), normal)
		solid.add(pos, convertTris(p.Tris))
		texture := strings.ToLower(strings.TrimSuffix(p.Texture, path.Ext(p.Texture)))
		if texture == "" {
			texture = "blank"
		}
		groups := map[string][][3]int32{texture: convertTris(p.Tris)}
		if strings.EqualFold(file, lampFile) {
			groups = map[string][][3]int32{}
			for _, part := range split(pos, convertTris(p.Tris)) {
				name := lampPart(pos, part)
				if name == "" {
					name = texture
				}
				groups[name] = append(groups[name], part...)
			}
		}
		all = append(all, pos...)
		for _, name := range slices.Sorted(maps.Keys(groups)) {
			material := func() int {
				if name == texture {
					return mats.get(p.Texture, false)
				}
				return mats.plain(name)
			}
			out.node(fmt.Sprintf("surf_%03d_%s", i, name), obj{
				"attributes": obj{
					"POSITION":   out.positions(pos),
					"NORMAL":     out.accessor(normal, n, typeFloat, "VEC3", arrayBuffer, nil),
					"TEXCOORD_0": out.accessor(uv, n, typeFloat, "VEC2", arrayBuffer, nil),
				},
				"indices":  out.indices(groups[name]),
				"material": material(),
			})
		}
	}
	m := Model{Warnings: mats.warnings, Textures: out.files}
	m.lo, m.hi = bounds(all)
	if m.GLB, err = out.encode(); err != nil {
		return m, err
	}
	m.Collision, err = solid.encode()
	return m, err
}
