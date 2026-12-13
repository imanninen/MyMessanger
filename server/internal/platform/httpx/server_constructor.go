package httpx

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"server/internal/platform/config"
	"syscall"
	"time"
)

func constructNewServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:                         addr,
		Handler:                      handler,
		DisableGeneralOptionsHandler: false,
		TLSConfig:                    nil,
		ReadTimeout:                  10 * time.Second,
		ReadHeaderTimeout:            5 * time.Second,
		WriteTimeout:                 30 * time.Second,
		IdleTimeout:                  60 * time.Second,
		MaxHeaderBytes:               0,
		TLSNextProto:                 nil,
		ConnState:                    nil,
		ErrorLog:                     nil,
		BaseContext:                  nil,
		ConnContext:                  nil,
		HTTP2:                        nil,
		Protocols:                    nil,
	}
}

type HandlerWithApi struct {
	Handler http.Handler
	apiPath string
}

func RunWithGracefulShutdown(conf config.ServerConfig, logger *slog.Logger, handlersAndApi []HandlerWithApi) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	mux := http.NewServeMux()

	for _, handlerWithApi := range handlersAndApi {
		mux.Handle(handlerWithApi.apiPath, handlerWithApi.Handler)
	}

	server := constructNewServer(conf.HTTPAddr, mux)

	errChan := make(chan error, 1)

	go func() {
		logger.Info("starting server")
		errChan <- server.ListenAndServe()
	}()

	defer func(server *http.Server, ctx context.Context) {
		err := server.Shutdown(ctx)
		if err != nil {
			logger.Error("server shutdown error", err)
		}
	}(server, ctx)

	select {
	case err := <-errChan:
		{
			// maybe we can handle other types of errors without shotdown
			if err != nil && !errors.Is(err, http.ErrServerClosed) {
				return nil
			}
			logger.Error("server error", err)
			return err
		}
	case <-ctx.Done():
		{
			logger.Info("shutting down server")
			return nil
		}
	}

}
