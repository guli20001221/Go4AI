package config

import "testing"

func TestApplyEnvOverrides_EmailConfig(t *testing.T) {
	t.Setenv("SMTP_EMAIL", "bot@example.com")
	t.Setenv("SMTP_AUTHCODE", "smtp-auth-code")

	cfg := &Config{
		EmailConfig: EmailConfig{
			Email:    "placeholder@example.com",
			Authcode: "placeholder-authcode",
		},
	}

	applyEnvOverrides(cfg)

	if cfg.Email != "bot@example.com" {
		t.Fatalf("expected email override, got %q", cfg.Email)
	}

	if cfg.Authcode != "smtp-auth-code" {
		t.Fatalf("expected authcode override, got %q", cfg.Authcode)
	}
}
