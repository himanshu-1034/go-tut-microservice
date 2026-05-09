package application

import (
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/himanshu-1034/go-tut-microservice/internal/handler"
	"github.com/himanshu-1034/go-tut-microservice/repository/order"
)

func (app *App) loadRoutes() {
	router := chi.NewRouter()

	router.Use(middleware.Logger)

	router.Route("/orders", app.loadOrderRoutes)

	app.Router = router
}

func (app *App) loadOrderRoutes(router chi.Router) {
	orderHandler := &handler.Order{
		Repo: &order.RedisRepo{
			Client: app.rdb,
		},
	}

	router.Get("/", orderHandler.List)
	router.Get("/{id}", orderHandler.GetByID)
	router.Post("/", orderHandler.Create)
	router.Put("/{id}", orderHandler.UpdateByID)
	router.Delete("/{id}", orderHandler.DeleteByID)
}
