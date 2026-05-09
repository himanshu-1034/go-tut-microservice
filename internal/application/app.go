package application

import (
	"context"
	"fmt"
	"net/http"
)

type App struct {
	Router http.Handler
}

func New() *App {
	return &App{
		Router: loadRoutes(),
	}
}

func (app *App) Start(ctx context.Context) error {
	server := &http.Server{
		Addr:    ":8080",
		Handler: app.Router,
	}

	err := server.ListenAndServe()

	if err != nil {
		return fmt.Errorf(err.Error())
	}

	return nil
}
