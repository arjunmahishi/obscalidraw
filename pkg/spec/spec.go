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
	DefaultWidth             = 180
	DefaultHeight            = 80
	maxNodeWidth             = 320
	maxTextWidth             = 640
	maxConnectionLabelRunes  = 32
	collisionPadding         = 16
	connectionLabelClearance = 80
)

type Spec struct {
	Title       string       `yaml:"title"`
	Direction   string       `yaml:"direction"`
	Elements    []Element    `yaml:"elements"`
	Connections []Connection `yaml:"connections"`
}

type Element struct {
	ID   string `yaml:"id"`
	Type string `yaml:"type"`
	Text string `yaml:"text"`
	Link string `yaml:"link"`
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
	nodes := make([]layout.Node, 0, len(s.Elements))
	for _, el := range s.Elements {
		width, height := elementSize(el)
		nodes = append(nodes, layout.Node{ID: el.ID, Width: width, Height: height})
	}
	edges := make([]layout.Edge, 0, len(s.Connections))
	for _, conn := range s.Connections {
		edges = append(edges, layout.Edge{From: conn.From, To: conn.To})
	}
	positions := layout.Positions(nodes, edges, layout.Direction(s.Direction))
	placed := map[string]placedElement{}
	occupied := make([]namedRect, 0, len(s.Elements)+len(s.Connections))
	for _, el := range s.Elements {
		position := positions[el.ID]
		x, y := position.X, position.Y
		width, height := position.Width, position.Height
		if !isFinite(x) || !isFinite(y) || !isFinite(width) || !isFinite(height) {
			return excalidraw.Scene{}, fmt.Errorf("element %q has non-finite geometry", el.ID)
		}
		if width <= 0 || height <= 0 {
			return excalidraw.Scene{}, fmt.Errorf("element %q has non-positive size", el.ID)
		}
		placedRect := namedRect{name: fmt.Sprintf("element %q", el.ID), rect: rect{x: x, y: y, width: width, height: height}}
		if overlap, ok := firstOverlap(placedRect, occupied); ok {
			return excalidraw.Scene{}, fmt.Errorf("%s overlaps or is too close to %s", placedRect.name, overlap.name)
		}
		occupied = append(occupied, placedRect)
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
			labelText := strings.TrimSpace(conn.Label)
			if len([]rune(labelText)) > maxConnectionLabelRunes {
				return excalidraw.Scene{}, fmt.Errorf(
					"connection from %q to %q has label longer than %d runes; use a text element for longer notes",
					conn.From, conn.To, maxConnectionLabelRunes,
				)
			}
			labelID := excalidraw.StableID("label:" + conn.From + ":" + conn.To + ":" + conn.Label)
			labelRect, err := connectionLabelRect(conn, start, end, occupied)
			if err != nil {
				return excalidraw.Scene{}, err
			}
			label := excalidraw.NewText(labelID, labelText, labelRect.x, labelRect.y, labelRect.width, labelRect.height)
			label.BackgroundColor = "#ffffff"
			scene.Elements = append(scene.Elements, label)
			occupied = append(occupied, namedRect{name: fmt.Sprintf("label %q -> %q", conn.From, conn.To), rect: labelRect})
		}
	}
	return scene, scene.Validate()
}

type namedRect struct {
	name string
	rect rect
}

type rect struct {
	x      float64
	y      float64
	width  float64
	height float64
}

func (r rect) padded(padding float64) rect {
	return rect{
		x:      r.x - padding,
		y:      r.y - padding,
		width:  r.width + 2*padding,
		height: r.height + 2*padding,
	}
}

func (r rect) intersects(other rect) bool {
	return r.x < other.x+other.width &&
		r.x+r.width > other.x &&
		r.y < other.y+other.height &&
		r.y+r.height > other.y
}

func firstOverlap(candidate namedRect, occupied []namedRect) (namedRect, bool) {
	for _, existing := range occupied {
		if candidate.rect.padded(collisionPadding).intersects(existing.rect) {
			return existing, true
		}
	}
	return namedRect{}, false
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

func connectionLabelRect(
	conn Connection, start, end layout.Point, occupied []namedRect,
) (rect, error) {
	label := strings.TrimSpace(conn.Label)
	width, height := connectionLabelSize(label)
	midX := (start.X + end.X) / 2
	midY := (start.Y + end.Y) / 2
	candidate := func(x, y float64) rect {
		return rect{x: x, y: y, width: width, height: height}
	}
	var candidates []rect
	if math.Abs(end.X-start.X) >= math.Abs(end.Y-start.Y) {
		for _, offset := range []float64{connectionLabelClearance, 120, 180, 260} {
			candidates = append(candidates,
				candidate(midX-width/2, midY-height-offset),
				candidate(midX-width/2, midY+offset),
				candidate(midX+offset, midY-height/2),
				candidate(midX-width-offset, midY-height/2),
			)
		}
	} else {
		for _, offset := range []float64{connectionLabelClearance, 120, 180, 260} {
			candidates = append(candidates,
				candidate(midX+offset, midY-height/2),
				candidate(midX-width-offset, midY-height/2),
				candidate(midX-width/2, midY-height-offset),
				candidate(midX-width/2, midY+offset),
			)
		}
	}
	name := fmt.Sprintf("label %q -> %q", conn.From, conn.To)
	for _, candidate := range candidates {
		if _, ok := firstOverlap(namedRect{name: name, rect: candidate}, occupied); !ok {
			return candidate, nil
		}
	}
	return rect{}, fmt.Errorf(
		"connection label from %q to %q cannot be placed without overlap or being too close to another element",
		conn.From, conn.To,
	)
}

func isFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func connectionLabelSize(label string) (float64, float64) {
	runes := len([]rune(label))
	width := math.Max(120, math.Min(240, float64(runes)*10+24))
	charsPerLine := maxInt(1, int((width-24)/10))
	lines := int(math.Ceil(float64(runes) / float64(charsPerLine)))
	height := math.Max(36, float64(lines)*25)
	return width, height
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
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

func elementSize(el Element) (float64, float64) {
	text := labelFor(el)
	if isTextOnly(el.Type) {
		return textBoxSize(text)
	}
	width, height := nodeSize(text)
	if strings.EqualFold(strings.TrimSpace(el.Type), "circle") {
		size := math.Max(width, height)
		return size, size
	}
	return width, height
}

func nodeSize(text string) (float64, float64) {
	maxLine := maxLineRunes(text)
	width := math.Max(DefaultWidth, math.Min(maxNodeWidth, float64(maxLine)*11+48))
	charsPerLine := maxInt(1, int((width-48)/11))
	lines := wrappedLineCount(text, charsPerLine)
	height := math.Max(DefaultHeight, float64(lines)*28+36)
	return width, height
}

func textBoxSize(text string) (float64, float64) {
	maxLine := maxLineRunes(text)
	width := math.Max(240, math.Min(maxTextWidth, float64(maxLine)*9+48))
	charsPerLine := maxInt(1, int((width-48)/9))
	lines := wrappedLineCount(text, charsPerLine)
	height := math.Max(60, float64(lines)*28+32)
	return width, height
}

func maxLineRunes(text string) int {
	maxLine := 1
	for _, line := range strings.Split(text, "\n") {
		if length := len([]rune(line)); length > maxLine {
			maxLine = length
		}
	}
	return maxLine
}

func wrappedLineCount(text string, charsPerLine int) int {
	count := 0
	for _, line := range strings.Split(text, "\n") {
		lineLen := maxInt(1, len([]rune(line)))
		count += int(math.Ceil(float64(lineLen) / float64(charsPerLine)))
	}
	return maxInt(1, count)
}
