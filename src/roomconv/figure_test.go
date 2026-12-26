package roomconv

import (
	"math"
	"os"
	"path/filepath"
	"testing"

	"game/b3d"
)

// The parts split makes must put a vertex where the matrices of the original
// would, only mirrored.
func TestSplitKeepsPlace(t *testing.T) {
	dir := os.Getenv("SCPCB_DIR")
	if dir == "" {
		t.Skip("SCPCB_DIR is not set")
	}
	for _, name := range []string{"guard.b3d", "classd.b3d"} {
		data, err := os.ReadFile(filepath.Join(dir, "GFX", "npcs", name))
		if err != nil {
			t.Fatal(err)
		}
		f, err := b3d.ReadFigure(data)
		if err != nil {
			t.Fatal(name, err)
		}
		for _, frame := range []float32{3, 100, 250, 400} {
			for i, p := range f.Pose(frame) {
				v := [3]float32{.3, -.7, .5}
				var want, got [3]float64
				for k := range 3 {
					want[k] = float64(p.Pos[k] + v[0]*p.Axes[0][k] + v[1]*p.Axes[1][k] + v[2]*p.Axes[2][k])
				}
				want[2] = -want[2]
				pos, q, s := mirrored(p, 1).split()
				u := [3]float64{float64(v[0] * s[0]), float64(v[1] * s[1]), float64(-v[2] * s[2])}
				x, y, z, w := float64(q[0]), float64(q[1]), float64(q[2]), float64(q[3])
				got[0] = (1-2*(y*y+z*z))*u[0] + 2*(x*y-w*z)*u[1] + 2*(x*z+w*y)*u[2] + float64(pos[0])
				got[1] = 2*(x*y+w*z)*u[0] + (1-2*(x*x+z*z))*u[1] + 2*(y*z-w*x)*u[2] + float64(pos[1])
				got[2] = 2*(x*z-w*y)*u[0] + 2*(y*z+w*x)*u[1] + (1-2*(x*x+y*y))*u[2] + float64(pos[2])
				for k := range 3 {
					if math.Abs(got[k]-want[k]) > .01 {
						t.Fatalf("%s frame %v bone %s: %v instead of %v", name, frame, f.Bones[i].Name, got, want)
					}
				}
			}
		}
	}
}

func TestInverse(t *testing.T) {
	m := mirrored(b3d.Place{Axes: [3][3]float32{{0, 2, 0}, {-2, 0, 0}, {0, 0, 2}}, Pos: [3]float32{1, 2, 3}}, .5)
	inv, err := m.inverse()
	if err != nil {
		t.Fatal(err)
	}
	p := [3]float64{}
	for k := range 3 { // the point one step along the first axis
		p[k] = m.pos[k] + m.axes[0][k]
	}
	for i, want := range []float64{1, 0, 0} {
		got := float64(inv[12+i])
		for k := range 3 {
			got += float64(inv[4*k+i]) * p[k]
		}
		if math.Abs(got-want) > 1e-5 {
			t.Fatalf("part %d is %v", i, got)
		}
	}
}
