package gameplay

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"kaijuengine.com/platform/audio"
	"kaijuengine.com/soloud"
)

func TestMakeRoom(t *testing.T) {
	var playing []audio.VoiceHandle
	for v := range audio.VoiceHandle(maxShots + 2) {
		playing = append(playing, v+1)
	}
	var stopped []audio.VoiceHandle
	left := makeRoom(playing, func(v audio.VoiceHandle) bool { return v != 2 }, func(v audio.VoiceHandle) { stopped = append(stopped, v) })
	if !slices.Equal(stopped, []audio.VoiceHandle{1, 3}) || len(left) != maxShots-1 || left[0] != 4 {
		t.Errorf("stopped %v, left %v", stopped, left)
	}
}

// The mixer has to survive as many single sounds as play3D allows, along with
// the loops of the fans, lamps and machines.
func TestMixerSurvivesShots(t *testing.T) {
	s := soloud.NewSoloud()
	s.Init(soloud.CLIP_ROUNDOFF, soloud.NULLDRIVER, 44100, 4096, 2)
	defer s.Deinit()
	w := soloud.NewWav()
	w.LoadRawWave(make([]float32, 44100), 44100, 44100, 1, true, false)
	for n := range maxShots + 40 {
		h := s.Play3d(&w.AudioSource, 0, 0, 0, 0, 0, 0, 1, true, 0)
		s.SetInaudibleBehavior(h, n < maxShots, false)
		s.SetPause(h, false)
	}
	s.MixSigned16(make([]int16, 4096*2), 4096) // panics with too many
}

func TestAllSoundsAreLimited(t *testing.T) {
	files, _ := filepath.Glob("*.go")
	for _, file := range files {
		text, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if name := filepath.Base(file); !strings.HasPrefix(name, "sounds") && strings.Contains(string(text), ".Play3D(") {
			t.Errorf("%s calls Play3D itself, use play3D", name)
		}
	}
}
