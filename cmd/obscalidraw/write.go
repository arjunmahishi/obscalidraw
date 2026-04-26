package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/armahishi/obscalidraw/pkg/obsidian"
	"github.com/armahishi/obscalidraw/pkg/spec"
)

func runWrite(args []string) error {
	fs := newFlagSet("write")
	vault := fs.String("vault", vaultDefault(), "Obsidian vault path")
	file := fs.String("file", "", "optional YAML input file; stdin is used by default")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return fmt.Errorf("write requires a drawing file")
	}
	drawingSpec, err := readSpec(*file, os.Stdin)
	if err != nil {
		return err
	}
	path, err := resolvePath(*vault, fs.Arg(0))
	if err != nil {
		return err
	}
	if err := writeDrawing(path, drawingSpec); err != nil {
		return err
	}
	fmt.Println(path)
	return nil
}

func readSpec(file string, in io.Reader) (spec.Spec, error) {
	if file != "" {
		return spec.ParseFile(file)
	}
	return spec.Parse(in)
}

func writeDrawing(path string, drawingSpec spec.Spec) error {
	scene, err := drawingSpec.Compile()
	if err != nil {
		return err
	}
	doc, err := obsidian.ReadFile(path)
	if err != nil {
		if !os.IsNotExist(err) {
			return err
		}
		doc = obsidian.NewDocument(scene)
	} else {
		doc.Scene = scene
		doc.ElementLinks = nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	return obsidian.WriteFile(path, doc)
}
