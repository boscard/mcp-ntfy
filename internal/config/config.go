package config

import (
	"fmt"
	"os"
	"strings"
)

const DefaultBaseURL = "https://ntfy.sh"

// Config holds runtime settings loaded from the environment.
type Config struct {
	BaseURL       string
	Token         string
	Username      string
	Password      string
	DefaultTopic  string
	AllowedTopics map[string]struct{}
}

// Load reads configuration from environment variables.
func Load() (*Config, error) {
	cfg := &Config{
		BaseURL:      strings.TrimRight(strings.TrimSpace(envOr("NTFY_BASE_URL", DefaultBaseURL)), "/"),
		Token:        strings.TrimSpace(os.Getenv("NTFY_TOKEN")),
		Username:     strings.TrimSpace(os.Getenv("NTFY_USERNAME")),
		Password:     os.Getenv("NTFY_PASSWORD"),
		DefaultTopic: strings.TrimSpace(os.Getenv("NTFY_DEFAULT_TOPIC")),
	}

	if cfg.BaseURL == "" {
		return nil, fmt.Errorf("NTFY_BASE_URL must not be empty")
	}
	if !strings.HasPrefix(cfg.BaseURL, "http://") && !strings.HasPrefix(cfg.BaseURL, "https://") {
		return nil, fmt.Errorf("NTFY_BASE_URL must start with http:// or https://")
	}
	if cfg.Token != "" && (cfg.Username != "" || cfg.Password != "") {
		return nil, fmt.Errorf("set either NTFY_TOKEN or NTFY_USERNAME/NTFY_PASSWORD, not both")
	}
	if (cfg.Username == "") != (cfg.Password == "") {
		return nil, fmt.Errorf("NTFY_USERNAME and NTFY_PASSWORD must be set together")
	}

	allowed := strings.TrimSpace(os.Getenv("NTFY_ALLOWED_TOPICS"))
	if allowed != "" {
		cfg.AllowedTopics = make(map[string]struct{})
		for _, t := range strings.Split(allowed, ",") {
			t = strings.TrimSpace(t)
			if t == "" {
				continue
			}
			cfg.AllowedTopics[t] = struct{}{}
		}
		if len(cfg.AllowedTopics) == 0 {
			return nil, fmt.Errorf("NTFY_ALLOWED_TOPICS is set but contains no topics")
		}
	}

	if cfg.DefaultTopic != "" {
		if err := cfg.ValidateTopic(cfg.DefaultTopic); err != nil {
			return nil, fmt.Errorf("NTFY_DEFAULT_TOPIC: %w", err)
		}
	}

	return cfg, nil
}

// ValidateTopic checks topic name rules and the optional allowlist.
func (c *Config) ValidateTopic(topic string) error {
	topic = strings.TrimSpace(topic)
	if topic == "" {
		return fmt.Errorf("topic must not be empty")
	}
	if strings.ContainsAny(topic, "/?#") {
		return fmt.Errorf("topic %q contains invalid characters", topic)
	}
	if c.AllowedTopics != nil {
		if _, ok := c.AllowedTopics[topic]; !ok {
			return fmt.Errorf("topic %q is not in NTFY_ALLOWED_TOPICS", topic)
		}
	}
	return nil
}

// ResolveTopic returns topic or the configured default.
func (c *Config) ResolveTopic(topic string) (string, error) {
	topic = strings.TrimSpace(topic)
	if topic == "" {
		topic = c.DefaultTopic
	}
	if topic == "" {
		return "", fmt.Errorf("topic is required (set argument or NTFY_DEFAULT_TOPIC)")
	}
	if err := c.ValidateTopic(topic); err != nil {
		return "", err
	}
	return topic, nil
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}
