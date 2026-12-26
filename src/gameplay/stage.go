package gameplay

import (
	"log/slog"

	"game/level"
	"kaijuengine.com/engine"
	"kaijuengine.com/engine/stages"
)

// Game is what the player chose for a new game.
type Game struct {
	Seed     level.Seed
	Explorer bool // nothing can hurt the player
}

// running is the game in progress, nil in the start menu and in a stage that
// was started directly, like from the editor. That has the fixed map.
var running *Game

// Running gives the game in progress, or nil.
func Running() *Game { return running }

// label describes the game in the pause menu.
func (g *Game) label() string {
	if g == nil {
		return ""
	}
	text := " · Seed " + g.Seed.String()
	if g.Explorer {
		text += " · Explorer"
	}
	return text
}

// newSeed proposes the seed of a new game. Tests set their own.
var newSeed = level.RandomSeed

var stageRoots = map[*engine.Host][]*engine.Entity{}

// SetStage remembers the loaded stage, so SwitchStage can remove it.
func SetStage(host *engine.Host, loaded stages.LoadResult) {
	stageRoots[host] = loaded.Roots
	adoptLighting(host)
}

// SwitchStage replaces the running stage. It is safe to call from the old
// stage's own callbacks. The old stage stays if the new one cannot be read.
// For a game the rooms of the new stage form the map of its seed.
func SwitchStage(host *engine.Host, id string, game *Game) {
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
	if game != nil {
		if err := ArrangeStage(&next, game.Seed); err != nil {
			slog.Error("cannot build the map, the fixed one is used", "seed", game.Seed, "error", err)
		}
	}
	host.RunNextFrame(func() {
		running = game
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
