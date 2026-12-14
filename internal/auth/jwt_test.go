package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func TestGenerateAccessToken_Success(t *testing.T) {
	userId := uuid.New()
	secret := []byte("this-is-a-strong-test-secret")
	ttl := 15 * time.Minute

	tokenString, err := GenerateAccessToken(userId, secret, ttl)
	if err != nil {
		t.Fatalf("failed to generate access token: %v", err)
	}

	if tokenString == "" {
		t.Fatal("expected token, got empty string")
	}

	token, err := jwt.ParseWithClaims(
		tokenString,
		&jwt.RegisteredClaims{},
		func(token *jwt.Token) (interface{}, error) {
			return secret, nil
		},
	)
	if err != nil {
		t.Fatalf("failed to parse token: %v", err)
	}

	if !token.Valid {
		t.Fatal("expected valid token")
	}

	claims, ok := token.Claims.(*jwt.RegisteredClaims)
	if !ok {
		t.Fatal("expected RegisteredClaims")
	}

	if claims.Subject != userId.String() {
		t.Errorf("expected subject %q, got %q", userId.String(), claims.Subject)
	}

	if claims.IssuedAt == nil {
		t.Fatal("expected issued-at claim")
	}

	if claims.ExpiresAt == nil {
		t.Fatal("expected expiration claim")
	}

	if !claims.ExpiresAt.Time.Equal(claims.IssuedAt.Time.Add(ttl)) {
		t.Error("token expiry does not match expected TTL")
	}
}

func TestGenerateAccessToken_InvalidInput(t *testing.T) {
	tests := []struct {
		name   string
		userId uuid.UUID
		secret []byte
		ttl    time.Duration
	}{
		{
			name:   "empty user ID",
			userId: uuid.Nil,
			secret: []byte("strong-secret"),
			ttl:    15 * time.Minute,
		},
		{
			name:   "empty secret",
			userId: uuid.New(),
			secret: []byte{},
			ttl:    15 * time.Minute,
		},
		{
			name:   "zero expiry",
			userId: uuid.New(),
			secret: []byte("strong-secret"),
			ttl:    0,
		},
		{
			name:   "negative expiry",
			userId: uuid.New(),
			secret: []byte("strong-secret"),
			ttl:    -time.Minute,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, err := GenerateAccessToken(
				tt.userId,
				tt.secret,
				tt.ttl,
			)

			if err == nil {
				t.Fatal("expected error, got nil")
			}

			if token != "" {
				t.Errorf("expected empty token, got %q", token)
			}
		})
	}
}
