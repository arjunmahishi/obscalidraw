package excalidraw

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
)

const (
	SceneType     = "excalidraw"
	SceneVersion  = 2
	DefaultSource = "https://github.com/armahishi/obscalidraw"
)

type Scene struct {
	Type     string          `json:"type"`
	Version  int             `json:"version"`
	Source   string          `json:"source"`
	Elements []Element       `json:"elements"`
	AppState AppState        `json:"appState"`
	Files    map[string]File `json:"files"`
	Extra    rawFields       `json:"-"`
}

type AppState struct {
	GridSize            *int      `json:"gridSize"`
	ViewBackgroundColor string    `json:"viewBackgroundColor"`
	Extra               rawFields `json:"-"`
}

type File struct {
	ID            string    `json:"id"`
	MimeType      string    `json:"mimeType"`
	DataURL       string    `json:"dataURL"`
	Created       int64     `json:"created"`
	LastRetrieved int64     `json:"lastRetrieved"`
	Extra         rawFields `json:"-"`
}

type Element struct {
	ID              string      `json:"id"`
	Type            string      `json:"type"`
	X               float64     `json:"x"`
	Y               float64     `json:"y"`
	Width           float64     `json:"width"`
	Height          float64     `json:"height"`
	Angle           float64     `json:"angle"`
	StrokeColor     string      `json:"strokeColor"`
	BackgroundColor string      `json:"backgroundColor"`
	FillStyle       string      `json:"fillStyle"`
	StrokeWidth     int         `json:"strokeWidth"`
	StrokeStyle     string      `json:"strokeStyle"`
	Roughness       int         `json:"roughness"`
	Opacity         int         `json:"opacity"`
	GroupIDs        []string    `json:"groupIds"`
	FrameID         *string     `json:"frameId"`
	Roundness       *Roundness  `json:"roundness"`
	Seed            int         `json:"seed"`
	Version         int         `json:"version"`
	VersionNonce    int         `json:"versionNonce"`
	IsDeleted       bool        `json:"isDeleted"`
	BoundElements   []any       `json:"boundElements"`
	Updated         int64       `json:"updated"`
	Link            *string     `json:"link"`
	Locked          bool        `json:"locked"`
	Text            string      `json:"text,omitempty"`
	FontSize        int         `json:"fontSize,omitempty"`
	FontFamily      int         `json:"fontFamily,omitempty"`
	TextAlign       string      `json:"textAlign,omitempty"`
	VerticalAlign   string      `json:"verticalAlign,omitempty"`
	ContainerID     *string     `json:"containerId,omitempty"`
	OriginalText    string      `json:"originalText,omitempty"`
	LineHeight      float64     `json:"lineHeight,omitempty"`
	Points          [][]float64 `json:"points,omitempty"`
	StartBinding    *Binding    `json:"startBinding,omitempty"`
	EndBinding      *Binding    `json:"endBinding,omitempty"`
	StartArrowhead  *string     `json:"startArrowhead,omitempty"`
	EndArrowhead    *string     `json:"endArrowhead,omitempty"`
	FileID          *string     `json:"fileId,omitempty"`
	Extra           rawFields   `json:"-"`
}

type rawFields map[string]json.RawMessage

type Roundness struct {
	Type  int       `json:"type"`
	Extra rawFields `json:"-"`
}

type Binding struct {
	ElementID string    `json:"elementId"`
	Focus     float64   `json:"focus"`
	Gap       float64   `json:"gap"`
	Extra     rawFields `json:"-"`
}

func NewScene() Scene {
	return Scene{
		Type:    SceneType,
		Version: SceneVersion,
		Source:  DefaultSource,
		AppState: AppState{
			GridSize:            nil,
			ViewBackgroundColor: "#ffffff",
		},
		Files: map[string]File{},
	}
}

