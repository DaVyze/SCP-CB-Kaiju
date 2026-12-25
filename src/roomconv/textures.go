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

// findTexture takes the first folder that has the texture.
func findTexture(dirs []string, name string) (string, bool) {
	for _, dir := range dirs {
		if file, ok := FindTexture(dir, name); ok {
			return file, true
		}
	}
	return "", false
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
