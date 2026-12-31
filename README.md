# DevDock

DevDock is a local-first developer workspace and environment orchestrator written in Go.

## Status

The initial implementation provides the Milestone 1 foundation:

- `devdock init [path]`
- `devdock discover [path]`
- `devdock config validate [path]`
- `devdock version`
- Human and JSON output
- Deterministic discovery of Go, Node.js, Python, Rust, Java, and container markers
- Strict YAML configuration validation
- Safe handling of existing configuration files and symlink escapes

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

Configuration fields are strictly validated, duplicate YAML keys and trailing YAML documents are rejected, and relative project paths must resolve inside the workspace root. Absolute project paths are rejected for portability. `devdock init` refuses to overwrite an existing `devdock.yaml`.

## Development

```bash
go version # Go 1.23.10 or newer
go mod download
make test
make build
go vet ./...
go test -race ./...
```
