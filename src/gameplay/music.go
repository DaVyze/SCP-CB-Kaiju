package gameplay

import (
	"log/slog"
	"slices"

	"kaijuengine.com/engine"
	"kaijuengine.com/engine_entity_data/content_id"
	"kaijuengine.com/platform/audio"
)

// Music asks for a track while its stage is loaded. Like in the original the
// old track fades out completely before the next one starts.
//
//kaiju:component game.Music
type Music struct {
	Track   content_id.Music `tip:"Looping background music. Leave blank for silence."`
	Volume  float32          `default:"1" clamp:"1,0,1" tip:"Loudness relative to the music option."`
	FadeIn  float32          `default:"0.5" tip:"Seconds until the track has its full volume."`
	FadeOut float32          `default:"2" tip:"Seconds until the track is silent when another one follows."`
}

func (c *Music) Start(ctx engine.Context) {
	stop := playMusic(ctx.Host, track{string(c.Track), c.Volume, c.FadeIn, c.FadeOut})
	ctx.Entity.OnDestroy.Add(stop)
}

type track struct {
	id                      string
	volume, fadeIn, fadeOut float32
}

// jukebox plays the latest requested track. It outlives the stages, so music
// can fade over a change and goes on when the next stage wants the same.
type jukebox struct {
	requests []*track
	current  track
	level    float32 // 0 to 1, how far the current track is faded in
	voice    audio.VoiceHandle
}

func (j *jukebox) request(t *track) { j.requests = append(j.requests, t) }

func (j *jukebox) release(t *track) {
	j.requests = slices.DeleteFunc(j.requests, func(r *track) bool { return r == t })
}

func (j *jukebox) gain() float32 { return min(max(j.level*j.current.volume, 0), 1) }

// step fades by dt seconds. It reports true when current has become another
// track, which then has to start.
func (j *jukebox) step(dt float32) bool {
	want := track{}
	if n := len(j.requests); n > 0 {
		want = *j.requests[n-1]
	}
	if want.id == j.current.id {
		j.current = want
		j.level = min(1, j.level+fade(dt, want.fadeIn))
		return false
	}
	j.level -= fade(dt, j.current.fadeOut)
	if j.current.id != "" && j.level > 0 {
		return false
	}
	j.current, j.level = want, 0
	return true
}

func fade(dt, seconds float32) float32 {
	if seconds <= 0 {
		return 1
	}
	return dt / seconds
}

var jukeboxes = map[*engine.Host]*jukebox{}

// playMusic requests a track until the returned function is called.
func playMusic(host *engine.Host, t track) (stop func()) {
	j := jukeboxes[host]
	if j == nil {
		j = &jukebox{}
		jukeboxes[host] = j
		// The game clock stands still while paused, the UI clock does not.
		host.UIUpdater.AddUpdate(func(dt float64) {
			// UI updates run side by side, and the options page changes the
			// volume in one of them. The mixer allows only one at a time.
			host.RunNextFrame(func() {
				// Loading a stage takes one long frame, which must not skip the fade.
				j.update(host, min(float32(dt), 0.1))
			})
		})
	}
	j.request(&t)
	return func() { j.release(&t) }
}

func (j *jukebox) update(host *engine.Host, dt float32) {
	a := host.Audio()
	if a == nil {
		return
	}
	if !j.step(dt) {
		a.SetMusicVoiceGain(j.voice, j.gain())
		return
	}
	a.Stop(j.voice)
	j.voice = audio.InvalidVoiceHandle
	if j.current.id == "" {
		return
	}
	clip, err := a.LoadMusic(host.AssetDatabase(), j.current.id)
	if err != nil {
		slog.Error("cannot load music", "track", j.current.id, "error", err)
		return
	}
	j.voice = a.PlayMusicVoice(clip, j.gain())
}

// NowPlaying gives the ID and the current loudness of the music for tests.
func NowPlaying(host *engine.Host) (id string, gain float32) {
	if j := jukeboxes[host]; j != nil {
		return j.current.id, j.gain()
	}
	return "", 0
}
