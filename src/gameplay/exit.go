package gameplay

import (
	"fmt"
	"math"

	"kaijuengine.com/box3d"
	"kaijuengine.com/engine"
	"kaijuengine.com/matrix"
)

// Exit is a way out of the facility. A living player who comes into its box has
// won. They can look around a little longer, then the picture fades and the menu
// shows the page for it.
//
//kaiju:component game.Exit
type Exit struct {
	Gate    string      `tip:"Name of the way out, as the page at the end shows it."`
	Size    matrix.Vec3 `default:"10,6,10" tip:"The box around this object, in metres. It turns with the room."`
	Seconds float32     `default:"7" tip:"Time from coming in to the end of the game."`
	Fade    float32     `default:"2.5" tip:"How long of that the picture fades to black, in seconds."`
}

// escape is a won game.
type escape struct {
	gate       string
	left, fade float64 // seconds until the end and of fading
}

func (x *Exit) Update(ctx engine.Context, _ matrix.Float) {
	player := Active(ctx.Host)
	if player == nil || player.Dead || player.escape != nil {
		return
	}
	t := &ctx.Entity.Transform
	if x.inside(engine.PhysicsVector(t.WorldPosition()), float64(t.WorldRotation().Y()), player.Pos) {
		player.escape = &escape{x.Gate, float64(x.Seconds), float64(x.Fade)}
	}
}

func (x *Exit) inside(at box3d.Vec3, yaw float64, p box3d.Vec3) bool {
	d := box3d.Sub(p, at)
	sin, cos := math.Sincos(yaw * math.Pi / 180)
	right, back := float64(d.X)*cos-float64(d.Z)*sin, float64(d.X)*sin+float64(d.Z)*cos
	return math.Abs(right) < float64(x.Size.X())/2 && math.Abs(float64(d.Y)) < float64(x.Size.Y())/2 && math.Abs(back) < float64(x.Size.Z())/2
}

// Escaped names the way out the player took, or is empty.
func (s *PlayerState) Escaped() string {
	if s.escape == nil {
		return ""
	}
	return s.escape.gate
}

// won tells whether the game is over because the player escaped.
func (s *PlayerState) won() bool { return s.escape != nil && s.escape.left <= 0 }

// Darkness of the picture, from 0 to 1, because of the eyes,
// the opening or the end.
func (s *PlayerState) Darkness() float64 {
	return max(s.Blink.Darkness(), s.ending(), s.dim, min(1, s.wake/wakeFade))
}

// ending goes from 0 to 1 while the picture of a won game fades.
func (s *PlayerState) ending() float64 {
	if e := s.escape; e != nil {
		return min(max(1-e.left/max(e.fade, .01), 0), 1)
	}
	return 0
}

// playTime writes seconds like 1:02:03 or 2:03.
func playTime(seconds float64) string {
	s := int(seconds)
	if s >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", s/3600, s/60%60, s%60)
	}
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}
