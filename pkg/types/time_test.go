package types

import (
	"encoding/json"
	"testing"
	"time"
)

func TestHetznerTime_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		expectError bool
		expectTime  string
	}{
		{
			name:        "Hetzner format with milliseconds",
			input:       `"2025-08-31 05:57:01.686 +0000 UTC"`,
			expectError: false,
			expectTime:  "2025-08-31T05:57:01.686Z",
		},
		{
			name:        "Hetzner format without milliseconds",
			input:       `"2025-08-31 05:57:01 +0000 UTC"`,
			expectError: false,
			expectTime:  "2025-08-31T05:57:01Z",
		},
		{
			name:        "RFC3339 format",
			input:       `"2025-08-31T05:57:01Z"`,
			expectError: false,
			expectTime:  "2025-08-31T05:57:01Z",
		},
		{
			name:        "RFC3339 with timezone",
			input:       `"2025-08-31T05:57:01+02:00"`,
			expectError: false,
			expectTime:  "2025-08-31T03:57:01Z",
		},
		{
			name:        "Empty timestamp",
			input:       `""`,
			expectError: false,
			expectTime:  "0001-01-01T00:00:00Z",
		},
		{
			name:        "Invalid format",
			input:       `"invalid-timestamp"`,
			expectError: true,
		},
		{
			name:        "Not a quoted string",
			input:       `2025-08-31`,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var ht HetznerTime
			err := ht.UnmarshalJSON([]byte(tt.input))

			if tt.expectError {
				if err == nil {
					t.Errorf("expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if tt.expectTime != "" {
				expectedTime, _ := time.Parse(time.RFC3339, tt.expectTime)
				if !ht.Time().Equal(expectedTime) {
					t.Errorf("expected time %v, got %v", expectedTime, ht.Time())
				}
			}
		})
	}
}

func TestHetznerTime_MarshalJSON(t *testing.T) {
	tests := []struct {
		name     string
		time     time.Time
		expected string
	}{
		{
			name:     "Normal time",
			time:     time.Date(2025, 8, 31, 5, 57, 1, 686000000, time.UTC),
			expected: `"2025-08-31T05:57:01.686Z"`,
		},
		{
			name:     "Zero time",
			time:     time.Time{},
			expected: `""`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ht := HetznerTime{t: tt.time}
			result, err := ht.MarshalJSON()
			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if string(result) != tt.expected {
				t.Errorf("expected %s, got %s", tt.expected, string(result))
			}
		})
	}
}

func TestHetznerTime_JSONRoundTrip(t *testing.T) {
	// Test that we can unmarshal a Hetzner timestamp and marshal it back
	originalJSON := `{"created": "2025-08-31 05:57:01.686 +0000 UTC"}`
	
	var data struct {
		Created HetznerTime `json:"created"`
	}
	
	err := json.Unmarshal([]byte(originalJSON), &data)
	if err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}
	
	// Marshal back to JSON
	result, err := json.Marshal(data)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}
	
	// Should be in RFC3339 format now
	expected := `{"created":"2025-08-31T05:57:01.686Z"}`
	if string(result) != expected {
		t.Errorf("expected %s, got %s", expected, string(result))
	}
}

func TestHetznerTime_String(t *testing.T) {
	tests := []struct {
		name     string
		time     time.Time
		expected string
	}{
		{
			name:     "Normal time",
			time:     time.Date(2025, 8, 31, 5, 57, 1, 686000000, time.UTC),
			expected: "2025-08-31 05:57:01",
		},
		{
			name:     "Zero time",
			time:     time.Time{},
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ht := HetznerTime{t: tt.time}
			result := ht.String()
			if result != tt.expected {
				t.Errorf("expected %s, got %s", tt.expected, result)
			}
		})
	}
}

func TestHetznerTime_Time(t *testing.T) {
	testTime := time.Date(2025, 8, 31, 5, 57, 1, 686000000, time.UTC)
	ht := HetznerTime{t: testTime}
	
	if !ht.Time().Equal(testTime) {
		t.Errorf("Time() method should return the underlying time.Time")
	}
}