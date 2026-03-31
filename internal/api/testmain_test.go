package api

import (
	"io"
	"log/slog"
	"testing"

	"go.uber.org/goleak"
)

func TestMain(m *testing.M) {
	// Quiet slog in api tests (handlers may log); use `go test ./internal/api -v` for verbose output.
	slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, nil)))
	// Keep goleak as the baseline suite guard; add synctest only in specific tests with complex
	// race/wait patterns where deterministic scheduling improves signal-to-noise.
	goleak.VerifyTestMain(m)
}
