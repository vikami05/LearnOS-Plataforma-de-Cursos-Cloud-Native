package security

import (
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestPasswordManagerHashAndCompare(t *testing.T) {
	t.Parallel()

	manager := NewPasswordManager(bcrypt.DefaultCost)

	hash, err := manager.Hash("password123")
	if err != nil {
		t.Fatalf("Hash() error = %v", err)
	}
	if hash == "" {
		t.Fatal("Hash() returned empty hash")
	}
	if hash == "password123" {
		t.Fatal("Hash() returned plaintext")
	}
	if err := manager.Compare(hash, "password123"); err != nil {
		t.Fatalf("Compare() error = %v", err)
	}
	if err := manager.Compare(hash, "wrong-password"); err == nil {
		t.Fatal("Compare() accepted wrong password")
	}
}
