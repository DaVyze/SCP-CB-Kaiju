// Package roomconv turns original rooms into GLB models and placement data.
package roomconv

import (
	"errors"
	"fmt"
	"math"
	"path"
	"strings"

	"game/rmesh"
	"kaijuengine.com/matrix"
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
	File  string     `json:"file"`
	Pos   [3]float32 `json:"pos"`
	Rot   [3]float32 `json:"rot"` // Euler angles for Kaiju
	Scale [3]float32 `json:"scale"`
	Low   [3]float32 `json:"low"` // corners of the unscaled model
	High  [3]float32 `json:"high"`
}

// Pos scales a point and mirrors Z, from Blitz3D's left-handed space to a
// right-handed one.
func Pos(p [3]float32) [3]float32 { return [3]float32{p[0] * Scale, p[1] * Scale, -p[2] * Scale} }

// Tri keeps faces pointing the same way after the mirroring in Pos.
func Tri(t [3]int32) [3]int32 { return [3]int32{t[0], t[2], t[1]} }

// euler converts pitch, yaw and roll of Blitz3D. Mirroring Z flips the pitch and
// leaves the other two as they are, but Kaiju applies them in another order.
func euler(rot [3]float32) [3]float32 {
	axis := func(x, y, z float32) matrix.Quaternion {
		return matrix.QuaternionFromEuler(matrix.NewVec3(matrix.Float(x), matrix.Float(y), matrix.Float(z)))
	}
	q := axis(0, rot[1], 0).Multiply(axis(-rot[0], 0, 0)).Multiply(axis(0, 0, rot[2]))
	return [3]float32(q.ToEuler())
}

const kindAlpha = 3

// metalFloors are the textures with "stepsound = 1" in Data/materials.ini.
var metalFloors = map[string]bool{
	"metal3.jpg": true, "dirtymetal.jpg": true, "metalpanels.jpg": true, "metalpanels2.jpg": true,
}

// block is an unseen block of the original that stands higher than the furniture
// inside it. Things would float on it.
type block struct {
	Min, Max [2]float32 // on the floor, x and z in metres
	Top      float32    // height of the furniture
}

// blocks are the ones a player can lay things on, by room.
var blocks = map[string][]block{
	"173bright_opt": { // bed and table in the cell of the player
		{Min: [2]float32{-17, -1.1}, Max: [2]float32{-16.2, .4}, Top: .47},
		{Min: [2]float32{-15.8, -.6}, Max: [2]float32{-15, .4}, Top: .609375},
	},
}

// LowerBlocks makes the unseen blocks of a room as high as the furniture.
func LowerBlocks(name string, room *rmesh.Room) {
	for _, b := range blocks[strings.ToLower(name)] {
		for _, h := range room.Collision {
			for i, v := range h.Verts {
				if p := Pos(v); p[0] > b.Min[0] && p[0] < b.Max[0] && p[2] > b.Min[1] && p[2] < b.Max[1] && p[1] > b.Top && p[1] < 1 {
					h.Verts[i][1] = b.Top / Scale
				}
			}
		}
	}
}

// Result holds GLB files and placement data. Warnings only affect looks.
type Result struct {
	Visual, Collision []byte
	MetalCollision    []byte            // solid surfaces that sound like metal, nil if none
	Textures          map[string][]byte // files for the folder "textures" beside the GLB
	Data              RoomData
	Warnings          []string
}

