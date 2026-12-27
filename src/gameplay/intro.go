package gameplay

import (
	"cmp"
	"fmt"
	"log/slog"
	"math"
	"math/rand/v2"
	"slices"
	"strings"

	"game/sim"
	"kaijuengine.com/box3d"
	"kaijuengine.com/engine"
	"kaijuengine.com/engine_entity_data/content_id"
	stageaudio "kaijuengine.com/engine_entity_data/engine_entity_data_audio"
	"kaijuengine.com/matrix"
	"kaijuengine.com/platform/audio"
)

// Intro is the opening: two guards bring the player from a cell to the chamber
// of SCP-173, and there it breaks out. When the light fails for the last time
// the game goes on in the same chamber of the stage for games.
//
// Children named "Weg..." are the way of the guards, in order. The other
// children are places (see introPlaces), voices and sound objects.
//
//kaiju:component game.Intro
type Intro struct {
	Games  content_id.Stage `tip:"Stage where the game goes on after the opening."`
	Offset matrix.Vec3      `default:"14.5,1.5,-5.125" tip:"From a place in the chamber of this stage to the same place in the stage for games."`

	Wake        float32 `default:"6" tip:"Seconds in the cell before the guards speak to the player."`
	WalkSpeed   float32 `default:"1" tip:"How fast the guards walk, in metres per second."`
	ChaseSpeed  float32 `default:"1.8" tip:"How fast the guards go after a player who runs away, in metres per second."`
	Gap         float32 `default:"3.5" tip:"How far the player may fall behind before the guards wait, in metres."`
	Patience    float32 `default:"8" tip:"Seconds until a guard loses his patience. After two warnings he shoots. Running away counts double."`
	PaperWait   float32 `default:"15" tip:"Seconds the guard holds out the document. Then the door opens anyway."`
	StayInside  float32 `default:"25" tip:"Seconds the player may stay in the chamber once SCP-173 is loose."`
	VoiceRange  float32 `default:"14" tip:"Distance at which voices fade out, in metres."`
	FigureWidth float32 `default:"0.36" tip:"Room the guards take, so that the player cannot walk through them, in metres."`

	Escort    engine.EntityId `tip:"The guard who leads the way."`
	Rear      engine.EntityId `tip:"The guard who walks behind the player."`
	Balcony   engine.EntityId `tip:"The guard above the chamber door."`
	Scientist engine.EntityId `tip:"The scientist behind the window."`
	First     engine.EntityId `tip:"The Class D who dies first."`
	Second    engine.EntityId `tip:"The Class D who dies next."`
	Statue    engine.EntityId `tip:"SCP-173."`
	Paper     engine.EntityId `tip:"The document the guard hands over, a spare item."`

	CellDoor    engine.EntityId `tip:"Door of the cell of the player."`
	LobbyDoor   engine.EntityId `tip:"Door to the room in front of the chamber."`
	ChamberDoor engine.EntityId `tip:"Gate of the chamber."`

	state *introState
}

// introPlaces are the children that mark a place.
var introPlaces = []string{"Erster_Ziel", "Erster_Vor", "Zweiter_Ziel", "SCP173_Balkon", "Wache_Balkon"}

// Tasks for the player, and causes of death.
const (
	cellTask    = "Die Tür ist offen. Verlasse die Zelle."
	followTask  = "Folge der Wache."
	paperTask   = "Nimm das Dokument."
	lobbyTask   = "Geh durch die Tür."
	chamberTask = "Betritt die Kammer von SCP-173."
	watchTask   = "Behalte SCP-173 im Blick. Es bewegt sich nur, wenn niemand hinsieht."
	runTask     = "Raus aus der Kammer!"
	exitTask    = "Finde einen Weg nach draußen."

	shotText = "Todesursache: erschossen. Klasse-D-Personal hat den Anweisungen der Wachen zu folgen."
	gasText  = "Todesursache: Giftgas. D-9341 weigerte sich, die Zelle zu verlassen."
)

type introPhase int

const (
	inCell    introPhase = iota
	leaveCell            // the door is open
	onTheWay
	atTheDoor // the guard hands over the document
	inLobby
	inChamber
	onTheLoose // SCP-173 kills
	onBalcony
	executed // the guards shoot the player
	done
)

var introNames = [...]string{"cell", "leave", "way", "door", "lobby", "chamber", "loose", "balcony", "executed", "done"}

