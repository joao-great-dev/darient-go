package server

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/tucredito/credit-service/internal/handler"
)

func NewRouter(
	health *handler.HealthHandler,
	clients *handler.ClientHandler,
	banks *handler.BankHandler,
	credits *handler.CreditHandler,
) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/health", health.Check)

	r.Route("/api/v1/clients", func(r chi.Router) {
		r.Post("/", clients.Create)
		r.Get("/", clients.List)
		r.Get("/{id}", clients.GetByID)
		r.Put("/{id}", clients.Update)
		r.Delete("/{id}", clients.Delete)
	})

	r.Route("/api/v1/banks", func(r chi.Router) {
		r.Post("/", banks.Create)
		r.Get("/", banks.List)
		r.Get("/{id}", banks.GetByID)
		r.Put("/{id}", banks.Update)
		r.Delete("/{id}", banks.Delete)
	})

	r.Route("/api/v1/credits", func(r chi.Router) {
		r.Post("/", credits.Create)
		r.Get("/", credits.List)
		r.Get("/by-client/{clientId}", credits.ListByClientID)
		r.Get("/{id}", credits.GetByID)
		r.Patch("/{id}/status", credits.UpdateStatus)
		r.Delete("/{id}", credits.Delete)
	})

	return r
}
