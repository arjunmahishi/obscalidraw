# Obscalidraw

Obscalidraw is a CLI for creating and updating drawings for the Obsidian
Excalidraw plugin from agent-friendly YAML specs. It is a CLI plus importable
Go packages, not an MCP server.

## Why

Agents should not hand-edit Excalidraw JSON or Obsidian `compressed-json`
blocks. Obscalidraw handles the Obsidian Excalidraw Markdown wrapper, reads both
raw `json` and plugin `compressed-json` drawing fences, and writes raw `json`
because the plugin can read it and raw JSON is easier to debug.

## Install

Requires Go 1.26.2 or newer.

Install the latest version from GitHub:

```bash
go install github.com/armahishi/obscalidraw/cmd/obscalidraw@latest
```

Or install from a local checkout:

```bash
go install ./cmd/obscalidraw
```

## Quick Start

Send a YAML diagram request on stdin:

```bash
obscalidraw write --vault ~/notes/obsedian Excalidraw/query-flow.md <<'YAML'
title: Query Flow
direction: right
elements:
  - id: user
    type: box
    text: User
  - id: api
    type: box
    text: API Server
    link: "[[API Server]]"
  - id: db
    type: ellipse
    text: Database
connections:
  - from: user
    to: api
    label: request
  - from: api
    to: db
    label: query
YAML

obscalidraw validate --vault ~/notes/obsedian Excalidraw/query-flow.md
```

## Commands

```bash
obscalidraw write [--vault path] [--file input.yaml] <file>
obscalidraw create [--vault path] [--folder Excalidraw] [--spec spec.yaml] <name>
obscalidraw apply --spec spec.yaml [--vault path] <file>
obscalidraw inspect [--vault path] <file>
obscalidraw validate [--vault path] <file>
obscalidraw export-json [--vault path] <file>
obscalidraw import-json --out <file> [--vault path] <scene.excalidraw>
```

`write` is the primary agent-facing command. It reads YAML from stdin by
default, or from `--file`, and creates or replaces the target drawing scene.
`create` and `apply` are lower-level commands that still accept spec files.
`export-json` extracts the raw Excalidraw scene JSON. `import-json` wraps a raw
`.excalidraw` scene in an Obsidian Excalidraw Markdown file.

## YAML Spec

Top-level fields:

- `title`: optional diagram title for humans and agents.
- `direction`: layout direction; use `right` or `down`.
- `elements`: diagram nodes.
- `connections`: arrows between nodes.

Element fields:

- `id`: required stable semantic ID.
- `type`: `box`, `ellipse`, `circle`, or `text`; unknown values use `box`.
- `text`: label shown in the drawing.
- `x`, `y`: optional explicit position.
- `width`, `height`: optional size overrides.
- `link`: optional Obsidian or URL link, such as `[[Some Note]]`.

Connection fields:

- `from`: source element ID.
- `to`: target element ID.
- `label`: optional arrow label.

Defaults are width `180`, height `80`, and direction `right`. Use direction
`down` for top-to-bottom layout. Element IDs must be non-empty and unique;
connections must reference known element IDs.

The YAML decoder is strict: unknown fields are rejected.

## Obsidian Compatibility

- Default vault: `~/notes/obsedian`.
- `OBSCALIDRAW_VAULT` overrides the default vault.
- Relative drawing paths resolve under the vault; absolute paths are used as-is.
- `create` and `import-json` refuse to overwrite existing files.
- `write` creates the target drawing if it does not exist and replaces the scene
  if it does.
- The parser reads raw `json` and plugin `compressed-json` drawing fences, even
  when a plugin file has `## Drawing` without `# Excalidraw Data`.
- The writer emits raw `json` with the canonical `# Excalidraw Data` wrapper;
  Obsidian Excalidraw can read it.
- Unknown Excalidraw JSON fields are preserved during parse and marshal.

## Packages

- `pkg/excalidraw`: scene model, JSON parsing/marshalling, validation, stable
  IDs, and element constructors.
- `pkg/obsidian`: Obsidian Excalidraw Markdown parsing, writing, and validation.
- `pkg/spec`: YAML spec parsing, validation, and compilation.
- `pkg/layout`: simple deterministic positioning.

Agent-facing usage guidance lives in `skills/obscalidraw/SKILL.md`.

See `ARCHITECTURE.md` for diagrams of how agents, the CLI, packages, and the
Obsidian vault interact.

## Development

```bash
gofmt -w <files>
go test ./...
```

There is no repo task runner or CI config yet.

## Limitations

- `apply` replaces the scene from a spec; incremental patch operations are not
  implemented yet.
- `write` also replaces the full scene; it is not an incremental patch system.
- YAML specs do not create image elements yet.
- Layout is intentionally simple and deterministic.
- Release packaging is not defined yet.
