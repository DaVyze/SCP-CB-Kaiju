package gameplay

import (
	"math"
	"math/rand/v2"
	"strconv"
	"time"

	"game/sim"
	"kaijuengine.com/box3d"
	"kaijuengine.com/engine"
	stageaudio "kaijuengine.com/engine_entity_data/engine_entity_data_audio"
	"kaijuengine.com/matrix"
	"kaijuengine.com/platform/audio"
)

// SCP173 stands still while the player sees it and hunts them otherwise. It
// waits where it stands until the Breach. Its children are the sound objects
// Drag, Door, Horror1 and Horror2, NeckSnap1 to NeckSnap3 and Rattle1 to
// Rattle3.
//
//kaiju:component game.SCP173
type SCP173 struct {
	Speed       float32 `default:"20" tip:"Metres per second while nobody looks."`
	KillRange   float32 `default:"0.65" tip:"How near it must come to break a neck, in metres."`
	Sight       float32 `default:"10" tip:"How far it notices the player, in metres."`
	DoorChance  float32 `default:"0.3" clamp:"0.3,0,1" tip:"How often it manages to open a shut door. Otherwise it turns away. 1 is always."`
	DoorPause   float32 `default:"90" tip:"Seconds between two times its own door sound plays. The ordinary door sound always plays."`
	DoorSeconds float32 `default:"1.2" tip:"How long it needs before it opens a shut door."`
	WaitSeconds float32 `default:"6" tip:"How long it stays at a place before it searches on."`
	Hunt        float32 `default:"0.5" clamp:"0.5,0,1" tip:"How often it searches towards the player instead of anywhere. 1 is always."`
	FarAway     float32 `default:"25" tip:"From this distance on it moves up out of sight, in metres. It also does if no way leads to the player."`
	MoveUp      float32 `default:"15" tip:"Seconds between two attempts to move up."`
	Nearest     float32 `default:"10" tip:"Shortest way to the player for a place to appear, in metres."`
	Farthest    float32 `default:"22" tip:"Longest way to the player for a place to appear, in metres."`
	Width       float32 `default:"0.4" tip:"Width of the figure, in metres. As long as any part is in view it stands still."`
	Height      float32 `default:"1" tip:"Height of the figure, in metres."`
	SoundRange  float32 `default:"12" tip:"Distance at which the scraping fades out, in metres."`

	state   *Statue
	clips   map[string]*stageaudio.Player
	drag    audio.VoiceHandle
	loud    float64
	since   float64 // seconds since the last horror sound
	knocked float64 // seconds since its door sound
	lift    matrix.Float
}

// Statue is the running SCP-173.
type Statue struct {
	SCP173
	Pos      box3d.Vec3 // centre of the body
	Yaw      float64
	Loose    bool
	Harmless bool
	Watched  bool // the player sees it right now
	Sees     bool // it sees the player right now

	net     *wayNet
	rand    func() float64
	last    *box3d.Vec3 // where it has seen the player last
	way     []box3d.Vec3
	doors   []*DoorState // on the way to each of these places, or nil
	wait    float64      // seconds until it searches on
	knock   float64      // seconds in front of a shut door
	stuck   float64
	closer  float64 // seconds until it moves up
	opened  *DoorState
	killed  bool
	lastGap float32 // to the player
}

// everyDoor lets SCP-173 open all doors at once, for tests that wait for it.
var everyDoor = false

// ActiveStatue returns the running SCP-173 of this host, or nil.
func ActiveStatue(host *engine.Host) *Statue { return statues[host] }

var statues = map[*engine.Host]*Statue{}

// view is what the player can see.
type view struct {
	eye        box3d.Vec3
	yaw, pitch float64
	tanX, tanY float64 // half of the picture at one metre
	closed     bool
	world      box3d.WorldId
}

// sees tells whether a point is in the picture with nothing solid before it.
func (v view) sees(p box3d.Vec3) bool {
	d := box3d.Sub(p, v.eye)
	sinY, cosY := math.Sincos(v.yaw * math.Pi / 180)
	sinP, cosP := math.Sincos(v.pitch * math.Pi / 180)
	x, y, z := float64(d.X), float64(d.Y), float64(d.Z)
	right := x*cosY - z*sinY
	flat := -x*sinY - z*cosY
	ahead, up := flat*cosP+y*sinP, y*cosP-flat*sinP
	return ahead > 0 && math.Abs(right) < ahead*v.tanX && math.Abs(up) < ahead*v.tanY && v.clear(p)
}

