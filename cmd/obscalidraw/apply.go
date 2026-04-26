package main

import (
	"fmt"
	"strings"

	"github.com/armahishi/obscalidraw/pkg/obsidian"
	"github.com/armahishi/obscalidraw/pkg/spec"
	"github.com/spf13/cobra"
)

func newApplyCommand() *cobra.Command {
	var vault string
	var specPath string
	cmd := &cobra.Command{
		Use:   "apply --spec spec.yaml [--vault path] <file>",
		Short: "Replace a drawing scene from a YAML spec file",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if strings.TrimSpace(specPath) == "" {
				return fmt.Errorf("apply requires --spec")
			}
			path, err := resolvePath(vault, args[0])
			if err != nil {
				return err
			}
			drawingSpec, err := spec.ParseFile(specPath)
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
	cmd.Flags().StringVar(&specPath, "spec", "", "YAML spec")
	return cmd
}
