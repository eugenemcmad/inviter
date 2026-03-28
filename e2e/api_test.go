//go:build e2e

package e2e

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

func baseURL(t *testing.T) string {
	t.Helper()
	if suiteBaseURL == "" {
		t.Fatal("e2e suite: suiteBaseURL not set")
	}
	return suiteBaseURL
}

func getPath(t *testing.T, base, path string) int {
	t.Helper()
	u := base + path
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("do: %v", err)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	return resp.StatusCode
}

func postInvitation(t *testing.T, base, code, contentType, body string) (int, []byte) {
	t.Helper()
	u := base + "/api/v1/invitations/" + url.PathEscape(code)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, strings.NewReader(body))
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("do: %v", err)
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return resp.StatusCode, b
}

func TestE2E_Health(t *testing.T) {
	base := baseURL(t)
	st := getPath(t, base, "/health")
	if st != http.StatusOK {
		t.Fatalf("GET /health: status %d", st)
	}
}

func TestE2E_Ready(t *testing.T) {
	base := baseURL(t)
	st := getPath(t, base, "/ready")
	if st != http.StatusOK {
		t.Fatalf("GET /ready: status %d", st)
	}
}

func TestE2E_RegisterOK(t *testing.T) {
	base := baseURL(t)
	email := fmt.Sprintf("e2e-ok-%d@example.com", time.Now().UnixNano())
	t.Logf("POST /invitations/twitter-reg1 register ok, email=%s", email)
	st, body := postInvitation(t, base, "twitter-reg1", "application/json",
		fmt.Sprintf(`{"Email":%q}`, email))
	if st != http.StatusOK {
		t.Fatalf("status %d, body %q", st, body)
	}
	if len(body) != 0 {
		t.Fatalf("want empty body, got %q", body)
	}
}

func TestE2E_DuplicateReturns409(t *testing.T) {
	base := baseURL(t)
	email := fmt.Sprintf("e2e-dup-%d@example.com", time.Now().UnixNano())
	t.Logf("duplicate -> 409: telegram-test, email=%s", email)
	payload := fmt.Sprintf(`{"Email":%q}`, email)
	st1, _ := postInvitation(t, base, "telegram-test", "application/json", payload)
	if st1 != http.StatusOK {
		t.Fatalf("first POST: status %d", st1)
	}
	st2, body := postInvitation(t, base, "telegram-test", "application/json", payload)
	if st2 != http.StatusConflict {
		t.Fatalf("second POST: status %d, body %q", st2, body)
	}
}

func TestE2E_LimitExhaustedReturns410(t *testing.T) {
	base := baseURL(t)
	if suiteLimitCode == "" {
		t.Fatal("suiteLimitCode not set")
	}
	t.Logf("limit -> 410: code=%s (maxUses=1)", suiteLimitCode)
	a := fmt.Sprintf("e2e-lim-a-%d@example.com", time.Now().UnixNano())
	b := fmt.Sprintf("e2e-lim-b-%d@example.com", time.Now().UnixNano())
	st1, body1 := postInvitation(t, base, suiteLimitCode, "application/json", fmt.Sprintf(`{"Email":%q}`, a))
	if st1 != http.StatusOK {
		t.Fatalf("first POST: status %d, body %q", st1, body1)
	}
	st2, body2 := postInvitation(t, base, suiteLimitCode, "application/json", fmt.Sprintf(`{"Email":%q}`, b))
	if st2 != http.StatusGone {
		t.Fatalf("second POST (limit): status %d, body %q", st2, body2)
	}
}

func TestE2E_UnknownCode404(t *testing.T) {
	base := baseURL(t)
	st, body := postInvitation(t, base, "no-such-invite-e2e", "application/json",
		`{"Email":"someone@example.com"}`)
	if st != http.StatusNotFound {
		t.Fatalf("status %d, body %q", st, body)
	}
}

func TestE2E_UnsupportedMediaType415(t *testing.T) {
	base := baseURL(t)
	st, body := postInvitation(t, base, "twitter-reg1", "text/plain", `{"Email":"a@b.c"}`)
	if st != http.StatusUnsupportedMediaType {
		t.Fatalf("status %d, body %q", st, body)
	}
}

func TestE2E_WrongJSONKey400(t *testing.T) {
	base := baseURL(t)
	st, body := postInvitation(t, base, "twitter-reg1", "application/json",
		`{"email":"wrong-key@example.com"}`)
	if st != http.StatusBadRequest {
		t.Fatalf("status %d, body %q", st, body)
	}
}

func TestE2E_InvalidEmail400(t *testing.T) {
	base := baseURL(t)
	st, body := postInvitation(t, base, "twitter-reg1", "application/json",
		`{"Email":"not-an-email"}`)
	if st != http.StatusBadRequest {
		t.Fatalf("status %d, body %q", st, body)
	}
}
