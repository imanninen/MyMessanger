package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"server/internal/auth"
	"server/internal/auth/storage"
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

	authConf, err := auth.LoadConfig()
	if err != nil {
		slog.Error("load auth config", "err", err)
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

	store := storage.NewStore(pool)
	svc, err := auth.NewService(store, authConf)
	if err != nil {
		slog.Error("create auth service", "err", err)
		os.Exit(1)
	}
	handlers := auth.NewHandler(svc).GetHandlers()

	err = httpx.RunWithGracefulShutdown(conf, handlers)
	if err != nil {
		slog.Error("server stopped", "err", err)
		return
	}
}
