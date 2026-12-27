// Command roomconv converts one original room and its furniture to GLB and JSON,
// or single models that the original adds to rooms in its code.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"game/rmesh"
	"game/roomconv"
)

func main() {
	src := flag.String("src", "", "folder of the original game")
	room := flag.String("room", "", "room name without extension, for example 173_opt")
	out := flag.String("out", "", "output folder")
	replace := flag.String("replace", "", "folder with textures that replace originals of the same name")
	solid := flag.String("solid", "", "those of the models that also need a mesh for collision")
	models := flag.String("models", "", "comma separated models from GFX/map, for example fan.b3d or forest/door.b3d")
	flag.Parse()
	if *src == "" || *room == "" && *models == "" || *out == "" {
		flag.Usage()
		os.Exit(2)
	}
	var err error
	if *models != "" {
		err = runModels(filepath.Join(*src, "GFX", "map"), strings.Split(*models, ","), strings.Split(*solid, ","), *out, *replace)
	}
	if err == nil && *room != "" {
		err = run(*src, *room, *out, *replace)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "roomconv:", err)
		os.Exit(1)
	}
}

func runModels(dir string, files, solid []string, out, replace string) error {
	textures := []string{dir, filepath.Join(dir, "Props"), filepath.Join(dir, "forest")}
	if replace != "" {
		textures = append([]string{replace}, textures...)
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	for _, file := range files {
		m, err := roomconv.ConvertProp(filepath.Join(dir, filepath.Dir(file)), filepath.Base(file), 1, textures...)
		if err != nil {
			return fmt.Errorf("%s: %w", file, err)
		}
		for _, w := range m.Warnings {
			fmt.Fprintf(os.Stderr, "%s: %s\n", file, w)
		}
		name := "part_" + strings.ReplaceAll(strings.ToLower(strings.TrimSuffix(file, filepath.Ext(file))), "/", "_")
		if err := os.WriteFile(filepath.Join(out, name+".glb"), m.GLB, 0o644); err != nil {
			return err
		}
		if err := roomconv.SaveTextures(filepath.Join(out, "textures"), m.Textures); err != nil {
			return err
		}
		if slices.Contains(solid, file) {
			if err := os.WriteFile(filepath.Join(out, name+"_col.glb"), m.Collision, 0o644); err != nil {
				return err
			}
		}
	}
	return nil
}

func run(src, name, out, replace string) error {
	dir := filepath.Join(src, "GFX", "map")
	data, err := os.ReadFile(filepath.Join(dir, name+".rmesh"))
	if err != nil {
		return err
	}
	room, err := rmesh.Read(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("%s.rmesh: %w", name, err)
	}
	roomconv.LowerBlocks(name, room)
	textures := []string{dir}
	if replace != "" {
		textures = []string{replace, dir}
	}
	r, err := roomconv.Convert(room, textures...)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	for _, w := range r.Warnings {
		fmt.Fprintf(os.Stderr, "%s: %s\n", name, w)
	}
	props := filepath.Join(dir, "Props")
	files, images := map[string][]byte{}, r.Textures
	if images == nil {
		images = map[string][]byte{}
	}
	for i := range r.Data.Models {
		p := &r.Data.Models[i]
		m, err := roomconv.ConvertProp(props, p.File, 1, append(textures, props)...)
		if err != nil {
			return fmt.Errorf("%s: %w", p.File, err)
		}
		for _, w := range m.Warnings {
			fmt.Fprintf(os.Stderr, "%s: %s\n", p.File, w)
		}
		p.Low, p.High = m.Bounds()
		files["prop_"+strings.TrimSuffix(strings.ToLower(p.File), ".x")+".glb"] = m.GLB
		maps.Copy(images, m.Textures)
	}
	text, err := json.MarshalIndent(r.Data, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	files[name+".glb"], files[name+"_col.glb"], files[name+".json"] = r.Visual, r.Collision, append(text, '\n')
	if r.MetalCollision != nil {
		files[name+"_col_metal.glb"] = r.MetalCollision
	}
	for file, content := range files {
		if err := os.WriteFile(filepath.Join(out, file), content, 0o644); err != nil {
			return err
		}
	}
	return roomconv.SaveTextures(filepath.Join(out, "textures"), images)
}
