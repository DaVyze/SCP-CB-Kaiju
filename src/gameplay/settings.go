package gameplay

import (
	"log/slog"
	"path/filepath"
	"slices"

	"game/options"
	"kaijuengine.com/engine"
	"kaijuengine.com/platform/filesystem"
	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/gpu_types"
)

// Settings are the active options. LoadSettings fills them at startup.
var Settings = options.Defaults

func settingsPath() (string, error) {
	dir, err := filesystem.GameDirectory()
	return filepath.Join(dir, "options.json"), err
}

func LoadSettings(host *engine.Host) {
	if path, err := settingsPath(); err == nil {
		Settings = options.Load(path)
	}
	applyVolume(host)
	applyVSync(host)
}

func saveSettings() {
	path, err := settingsPath()
	if err == nil {
		err = Settings.Save(path)
	}
	if err != nil {
		slog.Error("cannot save options", "error", err)
	}
}

func applyVolume(host *engine.Host) {
	if a := host.Audio(); a != nil {
		a.SetSoundVolume(Settings.Volume)
		a.SetMusicVolume(Settings.Volume)
	}
}

var supportedModes []gpu_types.PresentMode

// applyVSync limits the present modes Kaiju may choose from, because the
// engine has no switch of its own, and rebuilds the swap chain with them.
func applyVSync(host *engine.Host) {
	vsync := Settings.VSync
	host.RunOnRenderThread(func(device *rendering.GPUDevice) {
		if supportedModes == nil {
			supportedModes = slices.Clone(device.PhysicalDevice.PresentModes)
		}
		device.PhysicalDevice.PresentModes = presentModes(supportedModes, vsync)
		if err := device.LogicalDevice.RemakeSwapChain(host.Window, host.Window.GpuInstance, device); err != nil {
			slog.Error("cannot change vsync", "error", err)
		}
	})
}

// presentModes puts the wanted mode first. FIFO is vsync and always supported.
func presentModes(supported []gpu_types.PresentMode, vsync bool) []gpu_types.PresentMode {
	if vsync {
		return []gpu_types.PresentMode{gpu_types.PresentModeFifo}
	}
	for _, mode := range []gpu_types.PresentMode{gpu_types.PresentModeImmediate, gpu_types.PresentModeMailbox} {
		if slices.Contains(supported, mode) {
			return []gpu_types.PresentMode{mode}
		}
	}
	return supported
}
