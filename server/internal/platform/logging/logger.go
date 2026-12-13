package logging

import (
	"log/slog"
	"os"
)

func InitLogger(logFile *os.File) {
	logger := slog.New(slog.NewTextHandler(logFile, nil))
	slog.SetDefault(logger)
}
