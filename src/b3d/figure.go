package b3d

import (
	"errors"
	"math"
	"slices"
	"sort"
	"strings"

	"game/xmesh"
)

// Figure is a model with bones, in the space of the original.
type Figure struct {
	Parts []xmesh.Part
	Pulls [][][]Pull // the bones of each vertex, for each part
	Bones []Bone
}

// Pull is how much a vertex follows a bone.
type Pull struct {
	Bone   int
	Weight float32
}

// Bone moves with its parent. Parents come before their children.
type Bone struct {
	Name   string
	Parent int // -1 for none
	rest   joint
	keys   []key
}

type joint struct {
	pos, scale [3]float32
	turn       [4]float32 // w, x, y, z
}

type key struct {
	frame int
	joint
	has int // bits of the original: 1 position, 2 scale, 4 rotation
}

// Place is where a bone is: its three axes, stretched by its scale, and its origin.
type Place struct {
	Axes [3][3]float32
	Pos  [3]float32
}

// ReadFigure reads a model with bones and all their key frames.
func ReadFigure(data []byte) (*Figure, error) {
	if len(data) < 12 || string(data[:4]) != "BB3D" {
		return nil, errors.New("not a Blitz3D model")
	}
	r := figureReader{reader: reader{index: map[string]int{}}, weights: map[int][]Pull{}}
	c := cursor{data: data}
	err := c.chunks(func(_ string, c *cursor) error {
		c.int()
		return c.chunks(func(name string, c *cursor) error {
			if name == "NODE" {
				return r.bone(c, -1)
			}
			return r.top(name, c)
		})
	})
	if err != nil {
		return nil, err
	}
	if len(r.verts) == 0 || len(r.weights) == 0 {
		return nil, errors.New("no mesh with bones")
	}
	return r.figure()
}

type figureReader struct {
	reader
	bones   []Bone
	verts   []xmesh.Vertex
	tris    []texturedTri
	weights map[int][]Pull
}

type texturedTri struct {
	texture string
	corners [3]int
}

func (r *figureReader) bone(c *cursor, parent int) error {
	b := Bone{Name: c.text(), Parent: parent}
	b.rest = joint{pos: [3]float32(c.floats(3)), scale: [3]float32(c.floats(3)), turn: [4]float32(c.floats(4))}
	at := len(r.bones)
	r.bones = append(r.bones, b)
	return c.chunks(func(name string, c *cursor) error {
		switch name {
		case "NODE":
			return r.bone(c, at)
		case "MESH":
			if len(r.verts) > 0 {
				return errors.New("more than one mesh")
			}
			return r.skin(c)
		case "BONE":
			for len(c.data) > 0 && c.err == nil {
				v := c.int()
				r.weights[v] = append(r.weights[v], Pull{at, c.floats(1)[0]})
			}
		case "KEYS":
			has := c.int()
			for len(c.data) > 0 && c.err == nil {
				k := key{frame: c.int(), has: has}
				if has&1 != 0 {
					k.pos = [3]float32(c.floats(3))
				}
				if has&2 != 0 {
					k.scale = [3]float32(c.floats(3))
				}
				if has&4 != 0 {
					k.turn = [4]float32(c.floats(4))
				}
				r.bones[at].keys = append(r.bones[at].keys, k)
			}
		}
		return c.err
	})
}

func (r *figureReader) skin(c *cursor) error {
	brush := c.int()
	return c.chunks(func(name string, c *cursor) error {
		switch name {
		case "VRTS":
			flags, sets, size := c.int(), c.int(), c.int()
			if c.err == nil && (sets < 1 || size < 2 || sets*size > 64) {
				return errors.New("vertices without texture coordinates")
			}
			for len(c.data) > 0 && c.err == nil {
				v := xmesh.Vertex{Pos: [3]float32(c.floats(3))}
				if flags&1 != 0 {
					v.Normal = unit([3]float32(c.floats(3)))
				}
				if flags&2 != 0 {
					c.skip(4 * 4) // colour
				}
				v.UV = [2]float32(c.floats(sets * size))
				r.verts = append(r.verts, v)
			}
		case "TRIS":
			b := c.int()
			if b < 0 {
				b = brush
			}
			texture := ""
			if b >= 0 && b < len(r.brushes) {
				texture = r.brushes[b]
			}
			for len(c.data) > 0 && c.err == nil {
				t := texturedTri{texture, [3]int{c.int(), c.int(), c.int()}}
				for _, v := range t.corners {
					if c.err == nil && (v < 0 || v >= len(r.verts)) {
						return errors.New("triangle without vertices")
					}
				}
				r.tris = append(r.tris, t)
			}
		}
		return c.err
	})
}

