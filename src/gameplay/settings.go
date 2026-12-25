package gameplay

import (
	"log/slog"
	"path/filepath"
	"slices"

	"game/locale"
	"game/options"
	"kaijuengine.com/engine"
	"kaijuengine.com/localization"
	"kaijuengine.com/matrix"
	"kaijuengine.com/platform/filesystem"
	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/gpu_types"
	"kaijuengine.com/rendering/lighting"
)

// Settings are the active options. LoadSettings fills them before the start.
var Settings = options.Defaults

// startLevel is the ray tracing level in use, it changes only with a restart.
var startLevel int

func settingsPath() (string, error) {
	dir, err := filesystem.GameDirectory()
	return filepath.Join(dir, "options.json"), err
}

// Language gives the code of the language in use.
func Language() string { return locale.Pick(Settings.Language, localization.String()) }

// LoadSettings must run before the renderer starts, because ray tracing is
// chosen together with the graphics device.
func LoadSettings() {
	if path, err := settingsPath(); err == nil {
		Settings = options.Load(path)
	}
	locale.Use(Language())
	startLevel = Settings.RayTracing
	rendering.SetRayTracingDefaults(raySettings(startLevel))
}

// rayLevels are the steps of the option. Kaiju traces the nearest lamps first
// and allows eight. More rays per lamp give smoother shadow edges.
// Rays are paid per pixel, so scale renders fewer of them on each axis and
// Kaiju rebuilds the full resolution from several frames. Menus stay sharp.
var rayLevels = [options.MaxRayTracing + 1]struct {
	name        string
	lamps, rays int
	scale       float32
}{{"Aus", 0, 0, 0}, {"Niedrig", 4, 1, .5}, {"Medium", 8, 1, .77}, {"Hoch", 8, 2, 1}}

func rayText(level int) string { return rayLevels[level].name }

// raySettings gives the engine settings of a level. Graphics cards without
// ray tracing keep the normal picture.
func raySettings(level int) rendering.RayTracingSettings {
	if level == 0 {
		return rendering.RayTracingSettings{}
	}
	p, err := lighting.RayTracingPreset("medium")
	if err != nil {
		slog.Error("cannot enable ray tracing", "error", err)
		return rendering.RayTracingSettings{}
	}
	p.MaxLights, p.Samples = rayLevels[level].lamps, rayLevels[level].rays
	return rendering.RayTracingProfile(p)
}

// renderScale is the part of the resolution to render at, 0 for the plain
// picture without reconstruction.
func renderScale(level int, rays, upscaler bool) float32 {
	if !rays || !upscaler {
		return 0
	}
	return rayLevels[level].scale
}

// sharpenPass is the camera pass in the lighting of a stage that makes up for
// the softer upscaled picture. Its strength is edited under Lighting, Camera.
const sharpenPass = "upscaler"

func enableSharpen(passes *lighting.CameraStack, on bool) {
	for i := range passes {
		if passes[i].ID == sharpenPass {
			passes[i].Disabled = !on
		}
	}
}

// ApplyRenderScale follows the upscaler option at once. It must run again
// after a stage has loaded, because that brings its own lighting.
func ApplyRenderScale(host *engine.Host) {
	view, ok := host.RenderViews.Default()
	if !ok {
		return
	}
	rays := host.Window != nil && host.Window.GpuInstance.PrimaryDevice().LogicalDevice.RayQueriesEnabled()
	scale := renderScale(startLevel, rays, Settings.Upscaler)
	view.SetTemporalAA(scale > 0)
	if err := view.SetTemporalScale(matrix.Float(scale)); err != nil {
		slog.Error("cannot set the render scale", "error", err)
	}
	light := view.Options().Lighting
	enableSharpen(&light.Post.Passes, scale > 0)
	if err := view.SetLighting(light); err != nil {
		slog.Error("cannot set the sharpening", "error", err)
	}
}

// ApplySettings applies the options that need a running host.
func ApplySettings(host *engine.Host) {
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
		a.SetMusicVolume(Settings.Music)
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
