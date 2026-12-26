package roomconv

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"strings"
)

type obj = map[string]any

const (
	arrayBuffer   = 34962
	elementBuffer = 34963
	typeUByte     = 5121
	typeUInt      = 5125
	typeFloat     = 5126
)

// glb collects the parts of a binary glTF 2.0 file.
type glb struct {
	bin                             bytes.Buffer
	views, accessors, meshes, nodes []obj
	materials, images, textures     []obj
	skins, animations               []obj
	files                           map[string][]byte // the images
}

func (g *glb) view(data any, target int) int {
	for g.bin.Len()%4 != 0 {
		g.bin.WriteByte(0)
	}
	start := g.bin.Len()
	binary.Write(&g.bin, binary.LittleEndian, data) // fixed-size types into memory cannot fail
	v := obj{"buffer": 0, "byteOffset": start, "byteLength": g.bin.Len() - start}
	if target != 0 {
		v["target"] = target
	}
	g.views = append(g.views, v)
	return len(g.views) - 1
}

func (g *glb) accessor(data any, count, component int, kind string, target int, extra obj) int {
	a := obj{"bufferView": g.view(data, target), "count": count, "componentType": component, "type": kind}
	for k, v := range extra {
		a[k] = v
	}
	g.accessors = append(g.accessors, a)
	return len(g.accessors) - 1
}

func (g *glb) positions(p [][3]float32) int {
	lo, hi := bounds(p)
	return g.accessor(p, len(p), typeFloat, "VEC3", arrayBuffer, obj{"min": lo, "max": hi})
}

func (g *glb) indices(t [][3]int32) int {
	return g.accessor(t, len(t)*3, typeUInt, "SCALAR", elementBuffer, nil)
}

// image links a file in the folder "textures" beside the model. Copies inside
// the models would make the project many times bigger.
func (g *glb) image(name, mime string, data []byte) int {
	file := textureStem(name) + ".jpg"
	if mime == "image/png" {
		file = textureStem(name) + ".png"
	}
	if g.files == nil {
		g.files = map[string][]byte{}
	}
	g.files[file] = data
	g.images = append(g.images, obj{"name": file, "mimeType": mime, "uri": "textures/" + file})
	g.textures = append(g.textures, obj{"source": len(g.images) - 1, "sampler": 0})
	return len(g.textures) - 1
}

// plainName avoids spaces and hyphens. The names become files that shell scripts
// handle, and Kaiju turns both into underscores for its surfaces.
func plainName(name string) string { return strings.NewReplacer(" ", "_", "-", "_").Replace(name) }

func (g *glb) node(name string, primitive obj) {
	name = plainName(name)
	g.meshes = append(g.meshes, obj{"name": name, "primitives": []obj{primitive}})
	g.nodes = append(g.nodes, obj{"name": name, "mesh": len(g.meshes) - 1})
}

func (g *glb) encode() ([]byte, error) {
	for g.bin.Len()%4 != 0 {
		g.bin.WriteByte(0)
	}
	roots := make([]int, len(g.nodes))
	for i := range roots {
		roots[i] = i
	}
	root := obj{
		"asset":  obj{"version": "2.0", "generator": "scpcb roomconv"},
		"scene":  0,
		"scenes": []obj{{"nodes": roots}},
		"nodes":  g.nodes, "meshes": g.meshes, "accessors": g.accessors, "bufferViews": g.views,
		"buffers": []obj{{"byteLength": g.bin.Len()}},
	}
	if len(g.materials) > 0 {
		root["materials"] = g.materials
	}
	if len(g.skins) > 0 {
		root["skins"] = g.skins
	}
	if len(g.animations) > 0 {
		root["animations"] = g.animations
	}
	if len(g.images) > 0 {
		root["images"], root["textures"] = g.images, g.textures
		root["samplers"] = []obj{{"magFilter": 9729, "minFilter": 9987, "wrapS": 10497, "wrapT": 10497}}
	}
	text, err := json.Marshal(root)
	if err != nil {
		return nil, err
	}
	for len(text)%4 != 0 {
		text = append(text, ' ')
	}
	var out bytes.Buffer
	u32 := func(v ...uint32) { binary.Write(&out, binary.LittleEndian, v) }
	out.WriteString("glTF")
	u32(2, uint32(28+len(text)+g.bin.Len()), uint32(len(text)), 0x4E4F534A)
	out.Write(text)
	u32(uint32(g.bin.Len()), 0x004E4942)
	out.Write(g.bin.Bytes())
	return out.Bytes(), nil
}
