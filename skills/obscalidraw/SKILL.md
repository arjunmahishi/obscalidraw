---
name: obscalidraw
description: Create and update Obsidian Excalidraw drawings with the obscalidraw CLI.
---

# Obscalidraw

Use `obscalidraw` to create and update drawings for the Obsidian Excalidraw plugin. Prefer the CLI over manually editing drawing JSON.

## Core Workflow

1. Write a YAML diagram request.
2. Pipe it to `obscalidraw create` for new drawings, or `obscalidraw apply` for existing drawings.
3. Run `obscalidraw validate` after writing.

## Commands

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
obscalidraw inspect --vault ~/notes/obsedian Excalidraw/query-flow.md
obscalidraw validate --vault ~/notes/obsedian Excalidraw/query-flow.md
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
- Prefer semantic YAML specs over raw Excalidraw JSON.
- Use stable element IDs in specs so regenerated drawings produce stable block references.
- Use Obsidian links in `link`, such as `[[Some Note]]`, when elements should appear in backlinks.
- Do not specify geometry. The tool owns element sizing, placement, and spacing.
- Keep connection labels short, at most 32 runes. Put explanatory prose in standalone `text` elements so generated diagrams stay readable.

## Current Limitations

- The CLI can read raw `json` and plugin `compressed-json` drawing sections.
- The CLI writes raw `json` drawing sections because the plugin can read them and raw JSON is easier to debug.
- `apply` replaces the full scene; incremental patch operations are not implemented yet.
- Embedded files are preserved by the parser/serializer, but the YAML spec does not create image elements yet.
