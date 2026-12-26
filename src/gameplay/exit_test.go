package gameplay

import (
	"testing"

	"kaijuengine.com/box3d"
	"kaijuengine.com/matrix"
)

func TestExitTurnsWithTheRoom(t *testing.T) {
	x := Exit{Size: matrix.NewVec3(10, 4, 2)}
	at := vec(100, 40, 50)
	for name, c := range map[string]struct {
		yaw    float64
		x, y   float32
		z      float32
		inside bool
	}{
		"along":        {0, 104, 40, 50, true},
		"across":       {0, 100, 40, 54, false},
		"turned along": {90, 100, 40, 54, true},
		"turned":       {90, 104, 40, 50, false},
		"above":        {0, 100, 43, 50, false},
	} {
		if got := x.inside(at, c.yaw, vec(c.x, c.y, c.z)); got != c.inside {
			t.Errorf("%s: %v", name, got)
		}
	}
}

func TestEscape(t *testing.T) {
	world := meshWorld(t, []box3d.Vec3{vec(-20, 0, -20), vec(-20, 0, 20), vec(20, 0, 20), vec(20, 0, -20)}, []int32{0, 1, 2, 0, 2, 3})
	p := newPlayerState(vec(0, .3, 0), 0, func() float64 { return .5 })
	p.tick(world, 1, controls{})
	if p.won() || p.Escaped() != "" {
		t.Error("not out yet")
	}
	p.escape = &escape{"Tor A", 4, 2}
	p.tick(world, 1, controls{})
	if p.won() || p.Darkness() != p.Blink.Darkness() {
		t.Error("the end must leave time to look around")
	}
	p.tick(world, 2, controls{})
	if d := p.Darkness(); p.won() || d < .49 {
		t.Errorf("should be half dark: %v", d)
	}
	p.tick(world, 1.1, controls{})
	if !p.won() || p.Darkness() != 1 {
		t.Error("the game is won")
	}
	p.Die(neckText)
	if p.Dead {
		t.Error("nothing kills a player who is out")
	}
	if p.Played < 5 || p.Played > 5.2 {
		t.Errorf("played %v s", p.Played)
	}
}

func TestPlayTime(t *testing.T) {
	for s, want := range map[float64]string{0: "0:00", 63.9: "1:03", 3723: "1:02:03"} {
		if got := playTime(s); got != want {
			t.Errorf("%v: %s", s, got)
		}
	}
}
