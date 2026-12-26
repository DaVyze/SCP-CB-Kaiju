package gameplay

import (
	"fmt"
	"log/slog"
	"math"
	"math/rand/v2"
	"strconv"

	"game/locale"
	"kaijuengine.com/box3d"
	"kaijuengine.com/engine"
	"kaijuengine.com/engine/ui"
	"kaijuengine.com/engine_entity_data/content_id"
	stageaudio "kaijuengine.com/engine_entity_data/engine_entity_data_audio"
	"kaijuengine.com/matrix"
	"kaijuengine.com/platform/hid"
	"kaijuengine.com/rendering/textures"
)

const (
	lockedText  = "Die Tür scheint abgeschlossen zu sein."
	keycardText = "Das Tor ist verschlossen. Das Lesegerät verlangt eine Zugangskarte."
)

// Interaction lets the player press the button in view with the "use" action or
// the left mouse button, and marks it with a hand. Its children are sound
// objects: Button, Lever, Locked, Siren, Open1 to Open3 and Close1 to Close3,
// and the last two again with the Sounds name of other doors, like BigOpen1.
// CardYes and CardNo belong to doors with a key card, PickSmall and PickPaper to
// items.
//
//kaiju:component game.Interaction
type Interaction struct {
	Reach          float32            `default:"0.7" tip:"How far away from the eyes a button can be, in metres."`
	SoundRange     float32            `default:"10" tip:"Distance at which door sounds fade out, in metres."`
	MessageSeconds float32            `default:"5" tip:"How long messages stay on the screen."`
	MessageHeight  float32            `default:"0.78" clamp:"0.78,0,1" tip:"Height of messages on the screen, 0 is the top and 1 the bottom."`
	HandIcon       content_id.Texture `tip:"Picture that marks a button within reach."`

	clips     map[string]*stageaudio.Player
	state     *InteractionState
	hadCursor bool // the mouse already belonged to the game last tick

	man     *ui.Manager
	hand    *ui.Panel
	box     *ui.Panel
	message *ui.Label
}

// InteractionState is what the player can reach and read right now.
type InteractionState struct {
	Target  *DoorState // nil if no button is within reach
	Thing   string     // name of something else within reach, like an item
	Message string

	thing    *thing
	button   box3d.Vec3
	showTime float32
}

// ActiveInteraction returns the running interaction of this host, or nil.
func ActiveInteraction(host *engine.Host) *InteractionState { return interactions[host] }

var interactions = map[*engine.Host]*InteractionState{}

func (i *Interaction) Start(ctx engine.Context) {
	host := ctx.Host
	i.state = &InteractionState{}
	interactions[host] = i.state
	ctx.Entity.OnDestroy.Add(func() { delete(interactions, host) })
	i.clips = soundChildren(ctx.Entity)
	if host.Window == nil {
		return
	}
	i.man = &ui.Manager{}
	i.man.Init(host)
	ctx.Entity.OnDestroy.Add(i.man.Clear)
	if tex, err := host.TextureCache().Texture(string(i.HandIcon), textures.TextureFilterLinear); err != nil {
		slog.Error("cannot load the hand icon", "id", i.HandIcon, "error", err)
	} else {
		img := i.man.Add().ToImage()
		img.Init(tex)
		i.hand = img.Base().ToPanel()
		i.hand.AllowClickThrough()
		i.hand.EnableCSSPaint() // blends in the web version too
		layout := i.hand.Base().Layout()
		layout.SetPositioning(ui.PositioningAbsolute)
		layout.SetZ(3)
		layout.Scale(handSize, handSize)
		i.hand.Base().Hide()
	}
	// Kaiju does not draw a label without a panel around it.
	i.box = i.man.Add().ToPanel()
	i.box.Init(nil, ui.ElementTypePanel)
	i.box.DontFitContent()
	i.box.AllowClickThrough()
	i.box.SetColor(matrix.NewColor(0.05, 0.05, 0.05, 1))
	i.box.Base().Layout().SetPositioning(ui.PositioningAbsolute)
	i.box.Base().Layout().SetZ(3)
	i.message = i.man.Add().ToLabel()
	i.message.Init("")
	i.message.SetFontSize(22)
	i.message.SetWrap(false)
	i.box.AddChild(i.message.Base())
	i.box.Base().Hide()
}

