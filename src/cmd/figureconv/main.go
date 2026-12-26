// Command figureconv converts the guard and the staff of the original, with
// their bones and the parts of their animations the game needs.
package main

import (
	"flag"
	"fmt"
	"image"
	"os"
	"path/filepath"

	"game/roomconv"
)

// staffClips are the same for everyone made from the model of the Class D.
var staffClips = []roomconv.Clip{
	{Name: "Idle", From: 210, To: 235, Step: 2}, {Name: "Walk", From: 236, To: 260, Step: 1},
	{Name: "Fall", From: 0, To: 19, Step: 1}, {Name: "Collapse", From: 40, To: 60, Step: 1},
	{Name: "Lean", From: 320, To: 328, Step: 1}, {Name: "Startle", From: 357, To: 381, Step: 1},
	{Name: "Retreat", From: 382, To: 406, Step: 1},
}

func at(x, y, size int) image.Rectangle { return image.Rect(x, y, x+size, y+size) }

func one(texture string) roomconv.Sheet {
	return roomconv.Sheet{Width: 1024, Height: 1024, Places: map[string]image.Rectangle{texture: at(0, 0, 1024)}}
}

func main() {
	src := flag.String("src", "", "folder of the original game")
	out := flag.String("out", "", "output folder")
	flag.Parse()
	if *src == "" || *out == "" {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(*src, *out); err != nil {
		fmt.Fprintln(os.Stderr, "figureconv:", err)
		os.Exit(1)
	}
}

func run(src, out string) error {
	dir := filepath.Join(src, "GFX", "npcs")
	guard := roomconv.Sheet{Width: 1536, Height: 1024, Places: map[string]image.Rectangle{
		"guard_diffuse.jpg": at(0, 0, 1024), "mtf_p90_diffuse02.jpg": at(1024, 0, 512), "helmet_guard.jpg": at(1024, 512, 256), "papertexture.jpg": at(1280, 512, 256)}}
	for _, f := range []struct {
		name, file string
		height     float32 // as big as in the original
		sheet      roomconv.Sheet
		clips      []roomconv.Clip
	}{
		{"guard", "guard.b3d", 1.085, guard, []roomconv.Clip{
			{Name: "Walk", From: 1, To: 38, Step: 1}, {Name: "Run", From: 39, To: 76, Step: 1}, {Name: "Idle", From: 77, To: 201, Step: 4},
			{Name: "Raise", From: 345, To: 357, Step: 1}, {Name: "Aim", From: 302, To: 344, Step: 3}, {Name: "Shoot", From: 245, To: 248, Step: 1},
			{Name: "Offer", From: 358, To: 482, Step: 4}, {Name: "Hold", From: 483, To: 607, Step: 4}, {Name: "Handed", From: 608, To: 621, Step: 1}}},
		{"staff", "classd.b3d", 1.003, one("classd1.jpg"), staffClips},
	} {
		m, err := roomconv.ConvertFigure(filepath.Join(dir, f.file), "figure_"+f.name, f.height, f.sheet, f.clips, dir)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(out, "figure_"+f.name+".glb"), m.GLB, 0o644); err != nil {
			return err
		}
		if err := roomconv.SaveTextures(filepath.Join(out, "textures"), m.Textures); err != nil {
			return err
		}
	}
	return nil
}
