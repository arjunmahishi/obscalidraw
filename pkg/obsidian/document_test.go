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

func TestParseCompressedJSON(t *testing.T) {
	chunked := compressedSceneFixture[:120] + "\n\n" + compressedSceneFixture[120:]
	input := []byte("# Excalidraw Data\n\n## Text Elements\nMarkdown text ^text1234\n\n%%\n## Drawing\n```compressed-json\n" + chunked + "\n```\n%%\n")
	parsed, err := Parse(input)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := len(parsed.Scene.Elements), 1; got != want {
		t.Fatalf("elements = %d, want %d", got, want)
	}
	if got, want := parsed.Scene.Elements[0].Text, "Markdown text"; got != want {
		t.Fatalf("scene text = %q, want %q", got, want)
	}

	data, err := parsed.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "```compressed-json") {
		t.Fatalf("marshal should write raw json, got:\n%s", data)
	}
	if !strings.Contains(string(data), "```json") {
		t.Fatalf("marshal should write json fence, got:\n%s", data)
	}
}

func TestParseHeadinglessCompressedJSON(t *testing.T) {
	chunked := compressedSceneFixture[:120] + "\n\n" + compressedSceneFixture[120:]
	prefix := "---\n\nexcalidraw-plugin: parsed\ntags: [excalidraw]\n\n---\nplugin warning\n\n"
	testCases := []struct {
		name              string
		input             string
		wantSceneText     string
		wantElementLinks  map[string]string
		wantEmbeddedFiles map[string]string
	}{
		{
			name:  "drawing block only",
			input: prefix + "## Drawing\n```compressed-json\n" + chunked + "\n```\n%%\n",
		},
		{
			name:  "wrapped drawing block",
			input: prefix + "%%\n## Drawing\n```compressed-json\n" + chunked + "\n```\n%%\n",
		},
		{
			name: "metadata sections before drawing",
			input: prefix + "## Text Elements\nMarkdown text ^text1234\n\n" +
				"## Element Links\ntext1234: [[Target Note]]\n\n" +
				"## Embedded Files\nfile1234: [[image.png]]\n\n" +
				"%%\n## Drawing\n```compressed-json\n" + chunked + "\n```\n%%\n",
			wantSceneText: "Markdown text",
			wantElementLinks: map[string]string{
				"text1234": "[[Target Note]]",
			},
			wantEmbeddedFiles: map[string]string{
				"file1234": "[[image.png]]",
			},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			parsed, err := Parse([]byte(tc.input))
			if err != nil {
				t.Fatal(err)
			}
			if got, want := parsed.Prefix, prefix; got != want {
				t.Fatalf("prefix = %q, want %q", got, want)
			}
			if got, want := len(parsed.Scene.Elements), 1; got != want {
				t.Fatalf("elements = %d, want %d", got, want)
			}
			if tc.wantSceneText != "" {
				if got := parsed.Scene.Elements[0].Text; got != tc.wantSceneText {
					t.Fatalf("scene text = %q, want %q", got, tc.wantSceneText)
				}
			}
			for id, want := range tc.wantElementLinks {
				if got := parsed.ElementLinks[id]; got != want {
					t.Fatalf("element link %s = %q, want %q", id, got, want)
				}
			}
			for id, want := range tc.wantEmbeddedFiles {
				if got := parsed.EmbeddedFiles[id]; got != want {
					t.Fatalf("embedded file %s = %q, want %q", id, got, want)
				}
			}

			data, err := parsed.Marshal()
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(data), "# Excalidraw Data") {
				t.Fatalf("marshal should add # Excalidraw Data, got:\n%s", data)
			}
			if strings.Contains(string(data), "```compressed-json") {
				t.Fatalf("marshal should write raw json, got:\n%s", data)
			}
			if !strings.Contains(string(data), "```json") {
				t.Fatalf("marshal should write json fence, got:\n%s", data)
			}
		})
	}
}

func TestParseInvalidCompressedJSON(t *testing.T) {
	input := []byte("# Excalidraw Data\n\n## Drawing\n```compressed-json\nabc\n```\n")
	_, err := Parse(input)
	if err == nil || !strings.Contains(err.Error(), "decompress drawing") {
		t.Fatalf("expected decompression error, got %v", err)
	}
}

const compressedSceneFixture = "N4KABGBEAuCeAOBTSAuKiAeBjAhgGwEsATAJxwHdIAacKAN0RIGcCB7AO1TACYaJImrAK4ksyNDERNo1WpER5EAW0TtoTLgG1aEUBH1RiXSRmgBGbgGYALLIP84SY9Ewy+9yBi4AGdwciwPn76kOTE0AAWXGbevjohEYgEAOYRMmgArHH2UC6mxgASCnisdh6sJCkE7PgAKq6FxaXxAL60ALrukDjw8ADK0DguXHohdASI5ABCOFgA1skkwuxEAMKsJSTGAMQAZvsHkLQtXbsEihpowG0tQA"
