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

func newRecordCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "record",
		Short: "Manage DNS records",
		Long:  `Manage DNS records within your zones.`,
	}

	cmd.AddCommand(newRecordListCmd())
	cmd.AddCommand(newRecordCreateCmd())
	cmd.AddCommand(newRecordGetCmd())
	cmd.AddCommand(newRecordDeleteCmd())

	return cmd
}

func newRecordListCmd() *cobra.Command {
	var zoneID, zoneName string

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List DNS records",
		Long:  `List DNS records. Use --zone-id or --zone-name to filter by zone.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			var finalZoneID string

			if zoneName != "" {
				zone, err := client.FindZoneByName(zoneName)
				if err != nil {
					return fmt.Errorf("failed to find zone '%s': %w", zoneName, err)
				}
				finalZoneID = zone.ID
			} else if zoneID != "" {
				finalZoneID = zoneID
			}

			records, err := client.GetRecords(finalZoneID)
			if err != nil {
				return fmt.Errorf("failed to get records: %w", err)
			}

			if len(records.Records) == 0 {
				fmt.Println("No records found.")
				return nil
			}

			w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
			fmt.Fprintln(w, "ID\tZONE_ID\tTYPE\tNAME\tVALUE\tTTL\t")

			for _, record := range records.Records {
				ttlStr := ""
				if record.TTL != nil {
					ttlStr = strconv.Itoa(*record.TTL)
				}

				fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\t\n",
					record.ID,
					record.ZoneID,
					record.Type,
					record.Name,
					record.Value,
					ttlStr)
			}

			return w.Flush()
		},
	}

	cmd.Flags().StringVar(&zoneID, "zone-id", "", "Filter records by zone ID")
	cmd.Flags().StringVar(&zoneName, "zone-name", "", "Filter records by zone name")
	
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

func newRecordCreateCmd() *cobra.Command {
	var (
		zoneID     string
		zoneName   string
		recordType string
		recordName string
		recordValue string
		ttl        int
	)

	cmd := &cobra.Command{
		Use:   "create --type <type> --name <name> --value <value>",
		Short: "Create a new DNS record",
		Long:  `Create a new DNS record with the specified type, name, and value.`,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			// Validate required flags
			if recordType == "" {
				return fmt.Errorf("--type is required")
			}
			if recordName == "" {
				return fmt.Errorf("--name is required")
			}
			if recordValue == "" {
				return fmt.Errorf("--value is required")
			}

			var finalZoneID string
			if zoneName != "" {
				zone, err := client.FindZoneByName(zoneName)
				if err != nil {
					return fmt.Errorf("failed to find zone '%s': %w", zoneName, err)
				}
				finalZoneID = zone.ID
			} else if zoneID != "" {
				finalZoneID = zoneID
			} else {
				return fmt.Errorf("either --zone-id or --zone-name must be specified")
			}

			req := types.CreateRecordRequest{
				Type:   recordType,
				Name:   recordName,
				Value:  recordValue,
				ZoneID: finalZoneID,
			}

			if ttl > 0 {
				req.TTL = &ttl
			}

			recordResp, err := client.CreateRecord(req)
			if err != nil {
				return fmt.Errorf("failed to create record: %w", err)
			}

			fmt.Printf("Record created successfully:\n")
			fmt.Printf("  ID: %s\n", recordResp.Record.ID)
			fmt.Printf("  Type: %s\n", recordResp.Record.Type)
			fmt.Printf("  Name: %s\n", recordResp.Record.Name)
			fmt.Printf("  Value: %s\n", recordResp.Record.Value)
			if recordResp.Record.TTL != nil {
				fmt.Printf("  TTL: %d\n", *recordResp.Record.TTL)
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&recordType, "type", "", "DNS record type (A, AAAA, CNAME, MX, TXT, etc.)")
	cmd.Flags().StringVar(&recordName, "name", "", "DNS record name")
	cmd.Flags().StringVar(&recordValue, "value", "", "DNS record value")
	cmd.Flags().StringVar(&zoneID, "zone-id", "", "Zone ID where the record will be created")
	cmd.Flags().StringVar(&zoneName, "zone-name", "", "Zone name where the record will be created")
	cmd.Flags().IntVar(&ttl, "ttl", 0, "TTL for the record (uses zone default if not specified)")
	
	// Mark required flags
	cmd.MarkFlagRequired("type")
	cmd.MarkFlagRequired("name") 
	cmd.MarkFlagRequired("value")
	
	// Add completion for flags
	cmd.RegisterFlagCompletionFunc("type", getRecordTypes)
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

func newRecordGetCmd() *cobra.Command {
	var recordID string

	cmd := &cobra.Command{
		Use:   "get --record-id <id>",
		Short: "Get record information",
		Long:  `Get detailed information about a specific DNS record by ID.`,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if recordID == "" {
				return fmt.Errorf("--record-id is required")
			}

			recordResp, err := client.GetRecord(recordID)
			if err != nil {
				return fmt.Errorf("failed to get record: %w", err)
			}

			record := recordResp.Record
			fmt.Printf("Record Details:\n")
			fmt.Printf("  ID: %s\n", record.ID)
			fmt.Printf("  Zone ID: %s\n", record.ZoneID)
			fmt.Printf("  Type: %s\n", record.Type)
			fmt.Printf("  Name: %s\n", record.Name)
			fmt.Printf("  Value: %s\n", record.Value)
			if record.TTL != nil {
				fmt.Printf("  TTL: %d\n", *record.TTL)
			}
			fmt.Printf("  Created: %s\n", record.Created.Time().Format("2006-01-02 15:04:05"))
			fmt.Printf("  Modified: %s\n", record.Modified.Time().Format("2006-01-02 15:04:05"))

			return nil
		},
	}

	cmd.Flags().StringVar(&recordID, "record-id", "", "Record ID")
	cmd.MarkFlagRequired("record-id")
	
	// Add completion for record ID
	cmd.RegisterFlagCompletionFunc("record-id", getRecordIDs)

	return cmd
}

func newRecordDeleteCmd() *cobra.Command {
	var recordID string

	cmd := &cobra.Command{
		Use:   "delete --record-id <id>",
		Short: "Delete a DNS record",
		Long:  `Delete a DNS record by ID.`,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if recordID == "" {
				return fmt.Errorf("--record-id is required")
			}

			if err := client.DeleteRecord(recordID); err != nil {
				return fmt.Errorf("failed to delete record: %w", err)
			}

			fmt.Printf("Record with ID '%s' deleted successfully.\n", recordID)
			return nil
		},
	}

	cmd.Flags().StringVar(&recordID, "record-id", "", "Record ID")
	cmd.MarkFlagRequired("record-id")
	
	// Add completion for record ID
	cmd.RegisterFlagCompletionFunc("record-id", getRecordIDs)

	return cmd
}