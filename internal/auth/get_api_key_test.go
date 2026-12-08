package auth

import (
	"net/http"
	"testing"
)

func TestGetAPIKeyPass(t *testing.T) {
	headers := http.Header{}
	headers.Set("Authorization", "ApiKey 12345")

	gotKey, err := GetAPIKey(headers)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotKey != "12345" {
		t.Errorf("expected %q, got %q", "12345", gotKey)
	}
}

func TestGetAPIKeyNoHeader(t *testing.T) {
	headers := http.Header{}
	headers.Set("Authorization", "")

	gotKey, err := GetAPIKey(headers)
	if err == nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotKey != "soidasd" {
		t.Errorf("expected %q, got %q", "12345", gotKey)
	}
}
