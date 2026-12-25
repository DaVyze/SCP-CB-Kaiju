package gameplay

import (
	"log/slog"
	"math"
	"slices"

	"game/locale"
	"game/options"
	"kaijuengine.com/engine"
	"kaijuengine.com/localization"
	"kaijuengine.com/matrix"
	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/gpu_types"
	"kaijuengine.com/rendering/lighting"
)

// Settings are the active options. LoadSettings fills them before the start.
var Settings = options.Defaults

// startLevel is the ray tracing level in use, it changes only with a restart.
var startLevel int

// Language gives the code of the language in use.
func Language() string { return locale.Pick(Settings.Language, localization.String()) }

// LoadSettings must run before the renderer starts, because ray tracing is
// chosen together with the graphics device.
func LoadSettings() {
	Settings = loadOptions()
	locale.Use(Language())
	if startLevel = Settings.RayTracing; browser {
		startLevel = 0 // the default is on, but WebGPU has no ray tracing
	}
	rendering.SetRayTracingDefaults(raySettings(startLevel))
}

// rayLevels are the steps of the option. shareShadows picks the lamps, Kaiju
// allows eight. More rays per lamp give smoother shadow edges.
// Rays are paid per pixel, so scale renders fewer of them on each axis and
// Kaiju rebuilds the full resolution from several frames. Menus stay sharp.
var rayLevels = [options.MaxRayTracing + 1]struct {
	name        string
	lamps, rays int
	scale       float32
}{{"Aus", 0, 0, 0}, {"Niedrig", 8, 1, .5}, {"Medium", 8, 1, .77}, {"Hoch", 8, 2, 1}}

func rayText(level int) string { return rayLevels[level].name }

// shadowLamps is how many lamps can have shadows, 0 without ray tracing.
func shadowLamps(host *engine.Host) int {
	if host.Window == nil || !host.Window.GpuInstance.PrimaryDevice().LogicalDevice.RayQueriesEnabled() {
		return 0
	}
	return rayLevels[startLevel].lamps
}

// lampRadius is the size of the lamps for ray tracing, in metres. Larger ones
// have softer shadows, but Kaiju casts its few rays per pixel in a fixed pattern
// that shows as stripes there. The default of 0.06 needs four rays or more.
const lampRadius = .01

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
	p.LocalRadius = lampRadius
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

// applyRenderScale follows the upscaler option at once.
func applyRenderScale(host *engine.Host) {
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

// stageExposure is the exposure the stage was made with.
var stageExposure = map[*engine.Host]matrix.Float{}

// applyBrightness scales the exposure of the stage. Menus stay as they are.
func applyBrightness(host *engine.Host) {
	view, ok := host.RenderViews.Default()
	base, known := stageExposure[host]
	if !ok || !known {
		return
	}
	light := view.Options().Lighting
	light.Post.Exposure = base * matrix.Float(Settings.Brightness)
	if err := view.SetLighting(light); err != nil {
		slog.Error("cannot set the brightness", "error", err)
	}
}

// adoptLighting applies the options to the lighting a stage has brought along.
func adoptLighting(host *engine.Host) {
	if view, ok := host.RenderViews.Default(); ok {
		stageExposure[host] = view.Options().Lighting.Post.Exposure
	}
	applyRenderScale(host)
	applyBrightness(host)
}

// sliderFactor turns a slider from 0 to 1 into a factor from 1/most to most,
// with 1 in the middle, where the slider catches.
func sliderFactor(slider, most float32) float32 {
	if slider > .48 && slider < .52 {
		return 1
	}
	return float32(math.Pow(float64(most), float64(2*slider-1)))
}

func factorSlider(factor, most float32) float32 {
	return float32(math.Log(float64(factor))/math.Log(float64(most))+1) / 2
}

// windowSize is the size to go back to from the full screen.
var windowSize [2]int

func applyFullscreen(host *engine.Host) {
	w := host.Window
	if w == nil || w.IsFullScreen() == Settings.Fullscreen {
		return
	}
	if Settings.Fullscreen {
		windowSize = [2]int{w.Width(), w.Height()}
		w.SetFullscreen()
	} else {
		w.SetWindowed(windowSize[0], windowSize[1])
	}
}

// ApplySettings applies the options that need a running host.
func ApplySettings(host *engine.Host) {
	applyVolume(host)
	applyVSync(host)
	applyFullscreen(host)
}

func saveSettings() {
	if err := storeOptions(Settings); err != nil {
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
	if browser {
		return
	}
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
