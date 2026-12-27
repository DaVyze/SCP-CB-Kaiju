package gameplay

import (
	"slices"
	"testing"

	"kaijuengine.com/platform/audio"
)

func TestTalk(t *testing.T) {
	var k talk
	k.add("a", 1, 2)
	k.clock = 1
	k.add("b", 2, 5)
	if len(k.now()) != 2 {
		t.Errorf("%v talk, want both", k.now())
	}
	k.clock = 3
	if got := k.hush(); !slices.Equal(got, []audio.VoiceHandle{2}) || k.busy() {
		t.Errorf("stopped %v, busy %v", got, k.busy())
	}
}
