package gameplay

import (
	"kaijuengine.com/box3d"
)

// route is a way along points, measured in metres from the first.
type route struct {
	points []box3d.Vec3
	starts []float32 // where each point lies
}

func newRoute(points []box3d.Vec3) route {
	r := route{points: points, starts: make([]float32, len(points))}
	for i := 1; i < len(points); i++ {
		r.starts[i] = r.starts[i-1] + box3d.Length(box3d.Sub(points[i], points[i-1]))
	}
	return r
}

func (r route) length() float32 {
	if len(r.starts) == 0 {
		return 0
	}
	return r.starts[len(r.starts)-1]
}

// at gives the point after some metres.
func (r route) at(metres float32) box3d.Vec3 {
	for i := 1; i < len(r.points); i++ {
		if metres < r.starts[i] {
			part := max(0, metres-r.starts[i-1]) / (r.starts[i] - r.starts[i-1])
			return box3d.Add(r.points[i-1], box3d.MulSV(part, box3d.Sub(r.points[i], r.points[i-1])))
		}
	}
	return r.points[len(r.points)-1]
}

// nearest tells after how many metres the way comes closest to a place. The
// height does not count.
func (r route) nearest(p box3d.Vec3) (metres float32) {
	best := float32(1e9)
	for i := 1; i < len(r.points); i++ {
		a, way := r.points[i-1], box3d.Sub(r.points[i], r.points[i-1])
		from := box3d.Sub(p, a)
		way.Y, from.Y = 0, 0
		long := box3d.Dot(way, way)
		if long == 0 {
			continue
		}
		part := max(0, min(1, box3d.Dot(from, way)/long))
		if off := box3d.Length(box3d.Sub(from, box3d.MulSV(part, way))); off < best {
			best, metres = off, r.starts[i-1]+part*(r.starts[i]-r.starts[i-1])
		}
	}
	return metres
}

// escort leads the player along a route: one guard walks ahead and waits when
// the player falls behind, the other follows.
type escort struct {
	route       route
	ahead, rear float32 // metres along the route
	waiting     bool
}

// step moves both guards. It needs the place of the player on the route.
func (e *escort) step(player, gap, speed, dt float32) {
	if e.waiting {
		e.waiting = e.ahead-player > gap*.7
	} else {
		e.waiting = e.ahead-player > gap
	}
	if !e.waiting {
		e.ahead = min(e.ahead+speed*dt, e.route.length())
	}
	if e.rear < player-rearGap {
		e.rear += min(speed*1.3*dt, player-rearGap-e.rear)
	}
}

// rearGap is how far the second guard stays behind the player, in metres.
const rearGap = 1.7

func (e *escort) arrived() bool { return e.ahead >= e.route.length() }
