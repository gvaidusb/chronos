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
	GetOrganisationMember(ctx context.Context, organisationId uuid.UUID, userId uuid.UUID) (*OrganisationMember, error)
	GetOrganisationMembers(ctx context.Context, organisationId uuid.UUID) ([]OrganisationMember, error)
	CreateOrganisationMember(ctx context.Context, member *OrganisationMember) error
	DeleteOrganisationMember(ctx context.Context, organisationId uuid.UUID, userId uuid.UUID) error
	UpdateOrganisationMemberRole(ctx context.Context, organisationId uuid.UUID, userId uuid.UUID, role string) error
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

func (s *Service) AddMember(ctx context.Context, organisationId uuid.UUID, actorUserId uuid.UUID, userId uuid.UUID, role string) error {
	if organisationId == uuid.Nil {
		return errors.New("add member: invalid organisation id")
	}

	if actorUserId == uuid.Nil {
		return errors.New("add member: invalid actor user id")
	}

	if userId == uuid.Nil {
		return errors.New("add member: invalid user id")
	}

	if role != "admin" && role != "member" {
		return errors.New("add member: invalid role")
	}

	actor, err := s.repo.GetOrganisationMember(
		ctx,
		organisationId,
		actorUserId,
	)
	if err != nil {
		return fmt.Errorf("add member: failed to get actor membership: %w", err)
	}

	if actor.Role != "owner" && actor.Role != "admin" {
		return errors.New("add member: unauthorized")
	}

	if actor.Role == "admin" && role != "member" {
		return errors.New("add member: admins can only add members")
	}

	existingMember, err := s.repo.GetOrganisationMember(ctx, organisationId, userId)

	if err == nil && existingMember != nil {
		return errors.New("add member: user is already a member")
	}

	if err != nil && !errors.Is(err, ErrOrganisationMemberNotFound) {
		return fmt.Errorf("add member: failed to check existing membership: %w", err)
	}

	member := &OrganisationMember{
		OrganisationId: organisationId,
		UserId:         userId,
		Role:           role,
	}

	err = s.repo.CreateOrganisationMember(ctx, member)
	if err != nil {
		return fmt.Errorf("add member: %w", err)
	}

	return nil
}

func (s *Service) RemoveMember(ctx context.Context, organisationId uuid.UUID, actorUserId uuid.UUID, userId uuid.UUID) error {
	if organisationId == uuid.Nil {
		return errors.New("remove member: invalid organisation id")
	}

	if actorUserId == uuid.Nil {
		return errors.New("remove member: invalid actor user id")
	}

	if userId == uuid.Nil {
		return errors.New("remove member: invalid user id")
	}

	actor, err := s.repo.GetOrganisationMember(ctx, organisationId, actorUserId)
	if err != nil {
		return fmt.Errorf("remove member: failed to get actor membership: %w", err)
	}

	if actor.Role != "owner" && actor.Role != "admin" {
		return errors.New("remove member: unauthorized")
	}

	member, err := s.repo.GetOrganisationMember(ctx, organisationId, userId)
	if err != nil {
		return fmt.Errorf("remove member: failed to get target membership: %w", err)
	}

	if member.Role == "owner" {
		return errors.New("remove member: cannot remove organisation owner")
	}

	if actor.Role == "admin" && member.Role != "member" {
		return errors.New("remove member: admins can only remove members")
	}

	err = s.repo.DeleteOrganisationMember(ctx, organisationId, userId)
	if err != nil {
		return fmt.Errorf("remove member: %w", err)
	}

	return nil
}

func (s *Service) UpdateMemberRole(ctx context.Context, organisationId uuid.UUID, actorUserId uuid.UUID, userId uuid.UUID, role string) error {
	if organisationId == uuid.Nil {
		return errors.New("update member role: invalid organisation id")
	}

	if actorUserId == uuid.Nil {
		return errors.New("update member role: invalid actor user id")
	}

	if userId == uuid.Nil {
		return errors.New("update member role: invalid user id")
	}

	if role != "admin" && role != "member" {
		return errors.New("update member role: invalid role")
	}

	actor, err := s.repo.GetOrganisationMember(ctx, organisationId, actorUserId)
	if err != nil {
		return fmt.Errorf("update member role: failed to get actor membership: %w", err)
	}

	if actor.Role != "owner" && actor.Role != "admin" {
		return errors.New("update member role: unauthorized")
	}

	member, err := s.repo.GetOrganisationMember(ctx, organisationId, userId)
	if err != nil {
		return fmt.Errorf("update member role: failed to get target membership: %w", err)
	}

	if member.Role == "owner" {
		return errors.New("update member role: cannot change owner role")
	}

	if actor.Role == "admin" && member.Role != "member" {
		return errors.New("update member role: admins can only modify members")
	}

	err = s.repo.UpdateOrganisationMemberRole(ctx, organisationId, userId, role)
	if err != nil {
		return fmt.Errorf("update member role: %w", err)
	}

	return nil
}
