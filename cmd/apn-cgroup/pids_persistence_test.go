package main

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestPIDStateDecode(t *testing.T) {
	expected := validPIDState()

	data, err := json.Marshal(expected)
	if err != nil {
		t.Fatal(err)
	}

	actual, err := decodePIDState(data)
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(expected, actual) {
		t.Fatal("PID state round-trip mismatch")
	}
}

func TestPIDStateDecodeRejection(t *testing.T) {
	data, err := json.Marshal(validPIDState())
	if err != nil {
		t.Fatal(err)
	}

	valid := string(data)

	tests := []struct {
		name string
		data string
	}{
		{"empty", ""},
		{"null", "null"},
		{"array", "[]"},
		{"malformed", "{"},
		{"duplicate schema",
			`{"schema":1,` + valid[1:]},
		{"case duplicate",
			`{"SCHEMA":1,` + valid[1:]},
		{"unknown field",
			`{"unexpected":true,` + valid[1:]},
		{"trailing object", valid + "{}"},
		{"trailing null", valid + "null"},
		{"oversized",
			strings.Repeat(" ", maxResourceStateSize+1)},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := decodePIDState(
				[]byte(tc.data),
			); err == nil {
				t.Fatal("invalid PID state accepted")
			}
		})
	}
}
