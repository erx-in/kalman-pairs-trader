package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Auth struct {
	KeyName   string `yaml:"key_name"`
	KeySecret string `yaml:"key_secret"`
}

type Config struct {
	Host       string `yaml:"host"`
	MaxSamples int32  `yaml:"max_samples"`
	Auth       Auth   `yaml:"auth"`
}

func LoadFile(path string) (Config, error) {
	var c Config
	b, err := os.ReadFile(path)
	if err != nil {
		return c, fmt.Errorf("reading config file %s: %w", path, err)
	}

	if err := yaml.Unmarshal(b, &c); err != nil {
		return c, fmt.Errorf("parsing config file %s: %w", path, err)
	}

	return c, nil
}

func Load(path ...string) (Config, error) {
	if len(path) > 0 {
		return LoadFile(path[0])
	}

	paths := []string{"config.local.yaml", "config.yaml"}
	var lastErr error

	for _, p := range paths {
		cfg, err := LoadFile(p)
		if err == nil {
			return cfg, nil
		}
		lastErr = err
	}

	return Config{}, fmt.Errorf("no valid configuration found, tried: %v (last error: %v)", paths, lastErr)
}
