package gameplay

import (
	"math"
	"math/rand/v2"

	"game/sim"
	"kaijuengine.com/engine"
	stageaudio "kaijuengine.com/engine_entity_data/engine_entity_data_audio"
	"kaijuengine.com/matrix"
	"kaijuengine.com/platform/audio"
)

// Fan turns its child "Rotor" and switches itself on and off at random. Its
// other children are the sound objects On, Off and Loop.
//
//kaiju:component game.Fan
type Fan struct {
	Speed      float32     `default:"300" tip:"Degrees per second at full speed."`
	Axis       matrix.Vec3 `default:"1,0,0" tip:"Axis of the rotor, in its own space."`
	MinSeconds float32     `default:"15" tip:"Shortest time until it may switch on or off."`
	MaxSeconds float32     `default:"30" tip:"Longest time until it may switch on or off."`
	SoundRange float32     `default:"8" tip:"Distance at which the fan fades out, in metres."`

	rotor *engine.Entity
	rest  matrix.Vec3
	motor sim.Fan
	clips map[string]*stageaudio.Player
	hum   audio.VoiceHandle
}

func (f *Fan) Start(ctx engine.Context) {
	f.clips = soundChildren(ctx.Entity)
	for _, child := range ctx.Entity.Children {
		if child.Name() == "Rotor" {
			f.rotor, f.rest = child, child.Transform.Rotation()
		}
	}
	host := ctx.Host
	ctx.Entity.OnDestroy.Add(func() {
		if out := host.Audio(); out != nil && f.hum != 0 {
			out.Stop(f.hum)
		}
	})
	f.motor = sim.Fan{On: rand.IntN(2) == 0}
	if f.motor.On {
		f.motor.Speed = 1
	}
}

func (f *Fan) Update(ctx engine.Context, dt matrix.Float) {
	wasOn := f.motor.On
	f.motor.Update(float64(dt), func() (float64, bool) {
		wait := f.MinSeconds + rand.Float32()*max(f.MaxSeconds-f.MinSeconds, 0)
		return float64(wait), rand.IntN(2) == 0
	})
	f.turn()
	if f.motor.On != wasOn {
		f.play(ctx, map[bool]string{true: "On", false: "Off"}[f.motor.On], 1, false)
	}
	out := ctx.Host.Audio()
	if out == nil {
		return
	}
	gain := float32(f.motor.Speed)
	switch running := f.hum != 0 && out.IsValidVoiceHandle(f.hum); {
	case running && gain < .02:
		out.Stop(f.hum)
	case running:
		out.Move3D(f.hum, ctx.Entity.Transform.WorldPosition(), min(1, f.SoundRange/8), f.SoundRange, gain)
	case gain >= .02:
		f.hum = f.play(ctx, "Loop", gain, true)
	}
}

func (f *Fan) turn() {
	if f.rotor != nil {
		angle := matrix.Float(math.Mod(f.motor.Turns*float64(f.Speed), 360))
		f.rotor.Transform.SetRotation(f.rest.Add(f.Axis.Scale(angle)))
	}
}

func (f *Fan) play(ctx engine.Context, name string, gain float32, loop bool) audio.VoiceHandle {
	out, clip := ctx.Host.Audio(), f.clips[name]
	if out == nil || clip == nil || clip.Clip == nil {
		return 0
	}
	return out.Play3D(clip.Clip, ctx.Entity.Transform.WorldPosition(), min(1, f.SoundRange/8), f.SoundRange, gain, loop)
}
