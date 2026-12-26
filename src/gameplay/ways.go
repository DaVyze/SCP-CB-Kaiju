package gameplay

import (
	"container/heap"
	"math"
	"time"

	"kaijuengine.com/box3d"
	"kaijuengine.com/engine"
	"kaijuengine.com/matrix"
)

// Waypoint marks a place where SCP-173 can walk. Ways lead to all other
// waypoints and doors around that it can reach in a straight line.
//
//kaiju:component game.Waypoint
type Waypoint struct {
	Appear bool `default:"true" tip:"SCP-173 may move up to this place while nobody can see it."`
}

type placedWaypoint struct {
	pos    box3d.Vec3
	appear bool
}

var waypoints = map[*engine.Host][]placedWaypoint{}

func (w *Waypoint) Start(ctx engine.Context) {
	host := ctx.Host
	waypoints[host] = append(waypoints[host], placedWaypoint{engine.PhysicsVector(ctx.Entity.Transform.WorldPosition()), w.Appear})
	ctx.Entity.OnDestroy.Add(func() { delete(waypoints, host) })
}

const (
	bodyHeight = bodyHalf + bodyRadius // of the centre above the floor
	maxLink    = 13                    // metres between two places
	maxSlope   = 9                     // the same on stairs
	doorCost   = 4                     // metres a shut door is worth
)

// wayNet is the net of all places SCP-173 can walk to. The links of a place
// are found by walking there, once somebody asks for them.
type wayNet struct {
	world box3d.WorldId
	doors []*DoorState
	nodes []wayNode
	next  int // first place prepare has not finished
}

type wayNode struct {
	pos    box3d.Vec3 // centre of the body
	appear bool
	links  []wayLink
	next   int // first other place it has not looked at
}

type wayLink struct {
	to   int
	cost float32
	door *DoorState // nil if there is none on the way
}

// passable tells whether SCP-173 can get through a door, opening it if needed. It has no key card.
func (l wayLink) passable() bool {
	return l.door == nil || l.door.Open || !l.door.Locked && l.door.Card == 0 && l.door.call == nil
}

func newWayNet(world box3d.WorldId, points []placedWaypoint, doors []*DoorState) *wayNet {
	n := &wayNet{world: world, doors: doors}
	for _, p := range points {
		if at, ok := n.floor(p.pos); ok {
			n.nodes = append(n.nodes, wayNode{pos: at, appear: p.appear})
		}
	}
	for _, d := range doors {
		side := engine.PhysicsVector(d.depth.Scale(matrix.Float(d.halfDepth + 2*bodyRadius)))
		middle := box3d.Add(engine.PhysicsVector(d.Pos), box3d.Vec3{Y: bodyHeight})
		a, okA := n.floor(box3d.Add(middle, side))
		b, okB := n.floor(box3d.Sub(middle, side))
		if !okA || !okB {
			continue
		}
		i, cost := len(n.nodes), box3d.Length(box3d.Sub(a, b))
		n.nodes = append(n.nodes, wayNode{pos: a, links: []wayLink{{i + 1, cost, d}}}, wayNode{pos: b, links: []wayLink{{i, cost, d}}})
	}
	return n
}

// floor puts a place on the ground below it.
func (n *wayNet) floor(p box3d.Vec3) (box3d.Vec3, bool) {
	hit := box3d.WorldCastRayClosest(n.world, box3d.Add(p, box3d.Vec3{Y: .1}), box3d.Vec3{Y: -2}, box3d.DefaultQueryFilter())
	if !hit.Hit || hit.Normal.Y < floorNormal {
		return p, false
	}
	return box3d.Vec3{X: p.X, Y: hit.Point.Y + bodyHeight + .005, Z: p.Z}, true
}

// prepare finds links for some time. No picture has to wait for all of them.
func (n *wayNet) prepare(budget time.Duration) {
	for end := time.Now().Add(budget); n.next < len(n.nodes); {
		if n.look(n.next) {
			n.next++
		}
		if time.Now().After(end) {
			return
		}
	}
}

func (n *wayNet) links(i int) []wayLink {
	for !n.look(i) {
	}
	return n.nodes[i].links
}

// look tries one more way from a place. It returns true when there are no more.
func (n *wayNet) look(i int) bool {
	node := &n.nodes[i]
	for ; node.next < len(n.nodes); node.next++ {
		j := node.next
		other := &n.nodes[j]
		way := box3d.Sub(other.pos, node.pos)
		length := box3d.Length(way)
		// The other place may have looked here before, the pair of a door is linked.
		if i == j || length > maxLink || other.next > i || len(node.links) > 0 && node.links[0].door != nil && node.links[0].to == j {
			continue
		}
		rise := float32(math.Abs(float64(way.Y)))
		if rise > .8*length || rise >= .1 && length > maxSlope {
			continue
		}
		node.next++
		if rise < .1 {
			if n.level(node.pos, other.pos) {
				node.links = append(node.links, wayLink{to: j, cost: length})
				other.links = append(other.links, wayLink{to: i, cost: length})
			}
			return false
		}
		if n.walkable(node.pos, other.pos) {
			node.links = append(node.links, wayLink{to: j, cost: length})
		}
		if n.walkable(other.pos, node.pos) {
			other.links = append(other.links, wayLink{to: i, cost: length})
		}
		return false
	}
	return true
}

