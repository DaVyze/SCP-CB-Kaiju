package roomconv

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"

	"game/xmesh"
)

// Model is a converted prop.
type Model struct {
	GLB      []byte
	Warnings []string

	lo, hi [3]float32
}

// Bounds are the corners of the box around the model.
func (m Model) Bounds() (lo, hi [3]float32) { return m.lo, m.hi }

// Door holds the parts of the standard door. A door has one frame, two leaves
// back to back and a button on each side.
type Door struct{ Leaf, Frame, Button Model }

// ConvertDoor reads the door from GFX/map and scales it like CreateDoor.
func ConvertDoor(dir string) (d Door, err error) {
	for _, m := range []struct {
		out   *Model
		file  string
		scale func(size [3]float32) [3]float32
	}{
		{&d.Leaf, "Door01.x", func(s [3]float32) [3]float32 {
			return [3]float32{204 * Scale / s[0], 312 * Scale / s[1], 16 * Scale / s[2]}
		}},
		{&d.Frame, "DoorFrame.x", func([3]float32) [3]float32 { return [3]float32{Scale, Scale, Scale} }},
		{&d.Button, "Button.x", func([3]float32) [3]float32 { return [3]float32{.03, .03, .03} }},
	} {
		if *m.out, err = convertModel(dir, m.file, m.scale); err != nil {
			return d, fmt.Errorf("%s: %w", m.file, err)
		}
	}
	return d, nil
}

func convertModel(dir, file string, scale func(size [3]float32) [3]float32) (Model, error) {
	text, err := os.ReadFile(filepath.Join(dir, file))
	if err != nil {
		return Model{}, err
	}
	parts, err := xmesh.Read(string(text))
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
	mats := materials{glb: &out, dirs: []string{dir}, byKey: map[string]int{}}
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
		all = append(all, pos...)
		name := strings.ToLower(strings.TrimSuffix(p.Texture, path.Ext(p.Texture)))
		out.node(fmt.Sprintf("surf_%03d_%s", i, name), obj{
			"attributes": obj{
				"POSITION":   out.positions(pos),
				"NORMAL":     out.accessor(normal, n, typeFloat, "VEC3", arrayBuffer, nil),
				"TEXCOORD_0": out.accessor(uv, n, typeFloat, "VEC2", arrayBuffer, nil),
			},
			"indices":  out.indices(convertTris(p.Tris)),
			"material": mats.get(p.Texture, false),
		})
	}
	m := Model{Warnings: mats.warnings}
	m.lo, m.hi = bounds(all)
	m.GLB, err = out.encode()
	return m, err
}
