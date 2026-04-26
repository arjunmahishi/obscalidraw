package main

import (
	"fmt"
	"strings"

	"github.com/armahishi/obscalidraw/pkg/obsidian"
	"github.com/armahishi/obscalidraw/pkg/spec"
)

func runApply(args []string) error {
	fs := newFlagSet("apply")
	vault := fs.String("vault", vaultDefault(), "Obsidian vault path")
	specPath := fs.String("spec", "", "YAML spec")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return fmt.Errorf("apply requires a drawing file")
	}
	if strings.TrimSpace(*specPath) == "" {
		return fmt.Errorf("apply requires --spec")
	}
	path, err := resolvePath(*vault, fs.Arg(0))
	if err != nil {
		return err
	}
	drawingSpec, err := spec.ParseFile(*specPath)
	if err != nil {
		return err
	}
	scene, err := drawingSpec.Compile()
	if err != nil {
		return err
	}
	doc, err := obsidian.ReadFile(path)
	if err != nil {
		return err
	}
	doc.Scene = scene
	doc.ElementLinks = nil
	if err := obsidian.WriteFile(path, doc); err != nil {
		return err
	}
	fmt.Println(path)
	return nil
}
