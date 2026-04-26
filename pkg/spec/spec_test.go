package spec

import (
	"math"
	"strings"
	"testing"

	"github.com/armahishi/obscalidraw/pkg/excalidraw"
)

func TestParse(t *testing.T) {
	s, err := Parse(strings.NewReader(`
title: Query Flow
direction: down
elements:
  - id: user
    text: User
connections: []
`))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := s.Direction, "down"; got != want {
		t.Fatalf("direction = %q, want %q", got, want)
	}
	if got, want := len(s.Elements), 1; got != want {
		t.Fatalf("elements = %d, want %d", got, want)
	}
}

func TestParseRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name: "unknown field",
			input: `
elements:
  - id: user
    unknown: value
`,
		},
		{
			name: "explicit geometry",
			input: `
elements:
  - id: user
    x: 10
`,
		},
		{
			name:  "empty input",
			input: "\n",
		},
		{
			name: "additional document",
			input: `
elements:
  - id: user
    text: User
---
unknown: value
`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := Parse(strings.NewReader(test.input))
			if err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func TestCompileSpec(t *testing.T) {
	tests := []struct {
		name       string
		direction  string
		checkArrow func(t *testing.T, from, to, arrow excalidraw.Element)
		checkLabel func(t *testing.T, arrow, label excalidraw.Element)
	}{
		{
			name: "default right",
			checkArrow: func(t *testing.T, from, to, arrow excalidraw.Element) {
				t.Helper()
				if to.X <= from.X+from.Width {
					t.Fatalf("to x = %v, want right of from end %v", to.X, from.X+from.Width)
				}
				if arrow.Width <= 0 || arrow.Height != 0 {
					t.Fatalf("arrow width,height = %v,%v, want horizontal arrow", arrow.Width, arrow.Height)
				}
			},
			checkLabel: func(t *testing.T, arrow, label excalidraw.Element) {
				t.Helper()
				if label.Y+label.Height >= arrow.Y {
					t.Fatalf("label bottom = %v, want above horizontal arrow y %v", label.Y+label.Height, arrow.Y)
				}
			},
		},
		{
			name:      "down",
			direction: "down",
			checkArrow: func(t *testing.T, from, to, arrow excalidraw.Element) {
				t.Helper()
				if to.Y <= from.Y+from.Height {
					t.Fatalf("to y = %v, want below from end %v", to.Y, from.Y+from.Height)
				}
				if arrow.Height <= 0 || arrow.Width != 0 {
					t.Fatalf("arrow width,height = %v,%v, want vertical arrow", arrow.Width, arrow.Height)
				}
			},
			checkLabel: func(t *testing.T, arrow, label excalidraw.Element) {
				t.Helper()
				if label.X <= arrow.X {
					t.Fatalf("label x = %v, want it offset to the right of vertical arrow x %v", label.X, arrow.X)
				}
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			s := Spec{
				Direction: test.direction,
				Elements: []Element{
					{ID: "user", Text: "User"},
					{ID: "api", Text: "API", Link: "[[API]]"},
				},
				Connections: []Connection{{From: "user", To: "api", Label: "request"}},
			}
			scene, err := s.Compile()
			if err != nil {
				t.Fatal(err)
			}
			if got, want := len(scene.Elements), 6; got != want {
				t.Fatalf("elements = %d, want %d", got, want)
			}
			if err := scene.Validate(); err != nil {
				t.Fatal(err)
			}

			userShape := scene.Elements[0]
			userText := scene.Elements[1]
			apiShape := scene.Elements[2]
			arrow := scene.Elements[4]
			label := scene.Elements[5]

			if userText.ContainerID == nil || *userText.ContainerID != userShape.ID {
				t.Fatalf("user text container = %v, want %q", userText.ContainerID, userShape.ID)
			}
			requireBoundElement(t, userShape, userText.ID, "text")

			test.checkArrow(t, userShape, apiShape, arrow)
			if arrow.StartBinding == nil || arrow.StartBinding.ElementID != userShape.ID {
				t.Fatalf("arrow start binding = %+v, want %q", arrow.StartBinding, userShape.ID)
			}
			if arrow.EndBinding == nil || arrow.EndBinding.ElementID != apiShape.ID {
				t.Fatalf("arrow end binding = %+v, want %q", arrow.EndBinding, apiShape.ID)
			}
			requireBoundElement(t, userShape, arrow.ID, "arrow")
			requireBoundElement(t, apiShape, arrow.ID, "arrow")

			test.checkLabel(t, arrow, label)
			if got, want := label.BackgroundColor, "#ffffff"; got != want {
				t.Fatalf("label background = %q, want %q", got, want)
			}
			for _, el := range []excalidraw.Element{userShape, apiShape} {
				if elementRect(label).intersects(elementRect(el)) {
					t.Fatalf("label overlaps element %q", el.ID)
				}
			}
		})
	}
}

func TestCompileSpecRejectsLongConnectionLabels(t *testing.T) {
	tests := []struct {
		name    string
		spec    Spec
		wantErr string
	}{
		{
			name: "long connection label",
			spec: Spec{
				Elements: []Element{{ID: "agent"}, {ID: "cli"}},
				Connections: []Connection{{
					From:  "agent",
					To:    "cli",
					Label: "this label is far too long to stay readable on an arrow",
				}},
			},
			wantErr: "has label longer than 32 runes",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := test.spec.Compile()
			if err == nil {
				t.Fatal("expected error")
			}
			if !strings.Contains(err.Error(), test.wantErr) {
				t.Fatalf("error = %q, want to contain %q", err, test.wantErr)
			}
		})
	}
}

