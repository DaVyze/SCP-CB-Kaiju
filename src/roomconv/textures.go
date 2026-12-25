package roomconv

import (
	"bytes"
	"fmt"
	"image/png"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/image/bmp"
)

// FindTexture looks up a file by name, ignoring case like Windows does.
func FindTexture(dir, name string) (string, bool) {
	name = filepath.Base(strings.ReplaceAll(name, `\`, "/"))
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", false
	}
	for _, e := range entries {
		if !e.IsDir() && strings.EqualFold(e.Name(), name) {
			return filepath.Join(dir, e.Name()), true
		}
	}
	return "", false
}

// findTexture takes the first folder that has the texture. A PNG wins over the
// JPEG the models ask for, so better textures only need the same name.
func findTexture(dirs []string, name string) (string, bool) {
	better := textureStem(name) + ".png"
	for _, dir := range dirs {
		entries, _ := os.ReadDir(dir) // a missing folder has no textures
		for _, e := range entries {
			if !e.IsDir() && strings.ToLower(plainName(e.Name())) == better {
				return filepath.Join(dir, e.Name()), true
			}
		}
		if file, ok := FindTexture(dir, name); ok {
			return file, true
		}
	}
	return "", false
}

// textureStem is the name of a texture in Imports/textures without the ending.
func textureStem(name string) string {
	name = strings.ToLower(plainName(filepath.Base(strings.ReplaceAll(name, `\`, "/"))))
	return strings.TrimSuffix(name, filepath.Ext(name))
}

// SaveTextures writes textures and removes those of the same name in the other
// format, which they replace.
func SaveTextures(dir string, textures map[string][]byte) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for name, data := range textures {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			return err
		}
		other := ".png"
		if filepath.Ext(name) == other {
			other = ".jpg"
		}
		if err := os.Remove(filepath.Join(dir, textureStem(name)+other)); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}

// loadImage returns PNG or JPEG bytes, the formats glTF allows.
func loadImage(path string) (data []byte, mime string, err error) {
	if data, err = os.ReadFile(path); err != nil {
		return nil, "", err
	}
	switch mime = http.DetectContentType(data); mime {
	case "image/png", "image/jpeg":
		return data, mime, nil
	case "image/bmp":
		img, err := bmp.Decode(bytes.NewReader(data))
		if err != nil {
			return nil, "", err
		}
		var out bytes.Buffer
		if err := png.Encode(&out, img); err != nil {
			return nil, "", err
		}
		return out.Bytes(), "image/png", nil
	}
	return nil, "", fmt.Errorf("%s: unsupported image type %s", filepath.Base(path), mime)
}
