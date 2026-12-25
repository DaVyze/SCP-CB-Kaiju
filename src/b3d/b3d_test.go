package b3d

import (
	"bytes"
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func chunk(name string, parts ...any) []byte {
	var body bytes.Buffer
	for _, p := range parts {
		switch p := p.(type) {
		case string:
			body.WriteString(p + "\x00")
		case []byte:
			body.Write(p)
		default:
			binary.Write(&body, binary.LittleEndian, p)
		}
	}
	return append(binary.LittleEndian.AppendUint32([]byte(name), uint32(body.Len())), body.Bytes()...)
}

func texture(name string, flags int32) []byte {
	return chunk("", name, flags, int32(2), [5]float32{0, 0, 1, 1, 0})[4:]
}

func node(pos [3]float32, rot [4]float32, inside ...any) []byte {
	return chunk("NODE", append([]any{"n", pos, [3]float32{2, 2, 2}, rot}, inside...)...)
}

// sample is a lightmap, a wall texture and one triangle in a nested node.
func sample(rot [4]float32) []byte {
	brush := append([]byte("b\x00"), make([]byte, 28)...)
	brush = binary.LittleEndian.AppendUint32(brush, 0) // lightmap first
	brush = binary.LittleEndian.AppendUint32(brush, 1)
	mesh := chunk("MESH", int32(-1),
		chunk("VRTS", int32(1), int32(2), int32(2),
			[10]float32{0, 0, 0, 0, 1, 0, .25, .5, 9, 9}, [10]float32{1, 0, 0, 0, 1, 0, 1, 0, 9, 9}, [10]float32{0, 0, 1, 0, 1, 0, 0, 1, 9, 9}),
		chunk("TRIS", int32(0), [3]int32{0, 1, 2}))
	return chunk("BB3D", int32(1),
		chunk("TEXS", texture("room_lm1.bmp", secondUV)[4:], texture(`GFX\wall.jpg`, 1)[4:]),
		chunk("BRUS", int32(2), brush),
		node([3]float32{0, 10, 0}, [4]float32{1, 0, 0, 0}, node([3]float32{1, 0, 0}, rot, mesh)))
}

func TestRead(t *testing.T) {
	parts, err := Read(sample([4]float32{1, 0, 0, 0}))
	if err != nil {
		t.Fatal(err)
	}
	if len(parts) != 1 || parts[0].Texture != "wall.jpg" || len(parts[0].Verts) != 3 || len(parts[0].Tris) != 1 {
		t.Fatalf("%+v", parts)
	}
	v := parts[0].Verts[1]
	if v.Pos != [3]float32{1*4 + 1*2, 10, 0} || v.Normal != [3]float32{0, 1, 0} || v.UV != [2]float32{1, 0} {
		t.Errorf("%+v", v)
	}
}

func TestReadTurned(t *testing.T) {
	parts, err := Read(sample([4]float32{math.Sqrt2 / 2, math.Sqrt2 / 2, 0, 0}))
	if err != nil {
		t.Fatal(err)
	}
	v := parts[0].Verts[2]
	for k, want := range [3]float32{2, 14, 0} {
		if math.Abs(float64(v.Pos[k]-want)) > 1e-5 {
			t.Errorf("position %v", v.Pos)
		}
	}
	for k, want := range [3]float32{0, 0, -1} {
		if math.Abs(float64(v.Normal[k]-want)) > 1e-5 {
			t.Errorf("normal %v", v.Normal)
		}
	}
}

func TestReadRejects(t *testing.T) {
	good := sample([4]float32{1, 0, 0, 0})
	for name, data := range map[string][]byte{
		"empty": nil, "other file": []byte("xof 0303txt 0032"),
		"cut off": good[:len(good)-20], "no mesh": chunk("BB3D", int32(1)),
	} {
		if _, err := Read(data); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func TestReadOriginals(t *testing.T) {
	src := os.Getenv("SCPCB_DIR")
	if src == "" {
		t.Skip("SCPCB_DIR not set")
	}
	for _, name := range []string{"fan", "room2gw_pipes", "room2tesla_caution", "elevatordoor", "CamHead"} {
		data, err := os.ReadFile(filepath.Join(src, "GFX", "map", name+".b3d"))
		if err != nil {
			t.Fatal(err)
		}
		parts, err := Read(data)
		if err != nil {
			t.Errorf("%s: %v", name, err)
		}
		for _, p := range parts {
			t.Log(name, p.Texture, len(p.Verts), len(p.Tris))
			for _, v := range p.Verts {
				if v.Normal == ([3]float32{}) {
					t.Errorf("%s: vertex without normal", name)
					break
				}
			}
			if p.Texture == "" && name != "CamHead" {
				t.Errorf("%s: part without texture", name)
			}
		}
	}
}

// The computed normals must agree with those the original models bring along.
func TestNormalsPointOutwards(t *testing.T) {
	src := os.Getenv("SCPCB_DIR")
	if src == "" {
		t.Skip("SCPCB_DIR not set")
	}
	data, err := os.ReadFile(filepath.Join(src, "GFX", "map", "fan.b3d"))
	if err != nil {
		t.Fatal(err)
	}
	parts, err := Read(data)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range parts {
		same, verts := 0, slices.Clone(p.Verts)
		for i := range verts {
			verts[i].Normal = [3]float32{}
		}
		addNormals(verts, p.Tris)
		for i, v := range verts {
			n := p.Verts[i].Normal
			if v.Normal[0]*n[0]+v.Normal[1]*n[1]+v.Normal[2]*n[2] > 0 {
				same++
			}
		}
		if same*10 < len(verts)*9 {
			t.Errorf("%s: only %d of %d normals agree", p.Texture, same, len(verts))
		}
	}
}
