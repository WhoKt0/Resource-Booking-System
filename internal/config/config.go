package config

import (
	"errors"
	"os"
)

type Config struct{ DatabaseURL, Address string }

func Load() (Config, error) {
	c := Config{DatabaseURL: os.Getenv("DATABASE_URL"), Address: os.Getenv("HTTP_ADDR")}
	if c.DatabaseURL == "" {
		return c, errors.New("DATABASE_URL is required")
	}
	if c.Address == "" {
		c.Address = "127.0.0.1:8080"
	}
	return c, nil
}
