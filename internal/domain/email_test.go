package domain

import (
	"errors"
	"strings"
	"testing"
)

func TestParseEmail(t *testing.T) {
	t.Parallel()

	t.Run("normalizes", func(t *testing.T) {
		t.Parallel()
		e, err := ParseEmail("  Test@Example.COM  ")
		if err != nil {
			t.Fatal(err)
		}
		if got := e.String(); got != "test@example.com" {
			t.Fatalf("got %q", got)
		}
	})

	t.Run("valid addresses", func(t *testing.T) {
		t.Parallel()
		vals := []string{
			"a@b.co",
			"user.name+tag@sub.example.com",
		}
		for _, raw := range vals {
			raw := raw
			t.Run(raw, func(t *testing.T) {
				t.Parallel()
				e, err := ParseEmail(raw)
				if err != nil {
					t.Fatal(err)
				}
				if e.String() != strings.ToLower(strings.TrimSpace(raw)) {
					t.Fatalf("round-trip: %q -> %q", raw, e.String())
				}
			})
		}
	})
}

func TestParseEmail_Invalid(t *testing.T) {
	t.Parallel()

	cases := []string{
		"",
		"not-email",
		"a@",
		"@b.co",
	}
	for _, raw := range cases {
		t.Run(raw, func(t *testing.T) {
			t.Parallel()
			if _, err := ParseEmail(raw); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func TestParseEmail_ErrIsInvalid(t *testing.T) {
	t.Parallel()
	_, err := ParseEmail("")
	if !errors.Is(err, ErrInvalidEmail) {
		t.Fatalf("want ErrInvalidEmail, got %v", err)
	}
}