// maxPulls is what graphics cards take for each vertex.
const maxPulls = 4

func (r *figureReader) figure() (*Figure, error) {
	f := &Figure{Bones: r.bones}
	for i := range f.Bones {
		keys := f.Bones[i].keys
		sort.SliceStable(keys, func(a, b int) bool { return keys[a].frame < keys[b].frame })
	}
	parts, used := map[string]int{}, []map[int]int32{}
	for _, t := range r.tris {
		name := strings.ToLower(t.texture)
		i, ok := parts[name]
		if !ok {
			i = len(f.Parts)
			parts[name] = i
			f.Parts, f.Pulls, used = append(f.Parts, xmesh.Part{Texture: t.texture}), append(f.Pulls, nil), append(used, map[int]int32{})
		}
		var tri [3]int32
		for k, v := range t.corners {
			if _, ok := used[i][v]; !ok {
				used[i][v] = int32(len(f.Parts[i].Verts))
				f.Parts[i].Verts = append(f.Parts[i].Verts, r.verts[v])
				f.Pulls[i] = append(f.Pulls[i], strongest(r.weights[v]))
			}
			tri[k] = used[i][v]
		}
		f.Parts[i].Tris = append(f.Parts[i].Tris, tri)
	}
	return f, nil
}

// strongest keeps the bones that matter most, with weights that add up to 1.
// Vertices without any bone follow the root.
func strongest(all []Pull) []Pull {
	all = slices.DeleteFunc(slices.Clone(all), func(p Pull) bool { return !(p.Weight > 0) })
	sort.SliceStable(all, func(a, b int) bool { return all[a].Weight > all[b].Weight })
	all = all[:min(len(all), maxPulls)]
	if len(all) == 0 {
		return []Pull{{0, 1}}
	}
	sum := float32(0)
	for _, p := range all {
		sum += p.Weight
	}
	for i := range all {
		all[i].Weight /= sum
	}
	return all
}

// Rest gives the places of all bones that the vertices belong to.
func (f *Figure) Rest() []Place { return f.places(func(b *Bone) joint { return b.rest }) }

// Pose gives the places of all bones at a frame.
func (f *Figure) Pose(frame float32) []Place {
	return f.places(func(b *Bone) joint { return b.at(frame) })
}

func (f *Figure) places(local func(*Bone) joint) []Place {
	out := make([]Place, len(f.Bones))
	for i := range f.Bones {
		b := &f.Bones[i]
		j := local(b)
		outer := place{axes: [3][3]float32{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}}
		if b.Parent >= 0 {
			outer = place{axes: out[b.Parent].Axes, pos: out[b.Parent].Pos}
		}
		out[i].Pos = outer.apply(j.pos)
		for k, axis := range turned(j.turn[:]) {
			for n := range axis {
				axis[n] *= j.scale[k]
			}
			out[i].Axes[k] = outer.turn(axis)
		}
	}
	return out
}

func (b *Bone) at(frame float32) joint {
	out := b.rest
	for _, part := range []int{1, 2, 4} {
		var before, after *key
		for i := range b.keys {
			if k := &b.keys[i]; k.has&part != 0 {
				if float32(k.frame) <= frame {
					before = k
				} else {
					after = k
					break
				}
			}
		}
		if before == nil {
			before = after
		}
		if before == nil {
			continue
		}
		t := float32(0)
		if after != nil && after != before {
			t = (frame - float32(before.frame)) / float32(after.frame-before.frame)
		} else {
			after = before
		}
		switch part {
		case 1:
			out.pos = blend(before.pos, after.pos, t)
		case 2:
			out.scale = blend(before.scale, after.scale, t)
		case 4:
			out.turn = blendTurn(before.turn, after.turn, t)
		}
	}
	return out
}

func blend(a, b [3]float32, t float32) [3]float32 {
	for k := range a {
		a[k] += (b[k] - a[k]) * t
	}
	return a
}

// blendTurn takes the short way. The key frames are close enough that a
// straight line instead of an arc makes no difference.
func blendTurn(a, b [4]float32, t float32) (out [4]float32) {
	dot := float32(0)
	for k := range a {
		dot += a[k] * b[k]
	}
	side := float32(1)
	if dot < 0 {
		side = -1
	}
	length := 0.
	for k := range a {
		out[k] = a[k]*(1-t) + b[k]*t*side
		length += float64(out[k] * out[k])
	}
	if length = math.Sqrt(length); length < 1e-6 {
		return [4]float32{1, 0, 0, 0}
	}
	for k := range out {
		out[k] /= float32(length)
	}
	return out
}
