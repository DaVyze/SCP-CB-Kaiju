package roomconv

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	_ "image/jpeg"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"

	"game/b3d"
)

// Clip is a part of the animation of a figure, from one frame to another.
type Clip struct {
	Name     string
	From, To int
	Step     int // every how many frames to keep
}

// Sheet puts the textures of a figure on one picture, so it is drawn at once.
type Sheet struct {
	Width, Height int
	Places        map[string]image.Rectangle // by lower-case file name
}

// ClipRate is the frames per second of all clips. The game sets the real speed.
const ClipRate = 30

// ConvertFigure turns a model with bones into GLB with a skin and the clips. It
// has the given height. The bones do not depend on each other: each clip holds
// their places in the model, so nothing gets lost between two ways to add
// rotations.
func ConvertFigure(file, name string, height float32, sheet Sheet, clips []Clip, texDirs ...string) (Model, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return Model{}, err
	}
	f, err := b3d.ReadFigure(data)
	if err != nil {
		return Model{}, fmt.Errorf("%s: %w", file, err)
	}
	picture := image.NewRGBA(image.Rect(0, 0, sheet.Width, sheet.Height))
	for texture, at := range sheet.Places {
		if err := paste(picture, at, texDirs, texture); err != nil {
			return Model{}, err
		}
	}
	var pixels bytes.Buffer
	if err := png.Encode(&pixels, picture); err != nil {
		return Model{}, err
	}

	low, high := float32(math.Inf(1)), float32(math.Inf(-1))
	joint, bones := map[int]int{}, []int(nil) // only those that move something
	for i, part := range f.Parts {
		for j, v := range part.Verts {
			low, high = min(low, v.Pos[1]), max(high, v.Pos[1])
			for _, p := range f.Pulls[i][j] {
				if _, ok := joint[p.Bone]; !ok {
					joint[p.Bone] = len(bones)
					bones = append(bones, p.Bone)
				}
			}
		}
	}
	scale := height / (high - low)
	var pos, normal [][3]float32
	var uv [][2]float32
	var joints [][4]uint8
	var weights [][4]float32
	var tris [][3]int32
	for i, part := range f.Parts {
		at, ok := sheet.Places[strings.ToLower(part.Texture)]
		if !ok {
			return Model{}, fmt.Errorf("%s: no place for texture %q", file, part.Texture)
		}
		first := int32(len(pos))
		for j, v := range part.Verts {
			pos = append(pos, [3]float32{v.Pos[0] * scale, v.Pos[1] * scale, -v.Pos[2] * scale})
			normal = append(normal, [3]float32{v.Normal[0], v.Normal[1], -v.Normal[2]})
			inside := func(t float32, from, size, all int) float32 {
				return (float32(from) + .5 + min(max(t, 0), 1)*float32(size-1)) / float32(all)
			}
			uv = append(uv, [2]float32{inside(v.UV[0], at.Min.X, at.Dx(), sheet.Width), inside(v.UV[1], at.Min.Y, at.Dy(), sheet.Height)})
			var js [4]uint8
			var ws [4]float32
			for k, p := range f.Pulls[i][j] {
				js[k], ws[k] = uint8(joint[p.Bone]), p.Weight
			}
			joints, weights = append(joints, js), append(weights, ws)
		}
		for _, t := range convertTris(part.Tris) {
			tris = append(tris, [3]int32{t[0] + first, t[1] + first, t[2] + first})
		}
	}

	var g glb
	mats := materials{glb: &g, byKey: map[string]int{}}
	material := mats.plain(name)
	g.materials[material]["pbrMetallicRoughness"].(obj)["baseColorTexture"] = obj{"index": g.image(name+".png", "image/png", pixels.Bytes())}
	g.node("material_"+name, obj{
		"attributes": obj{
			"POSITION":   g.positions(pos),
			"NORMAL":     g.accessor(normal, len(pos), typeFloat, "VEC3", arrayBuffer, nil),
			"TEXCOORD_0": g.accessor(uv, len(pos), typeFloat, "VEC2", arrayBuffer, nil),
			"JOINTS_0":   g.accessor(joints, len(pos), typeUByte, "VEC4", arrayBuffer, nil),
			"WEIGHTS_0":  g.accessor(weights, len(pos), typeFloat, "VEC4", arrayBuffer, nil),
		},
		"indices":  g.indices(tris),
		"material": material,
	})
	g.nodes[0]["skin"] = 0
	places := func(all []b3d.Place) (out []mat) {
		for _, b := range bones {
			out = append(out, mirrored(all[b], scale))
		}
		return out
	}
	rest, inverse, nodes := places(f.Rest()), make([][16]float32, len(bones)), make([]int, len(bones))
	for i, m := range rest {
		if inverse[i], err = m.inverse(); err != nil {
			return Model{}, fmt.Errorf("%s: bone %s: %w", file, f.Bones[bones[i]].Name, err)
		}
		t, q, s := m.split()
		nodes[i] = len(g.nodes)
		g.nodes = append(g.nodes, obj{"name": plainName(f.Bones[bones[i]].Name), "translation": t, "rotation": q, "scale": s})
	}
	g.skins = []obj{{"joints": nodes, "inverseBindMatrices": g.accessor(inverse, len(inverse), typeFloat, "MAT4", 0, nil)}}
	for _, c := range clips {
		g.animations = append(g.animations, g.clip(f, c, nodes, places))
	}
	out, err := g.encode()
	return Model{GLB: out, Textures: g.files}, err
}

