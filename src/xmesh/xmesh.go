// Package xmesh reads the models of the original game: DirectX .x files in
// text form. Animations and skins are ignored.
package xmesh

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

type Vertex struct {
	Pos, Normal [3]float32
	UV          [2]float32
}

// Part holds all triangles with one texture. Every corner has its own vertex.
type Part struct {
	Texture string
	Verts   []Vertex
	Tris    [][3]int32
}

// Read returns the parts of all meshes in the order their textures appear.
func Read(text string) ([]Part, error) {
	if !strings.HasPrefix(text, "xof ") || len(text) < 16 || text[8:11] != "txt" {
		return nil, errors.New("not a DirectX text file")
	}
	text = comment.ReplaceAllString(text[16:], "")
	p := &parser{tokens: token.FindAllString(text, -1)}
	root, err := p.block(true)
	if err != nil {
		return nil, err
	}
	r := reader{textures: map[string]string{}, index: map[string]int{}}
	if err := r.walk(root, identity); err != nil {
		return nil, err
	}
	if len(r.parts) == 0 {
		return nil, errors.New("no mesh")
	}
	return r.parts, nil
}

var (
	comment = regexp.MustCompile(`//[^\n]*|<[^>\n]*>`)
	token   = regexp.MustCompile(`"[^"]*"|[{}]|-?\d[\w.+-]*|[A-Za-z_][\w]*`)
)

// block is one { } section. Separators carry no information that the counts
// in the file do not give as well, so only the values are kept.
type block struct {
	kind, name string // a reference like { mat } has only a name
	nums       []float64
	texts      []string
	children   []*block
}

type parser struct {
	tokens []string
	pos    int
}

func (p *parser) block(root bool) (*block, error) {
	b := &block{}
	var words []string
	for p.pos < len(p.tokens) {
		t := p.tokens[p.pos]
		p.pos++
		switch c := t[0]; {
		case c == '}':
			if root {
				continue // Door01.x closes one section too many
			}
			if len(words) > 0 {
				b.name = words[0]
			}
			return b, nil
		case c == '{':
			child, err := p.block(false)
			if err != nil {
				return nil, err
			}
			if n := len(words); n > 0 {
				child.kind, child.name = words[0], words[n-1]
			}
			words = nil
			b.children = append(b.children, child)
		case c == '"':
			b.texts = append(b.texts, strings.Trim(t, `"`))
		case (c == '-' || c >= '0' && c <= '9') && !strings.Contains(t, "_"):
			v, err := strconv.ParseFloat(t, 64)
			if err != nil {
				return nil, err
			}
			b.nums = append(b.nums, v)
		default:
			words = append(words, t)
		}
	}
	if !root {
		return nil, errors.New("file ends inside a section")
	}
	return b, nil
}

func (b *block) child(kind string) *block {
	for _, c := range b.children {
		if c.kind == kind {
			return c
		}
	}
	return nil
}

type reader struct {
	textures map[string]string // by material name
	index    map[string]int    // part of each texture
	parts    []Part
}

// frame places the meshes in it: three axes and an origin.
type frame [4][3]float32

var identity = frame{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}

func newFrame(nums []float64) (f frame, err error) {
	if len(nums) != 16 {
		return f, errors.New("a frame matrix needs 16 values")
	}
	for i := range f {
		for k := range 3 {
			f[i][k] = float32(nums[i*4+k])
		}
	}
	return f, nil
}

func (f frame) turn(v [3]float32) (out [3]float32) {
	for k := range 3 {
		out[k] = v[0]*f[0][k] + v[1]*f[1][k] + v[2]*f[2][k]
	}
	return out
}

func (f frame) place(v [3]float32) [3]float32 {
	v = f.turn(v)
	return [3]float32{v[0] + f[3][0], v[1] + f[3][1], v[2] + f[3][2]}
}

// in gives the frame inside another one.
func (f frame) in(outer frame) frame {
	return frame{outer.turn(f[0]), outer.turn(f[1]), outer.turn(f[2]), outer.place(f[3])}
}

