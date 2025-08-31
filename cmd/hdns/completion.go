package main

import (
	"strings"

	"github.com/spf13/cobra"
)

// getZoneNames returns zone names for completion
func getZoneNames(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if client == nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	zones, err := client.GetZones()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	var zoneNames []string
	for _, zone := range zones.Zones {
		if strings.HasPrefix(zone.Name, toComplete) {
			zoneNames = append(zoneNames, zone.Name)
		}
	}

	return zoneNames, cobra.ShellCompDirectiveNoFileComp
}

// getZoneNamesAndIDs returns zone names and IDs for completion
func getZoneNamesAndIDs(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if client == nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	zones, err := client.GetZones()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	var completions []string
	for _, zone := range zones.Zones {
		// Add zone name with description
		if strings.HasPrefix(zone.Name, toComplete) {
			completions = append(completions, zone.Name+"\t"+zone.Status+" zone")
		}
		// Add zone ID if it matches
		if strings.HasPrefix(zone.ID, toComplete) {
			completions = append(completions, zone.ID+"\t"+zone.Name+" (ID)")
		}
	}

	return completions, cobra.ShellCompDirectiveNoFileComp
}

// getRecordIDs returns record IDs for completion
func getRecordIDs(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if client == nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	// Try to get zone from flags first
	zoneID, _ := cmd.Flags().GetString("zone-id")
	zoneName, _ := cmd.Flags().GetString("zone-name")

	var finalZoneID string
	if zoneName != "" {
		zone, err := client.FindZoneByName(zoneName)
		if err != nil {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		finalZoneID = zone.ID
	} else if zoneID != "" {
		finalZoneID = zoneID
	}

	records, err := client.GetRecords(finalZoneID)
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	var completions []string
	for _, record := range records.Records {
		if strings.HasPrefix(record.ID, toComplete) {
			desc := record.Type + " " + record.Name + " -> " + record.Value
			completions = append(completions, record.ID+"\t"+desc)
		}
	}

	return completions, cobra.ShellCompDirectiveNoFileComp
}

// getContextNames returns context names for completion
func getContextNames(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if contextManager == nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	contexts, err := contextManager.List()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	activeContext, _ := contextManager.GetActive()

	var completions []string
	for _, ctx := range contexts {
		if strings.HasPrefix(ctx.Name, toComplete) {
			desc := "context"
			if ctx.Name == activeContext {
				desc += " (active)"
			}
			completions = append(completions, ctx.Name+"\t"+desc)
		}
	}

	return completions, cobra.ShellCompDirectiveNoFileComp
}

// getRecordTypes returns valid DNS record types for completion
func getRecordTypes(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	recordTypes := []string{
		"A\tIPv4 address",
		"AAAA\tIPv6 address", 
		"CNAME\tCanonical name",
		"MX\tMail exchange",
		"TXT\tText record",
		"SRV\tService record",
		"NS\tName server",
		"PTR\tPointer record",
		"CAA\tCertificate authority authorization",
		"SOA\tStart of authority",
	}

	var completions []string
	for _, recordType := range recordTypes {
		if strings.HasPrefix(strings.ToLower(recordType), strings.ToLower(toComplete)) {
			completions = append(completions, recordType)
		}
	}

	return completions, cobra.ShellCompDirectiveNoFileComp
}