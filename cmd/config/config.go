package config

import (
	"encoding/json"
	"errors"
	"os"
	"time"
)

type Config struct {
	Env         string `json:"env"`
	HTTPAddr    string `json:"http_addr"`
	MetricsAddr string `json:"metrics_addr"`

	MongoURI string `json:"mongo_uri"`
	MongoDB  string `json:"mongo_db"`

	// Broker
	Broker    string `json:"broker"`
	RabbitURL string `json:"rabbit_url"`

	// CORS
	CORSAllowedOrigins []string `json:"cors_allowed_origins"`

	// Optional: read secrets.json if present
	secretsPath string
}

func Load() (*Config, error) {
	cfg := &Config{
		Env:         getenv("ENV", "dev"),
		HTTPAddr:    getenv("HTTP_ADDR", ":8080"),
		MetricsAddr: getenv("METRICS_ADDR", ":9090"),
		MongoURI:    getenv("MONGO_URI", "mongodb://localhost:27017"),
		MongoDB:     getenv("MONGO_DB", "app"),
		Broker:      getenv("BROKER", "rabbitmq"),
		RabbitURL:   getenv("RABBIT_URL", "amqp://guest:guest@localhost:5672/"),
		secretsPath: getenv("SECRETS_PATH", "secrets.json"),
	}
	_ = cfg.mergeSecretsIfExists()
	return cfg, nil
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func (c *Config) mergeSecretsIfExists() error {
	b, err := os.ReadFile(c.secretsPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	var s map[string]any
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	if v, ok := s["mongo_uri"].(string); ok {
		c.MongoURI = v
	}
	if v, ok := s["mongo_db"].(string); ok {
		c.MongoDB = v
	}
	if v, ok := s["rabbit_url"].(string); ok {
		c.RabbitURL = v
	}

	return nil
}

// Common timeouts
const (
	DefaultDBTimeout   = 5 * time.Second
	DefaultHTTPTimeout = 15 * time.Second
)
