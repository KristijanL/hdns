package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"text/tabwriter"

	"hdns/pkg/types"

	"github.com/spf13/cobra"
)

func newZoneCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "zone",
		Short: "Manage DNS zones",
		Long:  `Manage DNS zones in your Hetzner DNS account.`,
	}

	cmd.AddCommand(newZoneListCmd())
	cmd.AddCommand(newZoneCreateCmd())
	cmd.AddCommand(newZoneGetCmd())
	cmd.AddCommand(newZoneDeleteCmd())

	return cmd
}

func newZoneListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List all zones",
		Long:  `List all DNS zones in your account.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			zones, err := client.GetZones()
			if err != nil {
				return fmt.Errorf("failed to get zones: %w", err)
			}

			if len(zones.Zones) == 0 {
				fmt.Println("No zones found.")
				return nil
			}

			w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
			fmt.Fprintln(w, "ID\tNAME\tTTL\tSTATUS\tCREATED\t")

			for _, zone := range zones.Zones {
				fmt.Fprintf(w, "%s\t%s\t%d\t%s\t%s\t\n",
					zone.ID,
					zone.Name,
					zone.TTL,
					zone.Status,
					zone.Created.Time().Format("2006-01-02 15:04:05"))
			}

			return w.Flush()
		},
	}
}

func newZoneCreateCmd() *cobra.Command {
	var (
		name string
		ttl  int
	)

	cmd := &cobra.Command{
		Use:   "create --name <name>",
		Short: "Create a new zone",
		Long:  `Create a new DNS zone with the specified name.`,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if name == "" {
				return fmt.Errorf("--name is required")
			}

			var ttlPtr *int
			if ttl > 0 {
				ttlPtr = &ttl
			}

			zoneResp, err := client.CreateZone(name, ttlPtr)
			if err != nil {
				return fmt.Errorf("failed to create zone: %w", err)
			}

			fmt.Printf("Zone created successfully:\n")
			fmt.Printf("  ID: %s\n", zoneResp.Zone.ID)
			fmt.Printf("  Name: %s\n", zoneResp.Zone.Name)
			fmt.Printf("  TTL: %d\n", zoneResp.Zone.TTL)
			fmt.Printf("  Status: %s\n", zoneResp.Zone.Status)

			return nil
		},
	}

	cmd.Flags().StringVar(&name, "name", "", "Zone name (domain name)")
	cmd.Flags().IntVar(&ttl, "ttl", 0, "TTL for the zone (default: 86400)")
	
	// Mark required flags
	cmd.MarkFlagRequired("name")
	
	return cmd
}

func newZoneGetCmd() *cobra.Command {
	var (
		zoneID   string
		zoneName string
	)

	cmd := &cobra.Command{
		Use:   "get --zone-id <id> | --zone-name <name>",
		Short: "Get zone information",
		Long:  `Get detailed information about a specific zone by ID or name.`,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if zoneID == "" && zoneName == "" {
				return fmt.Errorf("either --zone-id or --zone-name is required")
			}
			if zoneID != "" && zoneName != "" {
				return fmt.Errorf("cannot specify both --zone-id and --zone-name")
			}

			var zoneIdentifier string
			if zoneID != "" {
				zoneIdentifier = zoneID
			} else {
				zoneIdentifier = zoneName
			}

			var zoneResp *types.ZoneResponse
			var err error

			// Try to get by ID first, if that fails, try by name
			if zoneResp, err = client.GetZone(zoneIdentifier); err != nil {
				// If getting by ID fails, try to find by name
				zone, nameErr := client.FindZoneByName(zoneIdentifier)
				if nameErr != nil {
					return fmt.Errorf("failed to find zone '%s' by ID or name: %w", zoneIdentifier, err)
				}
				zoneResp, err = client.GetZone(zone.ID)
				if err != nil {
					return fmt.Errorf("failed to get zone details: %w", err)
				}
			}

			zone := zoneResp.Zone
			fmt.Printf("Zone Details:\n")
			fmt.Printf("  ID: %s\n", zone.ID)
			fmt.Printf("  Name: %s\n", zone.Name)
			fmt.Printf("  TTL: %d\n", zone.TTL)
			fmt.Printf("  Status: %s\n", zone.Status)
			fmt.Printf("  Created: %s\n", zone.Created.Time().Format("2006-01-02 15:04:05"))
			fmt.Printf("  Modified: %s\n", zone.Modified.Time().Format("2006-01-02 15:04:05"))
			
			if len(zone.NS) > 0 {
				fmt.Printf("  Name Servers:\n")
				for _, ns := range zone.NS {
					fmt.Printf("    - %s\n", ns)
				}
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&zoneID, "zone-id", "", "Zone ID")
	cmd.Flags().StringVar(&zoneName, "zone-name", "", "Zone name")
	
	// Add completion for zone flags
	cmd.RegisterFlagCompletionFunc("zone-name", getZoneNames)
	cmd.RegisterFlagCompletionFunc("zone-id", func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		if client == nil {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		zones, err := client.GetZones()
		if err != nil {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		var zoneIDs []string
		for _, zone := range zones.Zones {
			if strings.HasPrefix(zone.ID, toComplete) {
				zoneIDs = append(zoneIDs, zone.ID+"\t"+zone.Name)
			}
		}
		return zoneIDs, cobra.ShellCompDirectiveNoFileComp
	})

	return cmd
}

func newZoneDeleteCmd() *cobra.Command {
	var (
		zoneID   string
		zoneName string
	)

	cmd := &cobra.Command{
		Use:   "delete --zone-id <id> | --zone-name <name>",
		Short: "Delete a zone",
		Long:  `Delete a DNS zone by ID or name.`,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if zoneID == "" && zoneName == "" {
				return fmt.Errorf("either --zone-id or --zone-name is required")
			}
			if zoneID != "" && zoneName != "" {
				return fmt.Errorf("cannot specify both --zone-id and --zone-name")
			}

			var zoneIdentifier string
			if zoneID != "" {
				zoneIdentifier = zoneID
			} else {
				zoneIdentifier = zoneName
			}

			var finalZoneID string
			var displayName string

			// Check if it's an ID (numeric) or name
			if _, err := strconv.Atoi(zoneIdentifier); err == nil {
				// It's numeric, treat as ID
				finalZoneID = zoneIdentifier
			} else {
				// It's not numeric, treat as name and find the ID
				zone, err := client.FindZoneByName(zoneIdentifier)
				if err != nil {
					return fmt.Errorf("failed to find zone '%s': %w", zoneIdentifier, err)
				}
				finalZoneID = zone.ID
				displayName = zone.Name
			}

			if err := client.DeleteZone(finalZoneID); err != nil {
				return fmt.Errorf("failed to delete zone: %w", err)
			}

			if displayName != "" {
				fmt.Printf("Zone '%s' (ID: %s) deleted successfully.\n", displayName, finalZoneID)
			} else {
				fmt.Printf("Zone with ID '%s' deleted successfully.\n", finalZoneID)
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&zoneID, "zone-id", "", "Zone ID")
	cmd.Flags().StringVar(&zoneName, "zone-name", "", "Zone name")
	
	// Add completion for zone flags
	cmd.RegisterFlagCompletionFunc("zone-name", getZoneNames)
	cmd.RegisterFlagCompletionFunc("zone-id", func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		if client == nil {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		zones, err := client.GetZones()
		if err != nil {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		var zoneIDs []string
		for _, zone := range zones.Zones {
			if strings.HasPrefix(zone.ID, toComplete) {
				zoneIDs = append(zoneIDs, zone.ID+"\t"+zone.Name)
			}
		}
		return zoneIDs, cobra.ShellCompDirectiveNoFileComp
	})

	return cmd
}