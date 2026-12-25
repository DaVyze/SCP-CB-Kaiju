package gameplay

import (
	"fmt"
	"log/slog"
	"math/rand/v2"

	"kaijuengine.com/engine"
	stageaudio "kaijuengine.com/engine_entity_data/engine_entity_data_audio"
	"kaijuengine.com/matrix"
	"kaijuengine.com/platform/audio"
)

// Breathing lets the player pant while the sprint key is held with little
// stamina left. Its children are sound objects: Breath0 for the moment of
// exhaustion and Breath1 to Breath3 for the way there.
//
//kaiju:component game.Breathing
type Breathing struct {
	Volume float32 `default:"1" clamp:"1,0,1" tip:"Loudness of the breath when exhausted."`

	clips map[string]*stageaudio.Player
	voice audio.VoiceHandle
}

// breath chooses the clip and its loudness as in the original, with n from 0
// to 2. Above half stamina nothing is heard.
func breath(stamina float64, n int) (clip string, gain float32) {
	switch {
	case stamina < 5:
		return "Breath0", 1
	case stamina < 50:
		return fmt.Sprint("Breath", n+1), float32((70 - stamina) / 70)
	}
	return "", 0
}

func (b *Breathing) Start(ctx engine.Context) {
	b.clips = soundChildren(ctx.Entity)
	b.voice = audio.InvalidVoiceHandle
}

func (b *Breathing) LateUpdate(ctx engine.Context, _ matrix.Float) {
	player, out := Active(ctx.Host), ctx.Host.Audio()
	if player == nil || out == nil || !player.sprintHeld || out.IsValidVoiceHandle(b.voice) {
		return
	}
	name, gain := breath(player.Stamina.Value, rand.IntN(3))
	if name == "" {
		return
	}
	clip, ok := b.clips[name]
	if !ok {
		slog.Warn("missing breath sound", "name", name)
		return
	}
	if clip.Clip != nil {
		b.voice = out.PlayWithGain(clip.Clip, b.Volume*gain)
		player.Breaths++
	}
}
