package auth

import (
	"errors"
	"net/http"
	"testing"
)

func TestGetAPIKey(t *testing.T) {
	tests := map[string]struct {
		header  string
		setAuth bool
		wantKey string
		wantErr error // nil means no error expected; errAny means any non-nil error
	}{
		"valid api key": {
			header:  "ApiKey my-secret-key",
			setAuth: true,
			wantKey: "my-secret-key",
		},
		"no authorization header": {
			setAuth: false,
			wantErr: ErrNoAuthHeaderIncluded,
		},
		"empty authorization header": {
			header:  "",
			setAuth: true,
			wantErr: ErrNoAuthHeaderIncluded,
		},
		"wrong scheme": {
			header:  "Bearer my-secret-key",
			setAuth: true,
			wantErr: errAny,
		},
		"scheme only, no key": {
			header:  "ApiKey",
			setAuth: true,
			wantErr: errAny,
		},
		"lowercase scheme is rejected": {
			header:  "apikey my-secret-key",
			setAuth: true,
			wantErr: errAny,
		},
		"extra parts returns second part": {
			header:  "ApiKey key extra",
			setAuth: true,
			wantKey: "key",
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			headers := http.Header{}
			if tc.setAuth {
				headers.Set("Authorization", tc.header)
			}

			got, err := GetAPIKey(headers)

			switch {
			case tc.wantErr == nil && err != nil:
				t.Fatalf("unexpected error: %v", err)
			case tc.wantErr == errAny && err == nil:
				t.Fatalf("expected an error, got nil")
			case tc.wantErr != nil && tc.wantErr != errAny && !errors.Is(err, tc.wantErr):
				t.Fatalf("expected error %v, got %v", tc.wantErr, err)
			}

			if got != tc.wantKey {
				t.Errorf("expected key %q, got %q", tc.wantKey, got)
			}
		})
	}
}

// errAny is a sentinel used in test cases where any non-nil error is acceptable.
var errAny = errors.New("any error")
