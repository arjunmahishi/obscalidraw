package main

import (
	"fmt"

	"github.com/armahishi/obscalidraw/pkg/obsidian"
	"github.com/spf13/cobra"
)

func newInspectCommand() *cobra.Command {
	var vault string
	cmd := &cobra.Command{
		Use:   "inspect [--vault path] <file>",
		Short: "Print drawing summary information",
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
			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "file: %s\n", path)
			fmt.Fprintf(out, "elements: %d\n", len(doc.Scene.Elements))
			fmt.Fprintf(out, "text elements: %d\n", len(doc.TextElements))
			fmt.Fprintf(out, "element links: %d\n", len(doc.ElementLinks))
			fmt.Fprintf(out, "embedded files: %d\n", len(doc.EmbeddedFiles))
			return nil
		},
	}
	cmd.Flags().StringVar(&vault, "vault", vaultDefault(), "Obsidian vault path")
	return cmd
}

func newValidateCommand() *cobra.Command {
	var vault string
	cmd := &cobra.Command{
		Use:   "validate [--vault path] <file>",
		Short: "Validate an Obsidian Excalidraw drawing",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path, err := resolvePath(vault, args[0])
			if err != nil {
				return err
			}
			if err := obsidian.ValidateFile(path); err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), "ok")
			return nil
		},
	}
	cmd.Flags().StringVar(&vault, "vault", vaultDefault(), "Obsidian vault path")
	return cmd
}