func (v view) clear(p box3d.Vec3) bool {
	return !box3d.WorldCastRayClosest(v.world, v.eye, box3d.Sub(p, v.eye), box3d.DefaultQueryFilter()).Hit
}

// outline gives points all over the figure as seen from the eye.
func (s *Statue) outline(at, eye box3d.Vec3) (out []box3d.Vec3) {
	way := box3d.Vec3{X: at.X - eye.X, Z: at.Z - eye.Z}
	side := box3d.Vec3{X: 1}
	if l := box3d.Length(way); l > .01 {
		side = box3d.Vec3{X: -way.Z / l, Z: way.X / l}
	}
	foot := at.Y - bodyHeight
	for _, h := range []float32{.05, .35, .65, .95} {
		for _, w := range []float32{-.48, 0, .48} {
			p := box3d.Add(at, box3d.MulSV(w*s.Width, side))
			p.Y = foot + h*s.Height
			out = append(out, p)
		}
	}
	return out
}

func (s *Statue) watched(v view) bool {
	if v.closed {
		return false
	}
	for _, p := range s.outline(s.Pos, v.eye) {
		if v.sees(p) {
			return true
		}
	}
	return false
}

// hidden tells whether a place cannot be seen from the eye, wherever it looks.
func (s *Statue) hidden(at box3d.Vec3, v view) bool {
	for _, p := range s.outline(at, v.eye) {
		if v.clear(p) {
			return false
		}
	}
	return true
}

// tick moves the statue. It returns true when it kills the player.
func (s *Statue) tick(host *engine.Host, v view, player box3d.Vec3, dt float64) bool {
	s.Watched = s.watched(v)
	gap := box3d.Length(box3d.Sub(player, s.Pos))
	s.Sees = gap < s.Sight && s.clear(player, v)
	s.lastGap = gap
	if s.closer -= dt; s.closer < 0 {
		s.closer = 0
	}
	if !s.Loose || s.killed || s.Watched {
		return false
	}
	if s.Sees {
		p := player
		s.last, s.way, s.wait = &p, nil, float64(s.WaitSeconds)
		if gap < s.KillRange {
			if !s.Harmless {
				s.killed = true
			}
			return s.killed
		}
		s.slideTo(player, s.KillRange*.8, dt)
		return false
	}
	if s.closer == 0 && len(s.way) == 0 {
		s.closer = float64(s.MoveUp)
		if (gap > s.FarAway || s.cutOff(player)) && s.moveUp(v, player) {
			return false
		}
	}
	s.search(host, player, dt)
	return false
}

func (s *Statue) clear(player box3d.Vec3, v view) bool {
	head := box3d.Add(s.Pos, box3d.Vec3{Y: s.Height*.8 - bodyHeight})
	return v.clear(head) || s.net.clear(head, player)
}

// slideTo slides towards a place, stopping short of it, and tells whether it is there.
func (s *Statue) slideTo(to box3d.Vec3, short float32, dt float64) bool {
	way := box3d.Vec3{X: to.X - s.Pos.X, Z: to.Z - s.Pos.Z}
	left := box3d.Length(way) - short
	step := box3d.Vec3{}
	if left > .03 {
		step = box3d.MulSV(min(s.Speed*float32(dt), left)/(left+short), way)
		s.Yaw = math.Atan2(-float64(way.X), -float64(way.Z)) * 180 / math.Pi
	}
	wanted := box3d.Length(step)
	step.Y = -max(.05, wanted*.5) // down stairs too
	next, _ := Move(s.net.world, s.Pos, step)
	if gone := box3d.Length(box3d.Vec3{X: next.X - s.Pos.X, Z: next.Z - s.Pos.Z}); wanted > 0 && gone < .3*wanted {
		s.stuck += dt
	} else {
		s.stuck = 0
	}
	s.Pos = next
	return left <= .05
}

