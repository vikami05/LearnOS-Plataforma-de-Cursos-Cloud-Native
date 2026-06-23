package services

import "testing"

func TestValidateAuthInput(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		email    string
		password string
		wantErr  bool
	}{
		{name: "valid", email: "user@example.com", password: "password123", wantErr: false},
		{name: "empty email", email: "", password: "password123", wantErr: true},
		{name: "empty password", email: "user@example.com", password: "", wantErr: true},
		{name: "short password", email: "user@example.com", password: "short", wantErr: true},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := validateAuthInput(tt.email, tt.password)
			if tt.wantErr && err == nil {
				t.Fatal("validateAuthInput() expected error")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("validateAuthInput() error = %v", err)
			}
		})
	}
}

func TestNormalizeEmail(t *testing.T) {
	t.Parallel()

	if got, want := normalizeEmail("  User@Example.com  "), "user@example.com"; got != want {
		t.Fatalf("normalizeEmail() = %q, want %q", got, want)
	}
}
