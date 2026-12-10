package auth

import (
	"errors"
	"net/http"
	"testing"
)

var ErrMalformedAuthHeader = errors.New("malformed authorization header")

func TestGetAPIKey(t *testing.T) {
	tests := []struct {
		name      string
		authValue string
		want      string
		wantErr   string
		noAuthErr bool
	}{
		{
			name:      "valid API key",
			authValue: "ApiKey test-api-key",
			want:      "test-api-key",
		},
		{
			name:      "missing authorization header",
			noAuthErr: true,
		},
		{
			name:      "wrong authorization scheme",
			authValue: "Bearer token",
			wantErr:   "malformed authorization header",
		},
		{
			name:      "missing API key",
			authValue: "ApiKey",
			wantErr:   "malformed authorization header",
		},
		{
			name:      "empty authorization header",
			authValue: "",
			noAuthErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			headers := make(http.Header)
			if tt.authValue != "" {
				headers.Set("Authorization", tt.authValue)
			}

			got, err := GetAPIKey(headers)

			switch {
			case tt.noAuthErr:
				if !errors.Is(err, ErrNoAuthHeaderIncluded) {
					t.Fatalf(
						"GetAPIKey() error = %v, want %v",
						err,
						ErrNoAuthHeaderIncluded,
					)
				}

			case tt.wantErr != "":
				if err == nil {
					t.Fatalf("GetAPIKey() error = nil, want %q", tt.wantErr)
				}
				if err.Error() != tt.wantErr {
					t.Fatalf(
						"GetAPIKey() error = %q, want %q",
						err,
						tt.wantErr,
					)
				}

			case err != nil:
				t.Fatalf("GetAPIKey() unexpected error: %v", err)
			}

			if got != tt.want {
				t.Errorf("GetAPIKey() = %q, want %q", got, tt.want)
			}
		})
	}
}