type introState struct {
	Intro
	host   *engine.Host
	phase  introPhase
	time   float64 // seconds in this phase
	cues   []introCue
	clips  map[string]*stageaudio.Player // sound objects
	spoken map[string]*voiceState
	load   []*voiceState // still to load, while the eyes are shut
	voices []introVoice
	talk   talk
	way    []box3d.Vec3
	places map[string]box3d.Vec3
	guards escort

	children []*engine.Entity

	escort, rear, balcony, scientist, first, second *FigureState
	cell, lobby, chamber                            *DoorState
	statue                                          *engine.Entity
	statueAt                                        box3d.Vec3
	paper                                           *ItemState

	offered, handed, seen, alerted, entered bool
	nag                                     float64 // seconds the player has kept the guards waiting
	warnings                                int
	ordered                                 float64        // when the last warning ends, in this phase
	called                                  bool           // the guard told the player not to run
	hunters                                 []*FigureState // who will shoot
	fireAt                                  float64
}

type introCue struct {
	at float64
	do func()
}

type introVoice struct {
	voice audio.VoiceHandle
	from  *FigureState
}

var intros = map[*engine.Host]*introState{}

// IntroPhase names the part of the opening that runs, or is empty.
func IntroPhase(host *engine.Host) string {
	if s := intros[host]; s != nil {
		return introNames[s.phase]
	}
	return ""
}

// IntroGuards tells how far the two guards are on their way, in metres.
func IntroGuards(host *engine.Host) map[string]float32 {
	if s := intros[host]; s != nil {
		return map[string]float32{"escort": s.guards.ahead, "rear": s.guards.rear}
	}
	return nil
}

// playtestIntro starts the opening at a later phase, see playtest_start.go.
var playtestIntro = ""

func (c *Intro) Start(ctx engine.Context) {
	host := ctx.Host
	s := &introState{Intro: *c, host: host, clips: soundChildren(ctx.Entity), places: map[string]box3d.Vec3{}, spoken: map[string]*voiceState{}}
	names := []string{}
	for _, child := range ctx.Entity.Children {
		s.children = append(s.children, child)
		at := engine.PhysicsVector(child.Transform.WorldPosition())
		if strings.HasPrefix(child.Name(), "Weg") {
			names = append(names, child.Name())
		}
		s.places[child.Name()] = at
	}
	slices.Sort(names)
	for _, n := range names {
		s.way = append(s.way, s.places[n])
	}
	c.state, intros[host], breaches[host] = s, s, &breachState{power: 1}
	ctx.Entity.OnDestroy.Add(func() {
		delete(intros, host)
		delete(breaches, host)
		for _, v := range s.voices {
			if out := host.Audio(); out != nil {
				out.Stop(v.voice)
			}
		}
	})
}

// setup finds all parts once they have started.
func (s *introState) setup() error {
	for _, child := range s.children {
		if v := voices[s.host][child.Id()]; v != nil {
			s.spoken[child.Name()] = v
			s.load = append(s.load, v)
		}
	}
	for _, f := range []struct {
		name string
		id   engine.EntityId
		to   **FigureState
	}{{"Escort", s.Escort, &s.escort}, {"Rear", s.Rear, &s.rear}, {"Balcony", s.Balcony, &s.balcony}, {"Scientist", s.Scientist, &s.scientist}, {"First", s.First, &s.first}, {"Second", s.Second, &s.second}} {
		if *f.to = figures[s.host][f.id]; *f.to == nil {
			return fmt.Errorf("%s is no figure", f.name)
		}
	}
	for _, d := range Doors(s.host) {
		switch d.id {
		case s.CellDoor:
			s.cell = d
		case s.LobbyDoor:
			s.lobby = d
		case s.ChamberDoor:
			s.chamber = d
		}
	}
	for _, i := range Items(s.host) {
		if i.entity.Id() == s.Paper {
			s.paper = i
		}
	}
	s.statue = s.host.EntityById(s.Statue)
	if s.cell == nil || s.lobby == nil || s.chamber == nil || s.paper == nil || s.statue == nil {
		return fmt.Errorf("a door, the document or SCP-173 is missing")
	}
	for _, name := range introPlaces {
		if _, ok := s.places[name]; !ok {
			return fmt.Errorf("the place %s is missing", name)
		}
	}
	if len(s.way) < 2 {
		return fmt.Errorf("the guards have no way")
	}
	s.statueAt = engine.PhysicsVector(s.statue.Transform.WorldPosition())
	s.guards = escort{route: newRoute(s.way)}
	s.guards.ahead = s.guards.route.nearest(s.escort.Pos)
	hand := func() box3d.Vec3 {
		sin, cos := math.Sincos(s.escort.Yaw * math.Pi / 180)
		// The paper is in the left hand.
		return box3d.Add(s.escort.Pos, box3d.Vec3{X: float32(-sin*.45 - cos*.3), Y: .7, Z: float32(-cos*.45 + sin*.3)})
	}
	things[s.host] = append(things[s.host], &thing{name: "Dokument", reach: 1.5, at: hand,
		on: func() bool { return s.offered && !s.handed }, use: func(i *Interaction, host *engine.Host) {
			s.handed, s.paper.Gone = true, false
			i.pick(host, s.paper)
		}})
	return nil
}

