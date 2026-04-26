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
		wantArrowX float64
		wantArrowY float64
		wantWidth  float64
		wantHeight float64
		checkLabel func(t *testing.T, arrow, label excalidraw.Element)
	}{
		{
			name:       "default right",
			wantArrowX: DefaultWidth,
			wantArrowY: float64(DefaultHeight) / 2,
			wantWidth:  80,
			wantHeight: 0,
			checkLabel: func(t *testing.T, arrow, label excalidraw.Element) {
				t.Helper()
				if label.Y+label.Height >= arrow.Y {
					t.Fatalf("label bottom = %v, want above horizontal arrow y %v", label.Y+label.Height, arrow.Y)
				}
			},
		},
		{
			name:       "down",
			direction:  "down",
			wantArrowX: float64(DefaultWidth) / 2,
			wantArrowY: DefaultHeight,
			wantWidth:  0,
			wantHeight: 80,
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

			if got, want := arrow.X, test.wantArrowX; got != want {
				t.Fatalf("arrow x = %v, want %v", got, want)
			}
			if got, want := arrow.Y, test.wantArrowY; got != want {
				t.Fatalf("arrow y = %v, want %v", got, want)
			}
			if got, want := arrow.Width, test.wantWidth; got != want {
				t.Fatalf("arrow width = %v, want %v", got, want)
			}
			if got, want := arrow.Height, test.wantHeight; got != want {
				t.Fatalf("arrow height = %v, want %v", got, want)
			}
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
		})
	}
}

func TestCompileSpecRoutesEllipseArrowsToEllipseEdge(t *testing.T) {
	x1, y1, x2, y2 := 0.0, 0.0, 200.0, 200.0
	s := Spec{
		Elements: []Element{
			{ID: "start", Type: "ellipse", X: &x1, Y: &y1, Width: ptr(100), Height: ptr(100)},
			{ID: "end", Type: "ellipse", X: &x2, Y: &y2, Width: ptr(100), Height: ptr(100)},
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
	if got, want := arrow.X, 50+50/math.Sqrt2; math.Abs(got-want) > 0.000001 {
		t.Fatalf("arrow x = %v, want %v", got, want)
	}
	if got, want := arrow.Y, 50+50/math.Sqrt2; math.Abs(got-want) > 0.000001 {
		t.Fatalf("arrow y = %v, want %v", got, want)
	}
	if got, want := arrow.X+arrow.Width, 250-50/math.Sqrt2; math.Abs(got-want) > 0.000001 {
		t.Fatalf("arrow end x = %v, want %v", got, want)
	}
	if got, want := arrow.Y+arrow.Height, 250-50/math.Sqrt2; math.Abs(got-want) > 0.000001 {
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

func ptr(v float64) *float64 {
	return &v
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
