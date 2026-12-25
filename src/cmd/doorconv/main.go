// Command doorconv converts the standard door of the original to GLB.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"game/roomconv"
)

func main() {
	src := flag.String("src", "", "folder of the original game")
	replace := flag.String("replace", "", "folder with textures that replace originals of the same name")
	out := flag.String("out", "", "output folder")
	flag.Parse()
	if *src == "" || *out == "" {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(*src, *out, *replace); err != nil {
		fmt.Fprintln(os.Stderr, "doorconv:", err)
		os.Exit(1)
	}
}

func run(src, out, replace string) error {
	d, err := roomconv.ConvertDoor(filepath.Join(src, "GFX", "map"), replace)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	for name, m := range map[string]roomconv.Model{"leaf": d.Leaf, "frame": d.Frame, "button": d.Button, "card_reader": d.CardReader,
		"gate_left": d.GateLeft, "gate_right": d.GateRight, "elevator_leaf": d.ElevatorLeaf} {
		for _, w := range m.Warnings {
			fmt.Fprintf(os.Stderr, "%s: %s\n", name, w)
		}
		if err := os.WriteFile(filepath.Join(out, "door_"+name+".glb"), m.GLB, 0o644); err != nil {
			return err
		}
		if err := roomconv.SaveTextures(filepath.Join(out, "textures"), m.Textures); err != nil {
			return err
		}
	}
	return nil
}
