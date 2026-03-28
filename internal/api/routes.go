package api

import (
	"github.com/go-chi/chi/v5"
)

// RegisterRoutes attaches HTTP routes (health, Swagger static UI, registration).
// pinger is used for GET /ready only (e.g. *repository.Mongo implements Pinger).
func RegisterRoutes(r chi.Router, h *Handler, pinger Pinger) {
	r.Get("/health", HealthLive)
	r.Get("/ready", HealthReady(pinger))
	registerSwagger(r)
	r.Post("/api/v1/invitations/{code}", h.Register)
}