func (s *introState) enter(phase introPhase) {
	s.phase, s.time, s.cues, s.nag, s.warnings = phase, 0, nil, 0, 0
	s.ordered, s.hunters = 0, nil
}

// cue plans something for a time in this phase.
func (s *introState) cue(at float64, do func()) {
	s.cues = append(s.cues, introCue{at, do})
	slices.SortStableFunc(s.cues, func(a, b introCue) int { return cmp.Compare(a.at, b.at) })
}

func (s *introState) runCues() {
	phase := s.phase
	for s.phase == phase && len(s.cues) > 0 && s.cues[0].at <= s.time {
		do := s.cues[0].do
		s.cues = s.cues[1:]
		do()
	}
}

// clip gives a sound object and its length. A number at the end is drawn if
// there are several, so "Escort" plays Escort1 or Escort2.
func (s *introState) clip(name string) (*audio.AudioClip, float64) {
	has := func(name string) bool { return s.clips[name] != nil || s.spoken[name] != nil }
	if !has(name) {
		count := 0
		for has(fmt.Sprint(name, count+1)) {
			count++
		}
		if count == 0 {
			slog.Warn("the opening misses a sound", "name", name)
			return nil, 0
		}
		name = fmt.Sprint(name, 1+rand.IntN(count))
	}
	var clip *audio.AudioClip
	if v := s.spoken[name]; v != nil {
		clip = v.load()
	} else {
		clip = s.clips[name].Clip
	}
	if clip == nil {
		return nil, 0 // no sound device
	}
	return clip, clip.Length()
}

// say lets a figure speak and returns for how long.
func (s *introState) say(name string, who *FigureState) float64 {
	clip, seconds := s.clip(name)
	if clip != nil {
		s.voices = append(s.voices, introVoice{play3D(s.host, clip, engineVector(box3d.Add(who.Pos, box3d.Vec3{Y: .9})), 2, s.VoiceRange, 1, false), who})
	}
	return seconds
}

// speak is say for sentences: whoever talks at the moment falls silent. With a
// partner both parts of a conversation start, they are recorded to fit.
func (s *introState) speak(name string, who *FigureState, partner ...*FigureState) (seconds float64) {
	s.hush()
	if len(partner) == 0 {
		return s.join(name, s.say(name, who))
	}
	seconds = s.join(name+"a", s.say(name+"a", who))
	return max(seconds, s.join(name+"b", s.say(name+"b", partner[0])))
}

// join remembers that the last voice is a sentence.
func (s *introState) join(name string, seconds float64) float64 {
	if seconds > 0 {
		s.talk.add(name, s.voices[len(s.voices)-1].voice, seconds)
	}
	return seconds
}

// announce is a sentence from the loudspeakers.
func (s *introState) announce(name string) float64 {
	s.hush()
	clip, seconds := s.clip(name)
	if out := s.host.Audio(); out != nil && clip != nil {
		s.talk.add(name, out.PlayWithGain(clip, 1), seconds)
	}
	return seconds
}

// hush cuts off whoever is talking.
func (s *introState) hush() {
	out := s.host.Audio()
	for _, v := range s.talk.hush() {
		if out != nil {
			out.Stop(v)
		}
	}
}

// sound plays everywhere and is no sentence.
func (s *introState) sound(name string) float64 {
	clip, seconds := s.clip(name)
	if out := s.host.Audio(); out != nil && clip != nil {
		out.PlayWithGain(clip, 1)
	}
	return seconds
}

func (s *introState) task(text string) { sayTask(s.host, text) }

func (s *introState) follow() {
	out := s.host.Audio()
	if out == nil {
		return
	}
	s.voices = slices.DeleteFunc(s.voices, func(v introVoice) bool { return !out.IsValidVoiceHandle(v.voice) })
	for _, v := range s.voices {
		out.Move3D(v.voice, engineVector(box3d.Add(v.from.Pos, box3d.Vec3{Y: .9})), 2, s.VoiceRange, 1)
	}
}