func (r *reader) walk(b *block, at frame) error {
	if c := b.child("FrameTransformMatrix"); c != nil {
		own, err := newFrame(c.nums)
		if err != nil {
			return err
		}
		at = own.in(at)
	}
	for _, c := range b.children {
		switch c.kind {
		case "Material":
			r.textures[c.name] = textureOf(c)
		case "Frame":
			if err := r.walk(c, at); err != nil {
				return err
			}
		case "Mesh":
			if err := r.mesh(c, at); err != nil {
				return fmt.Errorf("mesh %s: %w", c.name, err)
			}
		}
	}
	return nil
}

func textureOf(material *block) string {
	if f := material.child("TextureFilename"); f != nil && len(f.texts) > 0 {
		return f.texts[0]
	}
	return ""
}

func (r *reader) mesh(b *block, at frame) error {
	n := numbers{list: b.nums}
	pos := n.vectors(3)
	faces := n.faces(len(pos))
	var normals, uvs [][3]float32
	var normalFaces [][]int
	if c := b.child("MeshNormals"); c != nil {
		m := numbers{list: c.nums}
		normals = m.vectors(3)
		normalFaces = m.faces(len(normals))
		n.err = errors.Join(n.err, m.err)
	}
	if c := b.child("MeshTextureCoords"); c != nil {
		m := numbers{list: c.nums}
		uvs = m.vectors(2)
		n.err = errors.Join(n.err, m.err)
	}
	if n.err != nil {
		return n.err
	}
	if len(uvs) != len(pos) || len(normalFaces) != len(faces) {
		return errors.New("texture coordinates or normals are missing")
	}
	textures, err := r.faceTextures(b.child("MeshMaterialList"), len(faces))
	if err != nil {
		return err
	}
	for f, face := range faces {
		if len(normalFaces[f]) != len(face) {
			return errors.New("normals do not match the faces")
		}
		i, ok := r.index[textures[f]]
		if !ok {
			i = len(r.parts)
			r.index[textures[f]] = i
			r.parts = append(r.parts, Part{Texture: textures[f]})
		}
		part := &r.parts[i]
		first := int32(len(part.Verts))
		for k, v := range face {
			part.Verts = append(part.Verts, Vertex{at.place(pos[v]), at.turn(normals[normalFaces[f][k]]), [2]float32{uvs[v][0], uvs[v][1]}})
		}
		for k := int32(2); k < int32(len(face)); k++ {
			part.Tris = append(part.Tris, [3]int32{first, first + k - 1, first + k})
		}
	}
	return nil
}

func (r *reader) faceTextures(list *block, faces int) ([]string, error) {
	out := make([]string, faces)
	if list == nil {
		return out, nil
	}
	var textures []string
	for _, c := range list.children {
		if c.kind == "Material" {
			textures = append(textures, textureOf(c))
			continue
		}
		t, ok := r.textures[c.name]
		if !ok {
			return nil, fmt.Errorf("unknown material %q", c.name)
		}
		textures = append(textures, t)
	}
	n := numbers{list: list.nums}
	n.count() // materials, the sections above tell the same
	assigned := n.count()
	for f := range out {
		if f < assigned { // the last entry covers all remaining faces
			i := n.index(len(textures))
			if n.err != nil {
				return nil, n.err
			}
			out[f] = textures[i]
		} else if f > 0 {
			out[f] = out[f-1]
		}
	}
	return out, n.err
}

// numbers takes values off a list. After an error it returns zeros.
type numbers struct {
	list []float64
	err  error
}

func (n *numbers) next() float64 {
	if len(n.list) == 0 {
		if n.err == nil {
			n.err = errors.New("values are missing")
		}
		return 0
	}
	v := n.list[0]
	n.list = n.list[1:]
	return v
}

// count reads a length. Each element needs at least one value.
func (n *numbers) count() int { return n.index(len(n.list) + 1) }

func (n *numbers) index(limit int) int {
	v := n.next()
	if n.err == nil && (v != float64(int(v)) || v < 0 || int(v) >= limit) {
		n.err = fmt.Errorf("value %v is out of range", v)
	}
	if n.err != nil {
		return 0
	}
	return int(v)
}

func (n *numbers) vectors(size int) [][3]float32 {
	out := make([][3]float32, n.count())
	for i := range out {
		for k := range size {
			out[i][k] = float32(n.next())
		}
	}
	return out
}

func (n *numbers) faces(limit int) [][]int {
	out := make([][]int, n.count())
	for i := range out {
		out[i] = make([]int, n.count())
		for k := range out[i] {
			out[i][k] = n.index(limit)
		}
	}
	return out
}
