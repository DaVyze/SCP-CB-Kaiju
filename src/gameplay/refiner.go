package gameplay

import (
	"log/slog"
	"math"
	"math/rand/v2"

	"game/sim"
	"kaijuengine.com/box3d"
	"kaijuengine.com/engine"
	stageaudio "kaijuengine.com/engine_entity_data/engine_entity_data_audio"
	"kaijuengine.com/matrix"
)

// refinerSettings are the marks around the knob from left to right.
var refinerSettings = [...]struct {
	name  string
	angle float64
}{{"Rough", 90}, {"Coarse", 40}, {"1:1", 0}, {"Fine", -40}, {"Very Fine", -90}}

// Refiner is SCP-914. The knob picks a setting and the key starts it. Then the
// booths close, and what lay in the first comes out of the second changed. Its
// children "Input" and "Output" mark the middle of the booth floors. The others
// are the sound objects Refining, DoorOpen, DoorClose, PlayerUse and PlayerDeath.
//
//kaiju:component game.Refiner
type Refiner struct {
	Key     engine.EntityId `tip:"The key that starts the machine."`
	Knob    engine.EntityId `tip:"The knob that picks the setting."`
	DoorIn  engine.EntityId `tip:"Door of the booth for things that go in."`
	DoorOut engine.EntityId `tip:"Door of the booth where they come out."`
	Setting int32           `default:"2" clamp:"2,0,4" tip:"0 Rough, 1 Coarse, 2 is 1:1, 3 Fine, 4 Very Fine."`
	Seconds float32         `default:"12" tip:"How long the machine works."`
	Booth   float32         `default:"0.7" tip:"Radius of a booth, in metres."`

	state *RefinerState
}

// RefinerState is the running machine.
type RefinerState struct {
	Refiner
	time      float64 // seconds since the key was turned, 0 while it rests
	in, out   box3d.Vec3
	key, knob turning
	doors     [2]*DoorState
	clips     map[string]*stageaudio.Player
	rand      func() float64
}

// turning is a part that turns around its own depth axis.
type turning struct {
	place *matrix.Transform
	rest  matrix.Vec3
	angle float64
}

func (t *turning) turn(goal, dt float64) {
	if t.place == nil {
		return
	}
	t.angle = sim.Curve(goal, t.angle, 10, sim.Ticks(dt))
	t.place.SetRotation(t.rest.Add(matrix.NewVec3(0, 0, matrix.Float(t.angle))))
}

var refiners = map[*engine.Host]*RefinerState{}

// ActiveRefiner returns SCP-914 of this host, or nil.
func ActiveRefiner(host *engine.Host) *RefinerState { return refiners[host] }

// SettingName is the mark the knob points to.
func (s *RefinerState) SettingName() string { return refinerSettings[s.Setting].name }

// Working tells whether the key was turned and nothing came out yet.
func (s *RefinerState) Working() bool { return s.time > 0 }

func (r *Refiner) Start(ctx engine.Context) {
	host := ctx.Host
	s := &RefinerState{Refiner: *r, clips: soundChildren(ctx.Entity), rand: rand.Float64}
	s.Setting = min(max(s.Setting, 0), int32(len(refinerSettings)-1))
	for _, c := range ctx.Entity.Children {
		switch c.Name() {
		case "Input":
			s.in = engine.PhysicsVector(c.Transform.WorldPosition())
		case "Output":
			s.out = engine.PhysicsVector(c.Transform.WorldPosition())
		}
	}
	r.state, refiners[host] = s, s
	ctx.Entity.OnDestroy.Add(func() { delete(refiners, host); delete(things, host) })
}

// playtestSetting starts the machine at once with this setting, for tests.
var playtestSetting = ""

// setup waits until all objects have started.
func (s *RefinerState) setup(host *engine.Host) {
	part := func(id engine.EntityId, name string, use func(*Interaction, *engine.Host)) turning {
		e := host.EntityById(id)
		if e == nil {
			slog.Error("SCP-914 misses a part", "part", name)
			return turning{}
		}
		t := &e.Transform
		things[host] = append(things[host], &thing{name: name, reach: 1, at: func() box3d.Vec3 {
			return engine.PhysicsVector(t.WorldPosition().Add(worldDirection(t, matrix.NewVec3(0, 0, 1)).Scale(.06)))
		}, on: func() bool { return s.time == 0 }, use: use})
		return turning{place: t, rest: t.Rotation()}
	}
	s.key = part(s.Key, "SCP914_Schluessel", func(i *Interaction, host *engine.Host) { s.time = 1e-6 })
	s.knob = part(s.Knob, "SCP914_Regler", func(i *Interaction, host *engine.Host) {
		s.Setting = (s.Setting + 1) % int32(len(refinerSettings))
		i.play(host, "Lever", s.knob.place.WorldPosition())
		i.say("SCP-914: " + s.SettingName())
	})
	for _, d := range Doors(host) {
		switch d.id {
		case s.DoorIn:
			s.doors[0] = d
		case s.DoorOut:
			s.doors[1] = d
		}
	}
	for n, mark := range refinerSettings {
		if mark.name == playtestSetting {
			s.Setting, s.time = int32(n), 1e-6
		}
	}
	if s.doors[0] == nil || s.doors[1] == nil {
		slog.Error("SCP-914 misses a door")
	}
}

