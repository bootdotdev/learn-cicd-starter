package auth

import (
	"testing"
  "net/http"
)

func TestGetAPIKey(t *testing.T) {
	headers := http.Header{}
	headers.Set("Authorization", "ApiKey my-secret-key")
	got, err := GetAPIKey(headers)

	if err == nil {
      t.Fatalf("unexpected error: %v", err)
	}

  want := "my-secret-key"
	if got != want {
      t.Errorf("got %q, want %q", got, want)
	}

}

func TestGetAPIKeyNoHeader(t *testing.T) {
	  headers := http.Header{}
		_, err := GetAPIKey(headers)
    if err == nil {
				t.Fatal("expected an error when Authorization header is missing, got nil")
		}
}
