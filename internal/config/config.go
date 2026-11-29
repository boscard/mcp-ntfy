package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// DefaultBaseURL is used when neither the config file nor NTFY_BASE_URL set a server.
const DefaultBaseURL = "https://ntfy.sh"

// Config holds the runtime settings the ntfy HTTP client and MCP tools use.
// Values come from defaults, then an optional YAML file, then environment variables.
type Config struct {
	BaseURL       string
	Token         string
	Username      string
	Password      string
	DefaultTopic  string
	AllowedTopics map[string]struct{} // nil means "any topic is allowed"

	// SourcePath is the YAML file that contributed settings, if any.
	// Empty means we only used defaults and/or environment variables.
	// Useful for logging at startup (never log secrets from the file).
	SourcePath string
}

// fileConfig mirrors the YAML document shape.
// We keep this separate from Config so YAML tags and list types do not leak
// into the rest of the program (AllowedTopics is a list in YAML, a set in Config).
type fileConfig struct {
	BaseURL       string   `yaml:"base_url"`
	Token         string   `yaml:"token"`
	Username      string   `yaml:"username"`
	Password      string   `yaml:"password"`
	DefaultTopic  string   `yaml:"default_topic"`
	AllowedTopics []string `yaml:"allowed_topics"`
}

// Load discovers a config file (if any) and loads settings.
// Search order is documented on FindDefaultConfigPath.
func Load() (*Config, error) {
	path, ok := FindDefaultConfigPath()
	if !ok {
		// No file found is fine: env vars and defaults are enough.
		return LoadFrom("")
	}
	return LoadFrom(path)
}

