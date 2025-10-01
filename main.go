package main

import (
	"fmt"
	"os"

	"github.com/njayp/ophis"
	"github.com/spf13/cobra"
)

const version = "0.1.0"

func main() {
	rootCmd := &cobra.Command{
		Use:   "helm-mcp",
		Short: "Helm MCP Server Plugin",
		Long:  "A plugin that provides MCP (Model Context Protocol) server functionality for Helm",
	}

	versionCmd := &cobra.Command{
		Use:   "version",
		Short: "Show plugin version",
		Run: func(cmd *cobra.Command, args []string) {
			showVersion()
		},
	}

	rootCmd.AddCommand(versionCmd)

	// Add MCP server commands with helm command filters at top level
	config := &ophis.Config{
		Selectors: []ophis.Selector{
			{
				CmdSelector: ophis.AllowCmd(
					"helm list",
					"helm status",
					"helm get",
					"helm history",
					"helm show",
					"helm search",
					"helm version",
					"helm repo list",
					"helm repo search",
				),
			},
		},
	}

	// Get the mcp command and extract its subcommands to add at top level
	mcpCmd := ophis.Command(config)
	for _, subCmd := range mcpCmd.Commands() {
		rootCmd.AddCommand(subCmd)
	}

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func showVersion() {
	fmt.Printf("helm-mcp version %s\n", version)
}
