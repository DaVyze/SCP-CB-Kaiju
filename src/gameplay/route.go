package gameplay

import (
	"math"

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

// smooth is like at, but goes round the corners.
func (r route) smooth(metres float32) box3d.Vec3 {
	metres = max(0, min(r.length(), metres))
	round := min(.4, metres, r.length()-metres)
	return box3d.MulSV(.5, box3d.Add(r.at(metres-round), r.at(metres+round)))
}

// escort leads the player along a route: one guard walks ahead and waits when
// the player falls behind, the other follows.
type escort struct {
	route                 route
	ahead, rear           float32 // metres along the route
	aheadSpeed, rearSpeed float32
	waiting               bool
	following             bool // the guard behind walks
	chasing               bool // both go back to the player
}

// runAway is how far the player gets before the guards go after them, in metres.
const runAway = 5.5

// toward changes a place on the route by walking to another, gently at both ends.
func toward(at, speed *float32, to, most, dt float32) {
	want := max(-most, min(most, (to-*at)*2.5))
	*speed = max(*speed-startUp*dt, min(*speed+startUp*dt, want))
	*at += *speed * dt
}

// chase sends both guards to the player, whoever is in front. They keep their
// order, because the way is too narrow to pass each other.
func (e *escort) chase(player, speed, dt float32) {
	ahead, rear := e.ahead, e.rear
	if player > e.ahead {
		ahead = max(ahead, player-chaseGap)
		rear = max(rear, e.ahead-chaseGap)
	} else {
		if player > e.rear {
			rear = max(rear, player-rearGap)
		} else {
			rear = min(rear, player+chaseGap)
		}
		ahead = min(ahead, max(player, e.rear)+chaseGap)
	}
	toward(&e.ahead, &e.aheadSpeed, min(ahead, e.route.length()), speed, dt)
	toward(&e.rear, &e.rearSpeed, rear, speed, dt)
}

// chaseGap is how close the guards come to the player and to each other, in metres.
const chaseGap = 1.5

// step moves both guards. It needs the place of the player on the route.
func (e *escort) step(player, gap, speed, hurry, dt float32) {
	if behind := e.ahead - player; behind > runAway {
		e.chasing = true
	} else if behind < gap*.7 || max(player, e.rear)+chaseGap+.1 > e.ahead {
		e.chasing = false
	}
	if e.chasing {
		e.waiting, e.following = true, false
		e.chase(player, hurry, dt)
		return
	}
	if e.waiting {
		e.waiting = e.ahead-player > gap*.7
	} else {
		e.waiting = e.ahead-player > gap
	}
	left := e.route.length() - e.ahead
	want := min(speed, float32(math.Sqrt(float64(2*startUp*max(left, 0))))+.05)
	if e.waiting {
		want = 0
	}
	e.aheadSpeed = max(min(want, e.aheadSpeed+startUp*dt), e.aheadSpeed-startUp*dt)
	e.ahead = min(e.ahead+e.aheadSpeed*dt, e.route.length())

	// The guard behind starts late and then keeps going, instead of stopping
	// whenever the player gets a bit slower.
	room := player - rearGap - e.rear
	if e.following {
		e.following = room > .03
	} else {
		e.following = room > .6
	}
	want = 0
	if e.following {
		want = min(speed*1.4, room*2.5)
	}
	e.rearSpeed = max(min(want, e.rearSpeed+startUp*dt), min(0, e.rearSpeed+startUp*dt))
	e.rear += e.rearSpeed * dt
}

// rearGap is how far the second guard stays behind the player, in metres.
const rearGap = 1.7

func (e *escort) arrived() bool { return e.ahead >= e.route.length() }
