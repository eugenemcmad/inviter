package api

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"net/url"

	"github.com/go-chi/chi/v5"

	"inviter/internal/domain"
	"inviter/internal/logging"
)

const maxBodyBytes = 1 << 20 // 1 MiB

// RegistrationService is the signup use case the handler calls (implemented by service.Registration).
type RegistrationService interface {
	Register(ctx context.Context, code string, email domain.Email) error
}

type Handler struct {
	Svc RegistrationService
}

// Register handles POST /api/v1/invitations/{code}.
// Expects Content-Type application/json and a JSON object with key "Email" only (capital E).
// On success and on client errors the response body is empty; only the status code carries meaning.
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	ct := r.Header.Get("Content-Type")
	mt, _, err := mime.ParseMediaType(ct)
	if err != nil || mt != "application/json" {
		w.WriteHeader(http.StatusUnsupportedMediaType)
		return
	}

	body := http.MaxBytesReader(w, r.Body, maxBodyBytes)
	raw, err := io.ReadAll(body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	rawEmail, ok := parseEmailPayload(raw)
	if !ok {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	email, err := domain.ParseEmail(rawEmail)
	if err != nil {
		w.WriteHeader(HTTPStatus(err))
		return
	}

	rawCode := chi.URLParam(r, "code")
	code, err := url.PathUnescape(rawCode)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	log := logging.FromContext(r.Context())
	err = h.Svc.Register(r.Context(), code, email)
	if err != nil {
		st := HTTPStatus(err)
		if st == http.StatusInternalServerError {
			log.Error("register failed", slog.String("invitation_code", code), slog.Any("err", err))
		}
		w.WriteHeader(st)
		return
	}
	log.Info("registration accepted", slog.String("invitation_code", code))
	w.WriteHeader(http.StatusOK)
}

// parseEmailPayload accepts only JSON with key "Email" (capital E). Extra keys ignored.
func parseEmailPayload(raw []byte) (string, bool) {
	var m map[string]json.RawMessage
	if err := json.Unmarshal(raw, &m); err != nil {
		return "", false
	}
	rawEmail, has := m["Email"]
	if !has {
		return "", false
	}
	var s string
	if err := json.Unmarshal(rawEmail, &s); err != nil {
		return "", false
	}
	return s, true
}
