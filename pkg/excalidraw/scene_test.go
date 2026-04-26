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
