package spec

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/armahishi/obscalidraw/pkg/excalidraw"
	"github.com/armahishi/obscalidraw/pkg/layout"
	"gopkg.in/yaml.v3"
)

const (
	DefaultWidth  = 180
	DefaultHeight = 80
)

type Spec struct {
	Title       string       `yaml:"title"`
	Direction   string       `yaml:"direction"`
	Elements    []Element    `yaml:"elements"`
	Connections []Connection `yaml:"connections"`
}

type Element struct {
	ID     string   `yaml:"id"`
	Type   string   `yaml:"type"`
	Text   string   `yaml:"text"`
	X      *float64 `yaml:"x"`
	Y      *float64 `yaml:"y"`
	Width  *float64 `yaml:"width"`
	Height *float64 `yaml:"height"`
	Link   string   `yaml:"link"`
}

type Connection struct {
	From  string `yaml:"from"`
	To    string `yaml:"to"`
	Label string `yaml:"label"`
}

func ParseFile(path string) (Spec, error) {
	f, err := os.Open(path)
	if err != nil {
		return Spec{}, err
	}
	defer f.Close()
	return Parse(f)
}

func Parse(r io.Reader) (Spec, error) {
	var spec Spec
	decoder := yaml.NewDecoder(r)
	decoder.KnownFields(true)
	if err := decoder.Decode(&spec); err != nil {
		if err == io.EOF {
			return Spec{}, fmt.Errorf("empty spec")
		}
		return Spec{}, err
	}
	var extra yaml.Node
	if err := decoder.Decode(&extra); err != io.EOF {
		if err != nil {
			return Spec{}, err
		}
		return Spec{}, fmt.Errorf("unexpected additional YAML document")
	}
	return spec, spec.Validate()
}

func (s Spec) Validate() error {
	seen := map[string]struct{}{}
	for _, el := range s.Elements {
		if strings.TrimSpace(el.ID) == "" {
			return fmt.Errorf("element with empty id")
		}
		if _, ok := seen[el.ID]; ok {
			return fmt.Errorf("duplicate element id %q", el.ID)
		}
		seen[el.ID] = struct{}{}
	}
	for _, conn := range s.Connections {
		if _, ok := seen[conn.From]; !ok {
			return fmt.Errorf("connection references unknown from element %q", conn.From)
		}
		if _, ok := seen[conn.To]; !ok {
			return fmt.Errorf("connection references unknown to element %q", conn.To)
		}
	}
	return nil
}

func (s Spec) Compile() (excalidraw.Scene, error) {
	if err := s.Validate(); err != nil {
		return excalidraw.Scene{}, err
	}
	scene := excalidraw.NewScene()
	ids := make([]string, 0, len(s.Elements))
	for _, el := range s.Elements {
		ids = append(ids, el.ID)
	}
	positions := layout.Positions(ids, layout.Direction(s.Direction))
	centers := map[string]layout.Point{}
	for _, el := range s.Elements {
		x, y := positions[el.ID].X, positions[el.ID].Y
		if el.X != nil {
			x = *el.X
		}
		if el.Y != nil {
			y = *el.Y
		}
		width := valueOr(el.Width, DefaultWidth)
		height := valueOr(el.Height, DefaultHeight)
		shapeID := excalidraw.StableID("shape:" + el.ID)
		textID := excalidraw.StableID("text:" + el.ID)
		if isTextOnly(el.Type) {
			text := excalidraw.NewText(textID, labelFor(el), x, y, width, height)
			if el.Link != "" {
				text = excalidraw.WithLink(text, el.Link)
			}
			scene.Elements = append(scene.Elements, text)
			centers[el.ID] = layout.Point{X: x + width/2, Y: y + height/2}
			continue
		}
		shape := shapeFor(el.Type, shapeID, x, y, width, height)
		text := excalidraw.NewText(textID, labelFor(el), x, y, width, height)
		if el.Link != "" {
			shape = excalidraw.WithLink(shape, el.Link)
			text = excalidraw.WithLink(text, el.Link)
		}
		scene.Elements = append(scene.Elements, shape, text)
		centers[el.ID] = layout.Point{X: x + width/2, Y: y + height/2}
	}
	for _, conn := range s.Connections {
		from := centers[conn.From]
		to := centers[conn.To]
		arrowID := excalidraw.StableID("arrow:" + conn.From + ":" + conn.To + ":" + conn.Label)
		scene.Elements = append(scene.Elements, excalidraw.NewArrow(arrowID, from.X, from.Y, to.X, to.Y))
		if strings.TrimSpace(conn.Label) != "" {
			labelID := excalidraw.StableID("label:" + conn.From + ":" + conn.To + ":" + conn.Label)
			midX := (from.X + to.X) / 2
			midY := (from.Y + to.Y) / 2
			scene.Elements = append(scene.Elements, excalidraw.NewText(labelID, conn.Label, midX-60, midY-18, 120, 36))
		}
	}
	return scene, scene.Validate()
}

func valueOr(v *float64, fallback float64) float64 {
	if v == nil {
		return fallback
	}
	return *v
}

func labelFor(el Element) string {
	if strings.TrimSpace(el.Text) != "" {
		return el.Text
	}
	return el.ID
}

func shapeFor(typ, id string, x, y, width, height float64) excalidraw.Element {
	switch strings.ToLower(strings.TrimSpace(typ)) {
	case "ellipse", "oval", "circle":
		return excalidraw.NewEllipse(id, x, y, width, height)
	default:
		return excalidraw.NewRectangle(id, x, y, width, height)
	}
}

func isTextOnly(typ string) bool {
	return strings.EqualFold(strings.TrimSpace(typ), "text")
}
