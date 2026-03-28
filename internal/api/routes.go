package api

import (
	"github.com/go-chi/chi/v5"
)

// RegisterRoutes attaches health, Swagger, and POST registration. pinger is only for GET /ready
// so routes do not depend on a concrete Mongo type (dependency inversion).
func RegisterRoutes(r chi.Router, h *Handler, pinger Pinger) {
	r.Get("/health", HealthLive)
	r.Get("/ready", HealthReady(pinger))
	registerSwagger(r)
	r.Post("/api/v1/invitations/{code}", h.Register)
}
