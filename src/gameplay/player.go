package gameplay

import (
	"log/slog"
	"math"
	"math/rand/v2"

	"game/sim"
	"kaijuengine.com/box3d"
	"kaijuengine.com/engine"
	"kaijuengine.com/engine/cameras"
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

	Bag []*ItemState // what the player carries

	Played  float64 // seconds
	wake    float64 // seconds until the eyes are open, at the start
	dim     float64 // darkness the opening asks for, 0 to 1
	escape  *escape // set once the player is out
	Dead    bool
	Cause   string  // of the death, in German
	deadFor float64 // seconds
	fall    float64 // side to fall to, -1 or 1

	crouched, onGround, sprintHeld bool

	safe    [2]box3d.Vec3 // the last places on solid ground, the newer one first
	safeFor float64       // ticks since the newer one
}

const (
	safeEvery = 70  // ticks between two safe places
	voidDrop  = 5   // metres to fall with nothing below
	deepDrop  = 25  // metres no way in the game leads down at once
	voidDepth = 200 // metres to look for ground
)

type controls struct {
	forward, right, lookRight, lookUp, pitchLimit float64 // look in degrees
	sprint, crouch, blink, blinkHeld              bool
}

func newPlayerState(pos box3d.Vec3, yaw float64, rand func() float64) *PlayerState {
	return &PlayerState{Pos: pos, Yaw: yaw, Blink: sim.NewBlink(rand), Stamina: sim.NewStamina(), onGround: true, safe: [2]box3d.Vec3{pos, pos}}
}

func (s *PlayerState) tick(world box3d.WorldId, dt float64, c controls) {
	ticks := sim.Ticks(dt)
	s.Played += dt
	s.wake = max(0, s.wake-dt)
	if s.escape != nil {
		s.escape.left -= dt
	}
	if s.Dead {
		s.deadFor += dt
		s.Pos, s.onGround = Move(world, s.Pos, box3d.Vec3{Y: float32(-.02 * ticks)})
		return
	}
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
	s.rescue(world, ticks)
}

// rescue brings a player who fell out of the map back to solid ground, a bit
// before the hole.
func (s *PlayerState) rescue(world box3d.WorldId, ticks float64) {
	if s.onGround {
		if s.safeFor += ticks; s.safeFor >= safeEvery {
			s.safe, s.safeFor = [2]box3d.Vec3{s.Pos, s.safe[0]}, 0
		}
		return
	}
	drop := s.safe[0].Y - s.Pos.Y
	if drop > deepDrop || drop > voidDrop && !box3d.WorldCastRayClosest(world, s.Pos, box3d.Vec3{Y: -voidDepth}, box3d.DefaultQueryFilter()).Hit {
		slog.Warn("the player fell out of the map", "at", s.Pos, "back to", s.safe[1])
		s.Pos, s.Motion = s.safe[1], sim.Motion{}
		s.safe[0], s.safeFor = s.safe[1], 0
	}
}

func (s *PlayerState) eye() box3d.Vec3 {
	height := s.Motion.EyeOffset()
	height += (deadHeight - height) * s.fallen()
	return box3d.Add(s.Pos, box3d.Vec3{Y: float32(height)})
}

const (
	deadHeight = -.18 // of the eyes on the ground, from the centre of the body
	deadRoll   = 75   // degrees
	fallTime   = .7   // seconds
)

// Causes of death, as the page after it shows them.
const (
	neckText    = "Todesursache: Genickbruch. Vermutlich ein Angriff von SCP-173."
	refinedText = "Todesursache: zerlegt in der Kabine von SCP-914. Unklar ist, wer den Schlüssel gedreht hat."
)

// Die ends the game. The view falls to the ground, then the menu opens.
func (s *PlayerState) Die(cause string) {
	if !s.Dead && s.escape == nil {
		s.Dead, s.Cause, s.fall = true, cause, 1
		if s.Yaw < 0 {
			s.fall = -1
		}
	}
}