func (c *Intro) Update(ctx engine.Context, delta matrix.Float) {
	s, player := c.state, Active(ctx.Host)
	if s == nil || player == nil {
		return
	}
	dt := float64(delta)
	if s.escort == nil {
		if err := s.setup(); err != nil {
			slog.Error("the opening cannot run", "error", err)
			c.state = nil
			return
		}
		player.wake = wakeSeconds
		s.beginCell()
		s.skipTo(player)
	}
	if len(s.load) > 0 {
		s.load[0].load()
		s.load = s.load[1:]
	}
	s.time += dt
	s.talk.clock += dt
	s.runCues()
	s.follow()
	player.dim = 0
	switch s.phase {
	case leaveCell:
		s.waitAtCell(player, dt)
	case onTheWay:
		s.walk(player, dt)
	case atTheDoor:
		s.escort.Face(player.Pos, dt)
		s.rear.Face(player.Pos, dt)
		if s.lobby.Open || s.far(player) {
			if s.keepWaiting(player, dt, "EscortRefuse") {
				return
			}
		}
		if s.lobby.Open {
			if player.Pos.X > float32(s.lobby.Pos.X())+.6 {
				s.beginLobby()
			}
		}
	case inLobby:
		s.lobbyScene(player, dt)
	case inChamber:
		s.chamberScene(player, dt)
	case onTheLoose:
		s.killings(player, dt)
	case onBalcony:
		s.balcony.Face(s.statueAt, dt*4)
		if s.time > .07 && s.time < 1.4 || s.time > 2.9 {
			player.dim = 1
		}
	case executed:
		if s.hunters != nil {
			s.hunt(player, dt)
		} else {
			s.escort.Face(player.Pos, dt)
			s.rear.Face(player.Pos, dt)
		}
		s.balcony.Face(player.Pos, dt)
	}
	s.solid(player)
}

func (s *introState) solid(player *PlayerState) {
	world := s.host.Physics().World()
	for _, f := range []*FigureState{s.escort, s.rear, s.first, s.second} {
		if f.Clip != "Fall" && f.Clip != "Collapse" {
			player.keepOut(world, box3d.Add(f.Pos, box3d.Vec3{Y: bodyHeight}), s.FigureWidth/2)
		}
	}
	player.keepOut(world, s.statueAt, .2)
}

func (s *introState) beginCell() {
	s.enter(inCell)
	s.cue(float64(s.Wake), func() {
		long := s.speak("BeforeDoorOpen", s.escort)
		s.cue(s.time+max(long, 4)+.3, s.openCell)
	})
}

func (s *introState) openCell() {
	s.enter(leaveCell)
	s.cell.open()
	s.cue(1.2, func() {
		s.speak("ExitCell", s.escort)
		s.task(cellTask)
	})
}

func (s *introState) waitAtCell(player *PlayerState, dt float64) {
	s.escort.Face(player.Pos, dt)
	outside := player.Pos.Z < float32(s.cell.Pos.Z())-.3
	if outside {
		s.beginWay()
		return
	}
	if running.harmless() {
		return
	}
	if s.time > 14 && s.warnings == 0 {
		s.warnings++
		s.speak("ExitCellRefuse", s.escort)
	}
	if s.time > 28 && s.warnings == 1 {
		s.warnings++
		s.speak("CellGas", s.escort)
	}
	if s.time > 34 && s.cell.Open {
		s.cell.shut()
	}
	if s.time > 36 {
		player.dim = min(1, (s.time-36)/6)
		if s.time > 42 {
			player.Die(gasText)
			s.enter(done)
		}
	}
}

func (s *introState) beginWay() {
	s.enter(onTheWay)
	long := s.speak("Escort", s.escort)
	s.task(followTask)
	s.cue(long+1, func() { s.chat(pastimes()) })
}

// pastime is something to hear on the way: a conversation of the guards or an
// announcement.
type pastime struct {
	name    string
	between bool // the guards talk
}

func pastimes() (all []pastime) {
	for n := range 5 {
		all = append(all, pastime{fmt.Sprint("Conversation", n+1), true}, pastime{fmt.Sprint("Announcement", n+1), false})
	}
	rand.Shuffle(len(all), func(i, j int) { all[i], all[j] = all[j], all[i] })
	return all
}

// chat plays the first pastime that ends before the guards reach the door, then
// one of the other kind if there is time left.
func (s *introState) chat(all []pastime) {
	left := float64((s.guards.route.length() - s.guards.ahead) / s.WalkSpeed)
	length := func(p pastime) float64 {
		names := []string{"AnnouncementOn", p.name, "AnnouncementOff"}
		if p.between {
			names = []string{p.name + "a"}
		}
		sum := 0.
		for _, name := range names {
			_, seconds := s.clip(name)
			sum += seconds
		}
		if p.between {
			_, other := s.clip(p.name + "b")
			sum = max(sum, other)
		}
		return sum
	}
	n := slices.IndexFunc(all, func(p pastime) bool { return length(p) < left })
	if n < 0 {
		return
	}
	next := all[n]
	all = slices.DeleteFunc(all, func(p pastime) bool { return p.between == next.between })
	after := func(seconds float64, do func()) { s.cue(s.time+seconds, do) }
	if next.between {
		after(s.speak(next.name, s.escort, s.rear)+1.5, func() { s.chat(all) })
		return
	}
	after(s.announce("AnnouncementOn"), func() {
		after(s.announce(next.name), func() {
			after(s.announce("AnnouncementOff")+1.5, func() { s.chat(all) })
		})
	})
}