func TestCompileSpecLayoutsBranchesWithoutOverlap(t *testing.T) {
	s := Spec{
		Elements: []Element{
			{ID: "request", Text: "Request"},
			{ID: "parser", Text: "Parser"},
			{ID: "validator", Text: "Validator"},
			{ID: "compiler", Text: "Compiler"},
			{ID: "note", Type: "text", Text: "Standalone notes are placed by the compiler too."},
		},
		Connections: []Connection{
			{From: "request", To: "parser"},
			{From: "parser", To: "validator"},
			{From: "parser", To: "compiler"},
		},
	}
	scene, err := s.Compile()
	if err != nil {
		t.Fatal(err)
	}
	boxes := generatedRects(scene.Elements)
	for i := range boxes {
		for j := i + 1; j < len(boxes); j++ {
			if boxes[i].intersects(boxes[j]) {
				t.Fatalf("generated rects overlap: %+v and %+v", boxes[i], boxes[j])
			}
		}
	}
}

func TestCompileSpecSizesLongText(t *testing.T) {
	s := Spec{Elements: []Element{{ID: "note", Type: "text", Text: strings.Repeat("long text ", 20)}}}
	scene, err := s.Compile()
	if err != nil {
		t.Fatal(err)
	}
	note := scene.Elements[0]
	if note.Width <= DefaultWidth {
		t.Fatalf("note width = %v, want expanded width", note.Width)
	}
	if note.Height <= 60 {
		t.Fatalf("note height = %v, want wrapped height", note.Height)
	}
}

func TestCompileSpecPlacesParallelLabelsWithoutOverlap(t *testing.T) {
	s := Spec{
		Elements: []Element{{ID: "left"}, {ID: "right"}},
		Connections: []Connection{
			{From: "left", To: "right", Label: "first"},
			{From: "left", To: "right", Label: "second"},
		},
	}
	scene, err := s.Compile()
	if err != nil {
		t.Fatal(err)
	}
	labels := connectionLabels(scene.Elements)
	if got, want := len(labels), 2; got != want {
		t.Fatalf("labels = %d, want %d", got, want)
	}
	if elementRect(labels[0]).intersects(elementRect(labels[1])) {
		t.Fatalf("parallel labels overlap: %+v and %+v", labels[0], labels[1])
	}
}

func TestCompileSpecSizesMultilineText(t *testing.T) {
	s := Spec{Elements: []Element{{ID: "note", Type: "text", Text: "one\ntwo\nthree\nfour"}}}
	scene, err := s.Compile()
	if err != nil {
		t.Fatal(err)
	}
	note := scene.Elements[0]
	if note.Height < 4*28+32 {
		t.Fatalf("note height = %v, want enough height for explicit lines", note.Height)
	}
}

