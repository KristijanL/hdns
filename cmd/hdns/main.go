package main

import (
	"fmt"
	"os"

	"hdns/internal/context"
	"hdns/pkg/hetzner"

	"github.com/spf13/cobra"
)

var (
	contextManager *context.Manager
	client         *hetzner.Client
	
	// Global flags
	globalToken   string
	globalContext string
)

func main() {
	var err error
	contextManager, err = context.NewManager()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error initializing context manager: %v\n", err)
		os.Exit(1)
	}

	rootCmd := &cobra.Command{
		Use:   "hdns",
		Short: "Hetzner DNS CLI",
		Long:  `A command line interface for managing Hetzner DNS zones and records.`,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			// Skip client initialization for context commands
			if cmd.Parent() != nil && cmd.Parent().Use == "context" {
				return nil
			}

			// Skip client initialization for help commands and completion
			if cmd.Name() == "help" || cmd.Name() == "completion" {
				return nil
			}

			var token string

			// Priority order: --token > --context > active context
			if globalToken != "" {
				token = globalToken
			} else if globalContext != "" {
				token, err = contextManager.GetToken(globalContext)
				if err != nil {
					return fmt.Errorf("failed to get token for context '%s': %w", globalContext, err)
				}
			} else {
				// Get token from active context
				token, err = contextManager.GetToken("")
				if err != nil {
					return fmt.Errorf("no active context set. Use 'hdns context create' to create a context and 'hdns context use' to activate it, or use --token or --context flags")
				}
			}

			client = hetzner.NewClient(token)
			return nil
		},
	}

	// Add global flags
	rootCmd.PersistentFlags().StringVar(&globalToken, "token", "", "Hetzner DNS API token (overrides context)")
	rootCmd.PersistentFlags().StringVar(&globalContext, "context", "", "Context to use (overrides active context)")
	
	// Add completion for context flag
	rootCmd.RegisterFlagCompletionFunc("context", getContextNames)

	// Add subcommands
	rootCmd.AddCommand(newContextCmd())
	rootCmd.AddCommand(newZoneCmd())
	rootCmd.AddCommand(newRecordCmd())

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}