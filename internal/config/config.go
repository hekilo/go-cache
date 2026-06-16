package config

import (
	"os"
	"strconv"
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
		ClearInterval time.Duration `yaml:"default_ttl"`
		ShardCount    int           `yaml:"shard_count"`
	} `yaml:"cache"`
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
		}
	}

	if envCapacity, exists := os.LookupEnv("APP_CAPACITY"); exists {
		if val, err := strconv.Atoi(envCapacity); err == nil {
			cfg.Cache.CacheCapacity = val
		}
	}

	if envInterval, exists := os.LookupEnv("APP_CLEAR_INTERVAL_MS"); exists {
		if val, err := strconv.Atoi(envInterval); err == nil {
			cfg.Cache.ClearInterval = time.Duration(val) * time.Millisecond
		}
	}

	if envShards, exists := os.LookupEnv("APP_SHARD_COUNT"); exists {
		if val, err := strconv.Atoi(envShards); err == nil {
			cfg.Cache.ShardCount = val
		}
	}

	return &cfg, nil
}
