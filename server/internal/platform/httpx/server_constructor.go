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

type HandlerWithApi struct {
	HandlerFunc http.HandlerFunc
	ApiPath     string
}

func RunWithGracefulShutdown(conf config.ServerConfig, handlersAndApi []HandlerWithApi) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	mux := http.NewServeMux()

	for _, handlerWithApi := range handlersAndApi {
		mux.Handle(handlerWithApi.ApiPath, handlerWithApi.HandlerFunc)
	}

	server := constructNewServer(conf.HTTPAddr, mux)

	errChan := make(chan error, 1)

	go func() {
		slog.Info("starting server")
		errChan <- server.ListenAndServe()
	}()

	defer func(server *http.Server, ctx context.Context) {
		// todo: shutdown WS here as well
		// todo: maybe move to dispose func
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		err := server.Shutdown(shutdownCtx)
		if err != nil {
			slog.Error("server shutdown error", "err", err)
		}
	}(server, ctx)

	select {
	case err := <-errChan:
		{
			// maybe we can handle other types of errors without shotdown
			if err != nil && errors.Is(err, http.ErrServerClosed) {
				return nil
			}
			slog.Error("server error", "err", err)
			return err
		}
	case <-ctx.Done():
		{
			slog.Info("shutting down server")
			return nil
		}
	}

}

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