func (s *introState) walk(player *PlayerState, dt float64) {
	g := &s.guards
	ahead, rear := g.ahead, g.rear
	g.step(g.route.nearest(player.Pos), s.Gap, s.WalkSpeed, s.ChaseSpeed, float32(dt))
	s.move(s.escort, ahead, g.ahead, player, "Idle", dt)
	s.move(s.rear, rear, g.rear, player, "Idle", dt)
	if g.chasing && !s.called && s.warnings == 0 {
		s.called, s.cues = true, nil
		s.ordered = s.time + s.speak("EscortRun", s.escort)
	}
	switch {
	case g.chasing:
		dt *= 2
		fallthrough
	case g.waiting, s.far(player):
		if s.keepWaiting(player, dt, "EscortRefuse", "EscortPissedOff") {
			return
		}
	default:
		s.nag = max(0, s.nag-dt/2)
	}
	if g.arrived() && box3d.Length(box3d.Sub(player.Pos, s.escort.Pos)) < s.Gap {
		s.beginDoor()
	}
}

// far tells whether the player is too far from the guard who leads.
func (s *introState) far(player *PlayerState) bool {
	return box3d.Length(box3d.Sub(player.Pos, s.escort.Pos)) > runAway
}

// move shows the way a guard went along the route, or lets him stand.
func (s *introState) move(f *FigureState, before, now float32, player *PlayerState, stand string, dt float64) {
	step := float64(now - before)
	if math.Abs(step) < .02*dt {
		f.Play(stand, 1, false)
		f.Face(player.Pos, dt)
		return
	}
	ahead := float32(math.Copysign(.5, step))
	f.Step(s.guards.route.smooth(now), s.guards.route.smooth(now+ahead), dt)
}

// hunt sends the guards after a player they are going to shoot. They fire once
// one of them has a clear line, at the latest after some seconds.
func (s *introState) hunt(player *PlayerState, dt float64) {
	g := &s.guards
	ahead, rear := g.ahead, g.rear
	g.chase(g.route.nearest(player.Pos), s.ChaseSpeed, float32(dt))
	s.move(s.escort, ahead, g.ahead, player, "Aim", dt)
	s.move(s.rear, rear, g.rear, player, "Aim", dt)
	if s.time < s.fireAt {
		return
	}
	world := s.host.Physics().World()
	for n, f := range s.hunters {
		eye := box3d.Add(f.Pos, box3d.Vec3{Y: 2 * bodyHeight})
		if (view{world: world, eye: eye}).clear(player.Pos) || s.time > s.fireAt+8 && n == 0 {
			s.hunters = nil
			s.shoot(player, s.time, f)
			return
		}
	}
}

// keepWaiting counts how long the player lets the guards wait. They warn, and
// then they shoot. It returns true once they do.
func (s *introState) keepWaiting(player *PlayerState, dt float64, warnings ...string) bool {
	s.nag += dt
	step := int(s.nag / float64(s.Patience))
	if step <= s.warnings || s.time < s.ordered {
		return false
	}
	if s.warnings < len(warnings) {
		s.cues = nil // no more chatting on this way
		s.ordered = s.time + s.speak(warnings[s.warnings], s.escort)
		s.warnings++
		s.nag = float64(s.warnings) * float64(s.Patience)
		return false
	}
	if running.harmless() {
		s.nag, s.warnings = 0, 0
		return false
	}
	long := s.speak("EscortKill", s.escort)
	s.enter(executed)
	s.hunters, s.fireAt = []*FigureState{s.escort, s.rear}, max(long, 1)
	return true
}

// shoot lets a guard shoot the player.
func (s *introState) shoot(player *PlayerState, at float64, guard *FigureState) {
	guard.Play("Aim", 1, false)
	for n := range 3 {
		s.cue(at+float64(n)*.14, func() {
			guard.Play("Shoot", 1, false)
			s.say("Gunshot", guard)
			if n == 1 {
				player.Die(shotText)
			}
		})
	}
	s.cue(at+.6, func() { guard.Play("Aim", 1, false) })
}

