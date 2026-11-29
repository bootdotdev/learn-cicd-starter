package auth

import (
	"net/http"
	"testing"
)

func TestGetAPIKeyCorrect(t *testing.T) {
	testHeader := http.Header{}
	testHeader.Set("Authorization", "ApiKey 5a09j302k502l5")

	got, err := GetAPIKey(testHeader)

	want := "5a09j302k502l5"

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if got != want {
		t.Fatalf("Expected: %v, got: %v", want, got)
	}
}

func TestGetAPIKeyEmptyAuthorization(t *testing.T) {
	testHeader := http.Header{}
	testHeader.Set("Authorization", "")

	_, err := GetAPIKey(testHeader)

	if err == nil {
		t.Fatal("Expected an error for empty authorization header, got nil")
	}
}

func TestGetAPIKeyAPICatch(t *testing.T) {
	testHeader := http.Header{}
	testHeader.Set("Authorization", "apikey 5a09j302k502l5")

	_, err := GetAPIKey(testHeader)

	if err == nil {
		t.Fatal("Expected an error for api mismatch, got nil")
	}
}

func TestGetAPIKeyMissingAuthorization(t *testing.T) {
	testHeader := http.Header{}

	_, err := GetAPIKey(testHeader)

	if err == nil {
		t.Fatal("Expected an error for missing authorization header, got nil")
	}
}
