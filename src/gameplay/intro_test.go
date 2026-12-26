package gameplay

import (
	"math"
	"testing"

	"game/options"
	"kaijuengine.com/box3d"
)

func corner() route {
	return newRoute([]box3d.Vec3{{}, {X: -10}, {X: -10, Z: 5}})
}

func TestRoute(t *testing.T) {
	r := corner()
	if r.length() != 15 {
		t.Fatalf("length %v", r.length())
	}
	for _, c := range []struct {
		metres float32
		want   box3d.Vec3
	}{{-1, box3d.Vec3{}}, {4, box3d.Vec3{X: -4}}, {12, box3d.Vec3{X: -10, Z: 2}}, {99, box3d.Vec3{X: -10, Z: 5}}} {
		if got := r.at(c.metres); box3d.Length(box3d.Sub(got, c.want)) > 1e-4 {
			t.Errorf("after %v m at %v, want %v", c.metres, got, c.want)
		}
	}
	for _, c := range []struct {
		at   box3d.Vec3
		want float32
	}{{box3d.Vec3{X: 3, Y: 1}, 0}, {box3d.Vec3{X: -4, Y: .3, Z: -.8}, 4}, {box3d.Vec3{X: -9.5, Z: 3}, 13}} {
		if got := r.nearest(c.at); math.Abs(float64(got-c.want)) > 1e-4 {
			t.Errorf("%v is at %v m, want %v", c.at, got, c.want)
		}
	}
}

func TestEscortWaitsForThePlayer(t *testing.T) {
	e := escort{route: corner(), ahead: 1}
	for range 600 { // ten seconds, the player stands still
		e.step(0, 3, 1, 1./60)
	}
	if !e.waiting || e.ahead > 3.1 || e.rear != 0 {
		t.Fatalf("waiting %v, ahead %v, rear %v", e.waiting, e.ahead, e.rear)
	}
	player := float32(0)
	for range 1200 {
		player = min(player+1.2/60, 13)
		e.step(player, 3, 1, 1./60)
		if e.rear > player-rearGap+.01 && e.rear > 0 {
			t.Fatalf("the guard behind walks into the player: %v and %v", e.rear, player)
		}
	}
	if !e.arrived() || player-e.rear > rearGap+.1 {
		t.Errorf("ahead %v, rear %v, player %v", e.ahead, e.rear, player)
	}
}

// Each murder happens in the dark.
func TestMurdersAreHidden(t *testing.T) {
	for _, at := range []float64{.86, 1.55} {
		if !killDark(at) {
			t.Errorf("SCP-173 jumps in the light after %v s", at)
		}
	}
	if killDark(3) {
		t.Error("dark for too long")
	}
}

func TestOpeningIsKeptInTheSave(t *testing.T) {
	_, game, err := parseSave([]byte(`{"version":1,"seed":"5","danger":2,"intro":true}`))
	if err != nil || !game.opened() {
		t.Errorf("opened %v, error %v", game.opened(), err)
	}
	if !options.Parse([]byte(`{"danger":2}`)).Intro {
		t.Error("older options switch the opening off")
	}
}

func TestEyesOpenAfterWaking(t *testing.T) {
	p := newPlayerState(box3d.Vec3{}, 0, func() float64 { return .5 })
	p.wake = wakeSeconds
	if p.Darkness() != 1 {
		t.Error("the eyes are open at once")
	}
	if p.wake = 0; p.Darkness() != 0 {
		t.Error("the eyes stay shut")
	}
}
