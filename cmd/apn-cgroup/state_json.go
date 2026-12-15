package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

func rejectDuplicateJSONKeys(data []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()

	if err := inspectJSONValue(decoder, 0); err != nil {
		return err
	}

	if _, err := decoder.Token(); err != io.EOF {
		return fmt.Errorf("unexpected trailing JSON data")
	}

	return nil
}

func inspectJSONValue(
	decoder *json.Decoder,
	depth int,
) error {
	if depth > 32 {
		return fmt.Errorf("JSON nesting limit exceeded")
	}

	token, err := decoder.Token()
	if err != nil {
		return err
	}

	delimiter, ok := token.(json.Delim)
	if !ok {
		return nil
	}

	switch delimiter {
	case '{':
		seen := make(map[string]bool)

		for decoder.More() {
			token, err := decoder.Token()
			if err != nil {
				return err
			}

			key, ok := token.(string)
			if !ok {
				return fmt.Errorf("invalid JSON object key")
			}

			normalized := strings.ToLower(key)

			if seen[normalized] {
				return fmt.Errorf(
					"duplicate JSON key: %s", key,
				)
			}

			seen[normalized] = true

			if err := inspectJSONValue(
				decoder, depth+1,
			); err != nil {
				return err
			}
		}

		end, err := decoder.Token()
		if err != nil {
			return err
		}

		if end != json.Delim('}') {
			return fmt.Errorf("invalid object termination")
		}

	case '[':
		for decoder.More() {
			if err := inspectJSONValue(
				decoder, depth+1,
			); err != nil {
				return err
			}
		}

		end, err := decoder.Token()
		if err != nil {
			return err
		}

		if end != json.Delim(']') {
			return fmt.Errorf("invalid array termination")
		}

	default:
		return fmt.Errorf("unexpected JSON delimiter")
	}

	return nil
}
