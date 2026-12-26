package config

import (
	"errors"
	"os"
)

type DBConfig struct {
	URL string
}

func LoadDBConfig() (DBConfig, error) {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return DBConfig{}, errors.New("DATABASE_URL is not set")
	}

	return DBConfig{URL: url}, nil
}
