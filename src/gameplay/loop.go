package gameplay

import (
	"math"

	"kaijuengine.com/engine"
	"kaijuengine.com/matrix"
)

// LoopCorridor makes a corridor endless, for SCP-970. The model repeats itself
// every Length metres along the X axis of this object. A player who leaves the
// middle piece comes back in on its other side. Doors at the same place in
// different pieces always do the same.
//
//kaiju:component game.LoopCorridor
type LoopCorridor struct {
	Length float32     `default:"4" tip:"Length of one piece, in metres."`
	Size   matrix.Vec3 `default:"12,3,2" tip:"Box around this object that holds the doors and the player."`

	doors [][]*DoorState // the same door in all pieces
	open  []bool
	ready bool
}

func (l *LoopCorridor) Start(engine.Context) {}

// local gives a world position as seen from this object.
func (l *LoopCorridor) local(t *matrix.Transform, p matrix.Vec3) (x, y, z float64) {
	d := p.Subtract(t.WorldPosition())
	along, across := worldDirection(t, matrix.NewVec3(1, 0, 0)), worldDirection(t, matrix.NewVec3(0, 0, 1))
	return float64(d.Dot(along)), float64(d.Y()), float64(d.Dot(across))
}

func (l *LoopCorridor) inside(x, y, z float64) bool {
	return math.Abs(x) < float64(l.Size.X())/2 && math.Abs(y) < float64(l.Size.Y())/2 && math.Abs(z) < float64(l.Size.Z())/2
}

// group sorts the doors by their place within a piece.
func (l *LoopCorridor) group(t *matrix.Transform, all []*DoorState) {
	length := float64(l.Length)
	var places []float64
	for _, d := range all {
		x, y, z := l.local(t, d.Pos)
		if !l.inside(x, y, z) {
			continue
		}
		place, found := math.Mod(x+10*length, length), -1
		for i, p := range places {
			if gap := math.Abs(place - p); min(gap, length-gap) < .15 {
				found = i
			}
		}
		if found < 0 {
			found = len(places)
			places, l.doors, l.open = append(places, place), append(l.doors, nil), append(l.open, d.Open)
		}
		l.doors[found] = append(l.doors[found], d)
	}
}

// follow makes all doors of a group do what one of them has started.
func (l *LoopCorridor) follow() {
	for i, group := range l.doors {
		for _, d := range group {
			if d.Open != l.open[i] {
				l.open[i] = d.Open
				break
			}
		}
		for _, d := range group {
			d.Open = l.open[i]
		}
	}
}

func (l *LoopCorridor) Update(ctx engine.Context, _ matrix.Float) {
	t := &ctx.Entity.Transform
	if !l.ready {
		l.ready = true
		l.group(t, Doors(ctx.Host))
	}
	l.follow()
	if p := Active(ctx.Host); p != nil {
		l.wrap(t, p)
	}
}

func (l *LoopCorridor) wrap(t *matrix.Transform, p *PlayerState) {
	x, y, z := l.local(t, matrix.NewVec3(matrix.Float(p.Pos.X), matrix.Float(p.Pos.Y), matrix.Float(p.Pos.Z)))
	half := float64(l.Length) / 2
	if !l.inside(x, y, z) || math.Abs(x) <= half {
		return
	}
	way := worldDirection(t, matrix.NewVec3(1, 0, 0)).Scale(matrix.Float(-math.Copysign(float64(l.Length), x)))
	p.Pos.X += float32(way.X())
	p.Pos.Z += float32(way.Z())
}