func (g *glb) clip(f *b3d.Figure, c Clip, nodes []int, places func([]b3d.Place) []mat) obj {
	var times []float32
	n := len(nodes)
	pos, turn, size := make([][][3]float32, n), make([][][4]float32, n), make([][][3]float32, n)
	for frame := c.From; ; frame = min(frame+max(c.Step, 1), c.To) {
		times = append(times, float32(frame-c.From)/ClipRate)
		for i, m := range places(f.Pose(float32(frame))) {
			t, q, s := m.split()
			if k := len(turn[i]); k > 0 { // the short way from key to key
				was, dot := turn[i][k-1], float32(0)
				for j := range q {
					dot += q[j] * was[j]
				}
				for j := range q {
					if dot < 0 {
						q[j] = -q[j]
					}
				}
			}
			pos[i], turn[i], size[i] = append(pos[i], t), append(turn[i], q), append(size[i], s)
		}
		if frame == c.To {
			break
		}
	}
	input := g.accessor(times, len(times), typeFloat, "SCALAR", 0, obj{"min": []float32{0}, "max": []float32{times[len(times)-1]}})
	var channels, samplers []obj
	add := func(node int, path, kind string, data any) {
		channels = append(channels, obj{"sampler": len(samplers), "target": obj{"node": node, "path": path}})
		samplers = append(samplers, obj{"input": input, "output": g.accessor(data, len(times), typeFloat, kind, 0, nil), "interpolation": "LINEAR"})
	}
	for i, node := range nodes {
		add(node, "translation", "VEC3", pos[i])
		add(node, "rotation", "VEC4", turn[i])
		add(node, "scale", "VEC3", size[i])
	}
	return obj{"name": c.Name, "channels": channels, "samplers": samplers}
}

func paste(to draw.Image, at image.Rectangle, dirs []string, name string) error {
	file, ok := findTexture(dirs, name)
	if !ok {
		return fmt.Errorf("texture %s not found", name)
	}
	in, err := os.Open(file)
	if err != nil {
		return err
	}
	defer in.Close()
	img, _, err := image.Decode(in)
	if err != nil {
		return fmt.Errorf("%s: %w", filepath.Base(file), err)
	}
	if img.Bounds().Size() != at.Size() {
		return fmt.Errorf("%s: size %v instead of %v", filepath.Base(file), img.Bounds().Size(), at.Size())
	}
	draw.Draw(to, at, img, img.Bounds().Min, draw.Src)
	return nil
}

