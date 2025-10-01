# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a Helm plugin that integrates MCP (Model Context Protocol) server functionality. It uses the `ophis` library (github.com/njayp/ophis) to expose Helm commands as MCP tools.

## Architecture

The plugin is structured as a single-file Go application (main.go:1-64) that:

1. Creates a Cobra CLI with standard plugin commands
2. Configures an `ophis.Config` with allowed Helm commands (main.go:31-47)
3. Uses `ophis.Command()` to generate MCP server subcommands (start, claude, vscode, tools)
4. Extracts and adds those subcommands directly to the root command

**Key architectural decision**: The MCP subcommands (start, claude, vscode, tools) are promoted to the top level of the plugin rather than nested under an "mcp" parent command. This is done by extracting subcommands from the ophis-generated command (main.go:49-53).

**Command filtering**: The plugin restricts available Helm commands to read-only operations via `ophis.AllowCmd()` (main.go:34-44). This allowlist includes commands like `helm list`, `helm status`, `helm get`, `helm show`, etc., but excludes destructive operations.

## Commands

### Building
```bash
make build          # Build for current platform
make build-all      # Build for all platforms (Linux, macOS, Windows)
make clean          # Remove build artifacts
```

### Testing
```bash
go test -v ./...
```

### Local Installation
```bash
make install        # Build and install plugin locally
helm plugin uninstall mcp  # Uninstall
```

### Plugin Usage
```bash
helm mcp version    # Show plugin version
helm mcp start      # Start MCP server
helm mcp claude     # Configure Claude Desktop
helm mcp vscode     # Configure VSCode
helm mcp tools      # Export available tools as JSON
```

## Dependencies

- Go 1.21+
- github.com/njayp/ophis - MCP server framework (wraps MCP SDK and adds Cobra integration)
- github.com/spf13/cobra - CLI framework
- github.com/modelcontextprotocol/go-sdk - MCP protocol implementation (indirect)

## Key Files

- `plugin.yaml` - Helm plugin manifest with platform-specific binary paths
- `main.go` - Single-file application containing all plugin logic
- `Makefile` - Build automation with multi-platform support
