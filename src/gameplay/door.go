package gameplay

import (
	"math"
	"strings"

	"game/sim"
	"kaijuengine.com/box3d"
	"kaijuengine.com/engine"
	"kaijuengine.com/matrix"
)

const (
	doorHalfDepth = 16. / 256 // both leaves together
	doorHalfWidth = 96. / 256
	leverAngle    = 80 // degrees up and down
	doorHeight    = 312. / 256
)

// Door slides its children named "Leaf..." along their own X axis. Place them
// in the closed position. Children named "Button..." can be pressed, which the
// Interaction component handles. A button with a child named "Handle" is a lever.
//
//kaiju:component game.Door
type Door struct {
	Open    bool    `tip:"Start with the door open."`
	Locked  bool    `tip:"Pressing a button only shows a message."`
	Keycard bool    `tip:"The buttons of the locked door are card readers, so the message asks for a card."`
	Card    int32   `clamp:"0,0,5" tip:"Level of the key card the buttons ask for. 0 needs none."`
	Travel  float32 `default:"0.716" tip:"How far each leaf slides, in metres."`
	Seconds float32 `default:"1.286" tip:"Duration of the movement."`

	StaysOpen float32         `tip:"Seconds until the open door shuts by itself, with a siren before. 0 leaves it open."`
	Width     float32         `default:"0.75" tip:"Width of the doorway, in metres. It keeps the player out of the closing leaves."`
	Depth     float32         `default:"0.125" tip:"Thickness of both leaves, in metres."`
	Sounds    string          `tip:"First part of the names of its sounds, for example Big for BigOpen1. Empty for the standard door."`
	Linked    engine.EntityId `tip:"Another door that moves together with this one. If one starts open and the other shut, they take turns."`

	state *DoorState
}

// DoorState is a running door.
type DoorState struct {
	*sim.Door
	Name    string
	Locked  bool
	Keycard bool // the message of the locked door asks for a card
	Card    int  // level of the key card it needs, 0 for none
	Pos     matrix.Vec3
	Buttons []*matrix.Transform

	call                func() string // an elevator takes over the buttons and returns a message
	sounds              string
	halfWidth           float64
	halfDepth           float64
	handles             []handle
	linked              engine.EntityId
	id                  engine.EntityId
	warned, fell, moved bool // happened since Interaction last played the sounds
	rose                bool

	leaves        []leaf
	across, depth matrix.Vec3 // directions along and through the doorway
}

type leaf struct {
	transform     *matrix.Transform
	closed, slide matrix.Vec3 // world position and way to the open position
}

// handle of a lever, down while the door is shut.
type handle struct {
	transform *matrix.Transform
	rest      matrix.Vec3
}

func newLeaf(t *matrix.Transform, travel float32) leaf {
	return leaf{t, t.WorldPosition(), worldDirection(t, matrix.NewVec3(1, 0, 0)).Scale(matrix.Float(travel))}
}

func (l leaf) place(fraction float64) {
	l.transform.SetWorldPosition(l.closed.Add(l.slide.Scale(matrix.Float(fraction))))
}

// worldDirection turns a direction of an object into the world. Kaiju's Right
// and Forward ignore the parent, and Euler angles are ambiguous at 180 degrees.
func worldDirection(t *matrix.Transform, d matrix.Vec3) matrix.Vec3 {
	m := t.WorldMatrix()
	return m.TransformPoint(d).Subtract(m.TransformPoint(matrix.Vec3Zero())).Normal()
}

// Doors returns the running doors of this host.
func Doors(host *engine.Host) []*DoorState { return doors[host] }

var doors = map[*engine.Host][]*DoorState{}

