package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/kilia/http-example/internal/logger"
	"github.com/kilia/http-example/internal/server"
	"github.com/kilia/http-example/internal/settings"
	"github.com/kilia/http-example/internal/storage"
)

type Server interface {
	Start(chan<- error)
	Stop(context.Context) error
}

type Application struct {
	settings *settings.Settings
	logger   *slog.Logger
	server   Server
	db       *storage.Db
}

func New(env string) (*Application, error) {
	log := logger.New(env)
	set, err := settings.Load(env)
	if err != nil {
		return nil, err
	}

	db, err := storage.NewPg(set)
	if err != nil {
		return nil, err
	}

	server := server.NewServer(set, log)

	return &Application{
		settings: set,
		server:   server,
		db:       db,
		logger:   log,
	}, nil
}

func (a *Application) Run() (err error) {
	defer func() {
		err = errors.Join(err, a.db.Stop())
	}()

	chErr := make(chan error, 1)
	go a.server.Start(chErr)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	if err = a.await(chErr, quit); err != nil {
		return
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		time.Duration(a.settings.Server.ShutdownTimeoutSecond)*time.Second,
	)
	defer cancel()

	err = errors.Join(err, a.server.Stop(ctx))
	return
}

func (a *Application) await(chErr <-chan error, quit <-chan os.Signal) error {
	select {
	case err := <-chErr:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	case sig := <-quit:
		fmt.Println("server reseived signal", sig)
		return nil
	}
}