// search follows the way to the place it has in mind, or thinks of one.
func (s *Statue) search(host *engine.Host, player box3d.Vec3, dt float64) {
	if s.last != nil {
		s.walkTo(*s.last)
		if s.way == nil { // no way there except straight on
			s.way, s.doors = []box3d.Vec3{*s.last}, []*DoorState{nil}
		}
		s.last = nil
	}
	if len(s.way) == 0 || s.stuck > .5 {
		s.way, s.stuck = nil, 0
		if s.wait -= dt; s.wait <= 0 {
			s.wait = float64(s.WaitSeconds)
			s.wander(player)
		}
		return
	}
	if d := s.doors[0]; d != nil && d.Fraction() < 1 {
		if d.Moving() {
			return
		}
		if d.Locked || d.Card > 0 || d.call != nil {
			s.way = nil
			return
		}
		if s.knock += dt; s.knock >= float64(s.DoorSeconds) {
			s.knock = 0
			if !everyDoor && s.rand() >= float64(s.DoorChance) {
				s.way = nil
				return
			}
			d.Toggle(host)
			s.opened = d
		}
		return
	}
	if s.slideTo(s.way[0], 0, dt) {
		s.way, s.doors = s.way[1:], s.doors[1:]
	}
}

// walkTo plans the way to a position through the net.
func (s *Statue) walkTo(to box3d.Vec3) {
	from, goal := s.net.near(s.Pos), s.net.near(to)
	s.plan(from, s.net.path(from, goal))
	if from >= 0 && goal >= 0 && (from == goal || s.way != nil) {
		s.way, s.doors = append(s.way, to), append(s.doors, nil)
	}
}

func (s *Statue) plan(from int, path []int) {
	s.way, s.doors, s.knock = nil, nil, 0
	if from < 0 || len(path) == 0 {
		return
	}
	s.way, s.doors = append(s.way, s.net.nodes[from].pos), append(s.doors, nil)
	for _, to := range path {
		s.way, s.doors = append(s.way, s.net.nodes[to].pos), append(s.doors, s.net.doorBetween(from, to))
		from = to
	}
}

// wander picks the next place to look at.
func (s *Statue) wander(player box3d.Vec3) {
	from := s.net.near(s.Pos)
	if from < 0 {
		return
	}
	if s.rand() < float64(s.Hunt) {
		if path := s.net.path(from, s.net.near(player)); len(path) > 0 {
			// Not all the way, or it would always know where the player is.
			s.plan(from, path[:(len(path)+1)/2])
			return
		}
	}
	if goal, ok := s.pick(from, 3, 15, func(int) bool { return true }); ok {
		s.plan(from, s.net.path(from, goal))
	}
}

// pick chooses one of the places with a way of the given length.
func (s *Statue) pick(from int, least, most float32, fits func(int) bool) (int, bool) {
	length, _ := s.net.spread(from, -1, most)
	var found []int
	for i := range s.net.nodes { // in order, maps are not
		if l, ok := length[i]; ok && l >= least && s.net.nodes[i].appear && fits(i) {
			found = append(found, i)
		}
	}
	if len(found) == 0 {
		return 0, false
	}
	return found[int(s.rand()*float64(len(found)))], true
}

// cutOff tells whether no way leads to the player, like behind a lift.
func (s *Statue) cutOff(player box3d.Vec3) bool {
	from, to := s.net.near(s.Pos), s.net.near(player)
	return to >= 0 && from != to && s.net.path(from, to) == nil
}

// moveUp appears nearer to the player, where they cannot see it.
func (s *Statue) moveUp(v view, player box3d.Vec3) bool {
	at := s.net.near(player)
	if at < 0 {
		return false
	}
	to, ok := s.pick(at, s.Nearest, s.Farthest, func(i int) bool { return s.hidden(s.net.nodes[i].pos, v) })
	if ok {
		s.Pos, s.way, s.last, s.wait = s.net.nodes[to].pos, nil, nil, float64(s.WaitSeconds)/2
	}
	return ok
}

const hiddenStatueY = -1000

func (c *SCP173) Start(ctx engine.Context) {
	if running.calm() {
		ctx.Entity.Deactivate()
		return
	}
	host, t := ctx.Host, &ctx.Entity.Transform
	host.StartPhysics()
	c.clips = soundChildren(ctx.Entity)
	c.since, c.knocked = 1e9, 1e9
	c.lift = matrix.Float(c.Height/2 - bodyHeight)
	at := engine.PhysicsVector(t.WorldPosition())
	at.Y -= float32(c.lift)
	if running.opened() { // nobody sees where it went after the opening
		at.Y = hiddenStatueY
		t.SetWorldPosition(engineVector(at))
	}
	c.state = &Statue{SCP173: *c, Pos: at, Yaw: float64(t.WorldRotation().Y()), rand: rand.Float64}
	statues[host] = c.state
	ctx.Entity.OnDestroy.Add(func() {
		delete(statues, host)
		if out := host.Audio(); out != nil && c.drag != 0 {
			out.Stop(c.drag)
		}
	})
}

