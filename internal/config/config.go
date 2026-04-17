package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Service   ServiceConfig   `yaml:"service"`
	Database  DatabaseConfig  `yaml:"database"`
	Auth      AuthConfig      `yaml:"auth"`
	Security  SecurityConfig  `yaml:"security"`
}

type ServiceConfig struct {
	Name    string `yaml:"name"`
	Domain  string `yaml:"domain"`
	BaseURL string `yaml:"base_url"`
}

type DatabaseConfig struct {
	Path string `yaml:"path"`
}

type AuthConfig struct {
	APIKeys []string `yaml:"api_keys"`
}

type SecurityConfig struct {
	RateLimitPerMin int      `yaml:"rate_limit_per_min"`
	MaxURLLength    int      `yaml:"max_url_length"`
	AllowedProtocols []string `yaml:"allowed_protocols"`
	ReservedPaths   []string `yaml:"reserved_paths"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func (c *Config) validate() error {
	if c.Service.BaseURL == "" {
		c.Service.BaseURL = "http://localhost:8080"
	}
	if c.Security.RateLimitPerMin == 0 {
		c.Security.RateLimitPerMin = 60
	}
	if c.Security.MaxURLLength == 0 {
		c.Security.MaxURLLength = 2048
	}
	if len(c.Security.AllowedProtocols) == 0 {
		c.Security.AllowedProtocols = []string{"http", "https"}
	}
	if len(c.Security.ReservedPaths) == 0 {
		c.Security.ReservedPaths = []string{"up", "api", "health", "admin", "config", "static", "metrics"}
	}
	return nil
}

func (c *Config) IsReservedPath(path string) bool {
	for _, reserved := range c.Security.ReservedPaths {
		if path == reserved {
			return true
		}
	}
	return false
}

func (c *Config) IsValidProtocol(protocol string) bool {
	for _, allowed := range c.Security.AllowedProtocols {
		if protocol == allowed {
			return true
		}
	}
	return false
}