func (r *Refiner) Update(ctx engine.Context, dt matrix.Float) {
	s, host := r.state, ctx.Host
	if s.key.place == nil {
		if s.setup(host); s.key.place == nil {
			return
		}
	}
	keyGoal := 0.
	if s.time > 0 && s.time < 6 {
		keyGoal = -180
	}
	s.key.turn(keyGoal, float64(dt))
	s.knob.turn(refinerSettings[s.Setting].angle, float64(dt))
	if s.time == 0 || s.doors[0] == nil || s.doors[1] == nil {
		return
	}
	before := s.time
	s.time += float64(dt)
	past := func(t float64) bool { return before < t && s.time >= t }
	if past(.001) {
		s.play(host, "Refining", s.key.place.WorldPosition())
		s.play(host, "DoorClose", s.doors[1].Pos)
		s.doors[1].Open = false
	}
	if past(2) {
		s.play(host, "DoorClose", s.doors[0].Pos)
		s.doors[0].Open = false
	}
	player := Active(host)
	inside := player != nil && s.holds(s.in, player.Pos)
	if inside && s.time > 3 && !player.Dead {
		player.Blink.Timer = -10 // eyes shut until it is over
		if past(3) || before <= 3 {
			if s.Setting < 2 && !running.harmless() {
				s.play(host, "PlayerDeath", s.doors[0].Pos)
				player.Die(refinedText)
			} else {
				s.play(host, "PlayerUse", s.doors[0].Pos)
			}
		}
	}
	if s.time < float64(s.Seconds) {
		return
	}
	s.refine(Items(host))
	if inside && !player.Dead {
		player.carry(engineVector(box3d.Sub(s.out, s.in)))
	}
	for _, d := range s.doors {
		d.Open = true
		s.play(host, "DoorOpen", d.Pos)
	}
	s.time = 0
}

func engineVector(v box3d.Vec3) matrix.Vec3 {
	return matrix.NewVec3(matrix.Float(v.X), matrix.Float(v.Y), matrix.Float(v.Z))
}

func (s *RefinerState) holds(booth, p box3d.Vec3) bool {
	return math.Hypot(float64(p.X-booth.X), float64(p.Z-booth.Z)) < float64(s.Booth) && math.Abs(float64(p.Y-booth.Y)) < 1
}

// refine changes everything that lies in the first booth.
func (s *RefinerState) refine(all []*ItemState) {
	n := 0
	for _, i := range all {
		if i.Held || i.Gone || !s.holds(s.in, i.Pos) {
			continue
		}
		result := i
		if kind := refined(i.Kind, int(s.Setting), s.rand()); kind != i.Kind {
			i.Gone, result = true, spare(all, kind)
			if result == nil && kind != "" { // none left, so nothing changes
				i.Gone, result = false, i
			}
			i.show()
		}
		if result != nil {
			result.lay(box3d.Add(s.out, box3d.Vec3{X: .12 * float32(n%3-1), Y: .3, Z: .12 * float32(n/3%3-1)}))
			n++
		}
	}
}

// spare finds an unused item of a kind.
func spare(all []*ItemState, kind string) *ItemState {
	for _, i := range all {
		if i.Gone && i.Spare && i.Kind == kind {
			return i
		}
	}
	return nil
}

// refined is what becomes of a kind of item, nothing if it is destroyed. roll
// is from 0 to 1. Cards up to level 3 are certain, no map can be won without.
func refined(kind string, setting int, roll float64) string {
	if setting < 2 {
		return ""
	}
	level := cardLevel(kind)
	switch {
	case level > 0 && setting == 3:
		if chance := [...]float64{1, 1, .1, .75, 0}[level-1]; roll < chance {
			return "Card" + string(rune('1'+level))
		}
		return "PlayingCard"
	case level > 0:
		return "PlayingCard"
	case kind == "Eyedrops" && setting > 2:
		return "FineEyedrops"
	}
	return kind
}

func (s *RefinerState) play(host *engine.Host, name string, at matrix.Vec3) {
	if out, clip := host.Audio(), s.clips[name]; out != nil && clip != nil && clip.Clip != nil {
		host.FollowAudioCamera()
		out.Play3D(clip.Clip, at, 1, 12, 1, false)
	}
}
