package auth

import (
	"errors"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func TestGenerateAccessToken_Success(t *testing.T) {
	userId := uuid.New()
	secret := []byte("secret-key")
	ttl := 15 * time.Minute

	tokenString, err := GenerateAccessToken(userId, secret, ttl)
	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}

	claims := &jwt.RegisteredClaims{}

	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (interface{}, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, errors.New("unexpected signing method")
			}

			return secret, nil
		},
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
	)

	if err != nil {
		t.Fatalf("failed to parse token: %v", err)
	}

	if !token.Valid {
		t.Fatalf("invalid token generated")
	}

	if claims.Subject != userId.String() {
		t.Errorf("expected subject %v, got %v", userId.String(), claims.Subject)
	}

	if claims.IssuedAt == nil {
		t.Error("expected issued-at claim, got nil")
	}

	if claims.ExpiresAt == nil {
		t.Error("expected expiration claim, got nil")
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
			name:   "Empty User Id",
			userId: uuid.Nil,
			secret: []byte("secret-key"),
			ttl:    15 * time.Minute,
		},
		{
			name:   "Empty Secret",
			userId: uuid.New(),
			secret: []byte{},
			ttl:    15 * time.Minute,
		},
		{
			name:   "Zero TTL",
			userId: uuid.New(),
			secret: []byte("secret-key"),
			ttl:    0,
		},
		{
			name:   "Negetive TTL",
			userId: uuid.New(),
			secret: []byte("secret-key"),
			ttl:    -1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokenString, err := GenerateAccessToken(tt.userId, tt.secret, tt.ttl)
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if tokenString != "" {
				t.Fatalf("expected a empty token, got %q", tokenString)
			}
		})
	}
}

func TestValidateAccessToken_Success(t *testing.T) {
	userId := uuid.New()
	secret := []byte("secret-key")
	ttl := 15 * time.Minute

	tokenString, err := GenerateAccessToken(userId, secret, ttl)
	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}

	validatedId, err := ValidateAccessToken(tokenString, secret)
	if err != nil {
		t.Fatalf("failed to validate token: %v", err)
	}

	if userId != validatedId {
		t.Fatalf("expected userID %v, got %v", userId, validatedId)
	}
}

func TestValidateAccessToken_ExpiredToken(t *testing.T) {
	userId := uuid.New()
	secret := []byte("secret-key")

	claims := &jwt.RegisteredClaims{
		Subject:   userId.String(),
		IssuedAt:  jwt.NewNumericDate(time.Now().Add(-60 * time.Minute)),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(-30 * time.Minute)),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString(secret)
	if err != nil {
		t.Fatalf("failed to sign token: %v", err)
	}

	validatedId, err := ValidateAccessToken(tokenString, secret)
	if err == nil {
		t.Fatalf("token is expired")
	}
	if validatedId != uuid.Nil {
		t.Fatalf("expected nil, got %v", userId)
	}
}

func TestValidateAccessToken_WrongSecret(t *testing.T) {
	userId := uuid.New()

	secret1 := []byte("first-secret-key")
	secret2 := []byte("second-secret-key")

	tokenString, err := GenerateAccessToken(userId, secret1, 15*time.Minute)
	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}

	validatedId, err := ValidateAccessToken(tokenString, secret2)

	if err == nil {
		t.Fatal("expected error for wrong secret")
	}

	if validatedId != uuid.Nil {
		t.Errorf("expected nil UUID, got %v", validatedId)
	}
}

func TestValidateAccessToken_MissingClaims(t *testing.T) {
	userId := uuid.New()
	secret := []byte("secret-key")

	tests := []struct {
		name   string
		claims jwt.RegisteredClaims
	}{
		{
			name: "Missing expiration",
			claims: jwt.RegisteredClaims{
				Subject:  userId.String(),
				IssuedAt: jwt.NewNumericDate(time.Now()),
			},
		},
		{
			name: "Missing issued-at",
			claims: jwt.RegisteredClaims{
				Subject:   userId.String(),
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token := jwt.NewWithClaims(jwt.SigningMethodHS256, tt.claims)

			tokenString, err := token.SignedString(secret)
			if err != nil {
				t.Fatalf("failed to sign token: %v", err)
			}

			validatedId, err := ValidateAccessToken(tokenString, secret)

			if err == nil {
				t.Fatal("expected error for missing claim")
			}

			if validatedId != uuid.Nil {
				t.Errorf("expected nil UUID, got %v", validatedId)
			}
		})
	}
}