func (i *Interaction) Update(ctx engine.Context, dt matrix.Float) {
	host, s := ctx.Host, i.state
	if s.showTime -= float32(dt); s.showTime <= 0 {
		s.Message = ""
	}
	for _, d := range Doors(host) {
		if d.warned {
			i.play(host, "Siren", d.Pos)
		}
		if d.fell || d.rose || d.moved {
			i.playMove(host, d)
		}
		d.warned, d.fell, d.rose, d.moved = false, false, false, false
	}
	pressed := host.Input.Pressed("use")
	if w := host.Window; w != nil {
		// The click that gives the mouse to the game must not press anything.
		pressed = pressed || i.hadCursor && w.Mouse.Pressed(hid.MouseButtonLeft)
		i.hadCursor = w.IsCursorLocked()
	}
	player := Active(host)
	if player == nil {
		s.Target, s.thing, s.Thing = nil, nil, ""
		return
	}
	s.find(host.Physics().World(), Doors(host), things[host], player.eye(), player.forward(), i.Reach)
	if pressed && s.Target != nil {
		i.press(host, s.Target)
	} else if pressed && s.thing != nil {
		s.thing.use(i, host)
	}
}

// find picks the button within reach that is closest to where the eyes point.
// Doors can be so close together that the nearest one is not the one in view.
func (s *InteractionState) find(world box3d.WorldId, doors []*DoorState, others []*thing, eye, look box3d.Vec3, reach float32) {
	s.Target, s.thing, s.Thing = nil, nil, ""
	best := float32(-2) // cosine of the angle to the view, never below -1
	for _, d := range doors {
		if d.Moving() {
			continue
		}
		for _, b := range d.Buttons {
			at := buttonFront(b)
			way := box3d.Sub(at, eye)
			if facing := box3d.Dot(way, look) / max(box3d.Length(way), .001); facing > best && canPress(world, eye, b, reach) {
				s.Target, s.button, best = d, at, facing
			}
		}
	}
	for _, o := range others {
		if !o.on() {
			continue
		}
		at := o.at()
		way := box3d.Sub(at, eye)
		if facing := box3d.Dot(way, look) / max(box3d.Length(way), .001); facing > max(best, .35) && canReach(world, eye, at, o.reach) {
			s.Target, s.thing, s.Thing, s.button, best = nil, o, o.name, at, facing
		}
	}
}

func (i *Interaction) press(host *engine.Host, d *DoorState) {
	if len(d.handles) > 0 && !d.Locked {
		i.play(host, "Lever", d.Pos)
	} else {
		i.play(host, "Button", d.Pos)
	}
	if d.call != nil {
		if text := d.call(); text != "" {
			i.say(locale.T(text))
		}
		return
	}
	if d.Locked {
		i.play(host, "Locked", d.Pos)
		text := lockedText
		if d.Keycard {
			text = keycardText
		}
		i.say(locale.T(text))
		return
	}
	if d.Card > 0 {
		if player := Active(host); player == nil || player.Card() < d.Card {
			i.play(host, "CardNo", d.Pos)
			i.say(fmt.Sprintf(locale.T(cardText), d.Card))
			return
		}
		i.play(host, "CardYes", d.Pos)
	}
	d.Toggle(host)
	i.state.Target = nil
	i.playMove(host, d)
}

// tell shows a text of the game in the language of the player.
func (s *InteractionState) tell(text string, seconds float32) {
	s.Message, s.showTime = locale.T(text), seconds
}

func (i *Interaction) say(text string) {
	i.state.Message, i.state.showTime = text, i.MessageSeconds
}

func (i *Interaction) playMove(host *engine.Host, d *DoorState) {
	kind := "Close"
	if d.Open {
		kind = "Open"
	}
	count := 0 // some doors have fewer sounds
	for i.clips[d.sounds+kind+strconv.Itoa(count+1)] != nil {
		count++
	}
	if count > 0 {
		i.play(host, d.sounds+kind+strconv.Itoa(rand.IntN(count)+1), d.Pos)
	}
}

