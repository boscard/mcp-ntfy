package config

import (
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	t.Setenv("NTFY_BASE_URL", "")
	t.Setenv("NTFY_TOKEN", "")
	t.Setenv("NTFY_USERNAME", "")
	t.Setenv("NTFY_PASSWORD", "")
	t.Setenv("NTFY_DEFAULT_TOPIC", "")
	t.Setenv("NTFY_ALLOWED_TOPICS", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.BaseURL != DefaultBaseURL {
		t.Fatalf("BaseURL = %q, want %q", cfg.BaseURL, DefaultBaseURL)
	}
}

func TestLoadRejectsMixedAuth(t *testing.T) {
	t.Setenv("NTFY_TOKEN", "tk_test")
	t.Setenv("NTFY_USERNAME", "user")
	t.Setenv("NTFY_PASSWORD", "pass")

	if _, err := Load(); err == nil {
		t.Fatal("expected error for mixed auth")
	}
}

func TestLoadRejectsPartialBasicAuth(t *testing.T) {
	t.Setenv("NTFY_TOKEN", "")
	t.Setenv("NTFY_USERNAME", "user")
	t.Setenv("NTFY_PASSWORD", "")

	if _, err := Load(); err == nil {
		t.Fatal("expected error for partial basic auth")
	}
}

func TestAllowedTopics(t *testing.T) {
	t.Setenv("NTFY_TOKEN", "")
	t.Setenv("NTFY_USERNAME", "")
	t.Setenv("NTFY_PASSWORD", "")
	t.Setenv("NTFY_ALLOWED_TOPICS", "alerts, deploys")
	t.Setenv("NTFY_DEFAULT_TOPIC", "alerts")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := cfg.ValidateTopic("alerts"); err != nil {
		t.Fatalf("alerts should be allowed: %v", err)
	}
	if err := cfg.ValidateTopic("other"); err == nil {
		t.Fatal("other should be rejected")
	}
}

func TestResolveTopicDefault(t *testing.T) {
	cfg := &Config{DefaultTopic: "inbox"}
	got, err := cfg.ResolveTopic("")
	if err != nil {
		t.Fatalf("ResolveTopic: %v", err)
	}
	if got != "inbox" {
		t.Fatalf("got %q, want inbox", got)
	}
}

func TestResolveTopicRequired(t *testing.T) {
	cfg := &Config{}
	if _, err := cfg.ResolveTopic(""); err == nil {
		t.Fatal("expected error when topic and default missing")
	}
}

func TestValidateTopicInvalidChars(t *testing.T) {
	cfg := &Config{}
	if err := cfg.ValidateTopic("bad/topic"); err == nil {
		t.Fatal("expected invalid topic error")
	}
}
