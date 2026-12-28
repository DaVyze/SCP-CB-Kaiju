//go:build ai_driver

package gameplay

import (
	"fmt"
	"log/slog"
	"os"
	"strings"

	"game/level"
	"game/options"
	"kaijuengine.com/matrix"
)

// Only builds for tools/playtest.sh have this: PLAYTEST_START="x y z yaw" lets
// a test begin in any room, PLAYTEST_PITCH looks up by some degrees.
// PLAYTEST_SEED is the seed the page for a new game proposes.
// Without PLAYTEST_BREACH=1 all stays peaceful.
// PLAYTEST_DOORS=1 lets SCP-173 open every door it wants to.
// PLAYTEST_CARD=5 opens doors as if the player had a key card of that level.
// PLAYTEST_BAG="Card1 Eyedrops" puts items into the bag.
// PLAYTEST_914="Very Fine" starts SCP-914 at once with that setting.
// PLAYTEST_INTRO=lobby starts the opening later: leave, way, door, lobby,
// chamber or loose. With Main, office starts just after the opening.
// PLAYTEST_NO_EFFECTS=1 draws without camera effects, like the browser.
// PLAYTEST_ALL_ROOMS=1 also draws the rooms nobody can see.
func init() {
	peaceful = os.Getenv("PLAYTEST_BREACH") == ""
	everyDoor = os.Getenv("PLAYTEST_DOORS") != ""
	if os.Getenv("PLAYTEST_NO_EFFECTS") != "" {
		cameraEffects = false
	}
	fmt.Sscan(os.Getenv("PLAYTEST_CARD"), &playtestCard)
	playtestSetting = os.Getenv("PLAYTEST_914")
	playtestBag = strings.Fields(os.Getenv("PLAYTEST_BAG"))
	playtestIntro = os.Getenv("PLAYTEST_INTRO")
	drawAllRooms = os.Getenv("PLAYTEST_ALL_ROOMS") != ""
	if text := os.Getenv("PLAYTEST_SEED"); text != "" {
		seed, err := level.ParseSeed(text)
		if err != nil {
			slog.Error("PLAYTEST_SEED is no seed", "value", text, "error", err)
		}
		newSeed = func() level.Seed { return seed }
	}
	if playtestIntro == "office" {
		running = &Game{Intro: true, Danger: options.Normal, Seed: newSeed()}
	}
	playtestStart = func(t *matrix.Transform) float64 {
		text := os.Getenv("PLAYTEST_START")
		if text == "" {
			return 0
		}
		var x, y, z, yaw, pitch float32
		if _, err := fmt.Sscan(text, &x, &y, &z, &yaw); err != nil {
			slog.Error("PLAYTEST_START needs x y z yaw", "value", text, "error", err)
			return 0
		}
		t.SetWorldPosition(matrix.NewVec3(matrix.Float(x), matrix.Float(y), matrix.Float(z)))
		t.SetRotation(matrix.NewVec3(0, matrix.Float(yaw), 0))
		if text = os.Getenv("PLAYTEST_PITCH"); text != "" {
			if _, err := fmt.Sscan(text, &pitch); err != nil {
				slog.Error("PLAYTEST_PITCH needs degrees", "value", text, "error", err)
			}
		}
		return float64(pitch)
	}
}
