# DevDock

DevDock is a local-first developer workspace and environment orchestrator written in Go.

## Status

The initial implementation provides the Milestone 1 foundation:

- `devdock init [path]`
- `devdock discover [path]`
- `devdock config validate [path]`
- `devdock version`
- Human and JSON output
- Common project marker discovery
- Strict YAML configuration validation

## Quick start

```bash
go run ./cmd/devdock init
go run ./cmd/devdock discover .
go run ./cmd/devdock config validate
go run ./cmd/devdock version
```

## Configuration

DevDock creates a `devdock.yaml` file for initialized workspaces:

```yaml
version: "1"
workspace:
  name: devdock
projects:
  - name: backend
    path: ./backend
    type: go
diagnostics:
  enabled: true
```

Configuration fields are strictly validated. Relative project paths must remain inside the workspace root.

## Development

```bash
go mod download
make test
make build
```
