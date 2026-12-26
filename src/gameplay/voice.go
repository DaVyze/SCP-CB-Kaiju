package gameplay

import (
	"log/slog"

	"kaijuengine.com/engine"
	"kaijuengine.com/engine_entity_data/content_id"
	"kaijuengine.com/matrix"
	"kaijuengine.com/platform/audio"
)

// Voice is a recording, stored compressed like music but heard like a sound
// from a place. With Loop it plays all the time, otherwise another component
// plays it, like the opening. The sound objects of Kaiju only take WAV files,
// which are ten times as big.
//
//kaiju:component game.Voice
type Voice struct {
	Clip   content_id.Music `tip:"The recording, an Ogg file with one channel."`
	Loop   bool             `tip:"Play from the start of the stage on, again and again."`
	Volume float32          `default:"1" clamp:"1,0,1" tip:"Loudness relative to the sound option."`
	Radius float32          `default:"14" tip:"Distance at which a looping voice fades out, in metres."`

	state *voiceState
}

type voiceState struct {
	Voice
	host    *engine.Host
	clip    *audio.AudioClip
	failed  bool
	playing audio.VoiceHandle
}

var voices = map[*engine.Host]map[engine.EntityId]*voiceState{}

func (v *Voice) Start(ctx engine.Context) {
	host, id := ctx.Host, ctx.Entity.Id()
	s := &voiceState{Voice: *v, host: host}
	v.state = s
	if voices[host] == nil {
		voices[host] = map[engine.EntityId]*voiceState{}
	}
	voices[host][id] = s
	ctx.Entity.OnDestroy.Add(func() {
		delete(voices[host], id)
		if out := host.Audio(); out != nil && s.playing != 0 {
			out.Stop(s.playing)
		}
	})
}

func (v *Voice) Update(ctx engine.Context, _ matrix.Float) {
	s := v.state
	if !s.Loop || s.playing != 0 || s.failed {
		return
	}
	if clip := s.load(); clip != nil {
		s.playing = play3D(ctx.Host, clip, ctx.Entity.Transform.WorldPosition(), min(1, s.Radius/2), s.Radius, s.Volume, true)
	}
}

// load gives the recording, or nil without a sound device. The engine keeps it.
func (s *voiceState) load() *audio.AudioClip {
	out := s.host.Audio()
	if s.clip != nil || s.failed || out == nil {
		return s.clip
	}
	clip, err := out.LoadSound(s.host.AssetDatabase(), string(s.Clip))
	if err != nil {
		slog.Error("cannot load a voice", "clip", s.Clip, "error", err)
		s.failed = true
		return nil
	}
	s.clip = clip
	return clip
}