// waysPerTick keeps the search for ways short enough for a steady picture.
const waysPerTick = time.Millisecond

func (c *SCP173) Update(ctx engine.Context, dt matrix.Float) {
	host, s := ctx.Host, c.state
	player := Active(host)
	if player == nil || s == nil {
		return
	}
	if s.net == nil {
		s.net = newWayNet(host.Physics().World(), waypoints[host], Doors(host))
		return // lifts take over their doors during this tick
	}
	s.net.prepare(waysPerTick)
	s.Harmless = running.harmless()
	v := player.view(host)
	if loose := breachLoose(host); loose != s.Loose {
		s.Loose, s.closer = loose, 0
		s.moveUp(v, player.Pos)
	}
	was := s.Pos
	if player.Dead || player.escape != nil {
		return
	}
	// The office scene owns the statue until the player leaves the safe area.
	// It cannot hunt, push the player or open doors during that sequence.
	scripted := running.opened() && !s.Loose
	if scripted {
		// Breach already advanced the statue. Use the previous transform for the scrape.
		was = engine.PhysicsVector(ctx.Entity.Transform.WorldPosition())
		was.Y -= float32(c.lift)
	} else if s.tick(host, v, player.Pos, float64(dt)) {
		player.Die(neckText)
		c.play(ctx, "NeckSnap"+strconv.Itoa(1+rand.IntN(3)), 1, false)
	}
	if !scripted {
		player.keepOut(host.Physics().World(), s.Pos, s.Width/2)
	}
	t := &ctx.Entity.Transform
	t.SetWorldPosition(matrix.NewVec3(matrix.Float(s.Pos.X), matrix.Float(s.Pos.Y)+c.lift, matrix.Float(s.Pos.Z)))
	t.SetRotation(matrix.NewVec3(0, matrix.Float(s.Yaw), 0))
	c.sounds(ctx, float64(box3d.Length(box3d.Sub(s.Pos, was))), float64(dt))
}

func (c *SCP173) sounds(ctx engine.Context, moved, dt float64) {
	s, out := c.state, ctx.Host.Audio()
	c.knocked += dt
	if s.opened != nil {
		s.opened.moved = true // Interaction plays the ordinary sound
		if c.knocked > float64(c.DoorPause) {
			c.knocked = 0
			c.play(ctx, "Door", 1, false)
		}
		s.opened = nil
	}
	c.since += dt
	if s.Loose && s.Watched && s.lastGap < 3.5 && c.since > 60 {
		c.since = 0
		if clip := c.clips["Horror"+strconv.Itoa(1+rand.IntN(2))]; out != nil && clip != nil && clip.Clip != nil {
			out.PlayWithGain(clip.Clip, 1)
		}
	}
	if s.Loose && s.Watched && s.lastGap < 1.5 && rand.Float64() < dt/10 {
		c.play(ctx, "Rattle"+strconv.Itoa(1+rand.IntN(3)), 1, false)
	}
	if out == nil {
		return
	}
	goal := 0.
	if moved > .001 && moved < 3 {
		goal = 1
	}
	c.loud = sim.Curve(goal, c.loud, 3, sim.Ticks(dt))
	switch on := c.drag != 0 && out.IsValidVoiceHandle(c.drag); {
	case on && c.loud < .02:
		out.Stop(c.drag)
	case on:
		out.Move3D(c.drag, ctx.Entity.Transform.WorldPosition(), 1, c.SoundRange, float32(c.loud))
	case c.loud >= .02:
		c.drag = c.play(ctx, "Drag", float32(c.loud), true)
	}
}

func (c *SCP173) play(ctx engine.Context, name string, gain float32, loop bool) audio.VoiceHandle {
	clip := c.clips[name]
	if clip == nil {
		return 0
	}
	return play3D(ctx.Host, clip.Clip, ctx.Entity.Transform.WorldPosition(), 1, c.SoundRange, gain, loop)
}

// Report tells tests what SCP-173 does.
func (s *Statue) Report() map[string]any {
	places, links := 0, 0
	if s.net != nil {
		places = len(s.net.nodes)
		for _, n := range s.net.nodes {
			links += len(n.links)
		}
	}
	return map[string]any{"x": s.Pos.X, "y": s.Pos.Y, "z": s.Pos.Z, "loose": s.Loose, "watched": s.Watched, "sees": s.Sees, "gap": s.lastGap, "way": len(s.way), "places": places, "links": links}
}
