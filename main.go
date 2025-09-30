package main

import (
	"fmt"
	"os"

	"github.com/njayp/ophis"
)

const version = "0.1.0"

func main() {
	if len(os.Args) < 2 {
		showHelp()
		return
	}

	command := os.Args[1]

	switch command {
	case "server":
		startServer()
	case "version":
		showVersion()
	case "help", "--help", "-h":
		showHelp()
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n\n", command)
		showHelp()
		os.Exit(1)
	}
}

func showHelp() {
	help := `Helm MCP Server Plugin

A plugin that provides MCP (Model Context Protocol) server functionality
for interacting with Helm repositories, charts, and releases.

Usage:
  helm mcp [command]

Available Commands:
  server      Start the MCP server
  version     Show plugin version
  help        Show this help message

Environment Variables:
  HELM_PLUGIN_NAME - The name of the plugin
  HELM_PLUGIN_DIR  - The directory that contains the plugin
  HELM_BIN         - The path to the helm command

Examples:
  # Start the MCP server
  helm mcp server

  # Show version
  helm mcp version
`
	fmt.Print(help)
}

func showVersion() {
	fmt.Printf("helm-mcp version %s\n", version)
}

func startServer() {
	pluginDir := os.Getenv("HELM_PLUGIN_DIR")
	helmBin := os.Getenv("HELM_BIN")

	fmt.Println("Starting Helm MCP server...")
	fmt.Printf("Plugin directory: %s\n", pluginDir)
	fmt.Printf("Helm binary: %s\n", helmBin)
	fmt.Println()
	fmt.Println("MCP server functionality will be implemented here.")
	fmt.Println("This will expose Helm operations via the Model Context Protocol.")
}
