package gameplay

import "testing"

func TestJukeboxFadesOutBeforeTheNextTrack(t *testing.T) {
	var j jukebox
	menu := &track{id: "menu", volume: 1, fadeIn: 1, fadeOut: 2}
	intro := &track{id: "intro", volume: 0.5, fadeIn: 1, fadeOut: 2}
	j.request(menu)
	if !j.step(0) || j.current.id != "menu" || j.gain() != 0 {
		t.Fatalf("first track should start silent: %+v", j)
	}
	if j.step(0.5) || j.gain() != 0.5 {
		t.Errorf("half faded in: %v", j.gain())
	}
	j.step(5)
	j.request(intro)
	if j.step(1) || j.current.id != "menu" || j.gain() != 0.5 {
		t.Errorf("old track should fade first: %+v", j)
	}
	if !j.step(1) || j.current.id != "intro" || j.gain() != 0 {
		t.Errorf("next track should start silent: %+v", j)
	}
	if j.step(1); j.gain() != 0.5 {
		t.Errorf("own volume of the track: %v", j.gain())
	}
	j.release(intro)
	j.release(menu)
	if !j.step(2) || j.current.id != "" {
		t.Errorf("nothing requested should end in silence: %+v", j)
	}
}

func TestJukeboxReturnsToTheEarlierTrack(t *testing.T) {
	var j jukebox
	menu, credits := &track{id: "menu", volume: 1}, &track{id: "credits", volume: 1}
	j.request(menu)
	j.step(1)
	j.request(credits)
	j.step(1)
	if j.current.id != "credits" {
		t.Errorf("latest request should win: %+v", j)
	}
	j.release(credits)
	j.step(1)
	if j.current.id != "menu" {
		t.Errorf("menu should return: %+v", j)
	}
}

func TestJukeboxKeepsPlayingTheSameTrack(t *testing.T) {
	var j jukebox
	first, second := &track{id: "menu", volume: 1}, &track{id: "menu", volume: 1}
	j.request(first)
	j.step(1)
	j.step(1)
	j.release(first)
	j.request(second)
	if j.step(1) || j.gain() != 1 {
		t.Errorf("same track must not restart: %+v", j)
	}
}