func (i *Interaction) play(host *engine.Host, name string, at matrix.Vec3) {
	clip, ok := i.clips[name]
	if !ok {
		slog.Warn("missing door sound", "name", name)
		return
	}
	play3D(host, clip.Clip, at.Add(matrix.NewVec3(0, doorHeight/2, 0)), min(1, i.SoundRange/10), i.SoundRange, 1, false)
}

const handSize = 64

func (i *Interaction) LateUpdate(ctx engine.Context, _ matrix.Float) {
	player := Active(ctx.Host)
	if i.man == nil || player == nil {
		return
	}
	w, h := float32(ctx.Host.Window.Width()), float32(ctx.Host.Window.Height())
	scale := max(h/1080, 1) // readable on big screens
	if i.hand != nil {
		if i.state.Target == nil && i.state.thing == nil {
			i.hand.Base().Hide()
		} else {
			x, y := handOffset(player.eye(), player.Yaw, player.Pitch, i.state.button)
			i.hand.Base().Layout().Scale(handSize*scale, handSize*scale)
			i.hand.Base().Layout().SetOffset(w*(.5+x)-handSize*scale/2, h*(.5+y)-handSize*scale/2)
			i.hand.Base().Show()
		}
	}
	if i.state.Message == "" {
		i.box.Base().Hide()
		return
	}
	i.message.SetFontSize(22 * scale)
	i.message.SetText(i.state.Message)
	i.message.SetMaxWidth(w)
	size := i.message.Measure()
	const padX, padY = 12, 6
	i.message.Base().Layout().SetOffset(padX, padY)
	i.box.Base().Layout().Scale(size.X()+2*padX, size.Y()+2*padY)
	i.box.Base().Layout().SetOffset((w-size.X())/2-padX, h*i.MessageHeight)
	i.box.Base().Show()
}

// buttonFront is the face of a button, just in front of the wall that hides its
// origin.
func buttonFront(t *matrix.Transform) box3d.Vec3 {
	const depth = 0.055
	return engine.PhysicsVector(t.WorldPosition().Add(worldDirection(t, matrix.NewVec3(0, 0, depth)).Scale(depth)))
}

// canReach reports whether a button is near the eyes and nothing solid is
// between them.
func canReach(world box3d.WorldId, eye, button box3d.Vec3, reach float32) bool {
	way := box3d.Sub(button, eye)
	if box3d.Length(way) > reach {
		return false
	}
	return !box3d.WorldCastRayClosest(world, eye, way, box3d.DefaultQueryFilter()).Hit
}

// edgeDepth is how far a button may lie behind something solid. The tunnels have
// unseen walls that stand out in front of the buttons.
const edgeDepth = .25

// canPress reports whether a button can be used from here: from its front side,
// with at most an edge in the way.
func canPress(world box3d.WorldId, eye box3d.Vec3, button *matrix.Transform, reach float32) bool {
	front := buttonFront(button)
	if canReach(world, eye, front, reach) {
		return true
	}
	way := box3d.Sub(front, eye)
	length := box3d.Length(way)
	if length > reach || box3d.Dot(way, engine.PhysicsVector(worldDirection(button, matrix.NewVec3(0, 0, 1)))) > -.1 {
		return false
	}
	hit := box3d.WorldCastRayClosest(world, eye, way, box3d.DefaultQueryFilter())
	return length*(1-hit.Fraction) <= edgeDepth
}

// handOffset places the hand like the original: over the button while the
// player looks at it, otherwise towards the edge on that side. The result is a
// part of the screen size, from the centre to the right and down.
func handOffset(eye box3d.Vec3, yaw, pitch float64, button box3d.Vec3) (x, y float32) {
	d := box3d.Sub(button, eye)
	flat := math.Hypot(float64(d.X), float64(d.Z))
	right := yaw - math.Atan2(-float64(d.X), -float64(d.Z))*180/math.Pi
	down := pitch - math.Atan2(float64(d.Y), flat)*180/math.Pi
	return edge(right), edge(down)
}

func edge(angle float64) float32 {
	angle = min(max(math.Remainder(angle, 360), -90), 90)
	return float32(math.Sin(angle*math.Pi/180) / 3)
}
