package spec

import (
	"strings"
	"testing"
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

func TestParseRejectsUnknownFields(t *testing.T) {
	_, err := Parse(strings.NewReader(`
elements:
  - id: user
    unknown: value
`))
	if err == nil {
		t.Fatal("expected unknown field error")
	}
}

func TestParseRejectsEmptyInput(t *testing.T) {
	_, err := Parse(strings.NewReader("\n"))
	if err == nil {
		t.Fatal("expected empty spec error")
	}
}

func TestParseRejectsAdditionalDocuments(t *testing.T) {
	_, err := Parse(strings.NewReader(`
elements:
  - id: user
    text: User
---
unknown: value
`))
	if err == nil {
		t.Fatal("expected additional document error")
	}
}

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