func (d *Door) Start(ctx engine.Context) {
	host := ctx.Host
	host.StartPhysics()
	s := &DoorState{Door: sim.NewDoor(d.Open), Name: ctx.Entity.Name(), Locked: d.Locked, Keycard: d.Keycard, Card: int(d.Card), id: ctx.Entity.Id(), linked: d.Linked,
		sounds: d.Sounds, halfWidth: float64(d.Width) / 2, halfDepth: float64(d.Depth) / 2}
	s.Hold = float64(d.StaysOpen) * sim.TicksPerSecond
	door := &ctx.Entity.Transform
	s.Pos, s.across, s.depth = door.WorldPosition(), worldDirection(door, matrix.NewVec3(1, 0, 0)), worldDirection(door, matrix.NewVec3(0, 0, 1))
	for _, child := range ctx.Entity.Children {
		switch {
		case strings.HasPrefix(child.Name(), "Button"):
			s.Buttons = append(s.Buttons, &child.Transform)
			for _, part := range child.Children {
				if part.Name() == "Handle" {
					s.handles = append(s.handles, handle{&part.Transform, part.Transform.Rotation()})
				}
			}
		case strings.HasPrefix(child.Name(), "Leaf"):
			s.leaves = append(s.leaves, newLeaf(&child.Transform, d.Travel))
		}
	}
	d.state = s
	doors[host] = append(doors[host], s)
	ctx.Entity.OnDestroy.Add(func() {
		left := doors[host][:0:0]
		for _, other := range doors[host] {
			if other != s {
				left = append(left, other)
			}
		}
		if doors[host] = left; len(left) == 0 {
			delete(doors, host)
		}
	})
	s.place()
}

func (d *Door) Update(ctx engine.Context, dt matrix.Float) {
	s := d.state
	if !s.Moving() && !(s.Open && s.Hold > 0) {
		return
	}
	ticks, wasOpen := sim.Ticks(float64(dt)), s.Open
	s.warned = s.Door.Update(ticks, float64(d.Seconds)*sim.TicksPerSecond) || s.warned
	s.fell = wasOpen && !s.Open || s.fell
	s.place()
	if player := Active(ctx.Host); player != nil && !s.Open {
		s.clearDoorway(ctx.Host.Physics().World(), player, ticks)
	}
}

// Toggle moves the door and the one linked to it. Like in the original each of
// them changes its own state, so an airlock can have one door open at a time.
func (s *DoorState) Toggle(host *engine.Host) {
	s.Open = !s.Open
	for _, other := range Doors(host) {
		if s.linked != "" && other.id == s.linked {
			other.Open = !other.Open
		}
	}
}

// key names the door by its place on the map.
func (s *DoorState) key() string { return placeKey(s.Name, s.Pos) }

// open and shut move only this door. Interaction plays the sound.
func (s *DoorState) open() { s.Open, s.rose = true, true }
func (s *DoorState) shut() { s.Open, s.fell = false, true }

func (s *DoorState) place() {
	for _, h := range s.handles {
		h.transform.SetRotation(h.rest.Add(matrix.NewVec3(matrix.Float(leverAngle*(2*s.Fraction()-1)), 0, 0)))
	}
	for _, l := range s.leaves {
		l.place(s.Fraction())
	}
}

// clearDoorway moves the player out of a closing door instead of crushing them.
func (s *DoorState) clearDoorway(world box3d.WorldId, player *PlayerState, ticks float64) {
	from := matrix.NewVec3(matrix.Float(player.Pos.X), matrix.Float(player.Pos.Y), matrix.Float(player.Pos.Z)).Subtract(s.Pos)
	push := doorwayPush(float64(from.Dot(s.across)), float64(from.Y()), float64(from.Dot(s.depth)), s.halfWidth, s.halfDepth, ticks)
	if push != 0 {
		player.Pos, _ = Move(world, player.Pos, engine.PhysicsVector(s.depth.Scale(matrix.Float(push))))
	}
}

// doorwayPush gives the way along the door's Z axis that brings a player out of
// the doorway. x, y and z are the centre of the body seen from the door.
func doorwayPush(x, y, z, halfWidth, halfDepth, ticks float64) float64 {
	clear := halfDepth + bodyRadius
	if math.Abs(z) >= clear || math.Abs(x) >= halfWidth+bodyRadius || y < 0 || y > doorHeight {
		return 0
	}
	side := clear
	if z < 0 {
		side = -clear
	}
	return sim.Curve(side, z, 5, ticks) - z
}
