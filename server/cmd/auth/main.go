package main

import (
	"log/slog"
	"server/internal/platform/config"
	"server/internal/platform/httpx"
	"server/internal/platform/logging"
)

func main() {
	conf, err := config.LoadConfig()
	if err != nil {
		panic(err)
	}

	logging.InitLogger(conf.LogFile)

	err = httpx.RunWithGracefulShutdown(conf, nil)
	if err != nil {
		slog.Error("Error:", err)
		return
	}
}
