# Architecture

Obscalidraw is a CLI bridge between agents and Obsidian Excalidraw drawings. It
lets agents describe diagrams with semantic YAML on stdin instead of manually
editing Obsidian Markdown wrappers or Excalidraw JSON.

```mermaid
flowchart LR
    Agent[Agent] -->|YAML on stdin / runs CLI| CLI[obscalidraw CLI]
    CLI --> Spec[pkg/spec]
    Spec --> Layout[pkg/layout]
    Spec --> Scene[pkg/excalidraw]
    CLI --> Obsidian[pkg/obsidian]
    Obsidian -->|read/write .md drawings| Vault[Obsidian vault]
    Vault -->|opened by plugin| Plugin[Obsidian Excalidraw plugin]

    Plugin -->|may save compressed-json| Vault
    Obsidian -->|writes raw json| Vault
```

## Data Flow

```mermaid
sequenceDiagram
    participant Agent
    participant CLI as obscalidraw
    participant Spec as pkg/spec
    participant Scene as pkg/excalidraw
    participant Doc as pkg/obsidian
    participant Vault as Obsidian vault

    Agent->>CLI: obscalidraw write drawing.md < YAML
    CLI->>Spec: parse and validate YAML spec
    Spec->>Scene: compile semantic elements into Excalidraw scene
    CLI->>Doc: create or update Obsidian Excalidraw document
    Doc->>Vault: write .md drawing with raw json fence

    Agent->>CLI: obscalidraw inspect/validate/export-json drawing.md
    CLI->>Doc: parse Obsidian Excalidraw Markdown
    Doc->>Doc: decode json or compressed-json drawing fence
    Doc->>Scene: parse and validate Excalidraw scene
    CLI-->>Agent: summary, validation result, or raw scene JSON
```

## Responsibilities

| Component | Responsibility |
| --- | --- |
| Agent | Sends YAML diagram requests on stdin and invokes the CLI. |
| `cmd/obscalidraw` | Handles flags, paths, stdout/stderr, and command dispatch. |
| `pkg/spec` | Parses, validates, and compiles semantic YAML diagram specs. |
| `pkg/layout` | Provides deterministic default positions. |
| `pkg/excalidraw` | Owns Excalidraw scene structs, constructors, validation, stable IDs, and JSON preservation. |
| `pkg/obsidian` | Owns Obsidian Excalidraw Markdown parsing, writing, compressed-json decoding, and validation. |
| Obsidian vault | Stores `.md` drawings consumed by the Obsidian Excalidraw plugin. |

## Format Policy

Obscalidraw reads both drawing formats emitted by the Obsidian Excalidraw plugin:

- raw `json`
- plugin `compressed-json`

Input files may include the canonical `# Excalidraw Data` heading or only a
plugin `## Drawing` block. Writes normalize documents to the canonical wrapper.

Obscalidraw writes raw `json` because the plugin can read it and raw JSON is
easier for agents and humans to inspect. The plugin may later rewrite the same
drawing as `compressed-json` when Obsidian saves it.

## Update Model

`write` and `apply` currently replace the scene from a compiled YAML request.
They preserve the Obsidian Markdown wrapper and unknown Excalidraw JSON fields,
but they are not incremental patch systems yet.

Future patch-style updates should flow through the same packages:

```mermaid
flowchart LR
    Patch[Patch operations] --> CLI[obscalidraw patch]
    CLI --> Doc[pkg/obsidian]
    Doc --> Scene[pkg/excalidraw]
    Scene --> Doc
    Doc --> Vault[Obsidian vault]
```
