package rmesh

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

type builder struct{ bytes.Buffer }

func (b *builder) put(vs ...any) *builder {
	for _, v := range vs {
		if s, ok := v.(string); ok {
			binary.Write(b, binary.LittleEndian, int32(len(s)))
			b.WriteString(s)
			continue
		}
		if err := binary.Write(b, binary.LittleEndian, v); err != nil {
			panic(err)
		}
	}
	return b
}

func f(vs ...float32) []float32 { return vs }
func i(vs ...int32) []int32     { return vs }

func room(trigger bool) []byte {
	b := &builder{}
	if trigger {
		b.put("RoomMesh.HasTriggerBox")
	} else {
		b.put("RoomMesh")
	}
	b.put(i(1), uint8(2), "a_lm1.png", uint8(1), "wall.jpg", i(3))
	for n := range 3 {
		b.put(f(float32(n), 2, 3, .25, .5, .75, 1), []uint8{10, 20, 30})
	}
	b.put(i(1, 0, 1, 2))
	b.put(i(1, 3), f(0, 0, 0, 1, 0, 0, 0, 0, 1), i(1, 0, 2, 1))
	if trigger {
		b.put(i(1, 1, 3), f(5, 5, 5, 6, 5, 5, 5, 5, 6), i(1, 2, 1, 0), "zone")
	}
	b.put(i(1), "light", f(7, 8, 9, 1000), "255 128 0", f(.5))
	return b.Bytes()
}

func TestReadMinimal(t *testing.T) {
	r, err := Read(bytes.NewReader(room(false)))
	if err != nil {
		t.Fatal(err)
	}
	m := r.Meshes[0]
	if m.Tex != [2]TexRef{{2, "a_lm1.png"}, {1, "wall.jpg"}} {
		t.Errorf("textures %v", m.Tex)
	}
	want := Vertex{[3]float32{1, 2, 3}, [2][2]float32{{.25, .5}, {.75, 1}}, [3]uint8{10, 20, 30}}
	if m.Verts[1] != want || m.Tris[0] != [3]int32{0, 1, 2} {
		t.Errorf("mesh %+v", m)
	}
	if r.Collision[0].Tris[0] != [3]int32{0, 2, 1} {
		t.Errorf("collision %+v", r.Collision)
	}
	if r.Entities.Lights[0] != (Light{[3]float32{7, 8, 9}, 1000, [3]uint8{255, 128, 0}, .5}) {
		t.Errorf("light %+v", r.Entities.Lights)
	}
}

func TestReadTriggerBox(t *testing.T) {
	r, err := Read(bytes.NewReader(room(true)))
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Triggers) != 1 || r.Triggers[0].Name != "zone" || r.Triggers[0].Meshes[0].Tris[0] != [3]int32{2, 1, 0} {
		t.Errorf("triggers %+v", r.Triggers)
	}
}

func TestReadEmpty(t *testing.T) {
	if _, err := Read(bytes.NewReader(nil)); err == nil {
		t.Error("no error for empty input")
	}
}

func TestReadTruncated(t *testing.T) {
	data := room(true)
	for n := range data {
		if _, err := Read(bytes.NewReader(data[:n])); err == nil {
			t.Fatalf("no error at length %d", n)
		}
	}
}

func TestReadHugeCount(t *testing.T) {
	b := (&builder{}).put("RoomMesh", i(1), uint8(0), uint8(0), i(0x7fffffff))
	if _, err := Read(bytes.NewReader(b.Bytes())); err == nil {
		t.Error("no error for huge count")
	}
}

func TestReadIndexOutOfRange(t *testing.T) {
	b := (&builder{}).put("RoomMesh", i(0, 1, 0, 1, 0, 1, 2), i(0))
	if _, err := Read(bytes.NewReader(b.Bytes())); err == nil {
		t.Error("no error for triangle without vertices")
	}
}

func TestReadOriginals(t *testing.T) {
	dir := os.Getenv("SCPCB_DIR")
	if dir == "" {
		t.Skip("SCPCB_DIR not set")
	}
	files, _ := filepath.Glob(filepath.Join(dir, "GFX/map/*.rmesh"))
	good := 0
	for _, path := range files {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		r, err := Read(bytes.NewReader(data))
		name := filepath.Base(path)
		if name == "room2.rmesh" {
			if err == nil {
				t.Error("empty room2.rmesh accepted")
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		good++
		if name == "173_opt.rmesh" {
			v, n := 0, 0
			for _, m := range r.Meshes {
				v, n = v+len(m.Verts), n+len(m.Tris)
			}
			got := [5]int{v, n, len(r.Entities.Models), len(r.Entities.Lights), len(r.Triggers)}
			if got != [5]int{24310, 12670, 47, 9, 3} {
				t.Errorf("173_opt %v", got)
			}
		}
	}
	if good != 111 {
		t.Errorf("read %d rooms, want 111", good)
	}
}
