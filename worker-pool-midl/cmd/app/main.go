package main

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/kilia/worker-pool-middle/internal/config"
	"github.com/kilia/worker-pool-middle/internal/wp"
)

func main() {
	cfg := confing.New(3,10,16)
	pool := wp.NewPool(cfg)

	consumerDone := make(chan struct{})
	go func() {
		defer close(consumerDone)

		for err := range pool.Errors(){
			var pe *wp.PanicError
			switch {
			case errors.As(err, &pe):
				slog.Error("panic", "recovered", pe.Recovered)
			case errors.Is(err, context.Canceled):

				
				slog.Warn("canceled", "err", err)
			default:
				slog.Error("crush", "err", err)	
			}
		}
	}()

	submit := func(ctx context.Context, fn func(context.Context) error) {
		if err := pool.Submit(ctx, fn); err != nil {
			slog.Error("submit is not completed", "err", err)
		}
	}

	submit(context.Background(), func(_ context.Context) error {
		slog.Info("Hello from task")
		return nil
	})

	submit(context.Background(), func(_ context.Context)error {
		panic("Random panic")
	})

	tasksCtx, cancel := context.WithTimeout(context.Background(), 50 * time.Millisecond)
	defer cancel()

	submit(tasksCtx, func(ctx context.Context) error {
		select {
		case <-time.After(time.Second):
			return wp.ErrNilTask
		case <-ctx.Done():
			return ctx.Err()
		}
	})

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 2 * time.Second)
	defer shutdownCancel()

	if err := pool.Shutdown(shutdownCtx); err != nil {
		slog.Error("shutdown err", "err", err)
	}
	pool.CloseErrs()
	<-consumerDone

	slog.Info("Done", "dropped erorrs", pool.DroppedErrors())
}