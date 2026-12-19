package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server struct {
		Port    string        `yaml:"port"`
		Timeout time.Duration `yaml:"timeout"`
	} `yaml:"server"`

	Cache struct {
		CacheCapacity int           `yaml:"default_cache_size"`
		ClearInterval time.Duration `yaml:"clear_ttl"`
		DefaultTTL    time.Duration `yaml:"default_ttl"`
		ShardCount    int           `yaml:"shard_count"`
	} `yaml:"cache"`
}

func (c *Config) Validate() error {
	if c.Cache.CacheCapacity <= 0 {
		return errors.New("default_cache_size must be positive")
	}

	if c.Cache.ClearInterval <= 0 {
		return errors.New("clear_ttl must be positive")
	}

	if c.Cache.DefaultTTL < 0 {
		return errors.New("default_ttl must be non-negative")
	}

	if c.Cache.ShardCount <= 0 {
		return errors.New("shard_count must be positive")
	}

	if c.Server.Timeout < 0 {
		return errors.New("timeout cant be negative")
	}

	if strings.TrimSpace(c.Server.Port) == "" {
		return  errors.New("port must be non empty")
	}
	return nil
}

func LoadConfig() (*Config, error) {
	data, err := os.ReadFile("cfg.yaml")

	if err != nil {
		return nil, err
	}

	var cfg Config
	err = yaml.Unmarshal(data, &cfg)

	if err != nil {
		return nil, err
	}

	if envPort, exists := os.LookupEnv("APP_PORT"); exists {
		cfg.Server.Port = envPort
	}

	if envTimeout, exists := os.LookupEnv("APP_TIMEOUT_MS"); exists {
		if val, err := strconv.Atoi(envTimeout); err == nil {
			cfg.Server.Timeout = time.Duration(val) * time.Millisecond
		} else {
			return nil, fmt.Errorf("invalid APP_TIMEOUT_MS: %w", err)
		}
	}

	if envCapacity, exists := os.LookupEnv("APP_CAPACITY"); exists {
		if val, err := strconv.Atoi(envCapacity); err == nil {
			cfg.Cache.CacheCapacity = val
		} else {
			return nil, fmt.Errorf("invalid APP_CAPACITY: %w", err)
		}
	}

	if envInterval, exists := os.LookupEnv("APP_DEFAULT_TTL_MS"); exists {
		if val, err := strconv.Atoi(envInterval); err == nil {
			cfg.Cache.DefaultTTL = time.Duration(val) * time.Millisecond
		} else {
			return nil, fmt.Errorf("invalid APP_DEFAULT_TTL_MS: %w", err)
		}
	}

	if envInterval, exists := os.LookupEnv("APP_CLEAR_INTERVAL_MS"); exists {
		if val, err := strconv.Atoi(envInterval); err == nil {
			cfg.Cache.ClearInterval = time.Duration(val) * time.Millisecond
		} else {
			return nil, fmt.Errorf("invalid APP_CLEAR_INTERVAL_MS: %w", err)
		}
	}

	if envShards, exists := os.LookupEnv("APP_SHARD_COUNT"); exists {
		if val, err := strconv.Atoi(envShards); err == nil {
			cfg.Cache.ShardCount = val
		} else {
			return nil, fmt.Errorf("invalid APP_SHARD_COUNT: %w", err)
		}
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return &cfg, nil
}