func TestCompileSpecSizesCircleAsSquare(t *testing.T) {
	s := Spec{Elements: []Element{{ID: "circle", Type: "circle", Text: "Circle"}}}
	scene, err := s.Compile()
	if err != nil {
		t.Fatal(err)
	}
	circle := scene.Elements[0]
	if got, want := circle.Type, "ellipse"; got != want {
		t.Fatalf("circle element type = %q, want %q", got, want)
	}
	if circle.Width != circle.Height {
		t.Fatalf("circle width,height = %v,%v, want square bounds", circle.Width, circle.Height)
	}
}

func TestCompileSpecRoutesEllipseArrowsToEllipseEdge(t *testing.T) {
	s := Spec{
		Elements: []Element{
			{ID: "start", Type: "ellipse"},
			{ID: "end", Type: "ellipse"},
		},
		Connections: []Connection{{From: "start", To: "end"}},
	}
	scene, err := s.Compile()
	if err != nil {
		t.Fatal(err)
	}
	startShape := scene.Elements[0]
	endShape := scene.Elements[2]
	arrow := scene.Elements[4]
	if got, want := arrow.X, startShape.X+startShape.Width; math.Abs(got-want) > 0.000001 {
		t.Fatalf("arrow x = %v, want %v", got, want)
	}
	if got, want := arrow.Y, startShape.Y+startShape.Height/2; math.Abs(got-want) > 0.000001 {
		t.Fatalf("arrow y = %v, want %v", got, want)
	}
	if got, want := arrow.X+arrow.Width, endShape.X; math.Abs(got-want) > 0.000001 {
		t.Fatalf("arrow end x = %v, want %v", got, want)
	}
	if got, want := arrow.Y+arrow.Height, endShape.Y+endShape.Height/2; math.Abs(got-want) > 0.000001 {
		t.Fatalf("arrow end y = %v, want %v", got, want)
	}
	if arrow.StartBinding == nil || arrow.StartBinding.ElementID != startShape.ID {
		t.Fatalf("arrow start binding = %+v, want %q", arrow.StartBinding, startShape.ID)
	}
	if arrow.EndBinding == nil || arrow.EndBinding.ElementID != endShape.ID {
		t.Fatalf("arrow end binding = %+v, want %q", arrow.EndBinding, endShape.ID)
	}
	requireBoundElement(t, startShape, arrow.ID, "arrow")
	requireBoundElement(t, endShape, arrow.ID, "arrow")
}

func requireBoundElement(t *testing.T, el excalidraw.Element, id, typ string) {
	t.Helper()
	for _, raw := range el.BoundElements {
		bound, ok := raw.(map[string]string)
		if ok && bound["id"] == id && bound["type"] == typ {
			return
		}
	}
	t.Fatalf("element %q bound elements = %#v, want %s %q", el.ID, el.BoundElements, typ, id)
}

func connectionLabels(elements []excalidraw.Element) []excalidraw.Element {
	var labels []excalidraw.Element
	for _, el := range elements {
		if el.Type == "text" && el.ContainerID == nil {
			labels = append(labels, el)
		}
	}
	return labels
}

func elementRect(el excalidraw.Element) rect {
	return rect{x: el.X, y: el.Y, width: el.Width, height: el.Height}
}

func generatedRects(elements []excalidraw.Element) []rect {
	var rects []rect
	for _, el := range elements {
		if el.Type == "arrow" || el.ContainerID != nil {
			continue
		}
		rects = append(rects, elementRect(el))
	}
	return rects
}

func TestValidateRejectsInvalidSpec(t *testing.T) {
	tests := []struct {
		name string
		spec Spec
	}{
		{
			name: "empty element id",
			spec: Spec{Elements: []Element{{ID: ""}}},
		},
		{
			name: "duplicate element id",
			spec: Spec{Elements: []Element{{ID: "user"}, {ID: "user"}}},
		},
		{
			name: "unknown connection from element",
			spec: Spec{
				Elements:    []Element{{ID: "api"}},
				Connections: []Connection{{From: "user", To: "api"}},
			},
		},
		{
			name: "unknown connection to element",
			spec: Spec{
				Elements:    []Element{{ID: "user"}},
				Connections: []Connection{{From: "user", To: "api"}},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := test.spec.Validate(); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}
