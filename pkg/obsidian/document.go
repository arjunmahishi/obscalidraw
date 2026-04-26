package obsidian

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"

	"github.com/armahishi/obscalidraw/pkg/excalidraw"
)

const defaultPrefix = `---
excalidraw-plugin: parsed
tags: [excalidraw]
---
==Switch to EXCALIDRAW VIEW in the MORE OPTIONS menu of this document.==

`

type Document struct {
	Prefix        string
	TextElements  []TextElement
	ElementLinks  map[string]string
	EmbeddedFiles map[string]string
	Scene         excalidraw.Scene
}

type TextElement struct {
	ID   string
	Text string
}

func NewDocument(scene excalidraw.Scene) Document {
	return Document{
		Prefix:        defaultPrefix,
		TextElements:  TextElementsFromScene(scene),
		ElementLinks:  LinksFromScene(scene),
		EmbeddedFiles: map[string]string{},
		Scene:         scene,
	}
}

func ReadFile(path string) (Document, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Document{}, err
	}
	return Parse(data)
}

func WriteFile(path string, doc Document) error {
	data, err := doc.Marshal()
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

func Parse(data []byte) (Document, error) {
	content := string(data)
	dataIdx, err := pluginDataStart(content)
	if err != nil {
		return Document{}, err
	}
	prefix := content[:dataIdx]
	pluginData := content[dataIdx:]
	sceneJSON, err := drawingJSON(pluginData)
	if err != nil {
		return Document{}, err
	}
	scene, err := excalidraw.ParseScene([]byte(sceneJSON))
	if err != nil {
		return Document{}, fmt.Errorf("parse drawing json: %w", err)
	}
	textElements := parseTextElements(section(pluginData, "## Text Elements"))
	if len(textElements) == 0 {
		textElements = TextElementsFromScene(scene)
	} else {
		applyTextElementsToScene(&scene, textElements)
	}
	doc := Document{
		Prefix:        prefix,
		TextElements:  textElements,
		ElementLinks:  parseMapping(section(pluginData, "## Element Links")),
		EmbeddedFiles: parseMapping(section(pluginData, "## Embedded Files")),
		Scene:         scene,
	}
	if doc.ElementLinks == nil {
		doc.ElementLinks = map[string]string{}
	}
	if doc.EmbeddedFiles == nil {
		doc.EmbeddedFiles = map[string]string{}
	}
	return doc, nil
}

func pluginDataStart(content string) (int, error) {
	if dataIdx := strings.Index(content, "# Excalidraw Data"); dataIdx >= 0 {
		return dataIdx, nil
	}

	offset := 0
	prevOffset := 0
	prevLine := ""
	sectionOffset := -1
	for _, line := range strings.SplitAfter(content, "\n") {
		trimmed := strings.TrimSpace(line)
		switch trimmed {
		case "## Text Elements", "## Element Links", "## Embedded Files":
			if sectionOffset < 0 {
				sectionOffset = offset
			}
		case "## Drawing":
			dataOffset := offset
			if strings.TrimSpace(prevLine) == "%%" {
				dataOffset = prevOffset
			}
			if sectionOffset >= 0 && sectionOffset < dataOffset {
				return sectionOffset, nil
			}
			return dataOffset, nil
		}
		prevOffset = offset
		prevLine = line
		offset += len(line)
	}
	return 0, fmt.Errorf("missing ## Drawing json fence")
}

func (d Document) Marshal() ([]byte, error) {
	if d.Prefix == "" {
		d.Prefix = defaultPrefix
	}
	d.TextElements = TextElementsFromScene(d.Scene)
	links := LinksFromScene(d.Scene)
	ids := ElementIDs(d.Scene)
	for id, link := range d.ElementLinks {
		if _, ok := links[id]; !ok && ids[id] {
			links[id] = link
		}
	}
	d.ElementLinks = links
	if d.EmbeddedFiles == nil {
		d.EmbeddedFiles = map[string]string{}
	}
	sceneJSON, err := excalidraw.MarshalScene(d.Scene)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	buf.WriteString(strings.TrimRight(d.Prefix, "\n"))
	buf.WriteString("\n\n# Excalidraw Data\n\n")
	buf.WriteString("## Text Elements\n")
	for i, text := range d.TextElements {
		if i > 0 {
			buf.WriteString("\n")
		}
		buf.WriteString(text.Text)
		buf.WriteString(" ^")
		buf.WriteString(text.ID)
		buf.WriteString("\n")
	}
	writeMapping(&buf, "## Element Links", d.ElementLinks)
	writeMapping(&buf, "## Embedded Files", d.EmbeddedFiles)
	buf.WriteString("\n%%\n## Drawing\n```json\n")
	buf.Write(sceneJSON)
	buf.WriteString("\n```\n%%\n")
	return buf.Bytes(), nil
}

func TextElementsFromScene(scene excalidraw.Scene) []TextElement {
	texts := []TextElement{}
	for _, el := range scene.Elements {
		if el.Type != "text" {
			continue
		}
		text := el.OriginalText
		if text == "" {
			text = el.Text
		}
		texts = append(texts, TextElement{ID: el.ID, Text: text})
	}
	return texts
}

func LinksFromScene(scene excalidraw.Scene) map[string]string {
	links := map[string]string{}
	for _, el := range scene.Elements {
		if el.Link != nil && strings.TrimSpace(*el.Link) != "" {
			links[el.ID] = strings.TrimSpace(*el.Link)
		}
	}
	return links
}

func ElementIDs(scene excalidraw.Scene) map[string]bool {
	ids := make(map[string]bool, len(scene.Elements))
	for _, el := range scene.Elements {
		ids[el.ID] = true
	}
	return ids
}

func applyTextElementsToScene(scene *excalidraw.Scene, texts []TextElement) {
	byID := make(map[string]string, len(texts))
	for _, text := range texts {
		byID[text.ID] = text.Text
	}
	for i := range scene.Elements {
		if scene.Elements[i].Type != "text" {
			continue
		}
		text, ok := byID[scene.Elements[i].ID]
		if !ok {
			continue
		}
		scene.Elements[i].Text = text
		scene.Elements[i].OriginalText = text
	}
}

func ValidateFile(path string) error {
	doc, err := ReadFile(path)
	if err != nil {
		return err
	}
	if err := doc.Scene.Validate(); err != nil {
		return err
	}
	seen := map[string]struct{}{}
	textIDs := TextElementIDs(doc.Scene)
	for _, text := range doc.TextElements {
		if text.ID == "" {
			return fmt.Errorf("text element with empty block reference")
		}
		if _, ok := seen[text.ID]; ok {
			return fmt.Errorf("duplicate text block reference %q", text.ID)
		}
		if !textIDs[text.ID] {
			return fmt.Errorf("text block reference %q has no matching text element", text.ID)
		}
		seen[text.ID] = struct{}{}
	}
	ids := ElementIDs(doc.Scene)
	for id := range doc.ElementLinks {
		if !ids[id] {
			return fmt.Errorf("element link references missing element %q", id)
		}
	}
	return nil
}

func TextElementIDs(scene excalidraw.Scene) map[string]bool {
	ids := map[string]bool{}
	for _, el := range scene.Elements {
		if el.Type == "text" {
			ids[el.ID] = true
		}
	}
	return ids
}

func drawingJSON(pluginData string) (string, error) {
	allLines := strings.Split(pluginData, "\n")
	drawingLine := -1
	for i, line := range allLines {
		if strings.TrimSpace(line) == "## Drawing" {
			drawingLine = i
		}
	}
	if drawingLine < 0 {
		return "", fmt.Errorf("missing ## Drawing json fence")
	}
	lines := allLines[drawingLine+1:]
	format := ""
	start := -1
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if strings.HasPrefix(trimmed, "```") {
			format = strings.TrimSpace(strings.TrimPrefix(trimmed, "```"))
			start = i + 1
			break
		}
		return "", fmt.Errorf("missing ## Drawing json fence")
	}
	if start < 0 {
		return "", fmt.Errorf("missing ## Drawing json fence")
	}
	end := -1
	for i := start; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "```" {
			end = i
			break
		}
	}
	if end < 0 {
		return "", fmt.Errorf("missing closing drawing fence")
	}
	body := strings.Join(lines[start:end], "\n")
	switch format {
	case "json":
		return validSceneJSON(body)
	case "compressed-json":
		decoded, err := decompressLZStringBase64(body)
		if err != nil {
			return "", fmt.Errorf("decompress drawing: %w", err)
		}
		sceneJSON, err := validSceneJSON(decoded)
		if err != nil {
			return "", fmt.Errorf("decompress drawing: %w", err)
		}
		return sceneJSON, nil
	default:
		return "", fmt.Errorf("unsupported drawing fence format %q", format)
	}
}

