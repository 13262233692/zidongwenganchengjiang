package config

import (
	"net/url"
	"testing"
)

func TestBuildDSN_WithSpecialCharsPassword(t *testing.T) {
	tests := []struct {
		name     string
		cfg      PolarDBConfig
		wantUser string
		wantPass string
	}{
		{
			name: "password with @ symbol",
			cfg: PolarDBConfig{
				Host:     "polardb.example.com",
				Port:     5432,
				User:     "admin",
				Password: "p@ss:w/rd%123",
				Database: "appdb",
			},
			wantUser: "admin",
			wantPass: "p@ss:w/rd%123",
		},
		{
			name: "password with space and quotes",
			cfg: PolarDBConfig{
				Host:     "polardb.example.com",
				Port:     5432,
				User:     "user",
				Password: `pass "word" with space`,
				Database: "db",
			},
			wantUser: "user",
			wantPass: `pass "word" with space`,
		},
		{
			name: "password with yaml escapable chars",
			cfg: PolarDBConfig{
				Host:     "polardb.example.com",
				Port:     5432,
				User:     "archiver",
				Password: "p\\ass\tword\n123",
				Database: "metrics",
			},
			wantUser: "archiver",
			wantPass: "p\\ass\tword\n123",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dsn, err := tt.cfg.BuildDSN()
			if err != nil {
				t.Fatalf("BuildDSN() error = %v", err)
			}

			parsed, err := url.Parse(dsn)
			if err != nil {
				t.Fatalf("Parse DSN error = %v, dsn=%s", err, dsn)
			}

			if parsed.User.Username() != tt.wantUser {
				t.Errorf("user = %q, want %q", parsed.User.Username(), tt.wantUser)
			}

			decodedPass, _ := parsed.User.Password()
			if decodedPass != tt.wantPass {
				t.Errorf("password = %q, want %q", decodedPass, tt.wantPass)
			}
		})
	}
}

func TestBuildDSN_DSNOverride(t *testing.T) {
	rawDSN := "postgres://u:p@h:5432/db"
	cfg := PolarDBConfig{DSN: rawDSN}
	dsn, err := cfg.BuildDSN()
	if err != nil {
		t.Fatalf("BuildDSN() error = %v", err)
	}
	if dsn != rawDSN {
		t.Errorf("DSN override failed: got %q, want %q", dsn, rawDSN)
	}
}
