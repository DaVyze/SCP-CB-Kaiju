package roomconv

import (
	"bytes"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"game/rmesh"
)

func originalDir(t *testing.T) string {
	t.Helper()
	dir := os.Getenv("SCPCB_DIR")
	if dir == "" {
		t.Skip("SCPCB_DIR not set")
	}
	return filepath.Join(dir, "GFX/map")
}

func hangingLamps(r *Result) (at [][3]float32) {
	for _, m := range r.Data.Models {
		if m.File == lampFile {
			at = append(at, m.Pos)
		}
	}
	return at
}

func TestLampsBecomeProps(t *testing.T) {
	dir := originalDir(t)
	for name, want := range map[string]struct {
		lamps    int
		y        float64
		fixtures bool // lights in the ceiling that no lamp replaces
	}{
		"room2_opt": {3, 2.42, false}, "room3_opt": {3, 2.92, true}, "room2C_opt": {3, 2.42, false},
		"endroom_opt": {3, 2.42, false}, "173_opt": {8, 0, true},
	} {
		data, err := os.ReadFile(filepath.Join(dir, name+".rmesh"))
		if err != nil {
			t.Fatal(err)
		}
		room, err := rmesh.Read(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		r, err := Convert(room, dir)
		if err != nil {
			t.Fatal(err)
		}
		lamps := hangingLamps(r)
		if len(lamps) != want.lamps {
			t.Errorf("%s: %d lamps at %v, want %d", name, len(lamps), lamps, want.lamps)
		}
		for _, p := range lamps {
			if want.y > 0 && math.Abs(float64(p[1])-want.y) > .01 {
				t.Errorf("%s: lamp at %v, want height %v", name, p, want.y)
			}
		}
		if bytes.Contains(r.Visual, []byte("office_lamps")) {
			t.Errorf("%s: the room still contains lamps", name)
		}
		if got := bytes.Contains(r.Visual, []byte(`_misc"`)); name != "173_opt" && got != want.fixtures {
			t.Errorf("%s: ceiling lights left: %v", name, got)
		}
	}
}

func TestLampHasBulbAndVisibleCable(t *testing.T) {
	dir := originalDir(t)
	m, err := ConvertProp(filepath.Join(dir, "Props"), lampFile, 1, filepath.Join(dir, "Props"), dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"office_lamps", "_lampbulb", "_lampcable"} {
		if !bytes.Contains(m.GLB, []byte(name)) {
			t.Errorf("no part %s", name)
		}
	}
}

func TestSplitFindsConnectedParts(t *testing.T) {
	// Two triangles share an edge through copied vertices, the third is apart.
	pos := [][3]float32{{0, 0, 0}, {1, 0, 0}, {0, 1, 0}, {1, 0, 0}, {0, 1, 0}, {1, 1, 0}, {5, 0, 0}, {6, 0, 0}, {5, 1, 0}}
	parts := split(pos, [][3]int32{{0, 1, 2}, {6, 7, 8}, {3, 4, 5}})
	var sizes []int
	for _, p := range parts {
		sizes = append(sizes, len(p))
	}
	slices.Sort(sizes)
	if !slices.Equal(sizes, []int{1, 2}) {
		t.Errorf("parts of %v triangles, want 1 and 2", sizes)
	}
}

// The last two downlights in the cell block are further from a shade
// than in the other corridors. The cell and the tunnel still need theirs.
func TestIntroCeilingLights(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(originalDir(t), "173bright_opt.rmesh"))
	if err != nil {
		t.Fatal(err)
	}
	room, err := rmesh.Read(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	var cell, tunnel int
	for _, m := range room.Meshes {
		if m.Tex[1].Name != "misc.jpg" {
			continue
		}
		pos := convertPoints(positions(m))
		tris := withoutCeilingLights(pos, convertTris(m.Tris), placement(room).Models)
		for _, part := range split(pos, tris) {
			lo, hi := corners(pos, part)
			if lo[0] > -10 || lo[1] < 1 {
				continue
			}
			switch {
			case hi[2] < -2:
				t.Errorf("redundant fixture in the cell block at %v", lo)
			case hi[2] < 0:
				cell++
			default:
				tunnel++
			}
		}
	}
	if cell != 1 || tunnel != 3 {
		t.Errorf("cell %d, tunnel %d, want 1 and 3", cell, tunnel)
	}
}
