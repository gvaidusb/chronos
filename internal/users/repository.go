package users

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

type CreateUserParams struct {
	FirstName string
	LastName string
	Email string
	PasswordHash string
}

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) (*Repository, error) {
	if pool == nil {
		return nil, errors.New("new user repository: database pool cannot be nil")
	}

	return &Repository{
		pool: pool,
	}, nil
}

func (r *Repository) CreateUser(ctx context.Context, user *User) error {
	if user == nil {
		return errors.New("create user: user cannot be nil")
	}

	if strings.TrimSpace(user.FirstName) == "" || strings.TrimSpace(user.Email) == "" || strings.TrimSpace(user.LastName) == "" || user.PasswordHash == "" {
		return errors.New("create user: user details cannot be empty")
	}

	query := `INSERT INTO users (
		first_name,
		last_name,
		email,
		password_hash
	) VALUES ($1, $2, $3, $4)
	RETURNING id, created_at, updated_at;`

	createdUser := CreateUserParams {
		FirstName: strings.TrimSpace(user.FirstName),
		LastName: strings.TrimSpace(user.LastName),
		Email: strings.TrimSpace(user.Email),
		PasswordHash: strings.TrimSpace(user.PasswordHash),
	}

	err := r.pool.QueryRow(ctx,
		query,
		createdUser.FirstName,
		createdUser.LastName,
		createdUser.Email,
		createdUser.PasswordHash,
	).Scan(&user.ID,
		&user.CreatedAt,
		&user.UpdatedAt)

	if err != nil {
		return fmt.Errorf("create user: %w", err)
	}

	return nil
}
