//go:build ai_driver

package gameplay

import (
	"fmt"
	"log/slog"
	"os"

	"kaijuengine.com/matrix"
)

// Only builds for tools/playtest.sh have this: PLAYTEST_START="x y z yaw" lets
// a test begin in any room, PLAYTEST_PITCH looks up by some degrees.
// PLAYTEST_ALL_ROOMS=1 also draws the rooms nobody can see.
func init() {
	drawAllRooms = os.Getenv("PLAYTEST_ALL_ROOMS") != ""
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
