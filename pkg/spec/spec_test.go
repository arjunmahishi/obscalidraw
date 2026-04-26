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
