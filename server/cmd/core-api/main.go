package main

import (
	"server/internal/platform/config"
	"server/internal/platform/httpx"
	"server/internal/platform/logging"
)

func main() {
	conf, err := config.LoadConfig()
	if err != nil {
		panic(err)
	}
	//todo create handles from business logic

	logger := logging.InitLogger(conf.LogFile)

	err = httpx.RunWithGracefulShutdown(conf, logger, nil)
	if err != nil {
		logger.Error("Error:", err)
		return
	}
}
