package main

import (
	"fmt"

	"github.com/armahishi/obscalidraw/pkg/obsidian"
	"github.com/spf13/cobra"
)

func newApplyCommand() *cobra.Command {
	var vault string
	cmd := &cobra.Command{
		Use:   "apply [--vault path] <file>",
		Short: "Replace a drawing scene from a YAML spec on stdin",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path, err := resolvePath(vault, args[0])
			if err != nil {
				return err
			}
			drawingSpec, err := parseSpecFromStdin(cmd, "apply")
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
			fmt.Fprintln(cmd.OutOrStdout(), path)
			return nil
		},
	}
	cmd.Flags().StringVar(&vault, "vault", vaultDefault(), "Obsidian vault path")
	return cmd
}
