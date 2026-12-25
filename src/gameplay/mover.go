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
	maxClimb    = 0.15 // highest stair
	stairDepth  = 0.08 // free space a stair needs, so skirting boards do not count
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
	climbed := false
	for range steps {
		next := slide(world, pos, part)
		if up, ok := climb(world, pos, next, part); ok {
			next, climbed = up, true
		}
		pos = next
	}
	if climbed {
		return pos, true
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

// climb steps onto a stair that stopped the way from pos to next. The round
// bottom of the capsule cannot slide up there, unlike the longer ellipsoid of
// the original.
func climb(world box3d.WorldId, pos, next, delta box3d.Vec3) (box3d.Vec3, bool) {
	way := box3d.Vec3{X: delta.X, Z: delta.Z}
	length := box3d.Length(way)
	if length < 1e-4 {
		return next, false
	}
	dir := box3d.MulSV(1/length, way)
	progress := box3d.Dot(box3d.Sub(next, pos), dir)
	if progress > .9*length {
		return next, false
	}
	// Look for the top of the stair just ahead.
	filter := box3d.DefaultQueryFilter()
	feet := pos.Y - bodyHalf - bodyRadius
	from := box3d.Add(pos, box3d.MulSV(bodyRadius+.03, dir))
	from.Y = feet + maxClimb
	top := box3d.WorldCastRayClosest(world, from, box3d.Vec3{Y: -maxClimb}, filter)
	rise := top.Point.Y - feet
	if !top.Hit || top.Normal.Y < floorNormal || rise < .005 {
		return next, false
	}
	free := func(at, by box3d.Vec3) float32 {
		return box3d.WorldCastMover(world, at, &body, by, filter, nil, nil)
	}
	up := box3d.Vec3{Y: rise + .005}
	if free(pos, up) < 1 {
		return next, false
	}
	raised := box3d.Add(pos, up)
	if free(raised, box3d.MulSV(stairDepth, dir)) < 1 {
		return next, false
	}
	raised = box3d.Add(raised, way)
	down := box3d.MulSV(-1, up)
	return box3d.Add(raised, box3d.MulSV(free(raised, down), down)), true
}
