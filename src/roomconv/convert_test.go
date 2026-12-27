package roomconv

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"image"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"game/rmesh"
)

func tri(tex0, tex1 rmesh.TexRef) rmesh.Mesh {
	return rmesh.Mesh{
		Tex: [2]rmesh.TexRef{tex0, tex1},
		Verts: []rmesh.Vertex{
			{Pos: [3]float32{0, 0, 0}, UV: [2][2]float32{{.1, .2}, {.9, .8}}},
			{Pos: [3]float32{0, 0, 256}}, {Pos: [3]float32{256, 0, 0}},
		},
		Tris: [][3]int32{{0, 1, 2}},
	}
}

func texDir(t *testing.T, names ...string) string {
	dir := t.TempDir()
	for _, n := range names {
		var b bytes.Buffer
		if err := jpeg.Encode(&b, image.NewGray(image.Rect(0, 0, 2, 2)), nil); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, n), b.Bytes(), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

type doc struct {
	Meshes []struct {
		Primitives []struct {
			Attributes map[string]int
			Indices    int
			Material   *int
		}
	}
	Nodes     []struct{ Name string }
	Images    []struct{ Name, MimeType, URI string }
	Materials []struct {
		AlphaMode            string
		DoubleSided          bool
		PbrMetallicRoughness struct{ BaseColorTexture *struct{ Index int } }
	}
	Accessors   []struct{ BufferView, Count int }
	BufferViews []struct{ ByteOffset, ByteLength int }
}

func parse(t *testing.T, glb []byte) (d doc, bin []byte) {
	t.Helper()
	if string(glb[:4]) != "glTF" || binary.LittleEndian.Uint32(glb[4:]) != 2 {
		t.Fatalf("bad header % x", glb[:8])
	}
	if n := binary.LittleEndian.Uint32(glb[8:]); int(n) != len(glb) || n%4 != 0 {
		t.Fatalf("length field %d, file %d", n, len(glb))
	}
	n := int(binary.LittleEndian.Uint32(glb[12:]))
	if err := json.Unmarshal(glb[20:20+n], &d); err != nil {
		t.Fatal(err)
	}
	return d, glb[28+n:]
}

func convert(t *testing.T, dir string, ms ...rmesh.Mesh) (doc, []byte, doc, []string) {
	t.Helper()
	r, err := Convert(&rmesh.Room{Meshes: ms}, dir)
	if err != nil {
		t.Fatal(err)
	}
	vd, vb := parse(t, r.Visual)
	cd, _ := parse(t, r.Collision)
	return vd, vb, cd, r.Warnings
}

func TestPos(t *testing.T) {
	if got := Pos([3]float32{256, 256, 256}); got != [3]float32{1, 1, -1} {
		t.Error(got)
	}
}

func TestTriFlipsWinding(t *testing.T) {
	if got := Tri([3]int32{0, 1, 2}); got != [3]int32{0, 2, 1} {
		t.Error(got)
	}
}

// A floor that is visible from above in Blitz3D must keep facing up.
func TestNormalFacesUp(t *testing.T) {
	d, bin, _, _ := convert(t, texDir(t, "a.jpg"), tri(rmesh.TexRef{}, rmesh.TexRef{Kind: 1, Name: "a.jpg"}))
	a := d.Accessors[d.Meshes[0].Primitives[0].Attributes["NORMAL"]]
	var n [3]float32
	binary.Read(bytes.NewReader(bin[d.BufferViews[a.BufferView].ByteOffset:]), binary.LittleEndian, &n)
	if n != [3]float32{0, 1, 0} {
		t.Errorf("normal %v", n)
	}
}

func TestUsesDiffuseUV(t *testing.T) {
	d, bin, _, _ := convert(t, texDir(t, "a.jpg"), tri(rmesh.TexRef{}, rmesh.TexRef{Kind: 1, Name: "a.jpg"}))
	a := d.Accessors[d.Meshes[0].Primitives[0].Attributes["TEXCOORD_0"]]
	var uv [2]float32
	binary.Read(bytes.NewReader(bin[d.BufferViews[a.BufferView].ByteOffset:]), binary.LittleEndian, &uv)
	if uv != [2]float32{.1, .2} {
		t.Errorf("uv %v", uv)
	}
}

func TestFindTextureCaseInsensitive(t *testing.T) {
	dir := texDir(t, "metal3.jpg")
	got, ok := FindTexture(dir, "Metal3.JPG")
	if !ok || got != filepath.Join(dir, "metal3.jpg") {
		t.Error(got, ok)
	}
	if _, ok := FindTexture(dir, "nope.jpg"); ok {
		t.Error("found missing file")
	}
}

func TestMissingTextureWarns(t *testing.T) {
	d, _, _, warn := convert(t, t.TempDir(), tri(rmesh.TexRef{}, rmesh.TexRef{Kind: 1, Name: "gone.jpg"}))
	if len(warn) != 1 || d.Materials[0].PbrMetallicRoughness.BaseColorTexture != nil {
		t.Errorf("warnings %v, materials %+v", warn, d.Materials)
	}
}

func TestAlphaNotInCollision(t *testing.T) {
	d, _, col, _ := convert(t, texDir(t, "a.jpg", "glass.jpg"),
		tri(rmesh.TexRef{}, rmesh.TexRef{Kind: 1, Name: "a.jpg"}),
		tri(rmesh.TexRef{}, rmesh.TexRef{Kind: 3, Name: "glass.jpg"}))
	if m := d.Materials[1]; m.AlphaMode != "BLEND" || !m.DoubleSided {
		t.Errorf("glass %+v", m)
	}
	if n := col.Accessors[0].Count; len(col.Meshes) != 1 || n != 3 {
		t.Errorf("collision has %d vertices", n)
	}
}

func TestLightmapDropped(t *testing.T) {
	d, _, _, _ := convert(t, texDir(t, "x_lm1.jpg", "a.jpg"),
		tri(rmesh.TexRef{Kind: 2, Name: "x_lm1.jpg"}, rmesh.TexRef{Kind: 1, Name: "a.jpg"}))
	if len(d.Images) != 1 || d.Images[0].URI != "textures/a.jpg" || d.Images[0].MimeType != "image/jpeg" {
		t.Errorf("images %+v", d.Images)
	}
	if d.Nodes[0].Name != "surf_000_a" {
		t.Errorf("node %q", d.Nodes[0].Name)
	}
}

func TestRoomData(t *testing.T) {
	r := &rmesh.Room{Meshes: []rmesh.Mesh{tri(rmesh.TexRef{}, rmesh.TexRef{})}}
	r.Entities.Lights = []rmesh.Light{{Pos: [3]float32{256, 0, 0}, Range: 1000, Color: [3]uint8{255, 0, 0}, Intensity: .5}}
	r.Triggers = []rmesh.Trigger{{Name: "z", Meshes: []rmesh.HiddenMesh{{Verts: [][3]float32{{0, 0, 0}, {256, 512, 256}}}}}}
	res, err := Convert(r, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	data := res.Data
	if l := data.Lights[0]; l.Pos != [3]float32{1, 0, 0} || l.Range != .5 || l.Color != [3]float32{1, 0, 0} || l.Intensity != .4 {
		t.Errorf("light %+v", l)
	}
	if tr := data.Triggers[0]; tr.Min != [3]float32{0, 0, -1} || tr.Max != [3]float32{1, 2, 0} {
		t.Errorf("trigger %+v", tr)
	}
}

func TestMetalCollisionIsSeparate(t *testing.T) {
	floor := tri(rmesh.TexRef{}, rmesh.TexRef{Kind: 1, Name: "a.jpg"})
	metal := tri(rmesh.TexRef{}, rmesh.TexRef{Kind: 1, Name: "DirtyMetal.jpg"})
	r, err := Convert(&rmesh.Room{Meshes: []rmesh.Mesh{floor, floor, metal}}, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	c, _ := parse(t, r.Collision)
	m, _ := parse(t, r.MetalCollision)
	if c.Accessors[0].Count != 6 || m.Accessors[0].Count != 3 {
		t.Errorf("%d normal and %d metal vertices", c.Accessors[0].Count, m.Accessors[0].Count)
	}
	r, _ = Convert(&rmesh.Room{Meshes: []rmesh.Mesh{floor}}, t.TempDir())
	if r.MetalCollision != nil {
		t.Error("metal file for a room without metal")
	}
}

func TestReplacementWinsOverOriginal(t *testing.T) {
	originals, replacements := texDir(t, "label173.jpg", "metal3.jpg"), texDir(t, "label173.jpg")
	dirs := []string{replacements, originals}
	for name, want := range map[string]string{"Label173.jpg": replacements, "metal3.jpg": originals} {
		if got, ok := findTexture(dirs, name); !ok || filepath.Dir(got) != want {
			t.Errorf("%s comes from %q, want %q", name, got, want)
		}
	}
}

func pngFile(t *testing.T, dir, name string) {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewGray(image.Rect(0, 0, 4, 4))); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), b.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
}

// A PNG replaces the JPEG of the same name. The names in Imports/textures work
// too, they have underscores instead of hyphens and spaces.
func TestPNGReplacesJPEG(t *testing.T) {
	originals, replacements := texDir(t, "White-Wall.jpg", "floor.jpg"), texDir(t, "floor.jpg")
	pngFile(t, replacements, "white_wall.png")
	pngFile(t, replacements, "floor.png")
	for name, want := range map[string]string{"white-wall.jpg": "white_wall.png", "Floor.jpg": "floor.png"} {
		if got, ok := findTexture([]string{replacements, originals}, name); !ok || got != filepath.Join(replacements, want) {
			t.Errorf("%s comes from %q, want %q", name, got, want)
		}
	}
}

// Models only name their textures, otherwise every room has its own copy.
func TestTexturesStayOutsideModels(t *testing.T) {
	originals, replacements := texDir(t, "Wall.jpg", "floor.jpg"), t.TempDir()
	pngFile(t, replacements, "wall.png")
	r, err := Convert(&rmesh.Room{Meshes: []rmesh.Mesh{
		tri(rmesh.TexRef{}, rmesh.TexRef{Kind: 1, Name: "Wall.jpg"}), tri(rmesh.TexRef{}, rmesh.TexRef{Kind: 1, Name: "floor.jpg"}),
	}}, replacements, originals)
	if err != nil {
		t.Fatal(err)
	}
	d, _ := parse(t, r.Visual)
	for i, want := range []string{"textures/wall.png", "textures/floor.jpg"} {
		if d.Images[i].URI != want {
			t.Errorf("image %d is %q, want %q", i, d.Images[i].URI, want)
		}
	}
	if d.Nodes[0].Name != "surf_000_Wall" {
		t.Errorf("surface %q", d.Nodes[0].Name)
	}
	if len(r.Textures) != 2 || !bytes.HasPrefix(r.Textures["wall.png"], []byte("\x89PNG")) {
		t.Errorf("%d textures", len(r.Textures))
	}
}

func TestSaveTexturesDropsOldFormat(t *testing.T) {
	dir := texDir(t, "wall.jpg", "wall2.jpg")
	if err := SaveTextures(dir, map[string][]byte{"wall.png": []byte("new")}); err != nil {
		t.Fatal(err)
	}
	left, _ := filepath.Glob(filepath.Join(dir, "*"))
	if len(left) != 2 || filepath.Base(left[0]) != "wall.png" || filepath.Base(left[1]) != "wall2.jpg" {
		t.Error(left)
	}
}

// The leaflet in the cell floated on an unseen block above the table.
func TestLowerBlocks(t *testing.T) {
	at := func(x, y, z float32) [3]float32 { return [3]float32{x / Scale, y / Scale, -z / Scale} }
	table, floor, outside := at(-15.4, .72, -.2), at(-15.4, 0, -.2), at(-14, .72, -.2)
	room := &rmesh.Room{Collision: []rmesh.HiddenMesh{{Verts: [][3]float32{table, floor, outside}}}}
	LowerBlocks("173bright_opt", room)
	v := room.Collision[0].Verts
	if got := Pos(v[0])[1]; got != .609375 || v[1] != floor || v[2] != outside {
		t.Errorf("table at %v, floor %v, outside %v", got, v[1], v[2])
	}
}