// Convert builds the visible surfaces and the solid geometry of a room.
func Convert(room *rmesh.Room, texDirs ...string) (*Result, error) {
	var vis glb
	var solid, metal solidMesh
	mats := materials{glb: &vis, dirs: texDirs, byKey: map[string]int{}}
	data := placement(room)
	for _, m := range room.Meshes {
		if isLampTexture(m.Tex[1].Name) {
			data.Models = append(data.Models, lampsIn(convertPoints(positions(m)), convertTris(m.Tris))...)
		}
	}
	for i, m := range room.Meshes {
		if len(m.Tris) == 0 || isLampTexture(m.Tex[1].Name) {
			continue
		}
		n := len(m.Verts)
		pos, uv, color := make([][3]float32, n), make([][2]float32, n), make([][4]uint8, n)
		for j, v := range m.Verts {
			pos[j], uv[j] = Pos(v.Pos), v.UV[0]
			color[j] = [4]uint8{v.Color[0], v.Color[1], v.Color[2], 255}
		}
		tris := convertTris(m.Tris)
		tex := m.Tex[1].Name // Tex[0] is the lightmap
		if strings.EqualFold(tex, "misc.jpg") {
			if tris = withoutCeilingLights(pos, tris, data.Models); len(tris) == 0 {
				continue
			}
		}
		alpha := m.Tex[0].Kind == kindAlpha || m.Tex[1].Kind == kindAlpha
		switch {
		case alpha:
		case metalFloors[strings.ToLower(tex)]:
			metal.add(pos, tris)
		default:
			solid.add(pos, tris)
		}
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
		solid.add(convertPoints(h.Verts), convertTris(h.Tris))
	}
	if len(solid.tris) == 0 {
		return nil, errors.New("room has no solid geometry")
	}
	r := &Result{Data: data, Textures: vis.files, Warnings: mats.warnings}
	var err error
	if r.Visual, err = vis.encode(); err != nil {
		return nil, err
	}
	if r.Collision, err = solid.encode(); err != nil {
		return nil, err
	}
	if len(metal.tris) > 0 {
		if r.MetalCollision, err = metal.encode(); err != nil {
			return nil, err
		}
	}
	return r, nil
}

type solidMesh struct {
	pos  [][3]float32
	tris [][3]int32
}

func (s *solidMesh) add(pos [][3]float32, tris [][3]int32) {
	base := int32(len(s.pos))
	s.pos = append(s.pos, pos...)
	for _, t := range tris {
		s.tris = append(s.tris, [3]int32{t[0] + base, t[1] + base, t[2] + base})
	}
}

func (s *solidMesh) encode() ([]byte, error) {
	var g glb
	g.node("collision", obj{
		"attributes": obj{
			"POSITION": g.positions(s.pos),
			"NORMAL":   g.accessor(normals(s.pos, s.tris), len(s.pos), typeFloat, "VEC3", arrayBuffer, nil),
		},
		"indices": g.indices(s.tris),
	})
	return g.encode()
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
		d.Models = append(d.Models, ModelData{File: m.File, Pos: Pos(m.Pos), Rot: euler(m.Rot), Scale: m.Scale})
	}
	return d
}

type materials struct {
	glb      *glb
	dirs     []string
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

// plain is a material without a texture, the project defines its look.
func (m *materials) plain(name string) int {
	m.glb.materials = append(m.glb.materials, obj{"name": name, "pbrMetallicRoughness": obj{"metallicFactor": 0, "roughnessFactor": .85}})
	return len(m.glb.materials) - 1
}

func (m *materials) texture(name string) (int, error) {
	if name == "" {
		return -1, nil
	}
	file, ok := findTexture(m.dirs, name)
	if !ok {
		return -1, fmt.Errorf("texture %s not found", name)
	}
	data, mime, err := loadImage(file)
	if err != nil {
		return -1, err
	}
	return m.glb.image(name, mime, data), nil
}

func positions(m rmesh.Mesh) [][3]float32 {
	out := make([][3]float32, len(m.Verts))
	for i, v := range m.Verts {
		out[i] = v.Pos
	}
	return out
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
		out[i] = unit(n)
	}
	return out
}

// trustedNormals replaces the normals of a mesh if most of them point away from
// their own faces. The terrain of the original has such ones.
func trustedNormals(pos [][3]float32, tris [][3]int32, normal [][3]float32) [][3]float32 {
	own := normals(pos, tris)
	wrong := 0
	for i, n := range normal {
		if n[0]*own[i][0]+n[1]*own[i][1]+n[2]*own[i][2] < 0 {
			wrong++
		}
	}
	if 2*wrong > len(normal) {
		return own
	}
	return normal
}

// unit gives a vector the length 1. Vectors without a direction point up.
func unit(v [3]float64) [3]float32 {
	l := math.Sqrt(v[0]*v[0] + v[1]*v[1] + v[2]*v[2])
	if l == 0 {
		return [3]float32{0, 1, 0}
	}
	return [3]float32{float32(v[0] / l), float32(v[1] / l), float32(v[2] / l)}
}
