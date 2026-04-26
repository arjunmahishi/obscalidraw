package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/armahishi/obscalidraw/pkg/excalidraw"
	"github.com/armahishi/obscalidraw/pkg/obsidian"
	"github.com/spf13/cobra"
)

func newExportJSONCommand() *cobra.Command {
	var vault string
	cmd := &cobra.Command{
		Use:   "export-json [--vault path] <file>",
		Short: "Export raw Excalidraw scene JSON",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path, err := resolvePath(vault, args[0])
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
			_, err = cmd.OutOrStdout().Write(append(data, '\n'))
			return err
		},
	}
	cmd.Flags().StringVar(&vault, "vault", vaultDefault(), "Obsidian vault path")
	return cmd
}

func newImportJSONCommand() *cobra.Command {
	var vault string
	var out string
	cmd := &cobra.Command{
		Use:   "import-json --out <file> [--vault path] <scene.excalidraw>",
		Short: "Import raw Excalidraw JSON into an Obsidian drawing",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if out == "" {
				return fmt.Errorf("import-json requires --out")
			}
			data, err := os.ReadFile(args[0])
			if err != nil {
				return err
			}
			scene, err := excalidraw.ParseScene(data)
			if err != nil {
				return err
			}
			path, err := resolvePath(vault, out)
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
			fmt.Fprintln(cmd.OutOrStdout(), path)
			return nil
		},
	}
	cmd.Flags().StringVar(&vault, "vault", vaultDefault(), "Obsidian vault path")
	cmd.Flags().StringVar(&out, "out", "", "output drawing file")
	return cmd
}
