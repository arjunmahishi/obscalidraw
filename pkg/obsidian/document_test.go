package obsidian

import (
	"strings"
	"testing"

	"github.com/armahishi/obscalidraw/pkg/excalidraw"
)

func TestMarshalParseRoundTrip(t *testing.T) {
	scene := excalidraw.NewScene()
	link := "[[Target Note]]"
	box := excalidraw.WithLink(excalidraw.NewRectangle("box12345", 0, 0, 100, 50), link)
	text := excalidraw.WithLink(excalidraw.NewText("text1234", "Hello", 0, 0, 100, 50), link)
	scene.Elements = append(scene.Elements, box, text)
	doc := NewDocument(scene)
	doc.EmbeddedFiles["file1234"] = "[[image.png]]"

	data, err := doc.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := len(parsed.Scene.Elements), 2; got != want {
		t.Fatalf("elements = %d, want %d", got, want)
	}
	if got, want := len(parsed.TextElements), 1; got != want {
		t.Fatalf("text elements = %d, want %d", got, want)
	}
	if got, want := parsed.TextElements[0].Text, "Hello"; got != want {
		t.Fatalf("text = %q, want %q", got, want)
	}
	if got, want := parsed.ElementLinks["box12345"], link; got != want {
		t.Fatalf("link = %q, want %q", got, want)
	}
	if got, want := parsed.EmbeddedFiles["file1234"], "[[image.png]]"; got != want {
		t.Fatalf("embedded file = %q, want %q", got, want)
	}
}

func TestParseMarkdownTextOverridesSceneText(t *testing.T) {
	scene := excalidraw.NewScene()
	scene.Elements = append(scene.Elements, excalidraw.NewText("text1234", "JSON text", 0, 0, 100, 50))
	doc := NewDocument(scene)
	data, err := doc.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	data = []byte(strings.Replace(string(data), "JSON text ^text1234", "Markdown text ^text1234", 1))

	parsed, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := parsed.Scene.Elements[0].Text, "Markdown text"; got != want {
		t.Fatalf("scene text = %q, want %q", got, want)
	}
}

func TestParseMultilineTextWithBlankLines(t *testing.T) {
	scene := excalidraw.NewScene()
	scene.Elements = append(scene.Elements, excalidraw.NewText("text1234", "line 1", 0, 0, 100, 50))
	doc := NewDocument(scene)
	data, err := doc.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	want := "line 1\n\nline 2"
	data = []byte(strings.Replace(string(data), "line 1 ^text1234", want+" ^text1234", 1))

	parsed, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if got := parsed.TextElements[0].Text; got != want {
		t.Fatalf("text = %q, want %q", got, want)
	}
}

func TestParseDrawingJSONWithBackticksInText(t *testing.T) {
	scene := excalidraw.NewScene()
	scene.Elements = append(scene.Elements, excalidraw.NewText("text1234", "## Drawing\n\n```go\nfmt.Println()\n```", 0, 0, 100, 50))
	doc := NewDocument(scene)
	data, err := doc.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Parse(data); err != nil {
		t.Fatal(err)
	}
}

func TestParseRejectsCompressedJSON(t *testing.T) {
	input := []byte("# Excalidraw Data\n\n## Drawing\n```compressed-json\nabc\n```\n")
	_, err := Parse(input)
	if err == nil || !strings.Contains(err.Error(), "compressed-json") {
		t.Fatalf("expected compressed-json error, got %v", err)
	}
}
