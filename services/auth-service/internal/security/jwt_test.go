package security

import (
	"strings"
	"testing"
	"time"

	"auth-service/internal/models"
)

func TestJWTManagerGenerateAndParseAccessToken(t *testing.T) {
	t.Parallel()

	manager := NewJWTManager(strings.Repeat("a", 32), 15*time.Minute, 30*time.Minute)
	user := models.User{ID: "user-123", Email: "user@example.com", Role: "student"}

	token, expiresAt, err := manager.GenerateAccessToken(user)
	if err != nil {
		t.Fatalf("GenerateAccessToken() error = %v", err)
	}
	if token == "" {
		t.Fatal("GenerateAccessToken() returned empty token")
	}
	if !expiresAt.After(time.Now().UTC()) {
		t.Fatal("GenerateAccessToken() returned expired time")
	}

	claims, err := manager.ParseAccessToken(token)
	if err != nil {
		t.Fatalf("ParseAccessToken() error = %v", err)
	}
	if claims.UserID != user.ID {
		t.Fatalf("claims.UserID = %q, want %q", claims.UserID, user.ID)
	}
	if claims.Email != user.Email {
		t.Fatalf("claims.Email = %q, want %q", claims.Email, user.Email)
	}
	if claims.Role != user.Role {
		t.Fatalf("claims.Role = %q, want %q", claims.Role, user.Role)
	}
	if claims.TokenType != accessTokenType {
		t.Fatalf("claims.TokenType = %q, want %q", claims.TokenType, accessTokenType)
	}
}

func TestJWTManagerGenerateRefreshToken(t *testing.T) {
	t.Parallel()

	manager := NewJWTManager(strings.Repeat("b", 32), 15*time.Minute, 30*time.Minute)

	plain, hash, expiresAt, err := manager.GenerateRefreshToken()
	if err != nil {
		t.Fatalf("GenerateRefreshToken() error = %v", err)
	}
	if plain == "" || hash == "" {
		t.Fatal("GenerateRefreshToken() returned empty values")
	}
	if got := HashToken(plain); got != hash {
		t.Fatalf("HashToken(plain) = %q, want %q", got, hash)
	}
	if len(hash) != 64 {
		t.Fatalf("hash length = %d, want 64", len(hash))
	}
	if !expiresAt.After(time.Now().UTC()) {
		t.Fatal("GenerateRefreshToken() returned expired time")
	}
}

func TestHashTokenIsDeterministic(t *testing.T) {
	t.Parallel()

	const token = "refresh-token"
	if got, want := HashToken(token), HashToken(token); got != want {
		t.Fatalf("HashToken() = %q, want %q", got, want)
	}
}
