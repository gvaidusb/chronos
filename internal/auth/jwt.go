package auth

import (
	"errors"
	"fmt"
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

func ValidateAccessToken(tokenString string, secret []byte) (uuid.UUID, error) {
	if tokenString == "" {
		return uuid.Nil, errors.New("token cannot be empty")
	}

	if len(secret) == 0 {
		return uuid.Nil, errors.New("JWT secret cannot be empty")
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
		return uuid.Nil, fmt.Errorf("validate access token: %w", err)
	}

	if !token.Valid {
		return uuid.Nil, errors.New("invalid token")
	}

	if claims.IssuedAt == nil {
		return uuid.Nil, errors.New("missing issued-at claim")
	}

	userId, err := uuid.Parse(claims.Subject)
	if err != nil {
		return uuid.Nil, errors.New("invalid token subject")
	}
	if userId == uuid.Nil {
		return uuid.Nil, errors.New("empty token subject")
	}

	return userId, nil
}
