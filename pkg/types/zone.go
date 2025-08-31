package types

// Zone represents a DNS zone in Hetzner DNS
type Zone struct {
	ID              string          `json:"id"`
	Name            string          `json:"name"`
	TTL             int             `json:"ttl"`
	Registrar       string          `json:"registrar"`
	LegacyDNSHost   string          `json:"legacy_dns_host"`
	LegacyNS        []string        `json:"legacy_ns"`
	NS              []string        `json:"ns"`
	Created         HetznerTime     `json:"created"`
	Verified        *HetznerTime    `json:"verified"`
	Modified        HetznerTime     `json:"modified"`
	Project         string          `json:"project"`
	Owner           string          `json:"owner"`
	Permission      string          `json:"permission"`
	ZoneType        ZoneType        `json:"zone_type"`
	Status          string          `json:"status"`
	Paused          bool            `json:"paused"`
	IsSecondaryDNS  bool            `json:"is_secondary_dns"`
	TxtVerification TxtVerification `json:"txt_verification"`
	RecordsCount    int             `json:"records_count"`
}

// ZoneType represents the zone type information
type ZoneType struct {
	ID          string      `json:"id"`
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Prices      interface{} `json:"prices"` // Can be null or various structures
}

// TxtVerification represents the TXT verification data for a zone
type TxtVerification struct {
	Name  string `json:"name"`
	Token string `json:"token"`
}

// ZonesResponse represents the response from the zones API
type ZonesResponse struct {
	Zones []Zone `json:"zones"`
	Meta  Meta   `json:"meta"`
}

// ZoneResponse represents the response from a single zone API call
type ZoneResponse struct {
	Zone Zone `json:"zone"`
}