// mat holds three axes and the origin of a bone in the space of Kaiju.
type mat struct {
	axes [3][3]float64
	pos  [3]float64
}

// mirrored flips Z of a place and scales its position. The bone turns the other
// way round then, so it stays a rotation.
func mirrored(p b3d.Place, scale float32) (m mat) {
	for i := range 3 {
		for k := range 3 {
			m.axes[i][k] = float64(p.Axes[i][k])
			if (i == 2) != (k == 2) {
				m.axes[i][k] = -m.axes[i][k]
			}
		}
		m.pos[i] = float64(p.Pos[i] * scale)
	}
	m.pos[2] = -m.pos[2]
	return m
}

// split takes a place apart into position, rotation (x, y, z, w) and scale. A
// hidden part has no size and so no direction.
func (m mat) split() (pos [3]float32, turn [4]float32, size [3]float32) {
	a := m.axes
	for i := range 3 {
		pos[i] = float32(m.pos[i])
		l := math.Sqrt(a[i][0]*a[i][0] + a[i][1]*a[i][1] + a[i][2]*a[i][2])
		size[i] = float32(l)
		if l < 1e-6 {
			return pos, [4]float32{0, 0, 0, 1}, [3]float32{}
		}
		for k := range 3 {
			a[i][k] /= l
		}
	}
	q := [4]float64{
		math.Sqrt(max(0, 1+a[0][0]-a[1][1]-a[2][2])) / 2, math.Sqrt(max(0, 1-a[0][0]+a[1][1]-a[2][2])) / 2,
		math.Sqrt(max(0, 1-a[0][0]-a[1][1]+a[2][2])) / 2, math.Sqrt(max(0, 1+a[0][0]+a[1][1]+a[2][2])) / 2,
	}
	big := 0
	for i := range q {
		if q[i] > q[big] {
			big = i
		}
	}
	yz, zx, xy := a[1][2]-a[2][1], a[2][0]-a[0][2], a[0][1]-a[1][0]
	xy2, xz2, yz2 := a[0][1]+a[1][0], a[0][2]+a[2][0], a[1][2]+a[2][1]
	d := 4 * q[big]
	switch big {
	case 0:
		q = [4]float64{q[0], xy2 / d, xz2 / d, yz / d}
	case 1:
		q = [4]float64{xy2 / d, q[1], yz2 / d, zx / d}
	case 2:
		q = [4]float64{xz2 / d, yz2 / d, q[2], xy / d}
	case 3:
		q = [4]float64{yz / d, zx / d, xy / d, q[3]}
	}
	for i := range q {
		turn[i] = float32(q[i])
	}
	return pos, turn, size
}

// inverse is the matrix that brings a vertex into the space of the bone, column by column.
func (m mat) inverse() (out [16]float32, err error) {
	a := m.axes
	cross := func(u, v [3]float64) [3]float64 {
		return [3]float64{u[1]*v[2] - u[2]*v[1], u[2]*v[0] - u[0]*v[2], u[0]*v[1] - u[1]*v[0]}
	}
	rows := [3][3]float64{cross(a[1], a[2]), cross(a[2], a[0]), cross(a[0], a[1])}
	det := a[0][0]*rows[0][0] + a[0][1]*rows[0][1] + a[0][2]*rows[0][2]
	if math.Abs(det) < 1e-9 {
		return out, fmt.Errorf("the bone has no size at rest")
	}
	for i := range 3 {
		shift := 0.
		for k := range 3 {
			out[4*k+i] = float32(rows[i][k] / det)
			shift += rows[i][k] / det * m.pos[k]
		}
		out[12+i] = float32(-shift)
	}
	out[15] = 1
	return out, nil
}
