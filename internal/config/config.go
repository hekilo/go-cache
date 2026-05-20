package config

import "time"

type Config struct {
	Port          string
	CacheCapacity int
	ClearInterval time.Duration
}
