package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/armahishi/obscalidraw/pkg/obsidian"
	"github.com/spf13/cobra"
)

func newCreateCommand() *cobra.Command {
	var vault string
	var folder string
	cmd := &cobra.Command{
		Use:   "create [--vault path] [--folder Excalidraw] <name>",
		Short: "Create a new drawing from a YAML spec on stdin",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			fileName := slug(name)
			if fileName == "" {
				return fmt.Errorf("drawing name produces empty file name")
			}
			path, err := resolvePath(vault, filepath.Join(folder, fileName+".md"))
			if err != nil {
				return err
			}
			if _, err := os.Stat(path); err == nil {
				return fmt.Errorf("drawing already exists: %s", path)
			} else if !os.IsNotExist(err) {
				return err
			}
			drawingSpec, err := parseSpecFromStdin(cmd, "create")
			if err != nil {
				return err
			}
			scene, err := drawingSpec.Compile()
			if err != nil {
				return err
			}
			if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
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
	cmd.Flags().StringVar(&folder, "folder", "Excalidraw", "vault-relative output folder")
	return cmd
}
