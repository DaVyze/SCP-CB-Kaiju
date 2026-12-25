package gameplay

import (
	"math"
	"math/rand/v2"

	"game/sim"
	"kaijuengine.com/box3d"
	"kaijuengine.com/engine"
	"kaijuengine.com/matrix"
	"kaijuengine.com/platform/hid"
)

// Player walks through the stage in first person and drives the main camera.
// Its entity marks the start position: the centre of the body, 0.3 above the
// floor, looking along its rotation.
//
//kaiju:component game.Player
type Player struct {
	MouseSensitivity float32 `default:"0.1" tip:"Degrees turned per pixel of mouse travel."`
	PitchLimit       float32 `default:"70" tip:"How far the player can look up and down, in degrees."`
	FOV              float32 `default:"60" tip:"Vertical field of view in degrees."`

	state *PlayerState
}

// PlayerState is the running player. The HUD and sound components read it.
type PlayerState struct {
	Pos        box3d.Vec3 // centre of the body
	Pitch, Yaw float64    // degrees, positive looks up and left
	Motion     sim.Motion
	Blink      *sim.Blink
	Stamina    *sim.Stamina
	Steps      int // footsteps so far
	Sprinting  bool

	Breaths int // breath sounds so far

	crouched, onGround, sprintHeld bool
}

type controls struct {
	forward, right, lookRight, lookUp, pitchLimit float64 // look in degrees
	sprint, crouch, blink, blinkHeld              bool
}

func newPlayerState(pos box3d.Vec3, yaw float64, rand func() float64) *PlayerState {
	return &PlayerState{Pos: pos, Yaw: yaw, Blink: sim.NewBlink(rand), Stamina: sim.NewStamina(), onGround: true}
}

func (s *PlayerState) tick(world box3d.WorldId, dt float64, c controls) {
	ticks := sim.Ticks(dt)
	s.Yaw = math.Mod(s.Yaw-c.lookRight, 360)
	s.Pitch = min(max(s.Pitch+c.lookUp, -c.pitchLimit), c.pitchLimit)
	if c.crouch {
		s.crouched = !s.crouched
	}
	s.Blink.Update(ticks, c.blink, c.blinkHeld)
	in := sim.Input{Forward: c.forward, Right: c.right, Sprint: c.sprint, Crouched: s.crouched}
	s.sprintHeld = c.sprint
	s.Sprinting = s.Stamina.Update(ticks, in.Moving(), c.sprint, s.crouched)
	d, step := s.Motion.Update(ticks, in, s.Yaw, s.Sprinting, s.onGround)
	if step {
		s.Steps++
	}
	s.Pos, s.onGround = Move(world, s.Pos, box3d.Vec3{X: float32(d[0]), Y: float32(d[1]), Z: float32(d[2])})
}

func (s *PlayerState) eye() box3d.Vec3 {
	return box3d.Add(s.Pos, box3d.Vec3{Y: float32(s.Motion.EyeOffset())})
}

func (s *PlayerState) forward() box3d.Vec3 {
	sinY, cosY := math.Sincos(s.Yaw * math.Pi / 180)
	sinP, cosP := math.Sincos(s.Pitch * math.Pi / 180)
	return box3d.Vec3{X: float32(-sinY * cosP), Y: float32(sinP), Z: float32(-cosY * cosP)}
}

// Active returns the running player of this host, or nil.
func Active(host *engine.Host) *PlayerState {
	return active[host]
}

// Components start and update on the main thread, so a plain map is enough.
var active = map[*engine.Host]*PlayerState{}

// playtestStart moves the player for a test, see playtest_start.go.
var playtestStart = func(*matrix.Transform) {}

func (p *Player) Start(ctx engine.Context) {
	host := ctx.Host
	host.StartPhysics()
	t := &ctx.Entity.Transform
	playtestStart(t)
	p.state = newPlayerState(engine.PhysicsVector(t.WorldPosition()), float64(t.WorldRotation().Y()), rand.Float64)
	active[host] = p.state
	ctx.Entity.OnDestroy.Add(func() { delete(active, host) })
	host.PrimaryCamera().SetFOV(p.FOV)
	if host.Window != nil {
		captureMouse(host.Window)
	}
	p.aim(host)
}

func (p *Player) Update(ctx engine.Context, dt matrix.Float) {
	host := ctx.Host
	p.state.tick(host.Physics().World(), float64(dt), p.read(host))
	p.aim(host)
}

func (p *Player) read(host *engine.Host) controls {
	in := host.Input
	c := controls{
		forward:    float64(in.Value("forward") - in.Value("back")),
		right:      float64(in.Value("right") - in.Value("left")),
		sprint:     in.Held("sprint"),
		crouch:     in.Pressed("crouch"),
		blink:      in.Pressed("blink"),
		blinkHeld:  in.Held("blink"),
		pitchLimit: float64(p.PitchLimit),
	}
	w := host.Window
	if w == nil {
		return c
	}
	if paused, _, _ := host.SimulationState(); !paused && !w.IsCursorLocked() && w.Mouse.Pressed(hid.MouseButtonLeft) {
		captureMouse(w)
	}
	if w.IsCursorLocked() {
		m := w.Mouse.RelativeMotion()
		speed := float64(p.MouseSensitivity * Settings.Mouse)
		c.lookRight, c.lookUp = float64(m.X())*speed, float64(m.Y())*speed
	}
	return c
}

func (p *Player) aim(host *engine.Host) {
	eye, f := p.state.eye(), p.state.forward()
	at := box3d.Add(eye, f)
	host.PrimaryCamera().SetPositionAndLookAt(
		matrix.NewVec3(matrix.Float(eye.X), matrix.Float(eye.Y), matrix.Float(eye.Z)),
		matrix.NewVec3(matrix.Float(at.X), matrix.Float(at.Y), matrix.Float(at.Z)))
}
