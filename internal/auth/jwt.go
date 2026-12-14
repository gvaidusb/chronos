package auth

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func GenerateAccessToken(userId uuid.UUID, secret []byte, ttl time.Duration) (string, error) {
	if userId == uuid.Nil {
		return "", errors.New("user ID cannot be empty")
	}

	if len(secret) == 0 {
		return "", errors.New("JWT secret cannot be empty")
	}

	if ttl <= 0 {
		return "", errors.New("token expiry must be positive")
	}

	now := time.Now()
	claims := jwt.RegisteredClaims{
		Subject:   userId.String(),
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := token.SignedString(secret)
	if err != nil {
		return "", err
	}

	return signedToken, nil
}
