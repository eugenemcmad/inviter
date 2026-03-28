package api

import "testing"

// parseEmailPayload accepts only capital "Email" (strict JSON contract for POST body).
func Test_parseEmailPayload(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		raw    string
		want   string
		wantOK bool
	}{
		{
			name:   "valid",
			raw:    `{"Email":"x@y.z"}`,
			want:   "x@y.z",
			wantOK: true,
		},
		{
			name:   "extra keys ignored",
			raw:    `{"Email":"a@b.co","foo":1,"bar":"baz"}`,
			want:   "a@b.co",
			wantOK: true,
		},
		{
			name:   "only lowercase email key rejected",
			raw:    `{"email":"a@b.co"}`,
			wantOK: false,
		},
		{
			name:   "missing Email",
			raw:    `{}`,
			wantOK: false,
		},
		{
			name:   "invalid json",
			raw:    `{`,
			wantOK: false,
		},
		{
			name:   "Email is number",
			raw:    `{"Email":1}`,
			wantOK: false,
		},
		{
			name:   "Email is null unmarshals to empty string",
			raw:    `{"Email":null}`,
			want:   "",
			wantOK: true, // encoding/json: null → ""
		},
		{
			name:   "empty string",
			raw:    `{"Email":""}`,
			want:   "",
			wantOK: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, ok := parseEmailPayload([]byte(tt.raw))
			if ok != tt.wantOK {
				t.Fatalf("ok: got %v want %v", ok, tt.wantOK)
			}
			if tt.wantOK && got != tt.want {
				t.Fatalf("email: got %q want %q", got, tt.want)
			}
		})
	}
}
