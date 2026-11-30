package auth

import (
    "net/http"
    "testing"
)

func TestGetAPIKeyValid(t *testing.T) {
    // Arrange
    headers := http.Header{}
    headers.Set("Authorization", "ApiKey abc123")

    // Act
    key, err := GetAPIKey(headers)

    // Assert
    if err != nil {
        t.Fatalf("Unexpected error: %v", err)
    }

    if key != "abc123" {
        t.Errorf("Expected abc123, got %q", key)
    }
}

func TestGetAPIKeyMissingHeader(t *testing.T) {
    // Arrange
    headers := http.Header{}

    // Act
    key, err := GetAPIKey(headers)

    // Assert
    if err != ErrNoAuthHeaderIncluded {
        t.Errorf("Expected missing header error, got %v", err)
    }

    if key != "" {
        t.Errorf("Expected empty key, got %q", key)
    }
}

func TestGetAPIKeyMissingCredential(t *testing.T) {
    // Arrange
    headers := http.Header{}
    headers.Set("Authorization", "ApiKey")

    // Act
    key, err := GetAPIKey(headers)

    // Assert
    if err == nil || err.Error() != "malformed authorization header" {
        t.Errorf("Expected malformed header error, got %v", err)
    }

    if key != "" {
        t.Errorf("Expected empty key, got %q", key)
    }
}

func TestGetAPIKeyIncorrectScheme(t *testing.T) {
    // Arrange
    headers := http.Header{}
    headers.Set("Authorization", "Bearer abc123")

    // Act
    key, err := GetAPIKey(headers)

    // Assert
    if err == nil || err.Error() != "malformed authorization header" {
        t.Errorf("Expected malformed header error, got %v", err)
    }

    if key != "" {
        t.Errorf("Expected empty key, got %q", key)
    }
}
