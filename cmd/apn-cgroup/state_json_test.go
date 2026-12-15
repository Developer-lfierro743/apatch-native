package main

import "testing"

func TestStrictJSON(t *testing.T) {
	tests := []struct {
		name  string
		input string
		valid bool
	}{
		{"valid object", `{"schema":1}`, true},
		{"valid nested", `{"groups":[{"inode":123}]}`, true},
		{"empty array", `[]`, true},
		{"duplicate key", `{"schema":1,"schema":2}`, false},
		{"case duplicate", `{"schema":1,"Schema":2}`, false},
		{"nested duplicate", `{"groups":[{"inode":1,"inode":2}]}`, false},
		{"trailing object", `{} {}`, false},
		{"trailing garbage", `{} garbage`, false},
		{"truncated object", `{"schema":`, false},
		{"truncated array", `{"groups":[`, false},
		{"empty input", ``, false},
		{"escaped duplicate", `{"schema":1,"\u0073chema":2}`, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := rejectDuplicateJSONKeys([]byte(tc.input))

			if (err == nil) != tc.valid {
				t.Fatalf(
					"expected valid=%v, got error=%v",
					tc.valid, err,
				)
			}
		})
	}
}
