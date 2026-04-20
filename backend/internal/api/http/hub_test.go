package httpapi

import (
	"net/http"
	"testing"
)

func TestIsAllowedWebSocketOrigin(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		allowedOrigin string
		origin        string
		host          string
		want          bool
	}{
		{
			name:          "allows exact configured origin",
			allowedOrigin: "http://localhost:4200",
			origin:        "http://localhost:4200",
			host:          "localhost:8080",
			want:          true,
		},
		{
			name:          "allows same backend origin when frontend is served by backend",
			allowedOrigin: "http://localhost:4200",
			origin:        "http://localhost:8080",
			host:          "localhost:8080",
			want:          true,
		},
		{
			name:          "allows https same host and port",
			allowedOrigin: "http://localhost:4200",
			origin:        "https://localhost:8080",
			host:          "localhost:8080",
			want:          true,
		},
		{
			name:          "allows empty origin",
			allowedOrigin: "http://localhost:4200",
			origin:        "",
			host:          "localhost:8080",
			want:          true,
		},
		{
			name:          "allows wildcard",
			allowedOrigin: "*",
			origin:        "http://example.com",
			host:          "localhost:8080",
			want:          true,
		},
		{
			name:          "rejects foreign origin",
			allowedOrigin: "http://localhost:4200",
			origin:        "http://evil.example",
			host:          "localhost:8080",
			want:          false,
		},
		{
			name:          "rejects invalid origin format",
			allowedOrigin: "http://localhost:4200",
			origin:        "::::",
			host:          "localhost:8080",
			want:          false,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			req := &http.Request{
				Header: make(http.Header),
				Host:   tt.host,
			}
			if tt.origin != "" {
				req.Header.Set("Origin", tt.origin)
			}

			if got := isAllowedWebSocketOrigin(req, tt.allowedOrigin); got != tt.want {
				t.Fatalf("isAllowedWebSocketOrigin() = %v, want %v", got, tt.want)
			}
		})
	}
}
