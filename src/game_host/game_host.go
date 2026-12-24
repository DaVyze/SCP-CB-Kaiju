package game_host

import (
	_ "embed"
	"log/slog"

	"kaijuengine.com/engine"
	"kaijuengine.com/engine/stages"
	"kaijuengine.com/platform/hid"
)

//go:embed input_actions.json
var inputActions []byte

type GameHost struct {
	// Developer should fill in structure and NewGameHost as needed
}

func NewGameHost(host *engine.Host) *GameHost {
	config, err := hid.ParseActionConfig(inputActions)
	if err == nil {
		host.Input, err = hid.NewActionMap(config)
	}
	if err != nil {
		slog.Error("invalid game_host/input_actions.json", "error", err)
		host.Close()
	}
	return &GameHost{}
}

func (g *GameHost) MainLoaded(host *engine.Host, mainStage stages.LoadResult) {
	// Define actions in Settings → Input actions, save and rebuild.
	// Read host.Input.Pressed(name), Held(name) or Value(name) in a gameplay update.
}