func (s Scene) Validate() error {
	if s.Type != SceneType {
		return fmt.Errorf("invalid scene type %q", s.Type)
	}
	if s.Version == 0 {
		return fmt.Errorf("missing scene version")
	}
	ids := map[string]struct{}{}
	for _, el := range s.Elements {
		if el.ID == "" {
			return fmt.Errorf("element with empty id")
		}
		if _, ok := ids[el.ID]; ok {
			return fmt.Errorf("duplicate element id %q", el.ID)
		}
		ids[el.ID] = struct{}{}
		if el.Type == "" {
			return fmt.Errorf("element %q has empty type", el.ID)
		}
	}
	return nil
}

func ParseScene(data []byte) (Scene, error) {
	var scene Scene
	if err := json.Unmarshal(data, &scene); err != nil {
		return Scene{}, err
	}
	if scene.Files == nil {
		scene.Files = map[string]File{}
	}
	return scene, scene.Validate()
}

func MarshalScene(scene Scene) ([]byte, error) {
	if scene.Files == nil {
		scene.Files = map[string]File{}
	}
	if err := scene.Validate(); err != nil {
		return nil, err
	}
	return json.MarshalIndent(scene, "", "  ")
}

func (s *Scene) UnmarshalJSON(data []byte) error {
	type sceneAlias Scene
	var alias sceneAlias
	if err := json.Unmarshal(data, &alias); err != nil {
		return err
	}
	var raw rawFields
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	deleteKnown(raw, "type", "version", "source", "elements", "appState", "files")
	*s = Scene(alias)
	s.Extra = raw
	return nil
}

func (s Scene) MarshalJSON() ([]byte, error) {
	type sceneAlias Scene
	alias := sceneAlias(s)
	alias.Extra = nil
	return marshalWithExtra(alias, s.Extra)
}

func (a *AppState) UnmarshalJSON(data []byte) error {
	type appStateAlias AppState
	var alias appStateAlias
	if err := json.Unmarshal(data, &alias); err != nil {
		return err
	}
	var raw rawFields
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	deleteKnown(raw, "gridSize", "viewBackgroundColor")
	*a = AppState(alias)
	a.Extra = raw
	return nil
}

func (a AppState) MarshalJSON() ([]byte, error) {
	type appStateAlias AppState
	alias := appStateAlias(a)
	alias.Extra = nil
	return marshalWithExtra(alias, a.Extra)
}

func (e *Element) UnmarshalJSON(data []byte) error {
	type elementAlias Element
	var alias elementAlias
	if err := json.Unmarshal(data, &alias); err != nil {
		return err
	}
	var raw rawFields
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	deleteKnown(raw,
		"id", "type", "x", "y", "width", "height", "angle", "strokeColor", "backgroundColor",
		"fillStyle", "strokeWidth", "strokeStyle", "roughness", "opacity", "groupIds", "frameId",
		"roundness", "seed", "version", "versionNonce", "isDeleted", "boundElements", "updated", "link",
		"locked", "text", "fontSize", "fontFamily", "textAlign", "verticalAlign", "containerId",
		"originalText", "lineHeight", "points", "startBinding", "endBinding", "startArrowhead",
		"endArrowhead", "fileId")
	*e = Element(alias)
	e.Extra = raw
	return nil
}

func (e Element) MarshalJSON() ([]byte, error) {
	type elementAlias Element
	alias := elementAlias(e)
	alias.Extra = nil
	return marshalWithExtra(alias, e.Extra)
}

func (f *File) UnmarshalJSON(data []byte) error {
	type fileAlias File
	var alias fileAlias
	if err := json.Unmarshal(data, &alias); err != nil {
		return err
	}
	var raw rawFields
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	deleteKnown(raw, "id", "mimeType", "dataURL", "created", "lastRetrieved")
	*f = File(alias)
	f.Extra = raw
	return nil
}

func (f File) MarshalJSON() ([]byte, error) {
	type fileAlias File
	alias := fileAlias(f)
	alias.Extra = nil
	return marshalWithExtra(alias, f.Extra)
}

func (r *Roundness) UnmarshalJSON(data []byte) error {
	type roundnessAlias Roundness
	var alias roundnessAlias
	if err := json.Unmarshal(data, &alias); err != nil {
		return err
	}
	var raw rawFields
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	deleteKnown(raw, "type")
	*r = Roundness(alias)
	r.Extra = raw
	return nil
}

