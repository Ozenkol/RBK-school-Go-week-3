package auth

import (
	"testing"
)

func TestHashAndCheckPassword(t *testing.T) {
	password := "mysecretpassword"
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("failed to hash password: %v", err)
	}

	if hash == password {
		t.Errorf("hash should not be equal to password")
	}

	if !CheckPasswordHash(password, hash) {
		t.Errorf("password check failed for correct password")
	}

	if CheckPasswordHash("wrongpassword", hash) {
		t.Errorf("password check succeeded for wrong password")
	}
}

func TestJWT(t *testing.T) {
	userID := 123
	email := "test@example.com"
	role := "admin"

	token, err := GenerateToken(userID, email, role)
	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}

	claims, err := ValidateToken(token)
	if err != nil {
		t.Fatalf("failed to validate token: %v", err)
	}

	if claims.UserID != userID {
		t.Errorf("expected user ID %d, got %d", userID, claims.UserID)
	}
	if claims.Email != email {
		t.Errorf("expected email %s, got %s", email, claims.Email)
	}
	if claims.Role != role {
		t.Errorf("expected role %s, got %s", role, claims.Role)
	}
}