// level tells whether a straight way on one floor is free.
func (n *wayNet) level(a, b box3d.Vec3) bool {
	if n.throughDoor(a, b) {
		return false
	}
	way, up := box3d.Sub(b, a), box3d.Vec3{Y: .1}
	filter := box3d.DefaultQueryFilter()
	if !n.clear(a, b) || box3d.WorldCastMover(n.world, box3d.Add(a, up), &body, way, filter, nil, nil) < 1 {
		return false
	}
	const every = .4
	steps := int(box3d.Length(way) / every)
	for s := 1; s <= steps; s++ {
		at := box3d.Add(a, box3d.MulSV(float32(s)/float32(steps+1), way))
		if !box3d.WorldCastRayClosest(n.world, at, box3d.Vec3{Y: -bodyHeight - maxClimb}, filter).Hit {
			return false
		}
	}
	return true
}

func (n *wayNet) clear(a, b box3d.Vec3) bool {
	return !box3d.WorldCastRayClosest(n.world, a, box3d.Sub(b, a), box3d.DefaultQueryFilter()).Hit
}

// walkable goes from a to b in a straight line, without passing a door.
func (n *wayNet) walkable(a, b box3d.Vec3) bool {
	up := box3d.Vec3{Y: .5}
	if !n.clear(box3d.Add(a, up), box3d.Add(b, up)) || n.throughDoor(a, b) {
		return false
	}
	at := a
	for range int(box3d.Length(box3d.Sub(b, a))/maxStep) + 5 {
		way := box3d.Vec3{X: b.X - at.X, Z: b.Z - at.Z}
		left := box3d.Length(way)
		if left < .12 {
			return math.Abs(float64(at.Y-b.Y)) < .25
		}
		step := box3d.MulSV(min(maxStep, left)/left, way)
		step.Y = -.06
		next, _ := Move(n.world, at, step)
		gone := box3d.Vec3{X: next.X - at.X, Z: next.Z - at.Z}
		if box3d.Dot(gone, way) < .2*maxStep*left && left > 2*maxStep {
			return false
		}
		at = next
	}
	return false
}

func (n *wayNet) throughDoor(a, b box3d.Vec3) bool {
	for _, d := range n.doors {
		pos, depth, across := engine.PhysicsVector(d.Pos), engine.PhysicsVector(d.depth), engine.PhysicsVector(d.across)
		from, to := box3d.Sub(a, pos), box3d.Sub(b, pos)
		if max(from.Y, to.Y) < -.5 || min(from.Y, to.Y) > doorHeight {
			continue
		}
		za, zb := box3d.Dot(from, depth), box3d.Dot(to, depth)
		if za*zb >= 0 {
			continue
		}
		t := za / (za - zb)
		at := box3d.Add(from, box3d.MulSV(t, box3d.Sub(to, from)))
		if math.Abs(float64(box3d.Dot(at, across))) < d.halfWidth+bodyRadius {
			return true
		}
	}
	return false
}

// near finds the place from which a position can be walked to, or -1.
func (n *wayNet) near(p box3d.Vec3) int {
	best, bestLength := -1, float32(8)
	for i, node := range n.nodes {
		length := box3d.Length(box3d.Sub(node.pos, p))
		if length < bestLength && n.clear(p, node.pos) && !n.throughDoor(p, node.pos) {
			best, bestLength = i, length
		}
	}
	return best
}

type wayStep struct {
	node int
	cost float32
}
type wayQueue []wayStep

func (q wayQueue) Len() int           { return len(q) }
func (q wayQueue) Less(a, b int) bool { return q[a].cost < q[b].cost }
func (q wayQueue) Swap(a, b int)      { q[a], q[b] = q[b], q[a] }
func (q *wayQueue) Push(x any)        { *q = append(*q, x.(wayStep)) }
func (q *wayQueue) Pop() any {
	last := (*q)[len(*q)-1]
	*q = (*q)[:len(*q)-1]
	return last
}

// spread gives the length of the way from a place to all others within reach,
// and the place before each of them. It stops at goal, -1 for none.
func (n *wayNet) spread(from, goal int, most float32) (length map[int]float32, before map[int]int) {
	length, before = map[int]float32{from: 0}, map[int]int{}
	done := map[int]bool{}
	q := &wayQueue{{from, 0}}
	for q.Len() > 0 {
		s := heap.Pop(q).(wayStep)
		if done[s.node] {
			continue
		}
		done[s.node] = true
		if s.node == goal {
			break
		}
		for _, l := range n.links(s.node) {
			if !l.passable() {
				continue
			}
			cost := s.cost + l.cost
			if l.door != nil && !l.door.Open {
				cost += doorCost
			}
			if old, seen := length[l.to]; cost <= most && (!seen || cost < old) {
				length[l.to], before[l.to] = cost, s.node
				heap.Push(q, wayStep{l.to, cost})
			}
		}
	}
	return length, before
}

// path gives the places from one to another, without the first. It is empty if
// there is no way.
func (n *wayNet) path(from, to int) (out []int) {
	if from < 0 || to < 0 {
		return nil
	}
	_, before := n.spread(from, to, 200)
	for at := to; at != from; {
		out = append([]int{at}, out...)
		b, ok := before[at]
		if !ok {
			return nil
		}
		at = b
	}
	return out
}

// doorBetween gives the door between two linked places, or nil.
func (n *wayNet) doorBetween(a, b int) *DoorState {
	for _, l := range n.links(a) {
		if l.to == b {
			return l.door
		}
	}
	return nil
}
