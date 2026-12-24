// Package roomconv turns original rooms into GLB models and placement data.
package roomconv

import (
	"errors"
	"fmt"
	"math"
	"path"
	"strings"

	"game/rmesh"
)

// Scale converts room units to world units (RoomScale in the original).
const Scale = 8.0 / 2048.0

type RoomData struct {
	Lights    []LightData   `json:"lights"`
	Sounds    []SoundData   `json:"sounds"`
	Waypoints [][3]float32  `json:"waypoints"`
	Triggers  []TriggerData `json:"triggers"`
	Models    []ModelData   `json:"models"`
}
type LightData struct {
	Pos       [3]float32 `json:"pos"`
	Range     float32    `json:"range"`
	Color     [3]float32 `json:"color"`
	Intensity float32    `json:"intensity"`
}
type SoundData struct {
	Pos   [3]float32 `json:"pos"`
	ID    int32      `json:"id"`
	Range float32    `json:"range"`
}
type TriggerData struct {
	Name string     `json:"name"`
	Min  [3]float32 `json:"min"`
	Max  [3]float32 `json:"max"`
}
type ModelData struct {
	File string     `json:"file"`
	Pos  [3]float32 `json:"pos"`
	Yaw  float32    `json:"yaw"`
}

// Pos scales a point and mirrors Z, from Blitz3D's left-handed space to a
// right-handed one.
func Pos(p [3]float32) [3]float32 { return [3]float32{p[0] * Scale, p[1] * Scale, -p[2] * Scale} }

// Tri keeps faces pointing the same way after the mirroring in Pos.
func Tri(t [3]int32) [3]int32 { return [3]int32{t[0], t[2], t[1]} }

const kindAlpha = 3

// Convert builds one GLB with the visible surfaces and one with the solid
// geometry. Problems that only affect looks are returned as warnings.
func Convert(room *rmesh.Room, texDir string) (visual, collision []byte, data RoomData, warnings []string, err error) {
	var vis, col glb
	var solidPos [][3]float32
	var solidTris [][3]int32
	addSolid := func(pos [][3]float32, tris [][3]int32) {
		base := int32(len(solidPos))
		solidPos = append(solidPos, pos...)
		for _, t := range tris {
			solidTris = append(solidTris, [3]int32{t[0] + base, t[1] + base, t[2] + base})
		}
	}
	mats := materials{glb: &vis, dir: texDir, byKey: map[string]int{}}
	for i, m := range room.Meshes {
		if len(m.Tris) == 0 {
			continue
		}
		n := len(m.Verts)
		pos, uv, color := make([][3]float32, n), make([][2]float32, n), make([][4]uint8, n)
		for j, v := range m.Verts {
			pos[j], uv[j] = Pos(v.Pos), v.UV[0]
			color[j] = [4]uint8{v.Color[0], v.Color[1], v.Color[2], 255}
		}
		tris := convertTris(m.Tris)
		alpha := m.Tex[0].Kind == kindAlpha || m.Tex[1].Kind == kindAlpha
		if !alpha {
			addSolid(pos, tris)
		}
		tex := m.Tex[1].Name // Tex[0] is the lightmap
		name := "plain"
		if tex != "" {
			name = strings.TrimSuffix(tex, path.Ext(tex))
		}
		vis.node(fmt.Sprintf("surf_%03d_%s", i, name), obj{
			"attributes": obj{
				"POSITION":   vis.positions(pos),
				"NORMAL":     vis.accessor(normals(pos, tris), n, typeFloat, "VEC3", arrayBuffer, nil),
				"TEXCOORD_0": vis.accessor(uv, n, typeFloat, "VEC2", arrayBuffer, nil),
				"COLOR_0":    vis.accessor(color, n, typeUByte, "VEC4", arrayBuffer, obj{"normalized": true}),
			},
			"indices":  vis.indices(tris),
			"material": mats.get(tex, alpha),
		})
	}
	for _, h := range room.Collision {
		addSolid(convertPoints(h.Verts), convertTris(h.Tris))
	}
	if len(solidTris) == 0 {
		return nil, nil, data, mats.warnings, errors.New("room has no solid geometry")
	}
	col.node("collision", obj{
		"attributes": obj{
			"POSITION": col.positions(solidPos),
			"NORMAL":   col.accessor(normals(solidPos, solidTris), len(solidPos), typeFloat, "VEC3", arrayBuffer, nil),
		},
		"indices": col.indices(solidTris),
	})
	if visual, err = vis.encode(); err != nil {
		return nil, nil, data, mats.warnings, err
	}
	if collision, err = col.encode(); err != nil {
		return nil, nil, data, mats.warnings, err
	}
	return visual, collision, placement(room), mats.warnings, nil
}

