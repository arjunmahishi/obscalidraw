package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/armahishi/obscalidraw/pkg/obsidian"
	"github.com/armahishi/obscalidraw/pkg/spec"
	"github.com/spf13/cobra"
)

func newWriteCommand() *cobra.Command {
	var vault string
	var file string
	cmd := &cobra.Command{
		Use:   "write [--vault path] [--file input.yaml] <file>",
		Short: "Create or replace a drawing from YAML on stdin",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			drawingSpec, err := readSpec(file, cmd.InOrStdin())
			if err != nil {
				return err
			}
			path, err := resolvePath(vault, args[0])
			if err != nil {
				return err
			}
			if err := writeDrawing(path, drawingSpec); err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), path)
			return nil
		},
	}
	cmd.Flags().StringVar(&vault, "vault", vaultDefault(), "Obsidian vault path")
	cmd.Flags().StringVar(&file, "file", "", "optional YAML input file; stdin is used by default")
	return cmd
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
