// Command roomconv converts one original room to GLB and JSON.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"game/rmesh"
	"game/roomconv"
)

func main() {
	src := flag.String("src", "", "folder of the original game")
	room := flag.String("room", "", "room name without extension, for example 173_opt")
	out := flag.String("out", "", "output folder")
	flag.Parse()
	if *src == "" || *room == "" || *out == "" {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(*src, *room, *out); err != nil {
		fmt.Fprintln(os.Stderr, "roomconv:", err)
		os.Exit(1)
	}
}

func run(src, name, out string) error {
	dir := filepath.Join(src, "GFX", "map")
	data, err := os.ReadFile(filepath.Join(dir, name+".rmesh"))
	if err != nil {
		return err
	}
	room, err := rmesh.Read(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("%s.rmesh: %w", name, err)
	}
	visual, collision, placement, warnings, err := roomconv.Convert(room, dir)
	for _, w := range warnings {
		fmt.Fprintf(os.Stderr, "%s: %s\n", name, w)
	}
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	text, err := json.MarshalIndent(placement, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	for suffix, content := range map[string][]byte{".glb": visual, "_col.glb": collision, ".json": append(text, '\n')} {
		if err := os.WriteFile(filepath.Join(out, name+suffix), content, 0o644); err != nil {
			return err
		}
	}
	return nil
}