func (s *introState) beginDoor() {
	s.enter(atTheDoor)
	s.rear.Play("Idle", 1, false)
	s.escort.Play("Idle", 1, false)
	long := s.speak("EscortDone", s.escort)
	s.cue(long+.3, func() {
		s.speak("OhAndByTheWay", s.escort)
		s.escort.Play("Offer", 1, true)
		s.cue(s.time+1.2, func() {
			s.offered = true
			s.task(paperTask)
		})
		s.waitForPaper(s.time + float64(s.PaperWait))
	})
}

// waitForPaper looks again and again whether the player took the document.
func (s *introState) waitForPaper(until float64) {
	if !s.handed && s.time < until {
		if s.escort.Clip == "Offer" && s.escort.left() == 0 {
			s.escort.Play("Hold", 1, false)
		}
		s.cue(s.time+.1, func() { s.waitForPaper(until) })
		return
	}
	s.offered = false
	s.escort.Play("Handed", 1, true)
	s.cue(s.time+.6, func() { s.escort.Play("Idle", 1, false) })
	s.cue(s.time+1, func() {
		s.lobby.open()
		s.task(lobbyTask)
	})
}

func (s *introState) beginLobby() {
	s.enter(inLobby)
	s.offered = false
	s.lobby.shut()
	s.cue(1.5, func() { s.chamber.open() })
	s.cue(3, func() {
		s.speak("EnterChamber", s.scientist)
		s.scientist.Play("Lean", .5, true)
		s.task(chamberTask)
	})
	s.cue(7, func() { s.scientist.Play("Idle", 1, false) })
	if clip, _ := s.clip("173Chamber"); clip != nil {
		at := &FigureState{Pos: s.places["Zweiter_Ziel"]}
		s.voices = append(s.voices, introVoice{play3D(s.host, clip, engineVector(at.Pos), 2, s.VoiceRange, 1, true), at})
	}
	s.cue(20, func() { s.refuse("Refuse1") })
	s.cue(29, func() { s.refuse("Refuse2") })
	s.cue(38, func() { s.refuse("Refuse3") })
}

func (s *introState) refuse(voice string) {
	if !s.entered {
		s.speak(voice, s.scientist)
	}
}

// goIn sends both Class D into the chamber and tells whether they are there.
func (s *introState) goIn(dt float64) bool {
	there := true
	for n, f := range []*FigureState{s.first, s.second} {
		if s.time < 5+float64(n)*.7 {
			there = false
			continue
		}
		if f.WalkTo(s.places[[]string{"Erster_Ziel", "Zweiter_Ziel"}[n]], .95, dt) {
			f.Play("Idle", 1, false)
			f.Face(s.statueAt, dt)
		} else {
			there = false
		}
	}
	return there
}

func (s *introState) inside(player *PlayerState, metres float32) bool {
	return player.Pos.X > float32(s.chamber.Pos.X())+metres
}

func (s *introState) lobbyScene(player *PlayerState, dt float64) {
	there := s.goIn(dt)
	s.scientist.Face(player.Pos, dt/3)
	s.entered = s.inside(player, .5)
	if !s.seen && player.Blink.Darkness() == 0 && player.view(s.host).sees(s.statueAt) {
		s.seen = true
		s.sound("See173")
		s.task(watchTask)
	}
	if !s.entered && s.time > 43 && !running.harmless() {
		s.enter(executed)
		s.shoot(player, 1, s.balcony)
		return
	}
	if there && s.entered {
		s.beginChamber()
	}
}

func (s *introState) beginChamber() {
	s.enter(inChamber)
	s.chamber.shut()
	s.cue(4.3, func() {
		s.announce("Approach173")
		s.scientist.Play("Lean", .5, true)
	})
	s.cue(6.3, func() {
		s.chamber.open()
		s.sound("Bang1")
	})
	s.cue(8.4, func() { // between the two announcements
		if !s.talk.busy() {
			s.speak("DontLikeThis", s.second)
		}
	})
	s.cue(11.9, s.explain)
	s.cue(16.4, func() {
		s.sound("Light1")
		s.flicker(.5)
	})
	s.cue(23.6, s.beginKillings)
}

// explain is the last announcement. It waits for the guard on the balcony.
func (s *introState) explain() {
	if s.talk.busy() {
		s.cue(s.time+.1, s.explain)
		return
	}
	s.announce("Problem")
}

// flicker dims the lamps for some seconds.
func (s *introState) flicker(seconds float64) {
	until := s.time + seconds
	var blink func()
	blink = func() {
		if s.time > until {
			breaches[s.host].power = 1
			return
		}
		breaches[s.host].power = .15 + .85*float32(rand.IntN(2))*rand.Float32()
		s.cue(s.time+.06, blink)
	}
	blink()
}

