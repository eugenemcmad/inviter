package api

import (
	"context"
	"net/http"
	"time"
)

// Pinger is the readiness dependency (e.g. Mongo connectivity). Implemented by the DB adapter.
type Pinger interface {
	Ping(ctx context.Context) error
}

// HealthLive responds with 200 when the HTTP server process is up (liveness).
func HealthLive(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}

// HealthReady responds with 200 when dependencies (e.g. MongoDB) are reachable, else 503.
func HealthReady(pinger Pinger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := pinger.Ping(ctx); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
	}
}
