# Obscalidraw

Obscalidraw is a CLI for creating and updating drawings for the Obsidian
Excalidraw plugin from agent-friendly YAML specs on stdin. It is a CLI plus
importable Go packages, not an MCP server.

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

Pipe a YAML diagram request into `create`:

```bash
cat > /tmp/query-flow.yaml <<'YAML'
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

obscalidraw create --vault ~/notes/obsedian "Query Flow" < /tmp/query-flow.yaml
obscalidraw validate --vault ~/notes/obsedian Excalidraw/query-flow.md
```

## Commands

```bash
obscalidraw create [--vault path] [--folder Excalidraw] <name> < spec.yaml
obscalidraw apply [--vault path] <file> < spec.yaml
obscalidraw inspect [--vault path] <file>
obscalidraw validate [--vault path] <file>
```

`create` creates a new drawing from a YAML spec on stdin and refuses to
overwrite existing files.

`apply` replaces an existing drawing scene from a YAML spec on stdin.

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
- `label`: optional short arrow label, up to 32 runes. Use standalone `text`
  elements for longer notes.

Defaults are width `180`, height `80`, and direction `right`. Use direction
`down` for top-to-bottom layout. Element IDs must be non-empty and unique;
connections must reference known element IDs.

The YAML decoder is strict: unknown fields are rejected.

The compiler rejects generated diagrams with overlapping or too-close elements
and unreadable connection labels. Keep arrow labels short; explanatory prose
belongs in nearby `text` elements.

## Obsidian Compatibility

- Default vault: `~/notes/obsedian`.
- `OBSCALIDRAW_VAULT` overrides the default vault.
- Relative drawing paths resolve under the vault; absolute paths are used as-is.
- `create` refuses to overwrite existing files.
- `create` and `apply` read YAML specs from stdin.
- `apply` requires an existing drawing and replaces its scene from stdin.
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
- YAML specs do not create image elements yet.
- Layout is intentionally simple and deterministic.
- Release packaging is not defined yet.
