package main

import "testing"

func TestMemoryBudget(t *testing.T) {
	tests := []struct {
		name     string
		ram      string
		combined string
		valid    bool
	}{
		{"production", "2147483648", "3221225472", true},
		{"minimum", "67108864", "67108864", true},
		{"below minimum", "33554432", "67108864", false},
		{"combined below RAM", "2147483648", "1073741824", false},
		{"unaligned", "67108865", "100663296", false},
		{"negative", "-1", "3221225472", false},
		{"invalid text", "invalid", "3221225472", false},
		{"overflow", "18446744073709551616", "3221225472", false},
		{"empty", "", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, err := parseMemoryBudget(tt.ram, tt.combined)

			if (err == nil) != tt.valid {
				t.Fatalf("unexpected validation result: %v", err)
			}
		})
	}
}
