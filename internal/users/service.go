package users

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

type UserRepository interface {
	CreateUser(ctx context.Context, user *User) error
	GetUserByEmail(ctx context.Context, email string) (*User, error)
}

type Service struct {
	repo UserRepository
}

type CreateUserParams struct {
	FirstName string
	LastName  string
	Email     string
	Password  string
}

func NewService(repo UserRepository) (*Service, error) {
	if repo == nil {
		return nil, errors.New("new user service: repository cannot be nil")
	}

	return &Service{
		repo: repo,
	}, nil
}

func (s *Service) CreateUser(ctx context.Context, params CreateUserParams) (*User, error) {
	if strings.TrimSpace(params.FirstName) == "" {
		return nil, errors.New("create user: first name cannot be empty")
	}
	if strings.TrimSpace(params.LastName) == "" {
		return nil, errors.New("create user: last name cannot be empty")
	}
	if strings.TrimSpace(params.Email) == "" {
		return nil, errors.New("create user: email cannot be empty")
	}
	if strings.TrimSpace(params.Password) == "" {
		return nil, errors.New("create user: password cannot be empty")
	}

	params.FirstName = strings.TrimSpace(params.FirstName)
	params.LastName = strings.TrimSpace(params.LastName)
	params.Email = strings.TrimSpace(params.Email)

	_, err := s.repo.GetUserByEmail(ctx, params.Email)
	if err == nil {
		return nil, errors.New("create user: email already exists")
	}

	if !errors.Is(err, ErrUserNotFound) {
		return nil, fmt.Errorf("create user: failed to check user: %w", err)
	}

	passwordHash, err := HashPassword(params.Password)
	if err != nil {
		return nil, fmt.Errorf("create user: failed to hash password: %w", err)
	}

	user := &User{
		FirstName:    params.FirstName,
		LastName:     params.LastName,
		Email:        params.Email,
		PasswordHash: passwordHash,
		Status:       "active",
	}

	if err := s.repo.CreateUser(ctx, user); err != nil {
		return nil, fmt.Errorf("create user: failed to save user: %w", err)
	}

	return user, nil
}

func (s *Service) Login(ctx context.Context, email string, password string) (*User, error) {
	email = strings.TrimSpace(email)

	if email == "" || strings.TrimSpace(password) == "" {
		return nil, ErrInvalidCredentials
	}

	user, err := s.repo.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return nil, ErrInvalidCredentials
		}

		return nil, fmt.Errorf("login: get user: %w", err)
	}

	if user.Status != "active" {
		return nil, ErrInvalidCredentials
	}

	valid, err := VerifyPassword(password, user.PasswordHash)
	if err != nil {
		return nil, fmt.Errorf("login: verify password: %w", err)
	}

	if !valid {
		return nil, ErrInvalidCredentials
	}

	return user, nil
}
