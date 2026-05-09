package application

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"
)

type App struct {
	Router http.Handler
	rdb    *redis.Client
	config Config
}

func New(config Config) *App {
	app := &App{
		rdb: redis.NewClient(&redis.Options{
			Addr: config.RedisAddress,
		}),
		config: config,
	}

	app.loadRoutes()

	return app
}

func (app *App) Start(ctx context.Context) error {
	server := &http.Server{
		Addr:    fmt.Sprintf(":%d", app.config.ServerPort),
		Handler: app.Router,
	}

	err := app.rdb.Ping(ctx).Err()

	if err != nil {
		return fmt.Errorf("app redis ping init error: %v... listen and serve won't happen", err.Error())
	}

	defer func() {
		err := app.rdb.Close()
		if err != nil {
			fmt.Println("app redis close error:", err.Error())
		}
	}()

	fmt.Println("app redis start success, starting server now - ")

	ch := make(chan error, 1)

	go func() {
		err = server.ListenAndServe()

		if err != nil {
			ch <- fmt.Errorf("app listen and server error: %v", err.Error())
		}

		close(ch)
	}()

	select {
	case err = <-ch:
		return err
	case <-ctx.Done():
		timeoutCtx, timeoutCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer timeoutCancel()

		return server.Shutdown(timeoutCtx)
	}

	return nil
}
