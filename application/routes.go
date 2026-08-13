package application

import (
	"gochi-microservices/handler"
	"gochi-microservices/repository/order"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func (a *App) loadRoutes() {
	router := chi.NewRouter()

	router.Use(middleware.Logger)

	router.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	router.Route("/orders", a.loadOrderRoutes)

	a.router = router
}

func (a *App) loadOrderRoutes(r chi.Router) {
	orderRepo := order.NewRedisRepo(a.rdb)
	orderHandler := handler.NewOrderHandler(orderRepo)

	r.Get("/", orderHandler.List)
	r.Post("/", orderHandler.Create)
	r.Get("/{id}", orderHandler.GetByID)
	r.Put("/{id}", orderHandler.UpdateByID)
	r.Delete("/{id}", orderHandler.DeleteByID)
}
