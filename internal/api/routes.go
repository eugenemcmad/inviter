package api

import (
	"github.com/go-chi/chi/v5"

	"inviter/internal/repository"
)

// RegisterRoutes attaches HTTP routes (health, Swagger static UI, registration).
func RegisterRoutes(r chi.Router, h *Handler, repo *repository.Mongo) {
	r.Get("/health", HealthLive)
	r.Get("/ready", HealthReady(repo))
	registerSwagger(r)
	r.Post("/api/v1/invitations/{code}", h.Register)
}
