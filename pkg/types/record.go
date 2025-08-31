package types

// Record represents a DNS record in Hetzner DNS
type Record struct {
	ID       string      `json:"id"`
	Type     string      `json:"type"`
	Name     string      `json:"name"`
	Value    string      `json:"value"`
	TTL      *int        `json:"ttl"`
	ZoneID   string      `json:"zone_id"`
	Created  HetznerTime `json:"created"`
	Modified HetznerTime `json:"modified"`
}

// RecordsResponse represents the response from the records API
type RecordsResponse struct {
	Records []Record `json:"records"`
}

// RecordResponse represents the response from a single record API call
type RecordResponse struct {
	Record Record `json:"record"`
	Actions []Action `json:"actions,omitempty"`
}

// CreateRecordRequest represents a request to create a new record
type CreateRecordRequest struct {
	Type   string `json:"type"`
	Name   string `json:"name"`
	Value  string `json:"value"`
	TTL    *int   `json:"ttl,omitempty"`
	ZoneID string `json:"zone_id"`
}

// UpdateRecordRequest represents a request to update an existing record
type UpdateRecordRequest struct {
	Type  string `json:"type"`
	Name  string `json:"name"`
	Value string `json:"value"`
	TTL   *int   `json:"ttl,omitempty"`
}