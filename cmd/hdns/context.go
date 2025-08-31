package main

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/spf13/cobra"
)

func newContextCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "context",
		Short: "Manage contexts",
		Long:  `Manage contexts for storing and switching between different API tokens.`,
	}

	cmd.AddCommand(newContextListCmd())
	cmd.AddCommand(newContextCreateCmd())
	cmd.AddCommand(newContextDeleteCmd())
	cmd.AddCommand(newContextUseCmd())
	cmd.AddCommand(newContextActiveCmd())
	cmd.AddCommand(newContextUnsetCmd())

	return cmd
}

func newContextListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List contexts",
		Long:  `List all available contexts.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			contexts, err := contextManager.List()
			if err != nil {
				return fmt.Errorf("failed to list contexts: %w", err)
			}

			if len(contexts) == 0 {
				fmt.Println("No contexts found.")
				return nil
			}

			activeContext, _ := contextManager.GetActive()

			w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
			fmt.Fprintln(w, "ACTIVE\tNAME\t")

			for _, ctx := range contexts {
				active := ""
				if ctx.Name == activeContext {
					active = "*"
				}
				fmt.Fprintf(w, "%s\t%s\t\n", active, ctx.Name)
			}

			return w.Flush()
		},
	}
}

func newContextCreateCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "create NAME TOKEN",
		Short: "Create a new context",
		Long:  `Create a new context with the specified name and API token.`,
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			name, token := args[0], args[1]

			if err := contextManager.Create(name, token); err != nil {
				return fmt.Errorf("failed to create context: %w", err)
			}

			fmt.Printf("Context '%s' created successfully.\n", name)
			return nil
		},
	}
}

func newContextDeleteCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "delete NAME",
		Short: "Delete a context",
		Long:  `Delete the specified context.`,
		Args:  cobra.ExactArgs(1),
		ValidArgsFunction: getContextNames,
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]

			if err := contextManager.Delete(name); err != nil {
				return fmt.Errorf("failed to delete context: %w", err)
			}

			fmt.Printf("Context '%s' deleted successfully.\n", name)
			return nil
		},
	}
}

func newContextUseCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "use NAME",
		Short: "Use a context",
		Long:  `Set the specified context as the active context.`,
		Args:  cobra.ExactArgs(1),
		ValidArgsFunction: getContextNames,
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]

			if err := contextManager.Use(name); err != nil {
				return fmt.Errorf("failed to use context: %w", err)
			}

			fmt.Printf("Active context switched to '%s'.\n", name)
			return nil
		},
	}
}

func newContextActiveCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "active",
		Short: "Show active context",
		Long:  `Show the currently active context.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			active, err := contextManager.GetActive()
			if err != nil {
				return fmt.Errorf("no active context set")
			}

			fmt.Printf("Active context: %s\n", active)
			return nil
		},
	}
}

func newContextUnsetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "unset",
		Short: "Unset used context",
		Long:  `Unset the currently active context.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := contextManager.Unset(); err != nil {
				return fmt.Errorf("failed to unset context: %w", err)
			}

			fmt.Println("Active context unset.")
			return nil
		},
	}
}