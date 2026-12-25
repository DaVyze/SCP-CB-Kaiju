package roomconv

import (
	"math"
	"os"
	"path/filepath"
	"testing"
)

// The sizes come from CreateDoor in Main.bb, in units of 1/256 metre.
func TestDoorSizes(t *testing.T) {
	src := os.Getenv("SCPCB_DIR")
	if src == "" {
		t.Skip("SCPCB_DIR not set")
	}
	d, err := ConvertDoor(filepath.Join(src, "GFX", "map"), "")
	if err != nil {
		t.Fatal(err)
	}
	near := func(what string, got, want float32) {
		if math.Abs(float64(got-want)) > .002 {
			t.Errorf("%s: %v, want %v", what, got, want)
		}
	}
	lo, hi := d.Leaf.Bounds()
	near("leaf width", hi[0]-lo[0], 204./256)
	near("leaf height", hi[1]-lo[1], 312./256)
	near("leaf depth", hi[2]-lo[2], 16./256)
	near("leaf bottom", lo[1], 0)
	lo, hi = d.Frame.Bounds()
	near("frame width", hi[0]-lo[0], 192./256)
	near("frame height", hi[1]-lo[1], 320./256)
	lo, hi = d.Button.Bounds()
	near("button back", lo[2], 0)
	near("button front", hi[2], 1.6878*.03)
	lo, hi = d.ElevatorLeaf.Bounds()
	if w, h := hi[0]-lo[0], hi[1]-lo[1]; w < .3 || w > 1 || h < 1.1 || h > 1.4 || lo[1] < -.05 {
		t.Errorf("elevator leaf from %v to %v", lo, hi)
	}
	for name, m := range map[string]Model{"leaf": d.Leaf, "frame": d.Frame, "button": d.Button, "card_reader": d.CardReader} {
		if len(m.Warnings) > 0 {
			t.Errorf("%s: %v", name, m.Warnings)
		}
		doc, _ := parse(t, m.GLB)
		if want := map[string]int{"leaf": 1, "frame": 2, "button": 1, "card_reader": 1}[name]; len(doc.Nodes) != want || len(doc.Images) != want {
			t.Errorf("%s: %d nodes, %d images", name, len(doc.Nodes), len(doc.Images))
		}
	}
}
