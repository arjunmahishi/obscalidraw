package excalidraw

import (
	"bytes"
	"testing"
)

func TestPreservesUnknownFields(t *testing.T) {
	input := []byte(`{
  "type": "excalidraw",
  "version": 2,
  "source": "test",
  "customSceneField": true,
  "elements": [{
    "id": "abc12345",
    "type": "rectangle",
    "x": 0,
    "y": 0,
    "width": 100,
    "height": 50,
    "roundness": {"type": 3, "customRoundnessField": true},
    "endBinding": {"elementId": "def67890", "focus": 0, "gap": 1, "customBindingField": true},
    "customElementField": "keep"
  }],
  "appState": {
    "viewBackgroundColor": "#ffffff",
    "customAppStateField": 42
  },
  "files": {
    "file1234": {
      "id": "file1234",
      "mimeType": "image/png",
      "dataURL": "data:image/png;base64,abc",
      "created": 1,
      "lastRetrieved": 2,
      "customFileField": true
    }
  }
}`)
	scene, err := ParseScene(input)
	if err != nil {
		t.Fatal(err)
	}
	output, err := MarshalScene(scene)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range [][]byte{
		[]byte("customSceneField"),
		[]byte("customElementField"),
		[]byte("customAppStateField"),
		[]byte("customFileField"),
		[]byte("customRoundnessField"),
		[]byte("customBindingField"),
	} {
		if !bytes.Contains(output, want) {
			t.Fatalf("expected output to preserve %s; output:\n%s", want, output)
		}
	}
}

func TestElementBindings(t *testing.T) {
	shape := NewRectangle("shape", 0, 0, 100, 50)
	text := NewText("text", "Label", 0, 0, 100, 50)
	shape, text = WithBoundText(shape, text)
	if text.ContainerID == nil || *text.ContainerID != shape.ID {
		t.Fatalf("text container = %v, want %q", text.ContainerID, shape.ID)
	}
	requireBoundElement(t, shape, text.ID, "text")

	end := NewRectangle("end", 200, 0, 100, 50)
	arrow := NewArrow("arrow", 100, 25, 200, 25)
	arrow, shape, end = WithArrowBindings(arrow, shape, end)
	if arrow.StartBinding == nil || arrow.StartBinding.ElementID != shape.ID {
		t.Fatalf("arrow start binding = %+v, want %q", arrow.StartBinding, shape.ID)
	}
	if arrow.EndBinding == nil || arrow.EndBinding.ElementID != end.ID {
		t.Fatalf("arrow end binding = %+v, want %q", arrow.EndBinding, end.ID)
	}
	requireBoundElement(t, shape, arrow.ID, "arrow")
	requireBoundElement(t, end, arrow.ID, "arrow")
}

func requireBoundElement(t *testing.T, el Element, id, typ string) {
	t.Helper()
	for _, raw := range el.BoundElements {
		bound, ok := raw.(map[string]string)
		if ok && bound["id"] == id && bound["type"] == typ {
			return
		}
	}
	t.Fatalf("element %q bound elements = %#v, want %s %q", el.ID, el.BoundElements, typ, id)
}