func validSceneJSON(sceneJSON string) (string, error) {
	var raw json.RawMessage
	if err := json.Unmarshal([]byte(sceneJSON), &raw); err != nil {
		return "", err
	}
	return sceneJSON, nil
}

func section(pluginData, heading string) string {
	idx := strings.Index(pluginData, heading)
	if idx < 0 {
		return ""
	}
	start := idx + len(heading)
	rest := pluginData[start:]
	next := len(rest)
	for _, marker := range []string{"\n## Element Links", "\n## Embedded Files", "\n%%\n## Drawing", "\n## Drawing"} {
		if i := strings.Index(rest, marker); i >= 0 && i < next {
			next = i
		}
	}
	return strings.TrimSpace(rest[:next])
}

func parseTextElements(raw string) []TextElement {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	refRE := regexp.MustCompile(`(?m)\s+\^([A-Za-z0-9_-]+)\s*$`)
	matches := refRE.FindAllStringSubmatchIndex(raw, -1)
	texts := make([]TextElement, 0, len(matches))
	start := 0
	for _, match := range matches {
		text := strings.Trim(raw[start:match[0]], "\n")
		id := raw[match[2]:match[3]]
		texts = append(texts, TextElement{Text: text, ID: id})
		start = match[1]
	}
	return texts
}

func parseMapping(raw string) map[string]string {
	result := map[string]string{}
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		result[strings.TrimSpace(key)] = strings.TrimSpace(value)
	}
	return result
}

func writeMapping(buf *bytes.Buffer, heading string, values map[string]string) {
	if len(values) == 0 {
		return
	}
	buf.WriteString("\n")
	buf.WriteString(heading)
	buf.WriteString("\n")
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		buf.WriteString(key)
		buf.WriteString(": ")
		buf.WriteString(values[key])
		buf.WriteString("\n")
	}
}
