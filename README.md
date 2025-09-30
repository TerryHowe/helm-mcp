# helm-mcp

A Helm plugin that provides MCP (Model Context Protocol) server functionality for interacting with Helm repositories, charts, and releases.

## Installation

Install the plugin from this repository:

```bash
helm plugin install https://github.com/yourusername/helm-mcp
```

Or install locally:

```bash
helm plugin install /path/to/helm-mcp
```

## Usage

Start the MCP server:

```bash
helm mcp server
```

Show plugin version:

```bash
helm mcp version
```

Show help:

```bash
helm mcp help
```

## Development

The plugin is written in Go and requires Go 1.21 or later.

### Building

Build the plugin:

```bash
make build
```

Build for all platforms:

```bash
make build-all
```

### Project Structure

- `plugin.yaml` - Plugin metadata and configuration
- `main.go` - Main plugin source code
- `go.mod` - Go module definition
- `Makefile` - Build automation
- `bin/` - Compiled binaries (generated)

## Uninstall

```bash
helm plugin uninstall mcp
```
