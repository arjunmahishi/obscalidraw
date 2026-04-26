# AGENTS.md

## Commands
- Run all tests with `go test ./...`.
- Rewrite datadriven CLI expectations with `go test ./cmd/obscalidraw -rewrite`.
- Format Go files with `gofmt -w <files>`; there is no repo task runner.
- Run the CLI from source with `go run ./cmd/obscalidraw <command>`.
- After Go changes, run `go test ./...` and `gopls` diagnostics.
- After every behavior, command, or workflow change, reassess whether
  `README.md` or `ARCHITECTURE.md` needs an update.

## Project Layout
- CLI wiring lives in `cmd/obscalidraw`; keep it thin.
- Reusable API logic belongs under `pkg/`.
- `pkg/excalidraw` owns scene structs, JSON parse/marshal, validation,
  stable IDs, and element constructors.
- `pkg/obsidian` owns Obsidian Excalidraw Markdown parsing, writing, and
  validation.
- `pkg/spec` owns YAML diagram specs and spec-to-scene compilation.
- `pkg/layout` owns deterministic size-aware positioning.
- Agent-facing usage guidance lives in `skills/obscalidraw/SKILL.md`.

## Obsidian Excalidraw Behavior
- The parser reads both raw `json` and plugin `compressed-json` drawing fences.
- The writer intentionally emits raw `json`; the plugin can read it and it is
  easier to debug.
- Preserve unknown Excalidraw JSON fields during parse/marshal.
- Do not manually edit compressed drawing blocks; update through package APIs or
  CLI commands.
- `create` must not overwrite existing files.

## CLI Conventions
- Default vault is `~/notes/obsedian`; `OBSCALIDRAW_VAULT` overrides it.
- Relative drawing paths resolve under the vault; absolute paths are used as-is.
- `create` and `apply` read YAML specs from stdin.
- `apply` replaces the scene from the compiled YAML spec.
- YAML spec element IDs must be non-empty and unique; connections must reference
  known element IDs.
- YAML specs describe semantics, not geometry. The tool owns sizing, placement,
  and spacing. Default direction is `right`; use `down` for top-to-bottom layout.
- Keep connection labels short, at most 32 runes; use standalone text elements for longer notes.

## Version Control
- This repo uses JJ. Prefer `jj status`, `jj diff`, and `jj desc` over git.
- Commit descriptions must use Conventional Commits, e.g.
  `feat(obsidian): read compressed drawings`.
- Keep commit subjects short and wrap body lines at 72 characters.
- Include `Co-authored-by:` in JJ descriptions based on the LLM model provider.