// LoadFrom loads configuration with explicit merge order:
//
//  1. built-in defaults
//  2. YAML file at path (skipped when path is empty)
//  3. environment variables (non-empty values always win)
//  4. validation
//
// If path is non-empty and the file does not exist, LoadFrom returns an error.
// That way an explicit --config pointing at a typo fails loudly.
func LoadFrom(path string) (*Config, error) {
	cfg := defaults()

	if path != "" {
		if err := applyFile(cfg, path); err != nil {
			return nil, err
		}
		cfg.SourcePath = path
	}

	if err := applyEnv(cfg); err != nil {
		return nil, err
	}

	if err := validate(cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

// defaults returns a Config with only built-in values filled in.
// Starting from a known baseline makes merge order easier to reason about.
func defaults() *Config {
	return &Config{
		BaseURL: DefaultBaseURL,
	}
}

// applyFile reads YAML from path and overlays non-empty fields onto cfg.
func applyFile(cfg *Config, path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read config file %q: %w", path, err)
	}

	var file fileConfig
	// yaml.v3 decodes into the struct using the yaml:"..." tags above.
	if err := yaml.Unmarshal(data, &file); err != nil {
		return fmt.Errorf("parse config file %q: %w", path, err)
	}

	// Only copy fields the file actually set. That lets a partial YAML file
	// (e.g. just default_topic) leave other defaults intact.
	if v := strings.TrimSpace(file.BaseURL); v != "" {
		cfg.BaseURL = strings.TrimRight(v, "/")
	}
	if v := strings.TrimSpace(file.Token); v != "" {
		cfg.Token = v
	}
	if v := strings.TrimSpace(file.Username); v != "" {
		cfg.Username = v
	}
	// Password may intentionally contain spaces; do not TrimSpace the value.
	if file.Password != "" {
		cfg.Password = file.Password
	}
	if v := strings.TrimSpace(file.DefaultTopic); v != "" {
		cfg.DefaultTopic = v
	}
	if len(file.AllowedTopics) > 0 {
		set, err := topicsToSet(file.AllowedTopics)
		if err != nil {
			return fmt.Errorf("config file allowed_topics: %w", err)
		}
		cfg.AllowedTopics = set
	}
	return nil
}

// applyEnv overlays environment variables onto cfg.
// A variable only wins when it is non-empty, so unset vars do not wipe file values.
func applyEnv(cfg *Config) error {
	if v := strings.TrimSpace(os.Getenv("NTFY_BASE_URL")); v != "" {
		cfg.BaseURL = strings.TrimRight(v, "/")
	}
	if v := strings.TrimSpace(os.Getenv("NTFY_TOKEN")); v != "" {
		cfg.Token = v
	}
	if v := strings.TrimSpace(os.Getenv("NTFY_USERNAME")); v != "" {
		cfg.Username = v
	}
	// Passwords may contain leading/trailing spaces; only skip when truly empty.
	if v := os.Getenv("NTFY_PASSWORD"); v != "" {
		cfg.Password = v
	}
	if v := strings.TrimSpace(os.Getenv("NTFY_DEFAULT_TOPIC")); v != "" {
		cfg.DefaultTopic = v
	}
	if v := strings.TrimSpace(os.Getenv("NTFY_ALLOWED_TOPICS")); v != "" {
		// CSV form matches how MCP clients often pass lists in env blocks.
		set, err := topicsToSet(strings.Split(v, ","))
		if err != nil {
			return fmt.Errorf("NTFY_ALLOWED_TOPICS: %w", err)
		}
		cfg.AllowedTopics = set
	}
	return nil
}

// validate enforces rules that must hold after the full merge.
func validate(cfg *Config) error {
	if strings.TrimSpace(cfg.BaseURL) == "" {
		return fmt.Errorf("base_url / NTFY_BASE_URL must not be empty")
	}
	if !strings.HasPrefix(cfg.BaseURL, "http://") && !strings.HasPrefix(cfg.BaseURL, "https://") {
		return fmt.Errorf("base_url / NTFY_BASE_URL must start with http:// or https://")
	}
	// Token and basic auth are two different mechanisms; mixing them is ambiguous.
	if cfg.Token != "" && (cfg.Username != "" || cfg.Password != "") {
		return fmt.Errorf("set either token (NTFY_TOKEN) or username/password, not both")
	}
	if (cfg.Username == "") != (cfg.Password == "") {
		return fmt.Errorf("username and password must be set together")
	}
	if cfg.AllowedTopics != nil && len(cfg.AllowedTopics) == 0 {
		return fmt.Errorf("allowed_topics / NTFY_ALLOWED_TOPICS is set but contains no topics")
	}
	if cfg.DefaultTopic != "" {
		if err := cfg.ValidateTopic(cfg.DefaultTopic); err != nil {
			return fmt.Errorf("default_topic: %w", err)
		}
	}
	return nil
}

// FindDefaultConfigPath returns the first existing candidate config file.
//
// Order (first hit wins):
//  1. NTFY_CONFIG env (explicit path without needing a CLI flag)
//  2. ./mcp-ntfy.yaml
//  3. ./mcp-ntfy.yml
//  4. $XDG_CONFIG_HOME/mcp-ntfy/config.yaml (or ~/.config/... when XDG is unset)
//
// The bool is false when nothing exists; callers should then use env/defaults only.
func FindDefaultConfigPath() (string, bool) {
	for _, path := range defaultSearchPaths() {
		if path == "" {
			continue
		}
		info, err := os.Stat(path)
		if err != nil || info.IsDir() {
			continue
		}
		return path, true
	}
	return "", false
}

// defaultSearchPaths builds the discovery list. Kept as a function so tests can
// reason about the same order the production code uses.
func defaultSearchPaths() []string {
	var paths []string

	if v := strings.TrimSpace(os.Getenv("NTFY_CONFIG")); v != "" {
		paths = append(paths, v)
	}

	paths = append(paths, "mcp-ntfy.yaml", "mcp-ntfy.yml")

	configHome := strings.TrimSpace(os.Getenv("XDG_CONFIG_HOME"))
	if configHome == "" {
		// XDG Base Directory Spec: default config home is $HOME/.config
		if home, err := os.UserHomeDir(); err == nil {
			configHome = filepath.Join(home, ".config")
		}
	}
	if configHome != "" {
		paths = append(paths, filepath.Join(configHome, "mcp-ntfy", "config.yaml"))
	}

	return paths
}

// topicsToSet turns a list of topic names into a set for O(1) allowlist checks.
// Empty strings after trimming are skipped; an all-empty list is an error.
func topicsToSet(topics []string) (map[string]struct{}, error) {
	set := make(map[string]struct{})
	for _, t := range topics {
		t = strings.TrimSpace(t)
		if t == "" {
			continue
		}
		set[t] = struct{}{}
	}
	if len(set) == 0 {
		return nil, fmt.Errorf("no topics provided")
	}
	return set, nil
}

// ValidateTopic checks topic name rules and the optional allowlist.
func (c *Config) ValidateTopic(topic string) error {
	topic = strings.TrimSpace(topic)
	if topic == "" {
		return fmt.Errorf("topic must not be empty")
	}
	// Topics become URL path segments; these characters would break the path or query.
	if strings.ContainsAny(topic, "/?#") {
		return fmt.Errorf("topic %q contains invalid characters", topic)
	}
	if c.AllowedTopics != nil {
		if _, ok := c.AllowedTopics[topic]; !ok {
			return fmt.Errorf("topic %q is not in allowed_topics", topic)
		}
	}
	return nil
}

// ResolveTopic returns topic or the configured default, then validates it.
func (c *Config) ResolveTopic(topic string) (string, error) {
	topic = strings.TrimSpace(topic)
	if topic == "" {
		topic = c.DefaultTopic
	}
	if topic == "" {
		return "", fmt.Errorf("topic is required (set argument or default_topic / NTFY_DEFAULT_TOPIC)")
	}
	if err := c.ValidateTopic(topic); err != nil {
		return "", err
	}
	return topic, nil
}
