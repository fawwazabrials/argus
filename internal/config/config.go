package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Postgres       PostgresConfig    `yaml:"postgres"`
	WorkerPool     WorkerPoolConfig  `yaml:"worker_pool"`
	CircuitBreaker CircuitBreakerConfig `yaml:"circuit_breaker"`
}

type PostgresConfig struct {
	DSN string `yaml:"dsn"`
}

type WorkerPoolConfig struct {
	General int `yaml:"general"`
	Browser int `yaml:"browser"`
}

type CircuitBreakerConfig struct {
	Threshold int `yaml:"threshold"`
}

// Load reads and parses the YAML config file at the given path.
func Load(path string) (*Config, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("opening config %q: %w", path, err)
	}
	defer f.Close()

	var cfg Config
	if err := yaml.NewDecoder(f).Decode(&cfg); err != nil {
		return nil, fmt.Errorf("decoding config %q: %w", path, err)
	}
	return &cfg, nil
}
