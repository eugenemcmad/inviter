package api

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"inviter/internal/domain"
)

type stubSvc struct {
	err error
}

func (s *stubSvc) Register(ctx context.Context, code string, email domain.Email) error {
	return s.err
}

func newRegisterRouter(h *Handler) http.Handler {
	mux := chi.NewRouter()
	mux.Post("/api/v1/invitations/{code}", h.Register)
	return mux
}

func postInvitation(t *testing.T, r http.Handler, path, contentType, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	return rr
}

// Register: Content-Type gate, JSON parsing, domain errors → HTTP status, empty body on 200, max body size.
func TestHandler_Register(t *testing.T) {
	t.Parallel()

	t.Run("content type", func(t *testing.T) {
		cases := []struct {
			name        string
			contentType string
			wantStatus  int
		}{
			{"missing header", "", http.StatusUnsupportedMediaType},
			{"text plain", "text/plain", http.StatusUnsupportedMediaType},
			{"application json", "application/json", http.StatusOK},
			{"json with charset", "application/json; charset=utf-8", http.StatusOK},
		}
		body := `{"Email":"a@b.co"}`
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				h := &Handler{Svc: &stubSvc{}}
				r := newRegisterRouter(h)
				rr := postInvitation(t, r, "/api/v1/invitations/twitter-reg1", tc.contentType, body)
				if rr.Code != tc.wantStatus {
					t.Fatalf("status: got %d want %d", rr.Code, tc.wantStatus)
				}
			})
		}
	})

	t.Run("request body", func(t *testing.T) {
		ct := "application/json"

		cases := []struct {
			name       string
			body       string
			wantStatus int
		}{
			{"invalid json", `{`, http.StatusBadRequest},
			{"empty body", ``, http.StatusBadRequest},
			{"missing Email key", `{}`, http.StatusBadRequest},
			{"wrong key email", `{"email":"a@b.co"}`, http.StatusBadRequest},
			{"invalid email string", `{"Email":"not-an-email"}`, http.StatusBadRequest},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				h := &Handler{Svc: &stubSvc{}}
				r := newRegisterRouter(h)
				rr := postInvitation(t, r, "/api/v1/invitations/twitter-reg1", ct, tc.body)
				if rr.Code != tc.wantStatus {
					t.Fatalf("got %d want %d", rr.Code, tc.wantStatus)
				}
			})
		}
	})

	t.Run("success and domain mapping", func(t *testing.T) {
		t.Parallel()

		cases := []struct {
			name       string
			svcErr     error
			wantStatus int
		}{
			{"ok", nil, http.StatusOK},
			{"not found", domain.ErrInvitationNotFound, http.StatusNotFound},
			{"limit", domain.ErrLimitReached, http.StatusGone},
			{"already registered", domain.ErrAlreadyRegistered, http.StatusConflict},
			{"internal", errOpaque, http.StatusInternalServerError},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				h := &Handler{Svc: &stubSvc{err: tc.svcErr}}
				r := newRegisterRouter(h)
				rr := postInvitation(t, r, "/api/v1/invitations/code-x", "application/json", `{"Email":"user@example.com"}`)
				if rr.Code != tc.wantStatus {
					t.Fatalf("got %d want %d body=%q", rr.Code, tc.wantStatus, rr.Body.String())
				}
			})
		}
	})

	t.Run("extra json keys ignored", func(t *testing.T) {
		t.Parallel()
		h := &Handler{Svc: &stubSvc{}}
		r := newRegisterRouter(h)
		rr := postInvitation(t, r, "/api/v1/invitations/twitter-reg1", "application/json",
			`{"Email":"a@b.co","noise":true,"nested":{"x":1}}`)
		if rr.Code != http.StatusOK {
			t.Fatalf("got %d", rr.Code)
		}
	})

	t.Run("path code url encoded", func(t *testing.T) {
		t.Parallel()
		h := &Handler{Svc: &stubSvc{}}
		r := newRegisterRouter(h)
		// chi decodes route params; hyphenated code must still work
		rr := postInvitation(t, r, "/api/v1/invitations/telegram-test", "application/json", `{"Email":"a@b.co"}`)
		if rr.Code != http.StatusOK {
			t.Fatalf("got %d", rr.Code)
		}
	})

	t.Run("response body empty on success", func(t *testing.T) {
		t.Parallel()
		h := &Handler{Svc: &stubSvc{}}
		r := newRegisterRouter(h)
		rr := postInvitation(t, r, "/api/v1/invitations/twitter-reg1", "application/json", `{"Email":"a@b.co"}`)
		if rr.Body.Len() != 0 {
			t.Fatalf("expected empty body, got %q", rr.Body.String())
		}
		if rr.Code != http.StatusOK {
			t.Fatalf("status %d", rr.Code)
		}
		cl := rr.Header().Get("Content-Length")
		if cl != "" && cl != "0" {
			t.Fatalf("empty 200 response: Content-Length should be absent or 0, got %q", cl)
		}
	})

	t.Run("max body size", func(t *testing.T) {
		t.Parallel()
		h := &Handler{Svc: &stubSvc{}}
		r := newRegisterRouter(h)
		large := bytes.Repeat([]byte("x"), maxBodyBytes+1)
		payload := append([]byte(`{"Email":"`), large...)
		payload = append(payload, []byte(`@x.co"}`)...)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/invitations/c", bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		rr := httptest.NewRecorder()
		r.ServeHTTP(rr, req)
		if rr.Code != http.StatusBadRequest {
			t.Fatalf("got %d want 400 (too large)", rr.Code)
		}
	})
}

// errOpaque simulates non-domain failure (e.g. Mongo).
var errOpaque = &opaqueError{"upstream"}

type opaqueError struct{ msg string }

func (e *opaqueError) Error() string { return e.msg }

func TestHandler_Register_readBodyError(t *testing.T) {
	t.Parallel()
	h := &Handler{Svc: &stubSvc{}}
	r := newRegisterRouter(h)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/invitations/x", errReader{})
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("got %d", rr.Code)
	}
}

type errReader struct{}

func (errReader) Read(p []byte) (n int, err error) { return 0, io.ErrUnexpectedEOF }
