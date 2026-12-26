package gameplay

import (
	"kaijuengine.com/engine"
	"kaijuengine.com/matrix"
	"kaijuengine.com/platform/audio"
)

// maxShots is how many single sounds may play in the rooms at once. The mixer
// of the engine keeps 16 voices and crashes as soon as that many single sounds
// leave no room for the others.
const maxShots = 12

// shots are the single sounds that are still playing, the oldest first.
var shots = map[*engine.Host][]audio.VoiceHandle{}

// play3D starts a sound at a place in the world. All components use it instead
// of audio.Play3D, see maxShots.
func play3D(host *engine.Host, clip *audio.AudioClip, at matrix.Vec3, inner, outer, gain float32, loop bool) audio.VoiceHandle {
	out := host.Audio()
	if out == nil || clip == nil {
		return audio.InvalidVoiceHandle
	}
	host.FollowAudioCamera()
	if !loop {
		if _, known := shots[host]; !known {
			host.OnClose.Add(func() { delete(shots, host) })
		}
		shots[host] = makeRoom(shots[host], out.IsValidVoiceHandle, out.Stop)
	}
	voice := out.Play3D(clip, at, inner, outer, gain, loop)
	if !loop && voice != audio.InvalidVoiceHandle {
		shots[host] = append(shots[host], voice)
	}
	return voice
}

// makeRoom forgets finished sounds and stops the oldest ones until another fits.
func makeRoom(playing []audio.VoiceHandle, valid func(audio.VoiceHandle) bool, stop func(audio.VoiceHandle)) []audio.VoiceHandle {
	left := make([]audio.VoiceHandle, 0, maxShots)
	for _, v := range playing {
		if valid(v) {
			left = append(left, v)
		}
	}
	for len(left) >= maxShots {
		stop(left[0])
		left = left[1:]
	}
	return left
}
