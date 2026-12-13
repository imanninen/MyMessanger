package logging

import (
	"log/slog"
	"os"
)

func InitLogger(logFile *os.File) *slog.Logger {
	logger := slog.New(slog.NewTextHandler(logFile, nil))
	slog.SetDefault(logger)
	return logger
}