func (r Roundness) MarshalJSON() ([]byte, error) {
	type roundnessAlias Roundness
	alias := roundnessAlias(r)
	alias.Extra = nil
	return marshalWithExtra(alias, r.Extra)
}

func (b *Binding) UnmarshalJSON(data []byte) error {
	type bindingAlias Binding
	var alias bindingAlias
	if err := json.Unmarshal(data, &alias); err != nil {
		return err
	}
	var raw rawFields
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	deleteKnown(raw, "elementId", "focus", "gap")
	*b = Binding(alias)
	b.Extra = raw
	return nil
}

func (b Binding) MarshalJSON() ([]byte, error) {
	type bindingAlias Binding
	alias := bindingAlias(b)
	alias.Extra = nil
	return marshalWithExtra(alias, b.Extra)
}

func marshalWithExtra(v any, extra rawFields) ([]byte, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	if len(extra) == 0 {
		return data, nil
	}
	var raw rawFields
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	for key, value := range extra {
		if _, ok := raw[key]; !ok {
			raw[key] = value
		}
	}
	return json.Marshal(raw)
}

func deleteKnown(fields rawFields, keys ...string) {
	for _, key := range keys {
		delete(fields, key)
	}
}

func StableID(name string) string {
	h := sha1.Sum([]byte(name))
	return hex.EncodeToString(h[:])[:8]
}

func NewRectangle(id string, x, y, width, height float64) Element {
	el := baseElement(id, "rectangle", x, y, width, height)
	el.Roundness = &Roundness{Type: 3}
	return el
}

func NewEllipse(id string, x, y, width, height float64) Element {
	return baseElement(id, "ellipse", x, y, width, height)
}

func NewText(id, text string, x, y, width, height float64) Element {
	el := baseElement(id, "text", x, y, width, height)
	el.BackgroundColor = "transparent"
	el.Text = text
	el.OriginalText = text
	el.FontSize = 20
	el.FontFamily = 1
	el.TextAlign = "center"
	el.VerticalAlign = "middle"
	el.LineHeight = 1.25
	return el
}

func NewArrow(id string, x1, y1, x2, y2 float64) Element {
	el := baseElement(id, "arrow", x1, y1, x2-x1, y2-y1)
	el.Points = [][]float64{{0, 0}, {x2 - x1, y2 - y1}}
	end := "triangle"
	el.EndArrowhead = &end
	return el
}

func WithBoundText(container, text Element) (Element, Element) {
	containerID := container.ID
	text.ContainerID = &containerID
	container.BoundElements = append(container.BoundElements, map[string]string{
		"id":   text.ID,
		"type": "text",
	})
	return container, text
}

func WithArrowBindings(arrow, start, end Element) (Element, Element, Element) {
	arrow.StartBinding = &Binding{ElementID: start.ID}
	arrow.EndBinding = &Binding{ElementID: end.ID}
	start.BoundElements = append(start.BoundElements, map[string]string{
		"id":   arrow.ID,
		"type": "arrow",
	})
	end.BoundElements = append(end.BoundElements, map[string]string{
		"id":   arrow.ID,
		"type": "arrow",
	})
	return arrow, start, end
}

func WithLink(el Element, link string) Element {
	link = strings.TrimSpace(link)
	if link != "" {
		el.Link = &link
	}
	return el
}

func baseElement(id, typ string, x, y, width, height float64) Element {
	return Element{
		ID:              id,
		Type:            typ,
		X:               x,
		Y:               y,
		Width:           width,
		Height:          height,
		StrokeColor:     "#1e1e1e",
		BackgroundColor: "transparent",
		FillStyle:       "solid",
		StrokeWidth:     2,
		StrokeStyle:     "solid",
		Roughness:       1,
		Opacity:         100,
		GroupIDs:        []string{},
		Seed:            1,
		Version:         1,
		VersionNonce:    1,
		BoundElements:   []any{},
	}
}
