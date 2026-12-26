package main

import (
	"context"
	"log/slog"
	"os"
	"server/internal/auth/storage"
	"time"

	"server/internal/auth"
	"server/internal/platform/config"
	"server/internal/platform/httpx"
	"server/internal/platform/logging"
	"server/internal/platform/postgresx"
)

func main() {
	conf, err := config.LoadConfig()
	if err != nil {
		panic(err)
	}

	logging.InitLogger(conf.LogFile)

	dbConf, err := config.LoadDBConfig()
	if err != nil {
		slog.Error("load db config", "err", err)
		os.Exit(1)
	}

	connectCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	pool, err := postgresx.NewPool(connectCtx, dbConf.URL)
	cancel()
	if err != nil {
		slog.Error("connect to database", "err", err)
		os.Exit(1)
	}
	defer pool.Close()
	slog.Info("connected to database")

	// TODO: pass store to the auth service once it exists
	_ = storage.NewStore(pool)

	handlers := auth.GetHandlers()

	err = httpx.RunWithGracefulShutdown(conf, handlers)
	if err != nil {
		slog.Error("server stopped", "err", err)
		return
	}
}
