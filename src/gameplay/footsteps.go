package gameplay

import (
	"fmt"
	"log/slog"
	"math"
	"math/rand/v2"
	"strings"

	"kaijuengine.com/box3d"
	"kaijuengine.com/engine"
	stageaudio "kaijuengine.com/engine_entity_data/engine_entity_data_audio"
	"kaijuengine.com/matrix"
)

const stepVariants = 8

// Footsteps plays a sound for each step of the player. Its children are sound
// objects named like the clips: Step1 to Step8, Run1, StepMetal1, RunMetal1.
//
//kaiju:component game.Footsteps
type Footsteps struct {
	Volume float32 `default:"1" clamp:"1,0,1" tip:"Loudness of steps while standing upright."`

	clips map[string]*stageaudio.Player
	steps int
}

// StepClip names the sound for a step, with n from 0 to 7.
func StepClip(metal, run bool, n int) string {
	name := "Step"
	if run {
		name = "Run"
	}
	if metal {
		name += "Metal"
	}
	return fmt.Sprint(name, n+1)
}

// stepGain lowers steps to 40 % while crouched.
func stepGain(crouch float64) float32 { return float32(1 - 0.6*crouch) }

func (f *Footsteps) Start(ctx engine.Context) {
	f.clips = soundChildren(ctx.Entity)
}

// soundChildren finds the clips of the sound objects below an entity by name.
func soundChildren(e *engine.Entity) map[string]*stageaudio.Player {
	clips := map[string]*stageaudio.Player{}
	for _, child := range e.Children {
		for _, data := range child.NamedData(stageaudio.SoundBindingKey()) {
			if p, ok := data.(*stageaudio.Player); ok {
				clips[child.Name()] = p
			}
		}
	}
	return clips
}

func (f *Footsteps) LateUpdate(ctx engine.Context, _ matrix.Float) {
	player := Active(ctx.Host)
	if player == nil || player.Steps == f.steps {
		return
	}
	f.steps = player.Steps
	name := StepClip(onMetal(ctx.Host, player.Pos), player.Sprinting, rand.IntN(stepVariants))
	clip, ok := f.clips[name]
	if !ok {
		slog.Warn("missing step sound", "name", name)
		return
	}
	if audio := ctx.Host.Audio(); audio != nil && clip.Clip != nil {
		audio.PlayWithGain(clip.Clip, f.Volume*stepGain(player.Motion.Crouch))
	}
}

// OnMetal tells the tests how the next step of the player sounds.
func OnMetal(host *engine.Host, player *PlayerState) bool { return onMetal(host, player.Pos) }

// footRadius keeps a foot from slipping through the gaps of a grate.
const footRadius = 0.12

// onMetal looks for a collision body named "...Metal" below the player. It
// tests a whole foot, because grates are single bars lying on the floor.
func onMetal(host *engine.Host, pos box3d.Vec3) bool {
	physics := host.Physics()
	below := func(dx, dz float64) (metal bool, height float32, ok bool) {
		from := pos
		from.X += float32(dx)
		from.Z += float32(dz)
		hit := box3d.WorldCastRayClosest(physics.World(), from, box3d.Vec3{Y: -1}, box3d.DefaultQueryFilter())
		entry, ok := physics.FindHit(hit)
		return ok && strings.HasSuffix(entry.Entity.Name(), "Metal"), hit.Point.Y, ok
	}
	metal, floor, ok := below(0, 0)
	if metal || !ok {
		return metal
	}
	for i := range 16 {
		sin, cos := math.Sincos(float64(i) * math.Pi / 4)
		r := footRadius / float64(1+i/8) // an outer and an inner ring
		// Metal at another height is a rail or a step beside the foot.
		if metal, height, _ := below(r*cos, r*sin); metal && math.Abs(float64(height-floor)) < 0.05 {
			return true
		}
	}
	return false
}
