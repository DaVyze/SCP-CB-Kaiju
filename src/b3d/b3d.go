// Package b3d reads the static models of the original game that are stored in
// Blitz3D's own format. Bones and animations are ignored.
package b3d

import (
	"bytes"
	"encoding/binary"
	"errors"
	"math"
	"slices"
	"strings"

	"game/xmesh"
)

// secondUV marks textures that use the second set of coordinates: lightmaps.
const secondUV = 1 << 16

var errShort = errors.New("file ends too early")

// Read returns the parts of all meshes in the order their textures appear.
func Read(data []byte) ([]xmesh.Part, error) {
	if len(data) < 12 || string(data[:4]) != "BB3D" {
		return nil, errors.New("not a Blitz3D model")
	}
	r := reader{index: map[string]int{}}
	c := cursor{data: data}
	if err := c.chunks(func(_ string, c *cursor) error {
		c.int()
		return c.chunks(r.top)
	}); err != nil {
		return nil, err
	}
	if len(r.parts) == 0 {
		return nil, errors.New("no mesh")
	}
	return r.parts, nil
}

type reader struct {
	textures []string // empty for lightmaps
	brushes  []string // texture of each brush
	parts    []xmesh.Part
	index    map[string]int
}

// place holds where the three axes of a node point, stretched by its scale.
type place struct {
	axes [3][3]float32
	pos  [3]float32
}

func (p place) turn(v [3]float32) (out [3]float32) {
	for k := range 3 {
		out[k] = v[0]*p.axes[0][k] + v[1]*p.axes[1][k] + v[2]*p.axes[2][k]
	}
	return out
}

func (p place) apply(v [3]float32) [3]float32 {
	v = p.turn(v)
	for k := range 3 {
		v[k] += p.pos[k]
	}
	return v
}

// turned gives the axes after a rotation, like Blitz3D reads it: w, x, y, z.
func turned(q []float32) [3][3]float32 {
	w, x, y, z := q[0], q[1], q[2], q[3]
	return [3][3]float32{
		{1 - 2*(y*y+z*z), 2 * (x*y - w*z), 2 * (x*z + w*y)},
		{2 * (x*y + w*z), 1 - 2*(x*x+z*z), 2 * (y*z - w*x)},
		{2 * (x*z - w*y), 2 * (y*z + w*x), 1 - 2*(x*x+y*y)},
	}
}

func (r *reader) top(name string, c *cursor) error {
	switch name {
	case "TEXS":
		for len(c.data) > 0 && c.err == nil {
			file, flags := c.text(), c.int()
			c.skip(6 * 4)
			if flags&secondUV != 0 {
				file = ""
			}
			r.textures = append(r.textures, file[strings.LastIndexAny(file, `\/`)+1:])
		}
	case "BRUS":
		count := c.int()
		for len(c.data) > 0 && c.err == nil {
			c.text()
			c.skip(7 * 4)
			texture := ""
			for range count {
				if i := c.int(); texture == "" && i >= 0 && i < len(r.textures) {
					texture = r.textures[i]
				}
			}
			r.brushes = append(r.brushes, texture)
		}
	case "NODE":
		return r.node(c, place{axes: [3][3]float32{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}})
	}
	return c.err
}

func (r *reader) node(c *cursor, outer place) error {
	c.text()
	pos, scale, turn := [3]float32(c.floats(3)), [3]float32(c.floats(3)), c.floats(4)
	if c.err != nil {
		return c.err
	}
	here := place{pos: outer.apply(pos)}
	for k, axis := range turned(turn) {
		for i := range axis {
			axis[i] *= scale[k]
		}
		here.axes[k] = outer.turn(axis)
	}
	return c.chunks(func(name string, c *cursor) error {
		switch name {
		case "NODE":
			return r.node(c, here)
		case "MESH":
			return r.mesh(c, here)
		}
		return nil
	})
}

