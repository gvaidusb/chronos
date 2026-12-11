package users

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

type Service struct {
	repo Repository
}

type CreateUserParams struct {
	FirstName    string
	LastName     string
	Email        string
	Password string
}

func NewService(repo *Repository) (*Service, error) {
	if repo == nil {
		return nil, errors.New("new user service: repository cannot be nil")
	}

	return &Service{
		repo: *repo,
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
		return nil, fmt.Errorf("user email already exists: %w", err)
	}

	if !errors.Is(err, ErrUserNotFound) {
		return nil, fmt.Errorf("create user: failed to check user: %w", err)
	}
}