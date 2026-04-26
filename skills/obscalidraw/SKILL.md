---
name: obscalidraw
description: Create and update Obsidian Excalidraw drawings with the obscalidraw CLI.
---

# Obscalidraw

Use `obscalidraw` to create and update drawings for the Obsidian Excalidraw plugin. Prefer the CLI over manually editing drawing JSON.

## Core Workflow

1. Send a YAML diagram request to `obscalidraw write` on stdin.
2. Run `obscalidraw validate` after writing.

## Commands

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

obscalidraw inspect --vault ~/notes/obsedian Excalidraw/query-flow.md
obscalidraw validate --vault ~/notes/obsedian Excalidraw/query-flow.md
obscalidraw export-json --vault ~/notes/obsedian Excalidraw/query-flow.md
```

The vault can also be configured with `OBSCALIDRAW_VAULT`.

## YAML Spec

```yaml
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
```

## Rules

- Do not manually edit `compressed-json` drawing sections.
- Prefer semantic YAML on stdin over raw Excalidraw JSON or sidecar spec files.
- Use stable element IDs in specs so regenerated drawings produce stable block references.
- Use Obsidian links in `link`, such as `[[Some Note]]`, when elements should appear in backlinks.

## Current Limitations

- The CLI can read raw `json` and plugin `compressed-json` drawing sections.
- The CLI writes raw `json` drawing sections because the plugin can read them and raw JSON is easier to debug.
- `write` replaces the full scene; incremental patch operations are not implemented yet.
- Embedded files are preserved by the parser/serializer, but the YAML spec does not create image elements yet.
