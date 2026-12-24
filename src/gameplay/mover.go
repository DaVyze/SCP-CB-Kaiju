// Package gameplay connects the game rules to Kaiju.
package gameplay

import (
	"math"

	"kaijuengine.com/box3d"
)

const (
	bodyRadius  = 0.15 // the original uses an ellipsoid of 0.15 by 0.30
	bodyHalf    = 0.15 // distance of the capsule ends from the centre
	maxStep     = 0.1  // below the radius, so no step can skip a wall
	floorNormal = 0.7  // steeper surfaces do not count as ground
	groundProbe = 0.02
)

var body = box3d.Capsule{
	Center1: box3d.Vec3{Y: -bodyHalf},
	Center2: box3d.Vec3{Y: bodyHalf},
	Radius:  bodyRadius,
}

// Move slides the player's capsule through the world and reports whether it
// stands on something. pos is the centre of the capsule.
func Move(world box3d.WorldId, pos, delta box3d.Vec3) (newPos box3d.Vec3, onGround bool) {
	steps := max(int(math.Ceil(float64(box3d.Length(delta)/maxStep))), 1)
	part := box3d.MulSV(1/float32(steps), delta)
	for range steps {
		pos = slide(world, pos, part)
	}
	for _, p := range touching(world, box3d.Sub(pos, box3d.Vec3{Y: groundProbe})) {
		if p.Plane.Normal.Y > floorNormal {
			return pos, true
		}
	}
	return pos, false
}

func slide(world box3d.WorldId, pos, delta box3d.Vec3) box3d.Vec3 {
	target := box3d.Add(pos, delta)
	for range 5 {
		want := box3d.SolvePlanes(box3d.Sub(target, pos), touching(world, pos)).Delta
		fraction := box3d.WorldCastMover(world, pos, &body, want, box3d.DefaultQueryFilter(), nil, nil)
		moved := box3d.MulSV(fraction, want)
		pos = box3d.Add(pos, moved)
		if box3d.Length(moved) < 0.001 {
			break
		}
	}
	return pos
}

func touching(world box3d.WorldId, pos box3d.Vec3) []box3d.CollisionPlane {
	var planes []box3d.CollisionPlane
	box3d.WorldCollideMover(world, pos, &body, box3d.DefaultQueryFilter(),
		func(_ box3d.ShapeId, found []box3d.PlaneResult, _ any) bool {
			for _, f := range found {
				planes = append(planes, box3d.CollisionPlane{Plane: f.Plane, PushLimit: math.MaxFloat32, ClipVelocity: true})
			}
			return true
		}, nil)
	return planes
}
