package config

import (
	"os"
	"path/filepath"
	"testing"
)

// clearConfigEnv resets every config-related variable so tests do not leak into each other.
// t.Setenv restores the previous values automatically when the test ends.
func clearConfigEnv(t *testing.T) {
	t.Helper()
	for _, key := range []string{
		"NTFY_BASE_URL",
		"NTFY_TOKEN",
		"NTFY_USERNAME",
		"NTFY_PASSWORD",
		"NTFY_DEFAULT_TOPIC",
		"NTFY_ALLOWED_TOPICS",
		"NTFY_CONFIG",
	} {
		t.Setenv(key, "")
	}
}

func TestLoadDefaults(t *testing.T) {
	clearConfigEnv(t)

	cfg, err := LoadFrom("")
	if err != nil {
		t.Fatalf("LoadFrom: %v", err)
	}
	if cfg.BaseURL != DefaultBaseURL {
		t.Fatalf("BaseURL = %q, want %q", cfg.BaseURL, DefaultBaseURL)
	}
	if cfg.SourcePath != "" {
		t.Fatalf("SourcePath = %q, want empty", cfg.SourcePath)
	}
}

func TestLoadFromYAMLFile(t *testing.T) {
	clearConfigEnv(t)

	// Write a temporary YAML file — the same shape users will put in ~/.config.
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	content := `
base_url: https://ntfy.example.com
token: tk_from_file
default_topic: alerts
allowed_topics:
  - alerts
  - deploys
`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	cfg, err := LoadFrom(path)
	if err != nil {
		t.Fatalf("LoadFrom: %v", err)
	}
	if cfg.SourcePath != path {
		t.Fatalf("SourcePath = %q, want %q", cfg.SourcePath, path)
	}
	if cfg.BaseURL != "https://ntfy.example.com" {
		t.Fatalf("BaseURL = %q", cfg.BaseURL)
	}
	if cfg.Token != "tk_from_file" {
		t.Fatalf("Token = %q", cfg.Token)
	}
	if cfg.DefaultTopic != "alerts" {
		t.Fatalf("DefaultTopic = %q", cfg.DefaultTopic)
	}
	if err := cfg.ValidateTopic("deploys"); err != nil {
		t.Fatalf("deploys should be allowed: %v", err)
	}
	if err := cfg.ValidateTopic("other"); err == nil {
		t.Fatal("other should be rejected by allowlist")
	}
}

func TestEnvOverridesFile(t *testing.T) {
	clearConfigEnv(t)

	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	content := `
base_url: https://from-file.example
token: tk_file
default_topic: file-topic
`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	// Env wins: this is the precedence rule documented in the README.
	t.Setenv("NTFY_BASE_URL", "https://from-env.example")
	t.Setenv("NTFY_DEFAULT_TOPIC", "env-topic")

	cfg, err := LoadFrom(path)
	if err != nil {
		t.Fatalf("LoadFrom: %v", err)
	}
	if cfg.BaseURL != "https://from-env.example" {
		t.Fatalf("BaseURL = %q, want env value", cfg.BaseURL)
	}
	if cfg.DefaultTopic != "env-topic" {
		t.Fatalf("DefaultTopic = %q, want env value", cfg.DefaultTopic)
	}
	// Token was only in the file and must survive when env does not set it.
	if cfg.Token != "tk_file" {
		t.Fatalf("Token = %q, want file value", cfg.Token)
	}
}

func TestLoadFromMissingExplicitPath(t *testing.T) {
	clearConfigEnv(t)

	// Explicit path must exist — a typo in --config should fail, not silently fall back.
	_, err := LoadFrom(filepath.Join(t.TempDir(), "does-not-exist.yaml"))
	if err == nil {
		t.Fatal("expected error for missing explicit config path")
	}
}

func TestFindDefaultConfigPathViaNTFYConfig(t *testing.T) {
	clearConfigEnv(t)

	dir := t.TempDir()
	path := filepath.Join(dir, "custom.yaml")
	if err := os.WriteFile(path, []byte("default_topic: x\n"), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	t.Setenv("NTFY_CONFIG", path)

	got, ok := FindDefaultConfigPath()
	if !ok {
		t.Fatal("expected to find NTFY_CONFIG path")
	}
	if got != path {
		t.Fatalf("got %q, want %q", got, path)
	}
}

func TestLoadDiscoversCwdYAML(t *testing.T) {
	clearConfigEnv(t)

	// Run discovery from a temp working directory that contains mcp-ntfy.yaml.
	dir := t.TempDir()
	path := filepath.Join(dir, "mcp-ntfy.yaml")
	if err := os.WriteFile(path, []byte("default_topic: cwd-topic\ntoken: tk_cwd\n"), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd: %v", err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("Chdir: %v", err)
	}
	t.Cleanup(func() { _ = os.Chdir(cwd) })

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.DefaultTopic != "cwd-topic" {
		t.Fatalf("DefaultTopic = %q", cfg.DefaultTopic)
	}
	if cfg.SourcePath != "mcp-ntfy.yaml" && cfg.SourcePath != path {
		// SourcePath is whatever FindDefaultConfigPath returned (relative name).
		t.Fatalf("SourcePath = %q", cfg.SourcePath)
	}
}

func TestLoadRejectsMixedAuth(t *testing.T) {
	clearConfigEnv(t)
	t.Setenv("NTFY_TOKEN", "tk_test")
	t.Setenv("NTFY_USERNAME", "user")
	t.Setenv("NTFY_PASSWORD", "pass")

	if _, err := LoadFrom(""); err == nil {
		t.Fatal("expected error for mixed auth")
	}
}

func TestLoadRejectsMixedAuthAcrossFileAndEnv(t *testing.T) {
	clearConfigEnv(t)

	// File sets token; env adds basic auth → still invalid after merge.
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte("token: tk_file\n"), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	t.Setenv("NTFY_USERNAME", "user")
	t.Setenv("NTFY_PASSWORD", "pass")

	if _, err := LoadFrom(path); err == nil {
		t.Fatal("expected mixed auth error after merge")
	}
}

func TestLoadRejectsPartialBasicAuth(t *testing.T) {
	clearConfigEnv(t)
	t.Setenv("NTFY_USERNAME", "user")

	if _, err := LoadFrom(""); err == nil {
		t.Fatal("expected error for partial basic auth")
	}
}

func TestAllowedTopicsFromEnv(t *testing.T) {
	clearConfigEnv(t)
	t.Setenv("NTFY_ALLOWED_TOPICS", "alerts, deploys")
	t.Setenv("NTFY_DEFAULT_TOPIC", "alerts")

	cfg, err := LoadFrom("")
	if err != nil {
		t.Fatalf("LoadFrom: %v", err)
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

func TestInvalidYAML(t *testing.T) {
	clearConfigEnv(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.yaml")
	if err := os.WriteFile(path, []byte(":\n  - broken\n"), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if _, err := LoadFrom(path); err == nil {
		t.Fatal("expected YAML parse error")
	}
}
