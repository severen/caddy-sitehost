package sitehost_test

import (
	"testing"

	"github.com/caddyserver/caddy/v2"
	"github.com/caddyserver/caddy/v2/caddyconfig/caddyfile"

	sitehost "github.com/sitehostnz/caddy-sitehost"
	libdns_sitehost "github.com/sitehostnz/libdns-sitehost"
)

func TestUnmarshalCaddyfile(t *testing.T) {
	type expected struct {
		apiKey   string
		clientID string
	}

	tests := []struct {
		name      string
		caddyfile string
		expected  expected
		wantErr   bool
	}{
		{
			name: "both fields set",
			caddyfile: `sitehost {
				api_key   test-api-key
				client_id 12345
			}`,
			expected: expected{
				apiKey:   "test-api-key",
				clientID: "12345",
			},
		},
		{
			name: "reversed field order",
			caddyfile: `sitehost {
				client_id 12345
				api_key   test-api-key
			}`,
			expected: expected{
				apiKey:   "test-api-key",
				clientID: "12345",
			},
		},
		{
			name: "missing api_key",
			caddyfile: `sitehost {
				client_id 12345
			}`,
			wantErr: true,
		},
		{
			name: "missing client_id",
			caddyfile: `sitehost {
				api_key test-api-key
			}`,
			wantErr: true,
		},
		{
			name:      "empty block",
			caddyfile: `sitehost {}`,
			wantErr:   true,
		},
		{
			name: "unknown subdirective",
			caddyfile: `sitehost {
				api_key   test-api-key
				client_id 12345
				bogus     value
			}`,
			wantErr: true,
		},
		{
			name:      "extra top-level args",
			caddyfile: `sitehost unexpected {}`,
			wantErr:   true,
		},
		{
			name: "api_key missing value",
			caddyfile: `sitehost {
				api_key
				client_id 12345
			}`,
			wantErr: true,
		},
		{
			name: "client_id missing value",
			caddyfile: `sitehost {
				api_key   test-api-key
				client_id
			}`,
			wantErr: true,
		},
		{
			name: "api_key too many args",
			caddyfile: `sitehost {
				api_key   one two
				client_id 12345
			}`,
			wantErr: true,
		},
		{
			name: "client_id too many args",
			caddyfile: `sitehost {
				api_key   test-api-key
				client_id one two
			}`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := caddyfile.NewTestDispenser(tt.caddyfile)
			p := &sitehost.Provider{Provider: &libdns_sitehost.Provider{}}

			err := p.UnmarshalCaddyfile(d)

			if (err != nil) != tt.wantErr {
				t.Errorf("UnmarshalCaddyfile() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr {
				return
			}

			if p.Provider.APIKey != tt.expected.apiKey {
				t.Errorf("APIKey = %q, want %q", p.Provider.APIKey, tt.expected.apiKey)
			}
			if p.Provider.ClientID != tt.expected.clientID {
				t.Errorf("ClientID = %q, want %q", p.Provider.ClientID, tt.expected.clientID)
			}
		})
	}
}

func TestProvision(t *testing.T) {
	t.Run("expands env placeholders", func(t *testing.T) {
		t.Setenv("TEST_SH_API_KEY", "expanded-key")
		t.Setenv("TEST_SH_CLIENT_ID", "99999")

		p := &sitehost.Provider{Provider: &libdns_sitehost.Provider{
			APIKey:   "{env.TEST_SH_API_KEY}",
			ClientID: "{env.TEST_SH_CLIENT_ID}",
		}}

		if err := p.Provision(caddy.Context{}); err != nil {
			t.Fatalf("Provision() unexpected error: %v", err)
		}
		if p.Provider.APIKey != "expanded-key" {
			t.Errorf("APIKey = %q, want %q", p.Provider.APIKey, "expanded-key")
		}
		if p.Provider.ClientID != "99999" {
			t.Errorf("ClientID = %q, want %q", p.Provider.ClientID, "99999")
		}
	})

	t.Run("trims whitespace", func(t *testing.T) {
		p := &sitehost.Provider{Provider: &libdns_sitehost.Provider{
			APIKey:   "  my-key  ",
			ClientID: "  12345  ",
		}}

		if err := p.Provision(caddy.Context{}); err != nil {
			t.Fatalf("Provision() unexpected error: %v", err)
		}
		if p.Provider.APIKey != "my-key" {
			t.Errorf("APIKey = %q, want %q", p.Provider.APIKey, "my-key")
		}
		if p.Provider.ClientID != "12345" {
			t.Errorf("ClientID = %q, want %q", p.Provider.ClientID, "12345")
		}
	})

	t.Run("literal values unchanged", func(t *testing.T) {
		p := &sitehost.Provider{Provider: &libdns_sitehost.Provider{
			APIKey:   "literal-key",
			ClientID: "12345",
		}}

		if err := p.Provision(caddy.Context{}); err != nil {
			t.Fatalf("Provision() unexpected error: %v", err)
		}
		if p.Provider.APIKey != "literal-key" {
			t.Errorf("APIKey = %q, want %q", p.Provider.APIKey, "literal-key")
		}
		if p.Provider.ClientID != "12345" {
			t.Errorf("ClientID = %q, want %q", p.Provider.ClientID, "12345")
		}
	})

	t.Run("unset env placeholder rejected", func(t *testing.T) {
		p := &sitehost.Provider{Provider: &libdns_sitehost.Provider{
			APIKey:   "{env.TEST_SH_UNSET_KEY}",
			ClientID: "12345",
		}}

		if err := p.Provision(caddy.Context{}); err == nil {
			t.Fatal("Provision() expected error for unset api_key env, got nil")
		}
	})

	t.Run("empty api_key rejected", func(t *testing.T) {
		p := &sitehost.Provider{Provider: &libdns_sitehost.Provider{
			APIKey:   "   ",
			ClientID: "12345",
		}}

		if err := p.Provision(caddy.Context{}); err == nil {
			t.Fatal("Provision() expected error for whitespace-only api_key, got nil")
		}
	})

	t.Run("empty client_id rejected", func(t *testing.T) {
		p := &sitehost.Provider{Provider: &libdns_sitehost.Provider{
			APIKey:   "literal-key",
			ClientID: "",
		}}

		if err := p.Provision(caddy.Context{}); err == nil {
			t.Fatal("Provision() expected error for missing client_id, got nil")
		}
	})
}
