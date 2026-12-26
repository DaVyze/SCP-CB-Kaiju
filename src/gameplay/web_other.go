//go:build !js

package gameplay

import (
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"game/options"
	"kaijuengine.com/klib"
	"kaijuengine.com/platform/filesystem"
)

const browser = false

func optionsPath() (string, error) {
	dir, err := filesystem.GameDirectory()
	return filepath.Join(dir, "options.json"), err
}

func loadOptions() options.Options {
	path, err := optionsPath()
	if err != nil {
		return options.Defaults
	}
	return options.Load(path)
}

func storeOptions(o options.Options) error {
	path, err := optionsPath()
	if err != nil {
		return err
	}
	return o.Save(path)
}

func savePath() (string, error) {
	dir, err := filesystem.GameDirectory()
	return filepath.Join(dir, "save.json"), err
}

func loadSave() ([]byte, error) {
	path, err := savePath()
	if err != nil {
		return nil, err
	}
	return os.ReadFile(path)
}

// storeSave replaces the old game only once the new one is written completely.
func storeSave(data []byte) error {
	path, err := savePath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path+".new", data, 0o644); err != nil {
		return err
	}
	return os.Rename(path+".new", path)
}

func mouseTaken() bool { return true }

func openWebsite(url string) {
	if runtime.GOOS != "linux" {
		go klib.OpenWebsite(url)
		return
	}
	// klib calls "open", which many distributions do not have.
	cmd := exec.Command("xdg-open", url)
	if err := cmd.Start(); err != nil {
		slog.Error("cannot open browser", "error", err)
		return
	}
	go cmd.Wait()
}
