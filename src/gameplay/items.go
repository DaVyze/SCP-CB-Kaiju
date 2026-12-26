package gameplay

import (
	"fmt"
	"log/slog"
	"math"
	"strings"

	"game/locale"
	"game/sim"
	"kaijuengine.com/box3d"
	"kaijuengine.com/engine"
	"kaijuengine.com/engine_entity_data/content_id"
	"kaijuengine.com/matrix"
)

const (
	pickedText  = "Aufgenommen: %s"
	fullText    = "Deine Taschen sind voll."
	dropText    = "Hier ist kein Platz dafür."
	soothedText = "Deine Augen fühlen sich besser an."
	cardText    = "Für diese Tür brauchst du eine Zugangskarte ab Stufe %d."
)

// bagSize is how many items the player can carry.
const bagSize = 10

// itemNames gives the names of all kinds. A Paper has its own title.
var itemNames = map[string]string{
	"Card1": "Zugangskarte Stufe 1", "Card2": "Zugangskarte Stufe 2", "Card3": "Zugangskarte Stufe 3",
	"Card4": "Zugangskarte Stufe 4", "Card5": "Zugangskarte Stufe 5", "PlayingCard": "Spielkarte",
	"Eyedrops": "Augentropfen", "FineEyedrops": "Feine Augentropfen", "Paper": "Dokument",
}

// Item is a thing the player can pick up, carry and drop. It falls to the
// ground below its place in the editor.
//
//kaiju:component game.Item
type Item struct {
	Kind  string             `default:"Paper" tip:"Card1 to Card5, PlayingCard, Eyedrops, FineEyedrops or Paper."`
	Title string             `tip:"Name of a document."`
	Page  content_id.Texture `tip:"Picture of a document to read."`
	Icon  content_id.Texture `tip:"Picture in the inventory."`
	Spare bool               `tip:"Not in the world until SCP-914 makes it."`

	state *ItemState
}

// ItemState is an item in the running game.
type ItemState struct {
	Item
	Key  string // the same in every game with the same seed
	Pos  box3d.Vec3
	Held bool // in the bag of the player
	Gone bool // not in the world: a spare, or destroyed

	entity  *engine.Entity
	place   *matrix.Transform
	half    float32 // of its height
	settled bool
}

var items = map[*engine.Host][]*ItemState{}

// Items returns all items of this host, also those carried or gone.
func Items(host *engine.Host) []*ItemState { return items[host] }

func (i *Item) Start(ctx engine.Context) {
	host, t := ctx.Host, &ctx.Entity.Transform
	s := &ItemState{Item: *i, Pos: engine.PhysicsVector(t.WorldPosition()), Gone: i.Spare, entity: ctx.Entity, place: t, half: float32(t.Scale().Y()) / 2}
	s.Key = fmt.Sprintf("%s@%.1f,%.1f,%.1f", ctx.Entity.Name(), s.Pos.X, s.Pos.Y, s.Pos.Z)
	i.state = s
	if itemNames[i.Kind] == "" {
		slog.Error("unknown kind of item", "item", ctx.Entity.Name(), "kind", i.Kind)
	}
	items[host] = append(items[host], s)
	t0 := &thing{name: ctx.Entity.Name(), reach: itemReach, at: func() box3d.Vec3 { return box3d.Add(s.Pos, box3d.Vec3{Y: .03}) },
		on:  func() bool { return !s.Held && !s.Gone },
		use: func(in *Interaction, host *engine.Host) { in.pick(host, s) }}
	things[host] = append(things[host], t0)
	ctx.Entity.OnDestroy.Add(func() { delete(items, host); delete(things, host) })
}

func (i *Item) Update(ctx engine.Context, _ matrix.Float) {
	s := i.state
	if s.settled {
		return
	}
	s.settled = true
	if !s.Held && !s.Gone {
		if at, ok := ground(ctx.Host.Physics().World(), s.Pos); ok {
			s.Pos = box3d.Add(at, box3d.Vec3{Y: s.half})
		} else {
			slog.Warn("nothing below the item", "item", s.Key)
		}
	}
	s.show()
}

// ground is the place an item falls to from a point.
func ground(world box3d.WorldId, from box3d.Vec3) (box3d.Vec3, bool) {
	hit := box3d.WorldCastRayClosest(world, from, box3d.Vec3{Y: -4}, box3d.DefaultQueryFilter())
	return hit.Point, hit.Hit
}

