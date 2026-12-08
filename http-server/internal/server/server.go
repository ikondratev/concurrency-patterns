package server

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/gorilla/mux"
	"github.com/kilia/http-example/internal/settings"
)

type HttpServer struct {
	engine 	 *http.Server
	logger 	 *slog.Logger
	settings *settings.Settings
}

func NewServer(s *settings.Settings, l *slog.Logger) *HttpServer {
	r := mux.NewRouter()
	r.HandleFunc("/ping", SystemHandler)

	return &HttpServer{
		engine: &http.Server {
			Addr: fmt.Sprintf("%v:%d", s.Server.Host, s.Server.Port),
			Handler: r,
		},
		logger:   l,
		settings: s,
	}
}

func (s *HttpServer) Start(chErr chan<- error) {
	defer func() {
		if r := recover(); r != nil {
			s.logger.Error("server error", "errs", r)			
			chErr <- &PanicError{Recovered: r, Stack: debug.Stack()}
		}
	}()

	s.logger.Info("http server started", "addr", s.engine.Addr, "env", s.settings.Env)
	chErr <- s.engine.ListenAndServe()
}

func (s *HttpServer) Stop(ctx context.Context) error {
	if err := s.engine.Shutdown(ctx); err != nil {
		s.logger.Error("server stopped with error", "errs", err)
		return fmt.Errorf("%w:%w", ErrStopServer, err)
	}

	s.logger.Info("server stopped gracefully")
	return nil
}
