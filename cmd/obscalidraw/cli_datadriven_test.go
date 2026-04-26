package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/armahishi/obscalidraw/pkg/excalidraw"
	"github.com/cockroachdb/datadriven"
)

func TestCLIDatadriven(t *testing.T) {
	vault := t.TempDir()
	datadriven.RunTest(t, "testdata/cli", func(t *testing.T, d *datadriven.TestData) string {
		return runCLICommandTest(t, vault, d)
	})
}

func runCLICommandTest(t *testing.T, vault string, d *datadriven.TestData) string {
	t.Helper()

	args := []string{d.Cmd, "--vault", vault}
	for _, arg := range d.CmdArgs {
		key := testArgPath(t, vault, d, arg.Key)
		args = append(args, key)
		for _, val := range arg.Vals {
			args = append(args, testArgPath(t, vault, d, val))
		}
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd := newRootCommand()
	cmd.SetArgs(args)
	cmd.SetIn(strings.NewReader(d.Input))
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)

	var out strings.Builder
	if err := cmd.Execute(); err != nil {
		fmt.Fprintf(&out, "error: %s\n", normalizeCLIOutput(err.Error(), vault))
	}
	if stdout.Len() > 0 {
		fmt.Fprintf(&out, "stdout:\n%s", normalizeCLIOutput(stdout.String(), vault))
	}
	if stderr.Len() > 0 {
		fmt.Fprintf(&out, "stderr:\n%s", normalizeCLIOutput(stderr.String(), vault))
	}
	return datadrivenOutput(out.String())
}

func testArgPath(t *testing.T, vault string, d *datadriven.TestData, arg string) string {
	t.Helper()
	if filepath.IsAbs(arg) {
		return arg
	}
	path := filepath.Join(vault, arg)
	switch {
	case d.Cmd == "write" && strings.HasSuffix(arg, ".yaml"):
		if err := os.WriteFile(path, []byte(d.Input), 0644); err != nil {
			t.Fatal(err)
		}
		return path
	case d.Cmd == "apply" && strings.HasSuffix(arg, ".yaml"):
		if err := os.WriteFile(path, []byte(d.Input), 0644); err != nil {
			t.Fatal(err)
		}
		return path
	case d.Cmd == "import-json" && strings.HasSuffix(arg, ".excalidraw"):
		data, err := excalidraw.MarshalScene(excalidraw.NewScene())
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, data, 0644); err != nil {
			t.Fatal(err)
		}
		return path
	default:
		return arg
	}
}

func normalizeCLIOutput(output, vault string) string {
	return strings.ReplaceAll(output, vault, "$VAULT")
}

func datadrivenOutput(output string) string {
	output = strings.TrimSuffix(output, "\n")
	lines := strings.Split(output, "\n")
	for i, line := range lines {
		if line == "" {
			lines[i] = "."
		}
	}
	return strings.Join(lines, "\n")
}
