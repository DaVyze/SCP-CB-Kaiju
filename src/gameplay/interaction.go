package gameplay

import (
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

const lockedText = "Die Tür scheint abgeschlossen zu sein."

// Interaction lets the player press the nearest button with the "use" action
// or the left mouse button, and marks it with a hand. Its children are sound
// objects: Button, Locked, Open1 to Open3 and Close1 to Close3.
//
//kaiju:component game.Interaction
type Interaction struct {
	Reach          float32            `default:"0.7" tip:"How far away from the eyes a button can be, in metres."`
	SoundRange     float32            `default:"10" tip:"Distance at which door sounds fade out, in metres."`
	MessageSeconds float32            `default:"5" tip:"How long messages stay on the screen."`
	HandIcon       content_id.Texture `tip:"Picture that marks a button within reach."`

	clips     map[string]*stageaudio.Player
	state     *InteractionState
	hadCursor bool // the mouse already belonged to the game last tick

	man     *ui.Manager
	hand    *ui.Panel
	message *ui.Label
}

// InteractionState is what the player can reach and read right now.
type InteractionState struct {
	Target  *DoorState // nil if no button is within reach
	Message string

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
		layout := i.hand.Base().Layout()
		layout.SetPositioning(ui.PositioningAbsolute)
		layout.SetZ(3)
		layout.Scale(handSize, handSize)
		i.hand.Base().Hide()
	}
	i.message = i.man.Add().ToLabel()
	i.message.Init("")
	i.message.SetFontSize(22)
	i.message.SetWrap(false)
	i.message.Base().Layout().SetPositioning(ui.PositioningAbsolute)
	i.message.Base().Layout().SetZ(3)
	i.message.Base().Hide()
}

func (i *Interaction) Update(ctx engine.Context, dt matrix.Float) {
	host, s := ctx.Host, i.state
	if s.showTime -= float32(dt); s.showTime <= 0 {
		s.Message = ""
	}
	pressed := host.Input.Pressed("use")
	if w := host.Window; w != nil {
		// The click that gives the mouse to the game must not press anything.
		pressed = pressed || i.hadCursor && w.Mouse.Pressed(hid.MouseButtonLeft)
		i.hadCursor = w.IsCursorLocked()
	}
	player := Active(host)
	if player == nil {
		s.Target = nil
		return
	}
	s.find(host, player.eye(), i.Reach)
	if pressed && s.Target != nil {
		i.press(host, s.Target)
	}
}

func (s *InteractionState) find(host *engine.Host, eye box3d.Vec3, reach float32) {
	s.Target = nil
	for _, d := range Doors(host) {
		if d.Moving() {
			continue
		}
		for _, b := range d.Buttons {
			at := buttonFront(b)
			if canReach(host.Physics().World(), eye, at, reach) {
				s.Target, s.button, reach = d, at, box3d.Length(box3d.Sub(at, eye))
			}
		}
	}
}

func (i *Interaction) press(host *engine.Host, d *DoorState) {
	i.play(host, "Button", d)
	if d.Locked {
		i.play(host, "Locked", d)
		i.state.Message, i.state.showTime = locale.T(lockedText), i.MessageSeconds
		return
	}
	d.Open = !d.Open
	i.state.Target = nil
	kind := "Close"
	if d.Open {
		kind = "Open"
	}
	i.play(host, kind+strconv.Itoa(rand.IntN(3)+1), d)
}

func (i *Interaction) play(host *engine.Host, name string, d *DoorState) {
	clip, ok := i.clips[name]
	if !ok {
		slog.Warn("missing door sound", "name", name)
		return
	}
	if audio := host.Audio(); audio != nil && clip.Clip != nil {
		host.FollowAudioCamera()
		audio.Play3D(clip.Clip, d.Pos.Add(matrix.NewVec3(0, doorHeight/2, 0)), min(1, i.SoundRange/10), i.SoundRange, 1, false)
	}
}

const handSize = 64

func (i *Interaction) LateUpdate(ctx engine.Context, _ matrix.Float) {
	player := Active(ctx.Host)
	if i.man == nil || player == nil {
		return
	}
	w, h := float32(ctx.Host.Window.Width()), float32(ctx.Host.Window.Height())
	if i.hand != nil {
		if i.state.Target == nil {
			i.hand.Base().Hide()
		} else {
			x, y := handOffset(player.eye(), player.Yaw, player.Pitch, i.state.button)
			i.hand.Base().Layout().SetOffset(w*(.5+x)-handSize/2, h*(.5+y)-handSize/2)
			i.hand.Base().Show()
		}
	}
	if i.state.Message == "" {
		i.message.Base().Hide()
		return
	}
	i.message.SetText(i.state.Message)
	i.message.SetMaxWidth(w)
	size := i.message.Measure()
	i.message.Base().Layout().SetOffset((w-size.X())/2, h/2+200)
	i.message.Base().Show()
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
