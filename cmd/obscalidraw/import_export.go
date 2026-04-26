package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/armahishi/obscalidraw/pkg/excalidraw"
	"github.com/armahishi/obscalidraw/pkg/obsidian"
)

func runExportJSON(args []string) error {
	fs := newFlagSet("export-json")
	vault := fs.String("vault", vaultDefault(), "Obsidian vault path")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return fmt.Errorf("export-json requires a drawing file")
	}
	path, err := resolvePath(*vault, fs.Arg(0))
	if err != nil {
		return err
	}
	doc, err := obsidian.ReadFile(path)
	if err != nil {
		return err
	}
	data, err := excalidraw.MarshalScene(doc.Scene)
	if err != nil {
		return err
	}
	_, err = os.Stdout.Write(append(data, '\n'))
	return err
}

func runImportJSON(args []string) error {
	fs := newFlagSet("import-json")
	vault := fs.String("vault", vaultDefault(), "Obsidian vault path")
	out := fs.String("out", "", "output drawing file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return fmt.Errorf("import-json requires an Excalidraw JSON file")
	}
	if *out == "" {
		return fmt.Errorf("import-json requires --out")
	}
	data, err := os.ReadFile(fs.Arg(0))
	if err != nil {
		return err
	}
	scene, err := excalidraw.ParseScene(data)
	if err != nil {
		return err
	}
	path, err := resolvePath(*vault, *out)
	if err != nil {
		return err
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
