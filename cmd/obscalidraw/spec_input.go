package main

import (
	"bytes"
	"fmt"
	"io"
	"strings"

	"github.com/armahishi/obscalidraw/pkg/spec"
	"github.com/spf13/cobra"
)

func parseSpecFromStdin(cmd *cobra.Command, command string) (spec.Spec, error) {
	input, err := io.ReadAll(cmd.InOrStdin())
	if err != nil {
		return spec.Spec{}, err
	}
	if strings.TrimSpace(string(input)) == "" {
		return spec.Spec{}, fmt.Errorf("%s requires YAML spec on stdin", command)
	}
	return spec.Parse(bytes.NewReader(input))
}