func (s *introState) chamberScene(player *PlayerState, dt float64) {
	s.scientist.Face(s.statueAt, dt/3)
	if s.time < 4.3 && !s.inside(player, .35) { // nobody leaves while the gate shuts
		world := s.host.Physics().World()
		player.Pos, _ = Move(world, player.Pos, box3d.Vec3{X: float32(s.chamber.Pos.X()) + .35 - player.Pos.X})
	}
	if s.time > 8 {
		if s.first.WalkTo(s.places["Erster_Vor"], .45, dt) {
			s.first.Play("Idle", 1, false)
		}
	}
	if s.time > 6.8 && !s.alerted && !s.inside(player, 0) {
		s.alerted = true
		s.speak("Alert", s.balcony)
		s.balcony.Play("Aim", 1, false)
	}
	if s.alerted {
		s.balcony.Face(player.Pos, dt)
	}
}

// stand puts SCP-173 somewhere, looking to a place.
func (s *introState) stand(at, look box3d.Vec3) {
	s.statueAt = at
	yaw, _ := yawTo(at, look)
	s.statue.Transform.SetWorldPosition(engineVector(at))
	s.statue.Transform.SetRotation(matrix.NewVec3(0, matrix.Float(yaw), 0))
}

func (s *introState) beginKillings() {
	s.enter(onTheLoose)
	s.hush() // the power cut silences the loudspeakers
	s.sound("Horror")
	s.scientist.Play("Startle", 1, true)
	level := s.statueAt.Y
	next := func(f *FigureState, look box3d.Vec3) {
		at := box3d.Add(f.Pos, box3d.Vec3{X: .32})
		at.Y = level
		s.stand(at, look)
		s.say("NeckSnap", f)
	}
	s.cue(.86, func() {
		s.first.Play("Fall", 1, true)
		next(s.first, s.second.Pos)
		s.second.Play("Retreat", 1, false)
		s.speak("WTF", s.balcony)
		s.balcony.Play("Aim", 1, false)
	})
	s.cue(.95, func() { s.say("Gasp", s.second) })
	s.cue(1.14, func() { s.sound("Light3") })
	s.cue(1.43, func() { s.sound("Bang2") })
	s.cue(1.55, func() {
		s.second.Play("Collapse", 1, true)
		next(s.second, Active(s.host).Pos)
	})
	s.cue(2.2, func() { s.task(runTask) })
}

// darkness of the killings, in seconds: the light is out for each murder.
func killDark(time float64) bool {
	return time > .15 && time < .95 || time > 1.43 && time < 1.86 || time > 8.6 && time < 9.8
}

func (s *introState) killings(player *PlayerState, dt float64) {
	breaches[s.host].power = .45 + .3*float32(math.Abs(math.Sin(s.time*7)*math.Sin(s.time*2.3)))
	if killDark(s.time) {
		player.dim = 1
	}
	if s.time < 3 { // nobody can look away
		player.lookAt(s.statueAt, dt)
	}
	if s.time > .95 && s.time < 1.5 {
		s.second.Stand(box3d.Add(s.second.Pos, box3d.Vec3{X: float32(-.7 * dt)}), s.second.Yaw)
	}
	s.balcony.Face(s.statueAt, dt)
	if s.time > 4.3 && !s.inside(player, .6) {
		s.beginBalcony(player)
		return
	}
	if s.time < float64(s.StayInside) {
		return
	}
	if running.harmless() {
		s.beginBalcony(player)
		return
	}
	s.say("NeckSnap", s.second)
	player.Die(neckText)
	s.enter(done)
}

func (s *introState) beginBalcony(player *PlayerState) {
	s.enter(onBalcony)
	s.sound("Bang3")
	s.cue(.1, func() {
		at := s.places["Wache_Balkon"]
		yaw, _ := yawTo(at, s.places["SCP173_Balkon"])
		s.balcony.Stand(at, yaw)
		s.balcony.Play("Shoot", 1, false)
		s.stand(s.places["SCP173_Balkon"], at)
		s.speak("OhSh", s.balcony)
	})
	for n := range 11 {
		s.cue(1.45+float64(n)*.13, func() {
			s.say("Gunshot", s.balcony)
			breaches[s.host].power = .4 + .6*rand.Float32()
		})
	}
	s.cue(2.9, func() {
		breaches[s.host].power = 0
		s.sound("Light2")
		s.say("NeckSnap", s.balcony)
		s.sound("173Vent")
	})
	s.cue(3.3, func() {
		s.enter(done)
		player.dim = 1
		s.goOn(player)
	})
}