// fallen goes from 0 to 1 while the dead player falls, faster and faster.
func (s *PlayerState) fallen() float64 {
	if !s.Dead {
		return 0
	}
	part := min(s.deadFor/fallTime, 1)
	return part * part
}

// view is what the player sees through the camera.
func (s *PlayerState) view(host *engine.Host) view {
	v := view{eye: s.eye(), yaw: s.Yaw, pitch: s.Pitch, closed: s.Blink.Darkness() == 1, world: host.Physics().World()}
	p := host.PrimaryCamera().Projection()
	v.tanX, v.tanY = math.Abs(1/float64(p[0])), math.Abs(1/float64(p[5]))
	return v
}

// keepOut pushes the player away from something round at a place.
func (s *PlayerState) keepOut(world box3d.WorldId, at box3d.Vec3, radius float32) {
	way := box3d.Vec3{X: s.Pos.X - at.X, Z: s.Pos.Z - at.Z}
	gap, length := radius+bodyRadius, box3d.Length(way)
	if length >= gap || length < .001 || math.Abs(float64(s.Pos.Y-at.Y)) > 1 {
		return
	}
	s.Pos, _ = Move(world, s.Pos, box3d.MulSV((gap-length)/length, way))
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
var playtestStart = func(*matrix.Transform) float64 { return 0 }

func (p *Player) Start(ctx engine.Context) {
	host := ctx.Host
	host.StartPhysics()
	t := &ctx.Entity.Transform
	pitch := playtestStart(t)
	p.state = newPlayerState(engine.PhysicsVector(t.WorldPosition()), float64(t.WorldRotation().Y()), rand.Float64)
	p.state.Pitch = pitch
	active[host] = p.state
	ctx.Entity.OnDestroy.Add(func() { delete(active, host) })
	host.PrimaryCamera().SetFOV(p.FOV)
	if host.Window != nil {
		captureMouse(host.Window)
	}
	p.state.aim(host.PrimaryCamera())
}

func (p *Player) Update(ctx engine.Context, dt matrix.Float) {
	host := ctx.Host
	if running != nil && running.load != nil {
		running.load.restore(host)
		running.load = nil
	}
	if running != nil && running.arrive != nil {
		running.arrive.enter(host)
		running.arrive = nil
	}
	if playtestBag != nil {
		p.state.fillBag(Items(host))
		playtestBag = nil
	}
	p.state.tick(host.Physics().World(), float64(dt), p.read(host))
	p.state.aim(host.PrimaryCamera())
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

// aim points the camera of the host, which outlives the player and the stage.
func (s *PlayerState) aim(camera cameras.Camera) {
	eye := s.eye()
	at := box3d.Add(eye, s.forward())
	look := matrix.NewVec3(matrix.Float(at.X), matrix.Float(at.Y), matrix.Float(at.Z))
	// Always set the up direction: the camera may still be tilted by an earlier death.
	sin, cos := math.Sincos(deadRoll * s.fallen() * s.fall * math.Pi / 180)
	sinY, cosY := math.Sincos(s.Yaw * math.Pi / 180)
	up := matrix.NewVec3(matrix.Float(sin*cosY), matrix.Float(cos), matrix.Float(-sin*sinY))
	camera.SetPositionAndLookAt(matrix.NewVec3(matrix.Float(eye.X), matrix.Float(eye.Y), matrix.Float(eye.Z)), look)
	camera.SetLookAtWithUp(look, up)
}

// carry moves the player with a lift or an endless corridor.
func (s *PlayerState) carry(way matrix.Vec3) {
	s.Pos = box3d.Add(s.Pos, box3d.Vec3{X: float32(way.X()), Y: float32(way.Y()), Z: float32(way.Z())})
	s.safe, s.safeFor = [2]box3d.Vec3{s.Pos, s.Pos}, 0
}
