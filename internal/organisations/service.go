package organisations

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

type OrganisationRepository interface {
	CreateOrganisationWithOwner(ctx context.Context, organisation *Organisation, userId uuid.UUID) error
}

type Service struct {
	repo OrganisationRepository
}

func NewService(repo OrganisationRepository) (*Service, error) {
	if repo == nil {
		return nil, errors.New("new organisation service: repository cannot be nil")
	}

	return &Service{
		repo: repo,
	}, nil
}

type CreateOrganisationParams struct {
	Name string
	Slug string
}

func (s *Service) CreateOrganisation(ctx context.Context, userId uuid.UUID, params CreateOrganisationParams) (*Organisation, error) {
	if userId == uuid.Nil {
		return nil, errors.New("create organisation: invalid user id")
	}

	if strings.TrimSpace(params.Name) == "" {
		return nil, errors.New("create organisation: name cannot be empty")
	}

	if strings.TrimSpace(params.Slug) == "" {
		return nil, errors.New("create organisation: slug cannot be empty")
	}

	organisation := &Organisation{
		Name: strings.TrimSpace(params.Name),
		Slug: strings.TrimSpace(params.Slug),
	}

	err := s.repo.CreateOrganisationWithOwner(
		ctx,
		organisation,
		userId,
	)
	if err != nil {
		return nil, fmt.Errorf("create organisation: %w", err)
	}

	return organisation, nil
}