func placement(room *rmesh.Room) RoomData {
	e := &room.Entities
	var d RoomData
	for _, l := range e.Lights {
		d.Lights = append(d.Lights, LightData{
			Pos: Pos(l.Pos), Range: l.Range / 2000,
			Color:     [3]float32{float32(l.Color[0]) / 255, float32(l.Color[1]) / 255, float32(l.Color[2]) / 255},
			Intensity: min(l.Intensity*.8, 1),
		})
	}
	for _, s := range e.Sounds {
		d.Sounds = append(d.Sounds, SoundData{Pos(s.Pos), s.ID, s.Range})
	}
	d.Waypoints = convertPoints(e.Waypoints)
	for _, t := range room.Triggers {
		var pts [][3]float32
		for _, m := range t.Meshes {
			pts = append(pts, convertPoints(m.Verts)...)
		}
		lo, hi := bounds(pts)
		d.Triggers = append(d.Triggers, TriggerData{t.Name, lo, hi})
	}
	for _, m := range e.Models {
		// Mirroring Z leaves the yaw unchanged.
		d.Models = append(d.Models, ModelData{m.File, Pos(m.Pos), m.Rot[1]})
	}
	return d
}

type materials struct {
	glb      *glb
	dir      string
	byKey    map[string]int
	warnings []string
}

func (m *materials) get(tex string, alpha bool) int {
	key := fmt.Sprint(strings.ToLower(tex), alpha)
	if i, ok := m.byKey[key]; ok {
		return i
	}
	pbr := obj{"metallicFactor": 0, "roughnessFactor": .85}
	mat := obj{"name": tex, "pbrMetallicRoughness": pbr}
	if alpha {
		mat["alphaMode"], mat["doubleSided"] = "BLEND", true
	}
	if index, err := m.texture(tex); err != nil {
		m.warnings = append(m.warnings, err.Error())
		pbr["baseColorFactor"] = []float32{.5, .5, .5, 1}
	} else if index >= 0 {
		pbr["baseColorTexture"] = obj{"index": index}
	}
	m.glb.materials = append(m.glb.materials, mat)
	m.byKey[key] = len(m.glb.materials) - 1
	return m.byKey[key]
}

func (m *materials) texture(name string) (int, error) {
	if name == "" {
		return -1, nil
	}
	file, ok := FindTexture(m.dir, name)
	if !ok {
		return -1, fmt.Errorf("texture %s not found", name)
	}
	data, mime, err := loadImage(file)
	if err != nil {
		return -1, err
	}
	return m.glb.image(name, mime, data), nil
}

func convertPoints(in [][3]float32) [][3]float32 {
	out := make([][3]float32, len(in))
	for i, p := range in {
		out[i] = Pos(p)
	}
	return out
}

func convertTris(in [][3]int32) [][3]int32 {
	out := make([][3]int32, len(in))
	for i, t := range in {
		out[i] = Tri(t)
	}
	return out
}

func bounds(pts [][3]float32) (lo, hi [3]float32) {
	for i, p := range pts {
		for k := range 3 {
			if i == 0 || p[k] < lo[k] {
				lo[k] = p[k]
			}
			if i == 0 || p[k] > hi[k] {
				hi[k] = p[k]
			}
		}
	}
	return lo, hi
}

// normals averages the faces around each vertex, weighted by area.
func normals(pos [][3]float32, tris [][3]int32) [][3]float32 {
	sum := make([][3]float64, len(pos))
	for _, t := range tris {
		a, b, c := pos[t[0]], pos[t[1]], pos[t[2]]
		var u, v [3]float64
		for k := range 3 {
			u[k], v[k] = float64(b[k]-a[k]), float64(c[k]-a[k])
		}
		n := [3]float64{u[1]*v[2] - u[2]*v[1], u[2]*v[0] - u[0]*v[2], u[0]*v[1] - u[1]*v[0]}
		for _, i := range t {
			for k := range 3 {
				sum[i][k] += n[k]
			}
		}
	}
	out := make([][3]float32, len(pos))
	for i, n := range sum {
		l := math.Sqrt(n[0]*n[0] + n[1]*n[1] + n[2]*n[2])
		if l == 0 {
			out[i] = [3]float32{0, 1, 0}
			continue
		}
		out[i] = [3]float32{float32(n[0] / l), float32(n[1] / l), float32(n[2] / l)}
	}
	return out
}
