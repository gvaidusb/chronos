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

func TestValidateAccessToken_Success(t *testing.T) {
	userID := uuid.New()
	secret := []byte("this-is-a-strong-test-secret")
	ttl := 15 * time.Minute

	tokenString, err := GenerateAccessToken(userID, secret, ttl)
	if err != nil {
		t.Fatalf("failed to generate access token: %v", err)
	}

	validatedUserID, err := ValidateAccessToken(tokenString, secret)
	if err != nil {
		t.Fatalf("failed to validate access token: %v", err)
	}

	if validatedUserID != userID {
		t.Errorf(
			"expected user ID %v, got %v",
			userID,
			validatedUserID,
		)
	}
}

func TestValidateAccessToken_InvalidToken(t *testing.T) {
	secret := []byte("this-is-a-strong-test-secret")

	tokenString := "this.is.not.a.valid.jwt"

	userID, err := ValidateAccessToken(tokenString, secret)

	if err == nil {
		t.Fatal("expected invalid token error, got nil")
	}

	if userID != uuid.Nil {
		t.Errorf("expected nil UUID, got %v", userID)
	}
}

func TestValidateAccessToken_ExpiredToken(t *testing.T) {
	userID := uuid.New()
	secret := []byte("this-is-a-strong-test-secret")

	now := time.Now()

	claims := jwt.RegisteredClaims{
		Subject:   userID.String(),
		IssuedAt:  jwt.NewNumericDate(now.Add(-2 * time.Hour)),
		ExpiresAt: jwt.NewNumericDate(now.Add(-time.Hour)),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString(secret)
	if err != nil {
		t.Fatalf("failed to sign expired token: %v", err)
	}

	validatedUserID, err := ValidateAccessToken(tokenString, secret)

	if err == nil {
		t.Fatal("expected expired token error, got nil")
	}

	if validatedUserID != uuid.Nil {
		t.Errorf("expected nil UUID, got %v", validatedUserID)
	}
}

func TestValidateAccessToken_WrongSecret(t *testing.T) {
	userID := uuid.New()

	correctSecret := []byte("correct-test-secret")
	wrongSecret := []byte("wrong-test-secret")

	tokenString, err := GenerateAccessToken(
		userID,
		correctSecret,
		15*time.Minute,
	)
	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}

	validatedUserID, err := ValidateAccessToken(
		tokenString,
		wrongSecret,
	)

	if err == nil {
		t.Fatal("expected signature validation error, got nil")
	}

	if validatedUserID != uuid.Nil {
		t.Errorf("expected nil UUID, got %v", validatedUserID)
	}
}

func TestValidateAccessToken_MissingClaims(t *testing.T) {
	secret := []byte("this-is-a-strong-test-secret")

	tests := []struct {
		name   string
		claims jwt.RegisteredClaims
	}{
		{
			name: "missing expiration",
			claims: jwt.RegisteredClaims{
				Subject:  uuid.NewString(),
				IssuedAt: jwt.NewNumericDate(time.Now()),
			},
		},
		{
			name: "missing issued at",
			claims: jwt.RegisteredClaims{
				Subject:   uuid.NewString(),
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token := jwt.NewWithClaims(
				jwt.SigningMethodHS256,
				tt.claims,
			)

			tokenString, err := token.SignedString(secret)
			if err != nil {
				t.Fatalf("failed to sign token: %v", err)
			}

			userID, err := ValidateAccessToken(tokenString, secret)

			if err == nil {
				t.Fatal("expected validation error, got nil")
			}

			if userID != uuid.Nil {
				t.Errorf("expected nil UUID, got %v", userID)
			}
		})
	}
}
