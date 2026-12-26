package gameplay

import (
	"math"

	"game/sim"
	"kaijuengine.com/engine"
	stageaudio "kaijuengine.com/engine_entity_data/engine_entity_data_audio"
	"kaijuengine.com/matrix"
)

const (
	elevatorHereText = "Der Aufzug ist schon da."
	elevatorBusyText = "Der Aufzug ist unterwegs."
)

// Elevator joins two doors. Pressing a button inside rides to the other floor,
// pressing one outside calls the cabin. Its children "Cabin1" and "Cabin2" mark
// the middle of both cabin floors, which must face the same way. The other
// children are the sound objects Move and Beep.
//
//kaiju:component game.Elevator
type Elevator struct {
	Door1      engine.EntityId `tip:"Door at Cabin1. The elevator starts on the floor whose door is open."`
	Door2      engine.EntityId `tip:"Door at Cabin2."`
	Seconds    float32         `default:"7" tip:"Duration of the ride."`
	CabinSize  float32         `default:"2.2" tip:"Width and depth of the cabins, in metres."`
	SoundRange float32         `default:"10" tip:"Distance at which the sounds fade out, in metres."`

	lift   sim.Elevator
	doors  [2]*DoorState
	cabins [2]matrix.Vec3
	clips  map[string]*stageaudio.Player
	player func() *PlayerState
	ready  bool

	humming bool // the ride has begun
}

var elevators = map[*engine.Host][]*Elevator{}

// key names the elevator by its place on the map.
func (e *Elevator) key() string { return placeKey("lift", e.cabins[0]) }

func (e *Elevator) Start(ctx engine.Context) {
	host := ctx.Host
	elevators[host] = append(elevators[host], e)
	ctx.Entity.OnDestroy.Add(func() { delete(elevators, host) })
	e.clips = soundChildren(ctx.Entity)
	e.player = func() *PlayerState { return Active(host) }
	for _, child := range ctx.Entity.Children {
		switch child.Name() {
		case "Cabin1":
			e.cabins[0] = child.Transform.WorldPosition()
		case "Cabin2":
			e.cabins[1] = child.Transform.WorldPosition()
		}
	}
}

// setup waits until the doors have started.
func (e *Elevator) setup(host *engine.Host) bool {
	for _, d := range Doors(host) {
		switch d.id {
		case e.Door1:
			e.doors[0] = d
		case e.Door2:
			e.doors[1] = d
		}
	}
	if e.doors[0] == nil || e.doors[1] == nil {
		return false
	}
	if e.doors[1].Open && !e.doors[0].Open {
		e.lift.At = 1
	}
	e.ready = true
	for floor, d := range e.doors {
		d.call = func() string { return e.press(floor) }
	}
	return true
}

// press handles a button at the door of a floor and returns a message.
func (e *Elevator) press(floor int) string {
	switch {
	case e.lift.Moving:
		return elevatorBusyText
	case floor == e.lift.At && !e.inside(floor):
		return elevatorHereText
	}
	e.lift.Call()
	e.doors[e.lift.At].shut()
	return ""
}

func (e *Elevator) inside(floor int) bool {
	p := e.player()
	if p == nil {
		return false
	}
	c, half := e.cabins[floor], float64(e.CabinSize)/2
	return math.Abs(float64(p.Pos.X)-float64(c.X())) < half && math.Abs(float64(p.Pos.Z)-float64(c.Z())) < half &&
		math.Abs(float64(p.Pos.Y)-float64(c.Y())) < half
}

func (e *Elevator) Update(ctx engine.Context, dt matrix.Float) {
	if !e.ready && !e.setup(ctx.Host) {
		return
	}
	from := e.lift.At
	shut := e.doors[from].Fraction() == 0
	if e.lift.Moving && shut && !e.humming {
		e.humming = true
		e.play(ctx.Host, "Move", from)
	}
	if !e.lift.Update(sim.Ticks(float64(dt)), float64(e.Seconds)*sim.TicksPerSecond, shut) {
		return
	}
	e.humming = false
	e.arrive(from)
	e.play(ctx.Host, "Beep", e.lift.At)
}

// arrive carries the player along and opens the door.
func (e *Elevator) arrive(from int) {
	to := e.lift.At
	if e.inside(from) {
		p := e.player()
		way := e.cabins[to].Subtract(e.cabins[from])
		p.carry(way)
	}
	e.doors[to].open()
}

func (e *Elevator) play(host *engine.Host, name string, floor int) {
	if out, clip := host.Audio(), e.clips[name]; out != nil && clip != nil && clip.Clip != nil {
		host.FollowAudioCamera()
		out.Play3D(clip.Clip, e.cabins[floor].Add(matrix.NewVec3(0, 1, 0)), min(1, e.SoundRange/10), e.SoundRange, 1, false)
	}
}