// show puts the figure where the item lies, or far away.
func (s *ItemState) show() {
	at := matrix.NewVec3(matrix.Float(s.Pos.X), matrix.Float(s.Pos.Y), matrix.Float(s.Pos.Z))
	if s.Held || s.Gone {
		at = farAway
	}
	s.place.SetWorldPosition(at)
}

// lay puts the item down below a place.
func (s *ItemState) lay(at box3d.Vec3) {
	s.Pos, s.Held, s.Gone, s.settled = at, false, false, false
}

// Name of the item in the language of the player.
func (s *ItemState) Name() string {
	if s.Kind == "Paper" && s.Title != "" {
		return s.Title
	}
	return locale.T(itemNames[s.Kind])
}

// cardLevel is what a key card opens, 0 for everything else.
func cardLevel(kind string) int {
	if n, ok := strings.CutPrefix(kind, "Card"); ok && len(n) == 1 {
		return int(n[0] - '0')
	}
	return 0
}

// Card is the level of the best key card in the bag.
func (s *PlayerState) Card() (best int) {
	for _, i := range s.Bag {
		best = max(best, cardLevel(i.Kind))
	}
	return max(best, playtestCard)
}

// playtestCard lets tests through doors, see playtest_start.go.
var playtestCard = 0

// playtestBag are kinds of items a test starts with.
var playtestBag []string

func (s *PlayerState) fillBag(all []*ItemState) {
	for _, kind := range playtestBag {
		for _, i := range all {
			if i.Kind == kind && !i.Held && !i.Gone {
				s.take(i)
				break
			}
		}
	}
}

// take puts an item into the bag, unless that is full.
func (s *PlayerState) take(i *ItemState) bool {
	if len(s.Bag) >= bagSize {
		return false
	}
	i.Held = true
	s.Bag = append(s.Bag, i)
	i.show()
	return true
}

func (s *PlayerState) remove(i *ItemState) {
	for n, other := range s.Bag {
		if other == i {
			s.Bag = append(s.Bag[:n:n], s.Bag[n+1:]...)
			return
		}
	}
}

// drop lays an item to the feet of the player, a bit ahead if there is room.
func (s *PlayerState) drop(world box3d.WorldId, i *ItemState) bool {
	sin, cos := math.Sincos(s.Yaw * math.Pi / 180)
	at := s.Pos
	way := box3d.Vec3{X: float32(-sin * .35), Z: float32(-cos * .35)}
	if !box3d.WorldCastRayClosest(world, s.Pos, box3d.MulSV(1.3, way), box3d.DefaultQueryFilter()).Hit {
		at = box3d.Add(at, way)
	}
	if _, ok := ground(world, at); !ok {
		if at = s.Pos; !s.onGround {
			return false
		}
	}
	s.remove(i)
	i.lay(at)
	return true
}

// itemUses are the items that rest the eyes: how fast these tire then and for
// how long.
var itemUses = map[string]struct{ drain, seconds float64 }{"Eyedrops": {.6, 25}, "FineEyedrops": {.4, 35}}

// useItem does what an item is for and returns a message.
func (s *PlayerState) useItem(i *ItemState) string {
	drops, ok := itemUses[i.Kind]
	if !ok {
		return ""
	}
	s.Blink.Soothe(drops.drain, drops.seconds*sim.TicksPerSecond)
	s.remove(i)
	i.Held, i.Gone = false, true
	i.show()
	return soothedText
}

// itemReach is how far away from the eyes an item can be, in metres.
const itemReach = 1.1

// thing is something besides doors that the player can use.
type thing struct {
	name  string
	reach float32
	at    func() box3d.Vec3
	on    func() bool
	use   func(*Interaction, *engine.Host)
}

var things = map[*engine.Host][]*thing{}

func (i *Interaction) pick(host *engine.Host, s *ItemState) {
	player := Active(host)
	if !player.take(s) {
		i.say(locale.T(fullText))
		return
	}
	i.play(host, map[bool]string{true: "PickPaper", false: "PickSmall"}[s.Kind == "Paper"], player.place())
	i.say(fmt.Sprintf(locale.T(pickedText), s.Name()))
}

func (s *PlayerState) place() matrix.Vec3 {
	return matrix.NewVec3(matrix.Float(s.Pos.X), matrix.Float(s.Pos.Y), matrix.Float(s.Pos.Z))
}
