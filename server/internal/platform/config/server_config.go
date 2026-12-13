package config

import (
	"os"
)

type ServerConfig struct {
	HTTPAddr    string
	LogFile     *os.File
	DatabaseURL string
}

func LoadConfig() (ServerConfig, error) {
	// todo: read env variables and mybe some config file
	databaseURL := os.Getenv("DATABASE_URL")
	httpAddr := os.Getenv("HTTP_ADDR")
	logFilePath := os.Getenv("LOG_FILE")
	logFile, err := os.OpenFile(logFilePath, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0644)

	if err != nil {
		return ServerConfig{}, err
	}

	return ServerConfig{
		HTTPAddr:    httpAddr,
		LogFile:     logFile,
		DatabaseURL: databaseURL,
	}, nil
}
