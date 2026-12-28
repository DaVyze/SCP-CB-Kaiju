package gameplay

import (
	"kaijuengine.com/engine"
	stageaudio "kaijuengine.com/engine_entity_data/engine_entity_data_audio"
	"kaijuengine.com/matrix"
)

// Breach starts the danger. All is peaceful until the player leaves the boxes
// around the start. With the opening, the blackout has already happened and
// the staff flee through the office. Otherwise leaving triggers the blackout.
// The child Blackout is the sound of the power cut.
//
//kaiju:component game.Breach
type Breach struct {
	Size       matrix.Vec3 `default:"9,6,17" tip:"Peaceful area around this object, in metres."`
	Second     matrix.Vec3 `tip:"Middle of another peaceful area, seen from this object."`
	SecondSize matrix.Vec3 `tip:"Size of the other peaceful area, in metres. 0 is none."`
	Delay      float32     `default:"1" tip:"Seconds from leaving the area to the power cut."`
	Dark       float32     `default:"4" tip:"How long the light is out, in seconds."`
	Flicker    float32     `default:"0.8" tip:"How long the light flickers before and after, in seconds."`

	Bridge       engine.EntityId `tip:"Door onto the bridge overlooking the office."`
	Exit         engine.EntityId `tip:"Locked door the staff escape through below the bridge."`
	Lead         engine.EntityId `tip:"First fleeing scientist. Place under the bridge."`
	Trail        engine.EntityId `tip:"Second fleeing scientist. Place under the bridge."`
	RunSpeed     float32         `default:"1.8" tip:"Staff speed in metres per second."`
	PursuitDelay float32         `default:"1.2" tip:"Seconds before SCP-173 follows the staff."`

	scene *officeChase
	clips map[string]*stageaudio.Player
}

// peaceful keeps SCP-173 where it is. Tests that walk through the rooms use it.
var peaceful = false

type breachState struct {
	power  float32 // of the lamps, 0 to 1
	loose  bool
	left   bool    // the player has left the peaceful area
	time   float32 // seconds since then
	office float32 // 0 waiting, positive seconds into the chase, -1 over
}

var breaches = map[*engine.Host]*breachState{}

func breachLoose(host *engine.Host) bool {
	b := breaches[host]
	return b != nil && b.loose
}

// LampPower is the part of their light the lamps have.
func LampPower(host *engine.Host) float32 {
	if b := breaches[host]; b != nil {
		return b.power
	}
	return 1
}

// power gives the light a time after the player left and tells whether SCP-173
// is loose by then.
func (b *Breach) power(time float32) (light float32, loose bool) {
	time -= b.Delay
	end := 2*b.Flicker + b.Dark
	switch {
	case time < 0:
		return 1, false
	case time >= end:
		return 1, true
	case time >= b.Flicker && time < b.Flicker+b.Dark:
		return 0, false
	}
	if time > b.Flicker {
		time = end - time // the same way back
	}
	// Three dips, each deeper than the one before.
	part := time / b.Flicker * 3
	dip := part - float32(int(part))
	if dip < .5 {
		return 1 - part/6, false
	}
	return .5 - part/6, false
}

func (b *Breach) Start(ctx engine.Context) {
	host := ctx.Host
	b.clips = soundChildren(ctx.Entity)
	for _, id := range []engine.EntityId{b.Lead, b.Trail} {
		if e := host.EntityById(id); e != nil {
			draw(e, false)
		}
	}
	breaches[host] = &breachState{power: 1}
	if running.opened() && !peaceful {
		// SCP-173 is out already. Only the light has to come back.
		breaches[host] = &breachState{left: true, time: b.Delay + b.Flicker + max(0, b.Dark-2)}
	}
	ctx.Entity.OnDestroy.Add(func() { delete(breaches, host) })
}

func (b *Breach) inside(at, player matrix.Vec3) bool {
	in := func(at, size matrix.Vec3) bool {
		d := player.Subtract(at).Abs()
		return d.X() < size.X()/2 && d.Y() < size.Y()/2 && d.Z() < size.Z()/2
	}
	return in(at, b.Size) || in(at.Add(b.Second), b.SecondSize)
}

func (b *Breach) Update(ctx engine.Context, dt matrix.Float) {
	state, player := breaches[ctx.Host], Active(ctx.Host)
	if player == nil || state == nil || state.loose || peaceful || running.calm() {
		return
	}
	at := engineVector(player.Pos)
	if running.opened() {
		state.time += float32(dt)
		power, outside := b.afterIntro(state.time, ctx.Entity.Transform.WorldPosition(), at)
		state.power = power
		if state.office >= 0 && power == 1 && (!outside || state.office > 0) {
			b.chase(ctx.Host, state, player, float32(dt))
		}
		state.loose = outside && state.office <= 0
		return
	}
	if !state.left {
		state.left = !b.inside(ctx.Entity.Transform.WorldPosition(), at)
		return
	}
	before := state.time
	state.time += float32(dt)
	if before <= b.Delay && state.time > b.Delay {
		if out, clip := ctx.Host.Audio(), b.clips["Blackout"]; out != nil && clip != nil && clip.Clip != nil {
			out.PlayWithGain(clip.Clip, 1)
		}
	}
	state.power, state.loose = b.power(state.time)
}

// Restoring the power after the breach doesn't summon the statue. Even after
// the office chase it stays away until the player leaves the starting rooms.
func (b *Breach) afterIntro(time float32, origin, at matrix.Vec3) (float32, bool) {
	power, ready := b.power(time)
	return power, ready && !b.inside(origin, at)
}
