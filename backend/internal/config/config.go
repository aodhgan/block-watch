package config

import (
	"fmt"
	"os"

	"github.com/aodhgan/block-watch-quality/internal/model"
	"gopkg.in/yaml.v3"
)

// Config is the root configuration structure.
type Config struct {
	Server     ServerConfig     `yaml:"server"`
	InfluxDB   InfluxDBConfig   `yaml:"influxdb"`
	Aggregator AggregatorConfig `yaml:"aggregator"`
	Providers  []model.ProviderConfig `yaml:"providers"`
}

type ServerConfig struct {
	Port int `yaml:"port"`
}

type InfluxDBConfig struct {
	URL    string `yaml:"url"`
	Token  string `yaml:"token"`
	Org    string `yaml:"org"`
	Bucket string `yaml:"bucket"`
}

type AggregatorConfig struct {
	BlockWindowMs int64 `yaml:"block_window_ms"`
}

// Load reads and parses the YAML config file at the given path.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config file: %w", err)
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parsing config file: %w", err)
	}
	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}
	return &cfg, nil
}

func (c *Config) validate() error {
	if len(c.Providers) == 0 {
		return fmt.Errorf("no providers configured")
	}
	for i, p := range c.Providers {
		if p.Name == "" {
			return fmt.Errorf("provider[%d]: name is required", i)
		}
		if p.URL == "" {
			return fmt.Errorf("provider[%d] %q: url is required", i, p.Name)
		}
	}
	if c.Server.Port == 0 {
		c.Server.Port = 8080
	}
	if c.Aggregator.BlockWindowMs == 0 {
		c.Aggregator.BlockWindowMs = 5000
	}
	if c.InfluxDB.URL == "" {
		return fmt.Errorf("influxdb.url is required")
	}
	if c.InfluxDB.Token == "" {
		return fmt.Errorf("influxdb.token is required")
	}
	return nil
}
