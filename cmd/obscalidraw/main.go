package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		usage()
		return nil
	}
	switch args[0] {
	case "write":
		return runWrite(args[1:])
	case "create":
		return runCreate(args[1:])
	case "inspect":
		return runInspect(args[1:])
	case "apply":
		return runApply(args[1:])
	case "validate":
		return runValidate(args[1:])
	case "export-json":
		return runExportJSON(args[1:])
	case "import-json":
		return runImportJSON(args[1:])
	case "help", "-h", "--help":
		usage()
		return nil
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `Usage:
  obscalidraw write [--vault path] [--file input.yaml] <file>
  obscalidraw create [--vault path] [--folder Excalidraw] [--spec spec.yaml] <name>
  obscalidraw inspect [--vault path] <file>
  obscalidraw apply --spec spec.yaml [--vault path] <file>
  obscalidraw validate [--vault path] <file>
  obscalidraw export-json [--vault path] <file>
  obscalidraw import-json --out <file> [--vault path] <scene.excalidraw>`)
}

func newFlagSet(name string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	return fs
}