func (r *reader) mesh(c *cursor, at place) error {
	brush := c.int()
	var verts []xmesh.Vertex
	return c.chunks(func(name string, c *cursor) error {
		switch name {
		case "VRTS":
			flags, sets, size := c.int(), c.int(), c.int()
			if c.err == nil && (sets < 1 || size < 2 || sets*size > 64) {
				return errors.New("vertices without texture coordinates")
			}
			for len(c.data) > 0 && c.err == nil {
				v := xmesh.Vertex{Pos: at.apply([3]float32(c.floats(3)))}
				if flags&1 != 0 {
					v.Normal = unit(at.turn([3]float32(c.floats(3))))
				}
				if flags&2 != 0 {
					c.skip(4 * 4) // colour
				}
				v.UV = [2]float32(c.floats(sets * size))
				verts = append(verts, v)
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
			return r.add(texture, verts, c)
		}
		return c.err
	})
}

// add copies the vertices that the triangles use, so parts stay independent.
func (r *reader) add(texture string, verts []xmesh.Vertex, c *cursor) error {
	key := strings.ToLower(texture)
	i, ok := r.index[key]
	if !ok {
		i = len(r.parts)
		r.index[key], r.parts = i, append(r.parts, xmesh.Part{Texture: texture})
	}
	part, used := &r.parts[i], map[int]int32{}
	first := len(part.Tris)
	for len(c.data) > 0 && c.err == nil {
		var tri [3]int32
		for k := range tri {
			v := c.int()
			if c.err == nil && (v < 0 || v >= len(verts)) {
				return errors.New("triangle without vertices")
			}
			if c.err != nil {
				return c.err
			}
			if _, ok := used[v]; !ok {
				used[v] = int32(len(part.Verts))
				part.Verts = append(part.Verts, verts[v])
			}
			tri[k] = used[v]
		}
		part.Tris = append(part.Tris, tri)
	}
	if first < len(part.Tris) && part.Verts[part.Tris[first][0]].Normal == ([3]float32{}) {
		addNormals(part.Verts, part.Tris[first:])
	}
	return c.err
}

// addNormals gives each vertex the mean direction of its triangles. Blitz3D
// models wind clockwise.
func addNormals(verts []xmesh.Vertex, tris [][3]int32) {
	for _, tri := range tris {
		a, b, c := verts[tri[0]].Pos, verts[tri[1]].Pos, verts[tri[2]].Pos
		var u, v [3]float32
		for k := range 3 {
			u[k], v[k] = b[k]-a[k], c[k]-a[k]
		}
		for _, i := range tri {
			for k := range 3 {
				verts[i].Normal[k] += u[(k+1)%3]*v[(k+2)%3] - u[(k+2)%3]*v[(k+1)%3]
			}
		}
	}
}

// cursor takes values from the front of its data. After the first error it
// only returns zeros.
type cursor struct {
	data []byte
	err  error
}

func (c *cursor) take(n int) []byte {
	if c.err != nil || n < 0 || n > len(c.data) {
		c.err = errShort
		return nil
	}
	out := c.data[:n]
	c.data = c.data[n:]
	return out
}

func (c *cursor) skip(n int) { c.take(n) }

func (c *cursor) int() int {
	if b := c.take(4); b != nil {
		return int(int32(binary.LittleEndian.Uint32(b)))
	}
	return 0
}

func (c *cursor) floats(n int) []float32 {
	out := make([]float32, n)
	if b := c.take(4 * n); b != nil {
		for i := range out {
			out[i] = math.Float32frombits(binary.LittleEndian.Uint32(b[4*i:]))
		}
	}
	return out
}

func (c *cursor) text() string {
	n := bytes.IndexByte(c.data, 0)
	if n < 0 {
		c.err = errShort
		return ""
	}
	return string(slices.Clone(c.take(n + 1)[:n]))
}

// chunks calls read for each remaining section.
func (c *cursor) chunks(read func(name string, c *cursor) error) error {
	for len(c.data) > 0 && c.err == nil {
		name := string(c.take(4))
		body := cursor{data: c.take(c.int())}
		if c.err != nil {
			break
		}
		if err := read(name, &body); err != nil {
			return err
		}
	}
	return c.err
}

func unit(v [3]float32) [3]float32 {
	if l := float32(math.Sqrt(float64(v[0]*v[0] + v[1]*v[1] + v[2]*v[2]))); l > 0 {
		for k := range v {
			v[k] /= l
		}
	}
	return v
}
