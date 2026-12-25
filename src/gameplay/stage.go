package gameplay

import (
	"log/slog"

	"kaijuengine.com/engine"
	"kaijuengine.com/engine/stages"
)

var stageRoots = map[*engine.Host][]*engine.Entity{}

// SetStage remembers the loaded stage, so SwitchStage can remove it.
func SetStage(host *engine.Host, loaded stages.LoadResult) {
	stageRoots[host] = loaded.Roots
	adoptLighting(host)
}

// SwitchStage replaces the running stage. It is safe to call from the old
// stage's own callbacks. The old stage stays if the new one cannot be read.
func SwitchStage(host *engine.Host, id string) {
	data, err := host.AssetDatabase().Read(id)
	if err != nil {
		slog.Error("cannot read stage", "stage", id, "error", err)
		return
	}
	next, err := stages.Deserialize(data)
	if err != nil {
		slog.Error("cannot load stage", "stage", id, "error", err)
		return
	}
	host.RunNextFrame(func() {
		for _, root := range stageRoots[host] {
			host.DestroyEntity(root)
		}
		delete(stageRoots, host)
		// Kaiju keeps the lamps of destroyed entities. They would shine again in
		// the next stage and wash out the ray traced shadows.
		host.Lighting().Lights.Clear()
		// Destroyed entities free their IDs on the following frame.
		host.RunAfterFrames(2, func() {
			host.SetSimulationPaused(false)
			SetStage(host, next.Load(host))
		})
	})
}
