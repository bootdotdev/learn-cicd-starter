package auth

import (
	"errors"
	"net/http"
	"testing"
)

func TestGetAPIKey(t *testing.T) {
	errMalformed := "malformed authorization header"

	tests := map[string]struct {
		headers http.Header
		wantKey string
		wantErr string
	}{
		"valid header": {
			headers: http.Header{"Authorization": []string{"ApiKey my-secret-key"}},
			wantKey: "my-secret-key",
		},
		"missing header": {
			headers: http.Header{},
			wantErr: ErrNoAuthHeaderIncluded.Error(),
		},
		"empty header": {
			headers: http.Header{"Authorization": []string{""}},
			wantErr: ErrNoAuthHeaderIncluded.Error(),
		},
		"wrong scheme": {
			headers: http.Header{"Authorization": []string{"Bearer my-secret-key"}},
			wantErr: errMalformed,
		},
		"scheme is case sensitive": {
			headers: http.Header{"Authorization": []string{"apikey my-secret-key"}},
			wantErr: errMalformed,
		},
		"scheme without key": {
			headers: http.Header{"Authorization": []string{"ApiKey"}},
			wantErr: errMalformed,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			gotKey, err := GetAPIKey(tc.headers)

			gotErr := ""
			if err != nil {
				gotErr = err.Error()
			}
			if gotErr != tc.wantErr {
				t.Fatalf("GetAPIKey() error = %q, want %q", gotErr, tc.wantErr)
			}
			if gotKey != tc.wantKey {
				t.Errorf("GetAPIKey() key = %q, want %q", gotKey, tc.wantKey)
			}
		})
	}
}

func TestGetAPIKeyMissingHeaderSentinel(t *testing.T) {
	_, err := GetAPIKey(http.Header{})
	if !errors.Is(err, ErrNoAuthHeaderIncluded) {
		t.Errorf("GetAPIKey() error = %v, want ErrNoAuthHeaderIncluded", err)
	}
}
