package domain

import (
	"net/mail"
	"strings"
)

// Email is a normalized value object (trim, lower case).
type Email struct {
	v string
}

// ParseEmail normalizes input (trim, lower case) and validates with net/mail.ParseAddress
// so local part, domain, and common edge cases stay consistent with Go’s mail parser.
func ParseEmail(raw string) (Email, error) {
	s := strings.TrimSpace(strings.ToLower(raw))
	if s == "" {
		return Email{}, ErrInvalidEmail
	}
	addr, err := mail.ParseAddress(s)
	if err != nil {
		return Email{}, ErrInvalidEmail
	}
	at := strings.LastIndex(addr.Address, "@")
	if at <= 0 || at == len(addr.Address)-1 {
		return Email{}, ErrInvalidEmail
	}
	local := addr.Address[:at]
	domain := addr.Address[at+1:]
	if local == "" || domain == "" {
		return Email{}, ErrInvalidEmail
	}
	return Email{v: addr.Address}, nil
}

func (e Email) String() string {
	return e.v
}
