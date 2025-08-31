package types

import (
	"encoding/json"
	"fmt"
	"time"
)

// HetznerTime wraps time.Time to handle Hetzner's timestamp format
type HetznerTime struct {
	t time.Time
}

// Hetzner returns timestamps in a few different formats
var hetznerTimeFormats = []string{
	"2006-01-02 15:04:05.000 -0700 MST",  // with milliseconds
	"2006-01-02 15:04:05 -0700 MST",      // without milliseconds  
	time.RFC3339,                          // fallback
	time.RFC3339Nano,
}

// UnmarshalJSON implements json.Unmarshaler interface
func (ht *HetznerTime) UnmarshalJSON(data []byte) error {
	// Remove quotes from JSON string
	if len(data) < 2 || data[0] != '"' || data[len(data)-1] != '"' {
		return fmt.Errorf("invalid timestamp format: expected quoted string")
	}
	
	timeStr := string(data[1 : len(data)-1])
	
	// Handle empty timestamps
	if timeStr == "" {
		ht.t = time.Time{}
		return nil
	}
	
	// Try each format until one works
	var err error
	for _, format := range hetznerTimeFormats {
		ht.t, err = time.Parse(format, timeStr)
		if err == nil {
			return nil
		}
	}
	
	// If none worked, return the last error with more context
	return fmt.Errorf("failed to parse timestamp '%s': %w", timeStr, err)
}

// OptionalHetznerTime handles optional timestamp fields that might be empty strings
type OptionalHetznerTime struct {
	*HetznerTime
}

// UnmarshalJSON implements json.Unmarshaler interface for optional timestamps
func (oht *OptionalHetznerTime) UnmarshalJSON(data []byte) error {
	// Handle null values
	if string(data) == "null" {
		oht.HetznerTime = nil
		return nil
	}
	
	// Remove quotes from JSON string
	if len(data) < 2 || data[0] != '"' || data[len(data)-1] != '"' {
		return fmt.Errorf("invalid timestamp format: expected quoted string or null")
	}
	
	timeStr := string(data[1 : len(data)-1])
	
	// Handle empty timestamps - set to nil instead of zero time
	if timeStr == "" {
		oht.HetznerTime = nil
		return nil
	}
	
	// Parse the timestamp
	ht := &HetznerTime{}
	err := ht.UnmarshalJSON(data)
	if err != nil {
		return err
	}
	
	oht.HetznerTime = ht
	return nil
}

// MarshalJSON implements json.Marshaler interface
func (ht HetznerTime) MarshalJSON() ([]byte, error) {
	if ht.t.IsZero() {
		return []byte(`""`), nil
	}
	
	// Use RFC3339Nano for output to preserve precision
	return json.Marshal(ht.t.Format(time.RFC3339Nano))
}

// Time returns the underlying time.Time
func (ht HetznerTime) Time() time.Time {
	return ht.t
}

// String returns a formatted string representation
func (ht HetznerTime) String() string {
	if ht.t.IsZero() {
		return ""
	}
	return ht.t.Format("2006-01-02 15:04:05")
}