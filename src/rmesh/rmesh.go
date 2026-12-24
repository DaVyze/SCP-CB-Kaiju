// Package rmesh reads the room format of SCP - Containment Breach.
package rmesh

import (
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
)

type Room struct {
	Meshes    []Mesh       // visible surfaces
	Collision []HiddenMesh // invisible
	Triggers  []Trigger
	Entities  Entities
}

// TexRef names a texture. Kind 0 means none, 3 means transparent.
type TexRef struct {
	Kind byte
	Name string
}
type Vertex struct {
	Pos   [3]float32
	UV    [2][2]float32
	Color [3]uint8
}
type Mesh struct {
	Tex   [2]TexRef
	Verts []Vertex
	Tris  [][3]int32
}
type HiddenMesh struct {
	Verts [][3]float32
	Tris  [][3]int32
}
type Trigger struct {
	Name   string
	Meshes []HiddenMesh
}
type Entities struct {
	Lights    []Light
	Spots     []Spot
	Sounds    []Sound
	Waypoints [][3]float32
	Models    []Model
	Screens   []Screen
	Starts    []Start
}
type Light struct {
	Pos       [3]float32
	Range     float32
	Color     [3]uint8
	Intensity float32
}
type Spot struct {
	Light
	Pitch, Yaw   float32
	Inner, Outer int32
}
type Sound struct {
	Pos   [3]float32
	ID    int32
	Range float32
}
type Model struct {
	File            string
	Pos, Rot, Scale [3]float32
}
type Screen struct {
	Pos   [3]float32
	Image string
}
type Start struct{ Pos, Rot [3]float32 }

// Read parses a complete room. The few bytes the original tools leave after
// the last entity are ignored.
func Read(r io.Reader) (*Room, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	d := &decoder{data: data}
	room := d.room()
	if d.err != nil {
		return nil, d.err
	}
	return room, nil
}

// decoder keeps the first error. Later reads return zero values.
type decoder struct {
	data []byte
	pos  int
	err  error
}

func (d *decoder) fail(format string, args ...any) {
	if d.err == nil {
		d.err = fmt.Errorf("rmesh: byte %d: %s", d.pos, fmt.Sprintf(format, args...))
	}
}

func (d *decoder) take(n int) []byte {
	if d.err == nil && (n < 0 || n > len(d.data)-d.pos) {
		d.fail("need %d bytes, have %d", n, len(d.data)-d.pos)
	}
	if d.err != nil {
		return nil
	}
	b := d.data[d.pos : d.pos+n]
	d.pos += n
	return b
}

func (d *decoder) byte() byte {
	if b := d.take(1); b != nil {
		return b[0]
	}
	return 0
}

func (d *decoder) int() int32 {
	if b := d.take(4); b != nil {
		return int32(binary.LittleEndian.Uint32(b))
	}
	return 0
}

func (d *decoder) float() float32 { return math.Float32frombits(uint32(d.int())) }
func (d *decoder) string() string { return string(d.take(int(d.int()))) }
func (d *decoder) vec3() [3]float32 {
	return [3]float32{d.float(), d.float(), d.float()}
}

// count reads a length and rejects it if the rest of the file cannot hold
// that many elements of the given minimum size.
func (d *decoder) count(size int) int {
	n := int(d.int())
	if n < 0 || n > (len(d.data)-d.pos)/size {
		d.fail("invalid count %d", n)
	}
	if d.err != nil {
		return 0
	}
	return n
}

func (d *decoder) numbers(want int) []float32 {
	text := d.string()
	out := make([]float32, want)
	for i, part := range strings.Fields(text) {
		if i == want {
			break
		}
		v, err := strconv.ParseFloat(part, 32)
		if err != nil {
			d.fail("invalid number in %q", text)
			break
		}
		out[i] = float32(v)
	}
	return out
}

func (d *decoder) tris(verts int) [][3]int32 {
	out := make([][3]int32, d.count(12))
	for i := range out {
		for j := range 3 {
			v := d.int()
			if v < 0 || int(v) >= verts {
				d.fail("vertex index %d of %d", v, verts)
			}
			out[i][j] = v
		}
	}
	return out
}

func (d *decoder) room() *Room {
	room := &Room{}
	header := d.string()
	if header != "RoomMesh" && header != "RoomMesh.HasTriggerBox" {
		d.fail("not a room file")
		return nil
	}
	room.Meshes = make([]Mesh, d.count(10))
	for i := range room.Meshes {
		room.Meshes[i] = d.mesh()
	}
	room.Collision = d.hidden()
	if header == "RoomMesh.HasTriggerBox" {
		room.Triggers = make([]Trigger, d.count(8))
		for i := range room.Triggers {
			meshes := d.hidden()
			room.Triggers[i] = Trigger{Name: d.string(), Meshes: meshes}
		}
	}
	for range d.count(4) {
		if d.err != nil {
			break
		}
		d.entity(&room.Entities)
	}
	return room
}

func (d *decoder) mesh() Mesh {
	var m Mesh
	for i := range m.Tex {
		if kind := d.byte(); kind != 0 {
			m.Tex[i] = TexRef{kind, d.string()}
		}
	}
	m.Verts = make([]Vertex, d.count(31))
	for i := range m.Verts {
		v := &m.Verts[i]
		v.Pos = d.vec3()
		for k := range v.UV {
			v.UV[k] = [2]float32{d.float(), d.float()}
		}
		v.Color = [3]uint8{d.byte(), d.byte(), d.byte()}
	}
	m.Tris = d.tris(len(m.Verts))
	return m
}

func (d *decoder) hidden() []HiddenMesh {
	out := make([]HiddenMesh, d.count(8))
	for i := range out {
		out[i].Verts = make([][3]float32, d.count(12))
		for j := range out[i].Verts {
			out[i].Verts[j] = d.vec3()
		}
		out[i].Tris = d.tris(len(out[i].Verts))
	}
	return out
}

func (d *decoder) light() Light {
	l := Light{Pos: d.vec3(), Range: d.float()}
	for i, v := range d.numbers(3) {
		l.Color[i] = uint8(min(max(v, 0), 255))
	}
	l.Intensity = d.float()
	return l
}

func (d *decoder) entity(e *Entities) {
	switch kind := d.string(); kind {
	case "light":
		e.Lights = append(e.Lights, d.light())
	case "spotlight":
		s := Spot{Light: d.light()}
		angles := d.numbers(2)
		s.Pitch, s.Yaw = angles[0], angles[1]
		s.Inner, s.Outer = d.int(), d.int()
		e.Spots = append(e.Spots, s)
	case "soundemitter":
		e.Sounds = append(e.Sounds, Sound{d.vec3(), d.int(), d.float()})
	case "waypoint":
		e.Waypoints = append(e.Waypoints, d.vec3())
	case "screen":
		e.Screens = append(e.Screens, Screen{d.vec3(), d.string()})
	case "playerstart":
		s := Start{Pos: d.vec3()}
		copy(s.Rot[:], d.numbers(3))
		e.Starts = append(e.Starts, s)
	case "model":
		m := Model{File: d.string(), Pos: d.vec3()}
		if m.File != "" { // unnamed models only store a position
			m.Rot, m.Scale = d.vec3(), d.vec3()
			e.Models = append(e.Models, m)
		}
	default:
		d.fail("unknown entity %q", kind)
	}
}
