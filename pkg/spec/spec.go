package spec

import (
	"fmt"
	"io"
	"math"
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
	placed := map[string]placedElement{}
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
			index := len(scene.Elements)
			scene.Elements = append(scene.Elements, text)
			placed[el.ID] = placedElement{index: index, kind: "text", x: x, y: y, width: width, height: height}
			continue
		}
		shape := shapeFor(el.Type, shapeID, x, y, width, height)
		text := excalidraw.NewText(textID, labelFor(el), x, y, width, height)
		shape, text = excalidraw.WithBoundText(shape, text)
		if el.Link != "" {
			shape = excalidraw.WithLink(shape, el.Link)
			text = excalidraw.WithLink(text, el.Link)
		}
		index := len(scene.Elements)
		scene.Elements = append(scene.Elements, shape, text)
		placed[el.ID] = placedElement{index: index, kind: shapeKind(el.Type), x: x, y: y, width: width, height: height}
	}
	for _, conn := range s.Connections {
		from := placed[conn.From]
		to := placed[conn.To]
		start := edgePoint(from, to)
		end := edgePoint(to, from)
		arrowID := excalidraw.StableID("arrow:" + conn.From + ":" + conn.To + ":" + conn.Label)
		arrow := excalidraw.NewArrow(arrowID, start.X, start.Y, end.X, end.Y)
		arrow, scene.Elements[from.index], scene.Elements[to.index] = excalidraw.WithArrowBindings(
			arrow, scene.Elements[from.index], scene.Elements[to.index],
		)
		scene.Elements = append(scene.Elements, arrow)
		if strings.TrimSpace(conn.Label) != "" {
			labelID := excalidraw.StableID("label:" + conn.From + ":" + conn.To + ":" + conn.Label)
			x, y, width, height := connectionLabelBounds(conn.Label, start, end)
			label := excalidraw.NewText(labelID, conn.Label, x, y, width, height)
			label.BackgroundColor = "#ffffff"
			scene.Elements = append(scene.Elements, label)
		}
	}
	return scene, scene.Validate()
}

type placedElement struct {
	index  int
	kind   string
	x      float64
	y      float64
	width  float64
	height float64
}

func (el placedElement) center() layout.Point {
	return layout.Point{X: el.x + el.width/2, Y: el.y + el.height/2}
}

func edgePoint(from, to placedElement) layout.Point {
	fromCenter := from.center()
	toCenter := to.center()
	dx := toCenter.X - fromCenter.X
	dy := toCenter.Y - fromCenter.Y
	if dx == 0 && dy == 0 {
		return fromCenter
	}
	if from.kind == "ellipse" {
		return ellipseEdgePoint(from, dx, dy)
	}
	xScale := math.Inf(1)
	if dx != 0 {
		xScale = from.width / 2 / math.Abs(dx)
	}
	yScale := math.Inf(1)
	if dy != 0 {
		yScale = from.height / 2 / math.Abs(dy)
	}
	scale := math.Min(xScale, yScale)
	return layout.Point{X: fromCenter.X + dx*scale, Y: fromCenter.Y + dy*scale}
}

func ellipseEdgePoint(from placedElement, dx, dy float64) layout.Point {
	center := from.center()
	rx := from.width / 2
	ry := from.height / 2
	if rx == 0 || ry == 0 {
		return center
	}
	scale := 1 / math.Sqrt(dx*dx/(rx*rx)+dy*dy/(ry*ry))
	return layout.Point{X: center.X + dx*scale, Y: center.Y + dy*scale}
}

func connectionLabelBounds(
	label string, start, end layout.Point,
) (float64, float64, float64, float64) {
	width := math.Max(120, math.Min(240, float64(len([]rune(label))*10+24)))
	height := 36.0
	midX := (start.X + end.X) / 2
	midY := (start.Y + end.Y) / 2
	if math.Abs(end.X-start.X) >= math.Abs(end.Y-start.Y) {
		return midX - width/2, midY - height - 12, width, height
	}
	return midX + 12, midY - height/2, width, height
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
	if shapeKind(typ) == "ellipse" {
		return excalidraw.NewEllipse(id, x, y, width, height)
	}
	return excalidraw.NewRectangle(id, x, y, width, height)
}

func shapeKind(typ string) string {
	switch strings.ToLower(strings.TrimSpace(typ)) {
	case "ellipse", "oval", "circle":
		return "ellipse"
	default:
		return "rectangle"
	}
}

func isTextOnly(typ string) bool {
	return strings.EqualFold(strings.TrimSpace(typ), "text")
}
