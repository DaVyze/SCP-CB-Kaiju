package roomconv

import (
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"kaijuengine.com/matrix"
)

// blitz turns a vector like Blitz3D: roll, pitch, then yaw, left-handed.
func blitz(rot [3]float32, v [3]float64) [3]float64 {
	turn := func(deg float32, a, b *float64) {
		s, c := math.Sincos(float64(deg) * math.Pi / 180)
		*a, *b = *a*c-*b*s, *a*s+*b*c
	}
	turn(rot[2], &v[0], &v[1])
	turn(rot[0], &v[1], &v[2])
	turn(rot[1], &v[0], &v[2])
	return v
}

func TestRotationMatchesTheOriginal(t *testing.T) {
	for _, rot := range [][3]float32{
		{}, {0, 90, 0}, {0, -90, 0}, {0, 179.99997, 0}, {0, 30, 0}, {-90, 0, 128.6598}, {75, 30, 180}, {0, 90, 15}, {20, -110, 40},
	} {
		m := matrix.Mat4Identity()
		m.Rotate(matrix.Vec3(euler(rot)))
		for _, v := range [][3]float64{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}, {1, 2, 3}} {
			b := blitz(rot, v)
			got := m.TransformPoint(matrix.NewVec3(matrix.Float(v[0]), matrix.Float(v[1]), matrix.Float(-v[2])))
			want := matrix.NewVec3(matrix.Float(b[0]), matrix.Float(b[1]), matrix.Float(-b[2]))
			if got.Subtract(want).Length() > .01 {
				t.Errorf("%v turns %v to %v, want %v", rot, v, got, want)
			}
		}
	}
}

func TestConvertProps(t *testing.T) {
	src := os.Getenv("SCPCB_DIR")
	if src == "" {
		t.Skip("SCPCB_DIR not set")
	}
	dir := filepath.Join(src, "GFX", "map", "Props")
	for _, name := range []string{"lamp1.x", "lamp2.x", "crate1.x", "crate2.x", "crate3.x", "cabinet_a.x", "cabinet_b.x",
		"boxfile_a.x", "boxfile_b.x", "keyboard.x", "monitor.x", "officeseat_a.x"} {
		m, err := ConvertProp(dir, name, 1, dir)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		lo, hi := m.Bounds()
		if len(m.Warnings) > 0 || hi[0]-lo[0] > 2 || hi[1]-lo[1] < .001 {
			t.Errorf("%s: %v to %v, %v", name, lo, hi, m.Warnings)
		}
	}
}

// Kaiju collides only with the first mesh of a model.
func TestPropCollisionHasAllParts(t *testing.T) {
	src := os.Getenv("SCPCB_DIR")
	if src == "" {
		t.Skip("SCPCB_DIR not set")
	}
	dir := filepath.Join(src, "GFX", "map")
	m, err := ConvertProp(dir, "gateatunnel.b3d", 1, dir)
	if err != nil {
		t.Fatal(err)
	}
	count := func(d doc) (n int) {
		for _, m := range d.Meshes {
			n += d.Accessors[m.Primitives[0].Indices].Count
		}
		return n
	}
	visual, _ := parse(t, m.GLB)
	solid, _ := parse(t, m.Collision)
	if len(visual.Meshes) < 2 || len(solid.Meshes) != 1 || count(solid) != count(visual) {
		t.Errorf("%d meshes with %d corners became %d meshes with %d", len(visual.Meshes), count(visual), len(solid.Meshes), count(solid))
	}
}

func TestWrongNormalsAreReplaced(t *testing.T) {
	pos := [][3]float32{{0, 0, 0}, {0, 0, 1}, {1, 0, 0}} // faces up
	tris := [][3]int32{{0, 1, 2}}
	up, tilted := [3]float32{0, 1, 0}, unit([3]float64{1, 1, 0})
	for _, c := range [][2][][3]float32{
		{{tilted, tilted, tilted}, {tilted, tilted, tilted}},
		{{{0, -1, 0}, {0, -1, 0}, tilted}, {up, up, up}},
	} {
		if got := trustedNormals(pos, tris, c[0]); !slices.Equal(got, c[1]) {
			t.Errorf("%v became %v, want %v", c[0], got, c[1])
		}
	}
}
