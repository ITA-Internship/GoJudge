package rabbitmq

import (
	"strings"
	"testing"
)

func TestConfig_Validate(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		wantErr string
	}{
		{
			name: "valid amqp url",
			url:  "amqp://localhost:5672/",
		},
		{
			name: "valid amqps url",
			url:  "amqps://rabbit.example.com:5671/vhost",
		},
		{
			name:    "empty url",
			url:     "   ",
			wantErr: "URL is required",
		},
		{
			name:    "invalid url syntax",
			url:     "://bad-url",
			wantErr: "invalid AMQP URL",
		},
		{
			name:    "unsupported scheme",
			url:     "http://localhost:5672/",
			wantErr: "scheme must be amqp or amqps",
		},
		{
			name:    "missing host",
			url:     "amqp:///vhost",
			wantErr: "host is required",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := Config{URL: tc.url}.Validate()
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("Validate() unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("Validate() error = %v, want substring %q", err, tc.wantErr)
			}
		})
	}
}
