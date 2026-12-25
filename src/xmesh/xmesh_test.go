package xmesh

import (
	"strings"
	"testing"
)

const head = `xof 0302txt 0064
// comment with { braces }
template Foo { <3cf169ce-ff7c> DWORD n; array DWORD i[n]; }
Material mat_a { 1.0;1.0;1.0;1.0;; 0.0; 1.0;1.0;1.0;; 0.0;0.0;0.0;; TextureFilename { "a.jpg"; } }
`

// One quad and one triangle with two materials, written with the separators
// that the original files use.
const mesh = `Mesh Brush1 {
 5; 0.0;0.0;0.0;, 1.0;0.0;0.0;, 1.0;1.0;0.0;, 0.0;1.0;0.0;, 2.0;2.0;-3.5;;
 2; 4;0,1,2,3;, 3;0,1,4;;
 MeshNormals { 2; 0.0;0.0;1.0;, 0.0;-1.0;0.0;; 2; 4;0,0,0,0;, 3;1,1,1;; }
 MeshTextureCoords { 5; 0.0,0.0;, 1.0,0.0;, 1.0,-1.0;, 0.0,-1.0;, 0.5,0.5;; }
 MeshMaterialList { 2; 2; 0, 1;; { mat_a } Material { 1.0;1.0;1.0;1.0;; 0.0; 1.0;1.0;1.0;; 0.0;0.0;0.0;; TextureFilename { "b.jpg"; } } }
}`

func TestReadSplitsByTexture(t *testing.T) {
	parts, err := Read(head + "Frame World { " + mesh + " }")
	if err != nil {
		t.Fatal(err)
	}
	if len(parts) != 2 || parts[0].Texture != "a.jpg" || parts[1].Texture != "b.jpg" {
		t.Fatalf("%+v", parts)
	}
	a, b := parts[0], parts[1]
	if len(a.Tris) != 2 || len(b.Tris) != 1 {
		t.Fatalf("%d and %d triangles", len(a.Tris), len(b.Tris))
	}
	if v := b.Verts[b.Tris[0][2]]; v.Pos != [3]float32{2, 2, -3.5} || v.UV != [2]float32{.5, .5} || v.Normal != [3]float32{0, -1, 0} {
		t.Errorf("corner %+v", v)
	}
	if v := a.Verts[a.Tris[1][2]]; v.Pos != [3]float32{0, 1, 0} || v.UV != [2]float32{0, -1} || v.Normal != [3]float32{0, 0, 1} {
		t.Errorf("corner %+v", v)
	}
}

func TestReadJoinsMeshes(t *testing.T) {
	parts, err := Read(head + mesh + mesh)
	if err != nil || len(parts) != 2 || len(parts[0].Tris) != 4 {
		t.Fatalf("%v %+v", err, parts)
	}
}

func TestReadIgnoresExtraBracket(t *testing.T) {
	if parts, err := Read(head + mesh + "} AnimationSet a { }"); err != nil || len(parts) != 2 {
		t.Fatalf("%v %+v", err, parts)
	}
}

func TestReadRejectsBrokenFiles(t *testing.T) {
	short := `Frame F { FrameTransformMatrix { 1.0,0.0,0.0;; } `
	for name, text := range map[string]string{
		"empty": "", "binary": "xof 0302bin 0064", "no mesh": head, "short matrix": head + short + mesh + "}",
		"cut":             head + mesh[:200],
		"bad vertex":      head + strings.Replace(mesh, "3;0,1,4", "3;0,1,9", 1),
		"bad count":       head + strings.Replace(mesh, "5; 0.0", "999999999; 0.0", 1),
		"negative vertex": head + strings.Replace(mesh, "3;0,1,4", "3;0,1,-4", 1),
		"unknown texture": head + strings.Replace(mesh, "{ mat_a }", "{ mat_x }", 1),
	} {
		if parts, err := Read(text); err == nil {
			t.Errorf("%s: no error, %d parts", name, len(parts))
		}
	}
}

func TestFramesMoveTheirMeshes(t *testing.T) {
	// The outer frame turns x to z and doubles everything, the inner one moves by 5 along x.
	text := head + `Frame Outer { FrameTransformMatrix { 0.0,0.0,2.0,0.0, 0.0,2.0,0.0,0.0, -2.0,0.0,0.0,0.0, 0.0,1.0,0.0,1.0;; }
Frame Inner { FrameTransformMatrix { 1.0,0.0,0.0,0.0, 0.0,1.0,0.0,0.0, 0.0,0.0,1.0,0.0, 5.0,0.0,0.0,1.0;; } ` + mesh + "} }"
	plain, err := Read(head + mesh)
	if err != nil {
		t.Fatal(err)
	}
	moved, err := Read(text)
	if err != nil {
		t.Fatal(err)
	}
	for i, p := range plain {
		for j, v := range p.Verts {
			want := [3]float32{-2 * v.Pos[2], 2*v.Pos[1] + 1, 2 * (v.Pos[0] + 5)}
			if got := moved[i].Verts[j].Pos; got != want {
				t.Fatalf("part %d vertex %d: %v, want %v", i, j, got, want)
			}
			turned := [3]float32{-2 * v.Normal[2], 2 * v.Normal[1], 2 * v.Normal[0]}
			if got := moved[i].Verts[j].Normal; got != turned {
				t.Fatalf("part %d normal %d: %v, want %v", i, j, got, turned)
			}
		}
	}
}

// Tank1.x calls a material 09_-_Default.
func TestReadAcceptsNamesWithLeadingDigit(t *testing.T) {
	name := "09_-_Default"
	parts, err := Read(strings.ReplaceAll(head+mesh, "mat_a", name))
	if err != nil {
		t.Fatal(err)
	}
	if len(parts) != 2 || parts[0].Texture != "a.jpg" {
		t.Fatalf("%+v", parts)
	}
}
