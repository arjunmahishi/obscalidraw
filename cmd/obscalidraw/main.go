package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

func main() {
	if err := newRootCommand().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func newRootCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:           "obscalidraw",
		Short:         "Create and update Obsidian Excalidraw drawings",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	cmd.CompletionOptions.DisableDefaultCmd = true
	cmd.AddCommand(
		newWriteCommand(),
		newCreateCommand(),
		newInspectCommand(),
		newApplyCommand(),
		newValidateCommand(),
		newExportJSONCommand(),
		newImportJSONCommand(),
	)
	return cmd
}
