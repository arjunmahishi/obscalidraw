package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/armahishi/obscalidraw/pkg/excalidraw"
	"github.com/armahishi/obscalidraw/pkg/obsidian"
	"github.com/armahishi/obscalidraw/pkg/spec"
)

func TestReadSpecUsesStdinByDefault(t *testing.T) {
	drawingSpec, err := readSpec("", strings.NewReader(`
elements:
  - id: user
    text: User
`))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := drawingSpec.Elements[0].ID, "user"; got != want {
		t.Fatalf("id = %q, want %q", got, want)
	}
}

func TestWriteDrawingCreatesFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Excalidraw", "query-flow.md")
	drawingSpec := spec.Spec{Elements: []spec.Element{{ID: "user", Text: "User"}}}

	if err := writeDrawing(path, drawingSpec); err != nil {
		t.Fatal(err)
	}
	doc, err := obsidian.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := len(doc.Scene.Elements), 2; got != want {
		t.Fatalf("elements = %d, want %d", got, want)
	}
}

func TestWriteDrawingUpdatesExistingFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "query-flow.md")
	scene := excalidraw.NewScene()
	scene.Elements = append(scene.Elements, excalidraw.NewText("oldtext1", "Old", 0, 0, 100, 50))
	if err := obsidian.WriteFile(path, obsidian.NewDocument(scene)); err != nil {
		t.Fatal(err)
	}
	drawingSpec := spec.Spec{Elements: []spec.Element{{ID: "new", Text: "New"}}}

	if err := writeDrawing(path, drawingSpec); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "Old") {
		t.Fatalf("expected old scene to be replaced, got:\n%s", data)
	}
	if !strings.Contains(string(data), "New") {
		t.Fatalf("expected new scene, got:\n%s", data)
	}
}
