package main

import (
	"net/http"
	"net/url"
	"testing"
)

func TestValidator(t *testing.T) {
	validator, err := newValidator(map[string]interface{}{
		"api_keys":        []interface{}{"first-secret", "second-secret"},
		"query_parameter": "key",
	})
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		headers map[string][]string
		query   url.Values
		valid   bool
	}{
		{"header accepted", map[string][]string{"X-API-Key": {"second-secret"}}, nil, true},
		{"query fallback accepted", nil, url.Values{"key": {"first-secret"}}, true},
		{"missing rejected", nil, nil, false},
		{"invalid rejected", map[string][]string{"X-API-Key": {"wrong"}}, nil, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validator.validate(test.headers, test.query)
			if (err == nil) != test.valid {
				t.Fatalf("validate() error = %v, valid = %v", err, test.valid)
			}
			if !test.valid && err.(unauthorizedError).StatusCode() != http.StatusUnauthorized {
				t.Fatalf("status = %d, want %d", err.(unauthorizedError).StatusCode(), http.StatusUnauthorized)
			}
		})
	}
}

func TestNewValidatorRequiresKey(t *testing.T) {
	if _, err := newValidator(nil); err == nil {
		t.Fatal("newValidator() accepted an empty configuration")
	}
}

func TestNewValidatorRejectsMalformedKeyList(t *testing.T) {
	if _, err := newValidator(map[string]interface{}{"api_keys": []interface{}{"ok", 42}}); err == nil {
		t.Fatal("newValidator() accepted a malformed api_keys list")
	}
}
