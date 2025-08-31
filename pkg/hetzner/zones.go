package hetzner

import (
	"encoding/json"
	"fmt"
	"net/http"

	"hdns/pkg/types"
)

// GetZones retrieves all zones
func (c *Client) GetZones() (*types.ZonesResponse, error) {
	respBody, err := c.doRequest(http.MethodGet, "/zones", nil)
	if err != nil {
		return nil, err
	}

	var zonesResp types.ZonesResponse
	if err := json.Unmarshal(respBody, &zonesResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal zones response: %w", err)
	}

	return &zonesResp, nil
}

// GetZone retrieves a specific zone by ID
func (c *Client) GetZone(zoneID string) (*types.ZoneResponse, error) {
	path := fmt.Sprintf("/zones/%s", zoneID)
	respBody, err := c.doRequest(http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var zoneResp types.ZoneResponse
	if err := json.Unmarshal(respBody, &zoneResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal zone response: %w", err)
	}

	return &zoneResp, nil
}

// CreateZone creates a new zone
func (c *Client) CreateZone(name string, ttl *int) (*types.ZoneResponse, error) {
	body := map[string]interface{}{
		"name": name,
	}
	if ttl != nil {
		body["ttl"] = *ttl
	}

	respBody, err := c.doRequest(http.MethodPost, "/zones", body)
	if err != nil {
		return nil, err
	}

	var zoneResp types.ZoneResponse
	if err := json.Unmarshal(respBody, &zoneResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal zone response: %w", err)
	}

	return &zoneResp, nil
}

// DeleteZone deletes a zone by ID
func (c *Client) DeleteZone(zoneID string) error {
	path := fmt.Sprintf("/zones/%s", zoneID)
	_, err := c.doRequest(http.MethodDelete, path, nil)
	return err
}

// UpdateZone updates a zone
func (c *Client) UpdateZone(zoneID, name string, ttl *int) (*types.ZoneResponse, error) {
	body := map[string]interface{}{
		"name": name,
	}
	if ttl != nil {
		body["ttl"] = *ttl
	}

	path := fmt.Sprintf("/zones/%s", zoneID)
	respBody, err := c.doRequest(http.MethodPut, path, body)
	if err != nil {
		return nil, err
	}

	var zoneResp types.ZoneResponse
	if err := json.Unmarshal(respBody, &zoneResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal zone response: %w", err)
	}

	return &zoneResp, nil
}

// FindZoneByName finds a zone by name
func (c *Client) FindZoneByName(name string) (*types.Zone, error) {
	zonesResp, err := c.GetZones()
	if err != nil {
		return nil, err
	}

	for _, zone := range zonesResp.Zones {
		if zone.Name == name {
			return &zone, nil
		}
	}

	return nil, fmt.Errorf("zone with name '%s' not found", name)
}