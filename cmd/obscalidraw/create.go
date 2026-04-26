package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/armahishi/obscalidraw/pkg/excalidraw"
	"github.com/armahishi/obscalidraw/pkg/obsidian"
	"github.com/armahishi/obscalidraw/pkg/spec"
)

func runCreate(args []string) error {
	fs := newFlagSet("create")
	vault := fs.String("vault", vaultDefault(), "Obsidian vault path")
	folder := fs.String("folder", "Excalidraw", "vault-relative output folder")
	specPath := fs.String("spec", "", "optional YAML spec")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return fmt.Errorf("create requires a drawing name")
	}
	name := fs.Arg(0)
	fileName := slug(name)
	if fileName == "" {
		return fmt.Errorf("drawing name produces empty file name")
	}
	path, err := resolvePath(*vault, filepath.Join(*folder, fileName+".md"))
	if err != nil {
		return err
	}
	scene := excalidraw.NewScene()
	if strings.TrimSpace(*specPath) != "" {
		drawingSpec, err := spec.ParseFile(*specPath)
		if err != nil {
			return err
		}
		scene, err = drawingSpec.Compile()
		if err != nil {
			return err
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("drawing already exists: %s", path)
	} else if !os.IsNotExist(err) {
		return err
	}
	if err := obsidian.WriteFile(path, obsidian.NewDocument(scene)); err != nil {
		return err
	}
	fmt.Println(path)
	return nil
}
