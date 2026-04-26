package main

import (
	"fmt"

	"github.com/armahishi/obscalidraw/pkg/obsidian"
)

func runInspect(args []string) error {
	fs := newFlagSet("inspect")
	vault := fs.String("vault", vaultDefault(), "Obsidian vault path")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return fmt.Errorf("inspect requires a drawing file")
	}
	path, err := resolvePath(*vault, fs.Arg(0))
	if err != nil {
		return err
	}
	doc, err := obsidian.ReadFile(path)
	if err != nil {
		return err
	}
	fmt.Printf("file: %s\n", path)
	fmt.Printf("elements: %d\n", len(doc.Scene.Elements))
	fmt.Printf("text elements: %d\n", len(doc.TextElements))
	fmt.Printf("element links: %d\n", len(doc.ElementLinks))
	fmt.Printf("embedded files: %d\n", len(doc.EmbeddedFiles))
	return nil
}

func runValidate(args []string) error {
	fs := newFlagSet("validate")
	vault := fs.String("vault", vaultDefault(), "Obsidian vault path")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return fmt.Errorf("validate requires a drawing file")
	}
	path, err := resolvePath(*vault, fs.Arg(0))
	if err != nil {
		return err
	}
	if err := obsidian.ValidateFile(path); err != nil {
		return err
	}
	fmt.Println("ok")
	return nil
}