// goOn continues in the stage for games, at the same place of the same chamber.
func (s *introState) goOn(player *PlayerState) {
	game := running
	if game == nil { // the stage was started directly
		game = &Game{Seed: newSeed(), Danger: Settings.Danger}
	}
	next := *game
	next.Intro = true
	next.arrive = &arrival{pos: box3d.Add(player.Pos, engine.PhysicsVector(s.Offset)), yaw: player.Yaw, pitch: player.Pitch, played: player.Played}
	for _, i := range player.Bag {
		next.arrive.bag = append(next.arrive.bag, i.Title)
	}
	SwitchStage(s.host, string(s.Games), &next)
}

// arrival is what the player takes along from the opening.
type arrival struct {
	pos        box3d.Vec3
	yaw, pitch float64
	played     float64
	bag        []string // titles of documents
}

// enter puts the player where the opening ended. Papers of the same title lie
// ready as spare items.
func (a *arrival) enter(host *engine.Host) {
	p := Active(host)
	p.Pos, p.Yaw, p.Pitch, p.Played = a.pos, a.yaw, a.pitch, a.played
	p.safe, p.wake = [2]box3d.Vec3{p.Pos, p.Pos}, arriveSeconds
	for _, title := range a.bag {
		for _, i := range Items(host) {
			if i.Kind == "Paper" && i.Title == title && i.Gone {
				i.Gone, i.settled = false, true
				p.take(i)
				break
			}
		}
	}
	sayTask(host, exitTask)
}

const (
	wakeSeconds   = 3   // to open the eyes in the cell
	arriveSeconds = 3.2 // from the last murder to the light in the chamber
	wakeFade      = 1.5 // how long of that the picture fades in
)

// skipTo lets a test begin later.
func (s *introState) skipTo(player *PlayerState) {
	put := func(x, z float32, yaw float64) {
		player.Yaw = yaw
		player.Pos = box3d.Vec3{X: x, Y: player.Pos.Y, Z: z}
		player.safe = [2]box3d.Vec3{player.Pos, player.Pos}
	}
	switch playtestIntro {
	case "":
		return
	case "leave":
		s.openCell()
	case "way":
		s.cell.open()
		if at := s.guards.route.nearest(player.Pos); at > 3 { // the test starts further on
			s.guards.ahead, s.guards.rear = at+1, at-rearGap
			s.escort.Stand(s.guards.route.at(at+1), player.Yaw)
			s.rear.Stand(s.guards.route.at(at-rearGap), player.Yaw)
		} else {
			put(-16, -3, 90)
		}
		s.beginWay()
	case "door":
		end := s.way[len(s.way)-1]
		s.guards.ahead, s.guards.rear = s.guards.route.length(), s.guards.route.length()-3
		s.escort.Stand(end, 90)
		s.rear.Stand(s.guards.route.at(s.guards.rear), 270)
		put(end.X-1.2, end.Z, 270)
		s.beginDoor()
	case "lobby":
		put(-1, .8, 300)
		s.beginLobby()
	case "chamber":
		put(2, -1, 290)
		s.first.Stand(s.places["Erster_Ziel"], 270)
		s.second.Stand(s.places["Zweiter_Ziel"], 270)
		s.chamber.open()
		s.beginChamber()
	case "loose":
		put(2, -1, 290)
		s.first.Stand(s.places["Erster_Vor"], 270)
		s.second.Stand(s.places["Zweiter_Ziel"], 270)
		s.chamber.open()
		s.beginKillings()
	default:
		slog.Error("unknown phase of the opening", "phase", playtestIntro)
	}
	player.wake = 0
}

// sayTask tells the player what to do.
func sayTask(host *engine.Host, text string) {
	if i := ActiveInteraction(host); i != nil {
		i.tell(text, 7)
	}
}

// lookAt turns the view towards a place like a reflex.
func (s *PlayerState) lookAt(at box3d.Vec3, dt float64) {
	d := box3d.Sub(at, s.eye())
	yaw, ok := yawTo(s.eye(), at)
	if !ok {
		return
	}
	goal := s.Yaw + math.Remainder(yaw-s.Yaw, 360)
	s.Yaw = sim.Curve(goal, s.Yaw, 12, sim.Ticks(dt))
	up := math.Atan2(float64(d.Y), math.Hypot(float64(d.X), float64(d.Z))) * 180 / math.Pi
	s.Pitch = sim.Curve(up, s.Pitch, 12, sim.Ticks(dt))
}

// Aftermath is something the opening leaves behind, like a body. Without the
// opening it is not there.
//
//kaiju:component game.Aftermath
type Aftermath struct {
	Always bool `tip:"Also there without the opening, to look at it."`
}

func (a *Aftermath) Start(ctx engine.Context) {
	if !a.Always && !running.opened() {
		ctx.Entity.Deactivate()
	}
}
