package spec

import "testing"

func TestCompileSpec(t *testing.T) {
	s := Spec{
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
}

func TestValidateUnknownConnection(t *testing.T) {
	s := Spec{
		Elements:    []Element{{ID: "user"}},
		Connections: []Connection{{From: "user", To: "api"}},
	}
	if err := s.Validate(); err == nil {
		t.Fatal("expected validation error")
	}
}
