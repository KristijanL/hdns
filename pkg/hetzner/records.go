package hetzner

import (
	"encoding/json"
	"fmt"
	"net/http"

	"hdns/pkg/types"
)

// GetRecords retrieves all records for a zone
func (c *Client) GetRecords(zoneID string) (*types.RecordsResponse, error) {
	params := map[string]string{}
	if zoneID != "" {
		params["zone_id"] = zoneID
	}
	
	path := c.buildURL("/records", params)
	respBody, err := c.doRequest(http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var recordsResp types.RecordsResponse
	if err := json.Unmarshal(respBody, &recordsResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal records response: %w", err)
	}

	return &recordsResp, nil
}

// GetAllRecords retrieves all records across all zones
func (c *Client) GetAllRecords() (*types.RecordsResponse, error) {
	return c.GetRecords("")
}

// GetRecord retrieves a specific record by ID
func (c *Client) GetRecord(recordID string) (*types.RecordResponse, error) {
	path := fmt.Sprintf("/records/%s", recordID)
	respBody, err := c.doRequest(http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var recordResp types.RecordResponse
	if err := json.Unmarshal(respBody, &recordResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal record response: %w", err)
	}

	return &recordResp, nil
}

// CreateRecord creates a new DNS record
func (c *Client) CreateRecord(req types.CreateRecordRequest) (*types.RecordResponse, error) {
	respBody, err := c.doRequest(http.MethodPost, "/records", req)
	if err != nil {
		return nil, err
	}

	var recordResp types.RecordResponse
	if err := json.Unmarshal(respBody, &recordResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal record response: %w", err)
	}

	return &recordResp, nil
}

// UpdateRecord updates an existing DNS record
func (c *Client) UpdateRecord(recordID string, req types.UpdateRecordRequest) (*types.RecordResponse, error) {
	path := fmt.Sprintf("/records/%s", recordID)
	respBody, err := c.doRequest(http.MethodPut, path, req)
	if err != nil {
		return nil, err
	}

	var recordResp types.RecordResponse
	if err := json.Unmarshal(respBody, &recordResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal record response: %w", err)
	}

	return &recordResp, nil
}

// DeleteRecord deletes a DNS record by ID
func (c *Client) DeleteRecord(recordID string) error {
	path := fmt.Sprintf("/records/%s", recordID)
	_, err := c.doRequest(http.MethodDelete, path, nil)
	return err
}

// FindRecordsByZone finds records by zone ID with optional filtering
func (c *Client) FindRecordsByZone(zoneID string, recordType, name, value string) ([]types.Record, error) {
	recordsResp, err := c.GetRecords(zoneID)
	if err != nil {
		return nil, err
	}

	var filteredRecords []types.Record
	for _, record := range recordsResp.Records {
		if recordType != "" && record.Type != recordType {
			continue
		}
		if name != "" && record.Name != name {
			continue
		}
		if value != "" && record.Value != value {
			continue
		}
		filteredRecords = append(filteredRecords, record)
	}

	return filteredRecords, nil
}

// FindRecordsByName finds records by zone name with optional filtering
func (c *Client) FindRecordsByName(zoneName string, recordType, name, value string) ([]types.Record, error) {
	zone, err := c.FindZoneByName(zoneName)
	if err != nil {
		return nil, err
	}

	return c.FindRecordsByZone(zone.ID, recordType, name, value)
}