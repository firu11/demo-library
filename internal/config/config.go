package config

import (
	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	Production  bool   `envconfig:"PRODUCTION"`
	Address     string `envconfig:"HTTP_ADDR" default:":8080"`
	DatabaseURL string `envconfig:"DATABASE_URL" required:"true"`
}

// Load reads the configuration from environment variables.
func Load() (Config, error) {
	var cfg Config
	err := envconfig.Process("", &cfg)
	return cfg, err
}
