package users

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CreateUserParams struct {
	FirstName    string
	LastName     string
	Email        string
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

	if strings.TrimSpace(user.FirstName) == "" {
		return errors.New("create user: first name cannot be empty")
	}

	if strings.TrimSpace(user.LastName) == "" {
		return errors.New("create user: last name cannot be empty")
	}

	if strings.TrimSpace(user.Email) == "" {
		return errors.New("create user: email cannot be empty")
	}

	if strings.TrimSpace(user.PasswordHash) == "" {
		return errors.New("create user: encrypted password cannot be empty")
	}

	query := `INSERT INTO users (
		first_name,
		last_name,
		email,
		password_hash
	) VALUES ($1, $2, $3, $4)
	RETURNING id, created_at, updated_at;`

	createdUser := CreateUserParams{
		FirstName:    strings.TrimSpace(user.FirstName),
		LastName:     strings.TrimSpace(user.LastName),
		Email:        strings.TrimSpace(user.Email),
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

func (r *Repository) GetUserByID(ctx context.Context, id uuid.UUID) (*User, error) {
	if id == uuid.Nil {
		return nil, errors.New("get user: invalid id")
	}

	query := `SELECT
				id,
				first_name,
				last_name,
				email,
				password_hash,
				status,
				email_verified_at,
				last_login_at,
				created_at,
				updated_at
			FROM users
			WHERE id = $1;`

	user := &User{}

	err := r.pool.QueryRow(
		ctx,
		query,
		id).Scan(&user.ID,
		&user.FirstName,
		&user.LastName,
		&user.Email,
		&user.PasswordHash,
		&user.Status,
		&user.EmailVerifiedAt,
		&user.LastLoginAt,
		&user.CreatedAt,
		&user.UpdatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("get user: failed to scan user: %w", err)
	}

	return user, nil
}

func (r *Repository) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	email = strings.TrimSpace(email)

	if email == "" {
		return nil, errors.New("get user: invalid email")
	}

	query := `SELECT id,
				first_name,
				last_name,
				email,
				password_hash,
				status,
				email_verified_at,
				last_login_at,
				created_at,
				updated_at
			FROM users
			WHERE email = $1
			`

	user := &User{}

	err := r.pool.QueryRow(ctx,
		query,
		email).Scan(&user.ID,
		&user.FirstName,
		&user.LastName,
		&user.Email,
		&user.PasswordHash,
		&user.Status,
		&user.EmailVerifiedAt,
		&user.LastLoginAt,
		&user.CreatedAt,
		&user.UpdatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("get user: failed to scan user: %w", err)
	}

	return user, nil
}

func (r *Repository) GetUsers(ctx context.Context, limit, offset int) ([]User, error) {
	if limit <= 0 {
		return nil, errors.New("get users: limit must be greater than zero")
	}

	if offset < 0 {
		return nil, errors.New("get users: offset cannot be negative")
	}
	users := make([]User, 0)

	query := `SELECT id,
				first_name,
				last_name,
				email,
				password_hash,
				status,
				email_verified_at,
				last_login_at,
				created_at,
				updated_at
			FROM users
			ORDER BY created_at DESC, id DESC
			LIMIT $1 OFFSET $2;`

	rows, err := r.pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("get users: failed to query users: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		user := User{}

		err := rows.Scan(&user.ID,
			&user.FirstName,
			&user.LastName,
			&user.Email,
			&user.PasswordHash,
			&user.Status,
			&user.EmailVerifiedAt,
			&user.LastLoginAt,
			&user.CreatedAt,
			&user.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("get users: failed to scan users: %w", err)
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get users: failed to iterate rows: %w", err)
	}

	return users, nil
}
