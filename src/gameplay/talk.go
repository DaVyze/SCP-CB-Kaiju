package gameplay

import (
	"slices"

	"kaijuengine.com/engine"
	"kaijuengine.com/platform/audio"
)

// talk knows who is speaking, so that nobody talks over somebody else.
type talk struct {
	clock     float64 // seconds
	sentences []sentence
}

type sentence struct {
	name  string
	voice audio.VoiceHandle
	until float64
}

func (t *talk) add(name string, voice audio.VoiceHandle, seconds float64) {
	t.sentences = append(t.sentences, sentence{name, voice, t.clock + seconds})
}

// now gives the sentences that can be heard.
func (t *talk) now() []sentence {
	t.sentences = slices.DeleteFunc(t.sentences, func(s sentence) bool { return s.until <= t.clock })
	return t.sentences
}

func (t *talk) busy() bool { return len(t.now()) > 0 }

// hush ends all sentences and gives their voices to stop.
func (t *talk) hush() (voices []audio.VoiceHandle) {
	for _, s := range t.now() {
		voices = append(voices, s.voice)
	}
	t.sentences = nil
	return voices
}

// IntroTalk names the sentences of the opening that can be heard right now.
func IntroTalk(host *engine.Host) []string {
	names := []string{}
	if s := intros[host]; s != nil {
		for _, one := range s.talk.now() {
			names = append(names, one.name)
		}
	}
	return names
}
