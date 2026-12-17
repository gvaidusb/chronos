package organisations

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) (*Repository, error) {
	if pool == nil {
		return nil, errors.New("new organisations repository: database pool cannot be nil")
	}

	return &Repository{
		pool: pool,
	}, nil
}

func (r *Repository) CreateOrganisation(ctx context.Context, organisation *Organisation) error {
	if organisation == nil {
		return errors.New("create organisation: organisation cannot be nil")
	}

	if strings.TrimSpace(organisation.Name) == "" {
		return errors.New("create organisation: name cannot be empty")
	}

	if strings.TrimSpace(organisation.Slug) == "" {
		return errors.New("create organisation: slug cannot be empty")
	}

	query := `INSERT INTO organisations (
		name,
		slug
	) VALUES ($1, $2)
	RETURNING id, created_at, updated_at;`

	createdOrganisation := Organisation{
		Name: strings.TrimSpace(organisation.Name),
		Slug: strings.TrimSpace(organisation.Slug),
	}

	err := r.pool.QueryRow(
		ctx,
		query,
		createdOrganisation.Name,
		createdOrganisation.Slug,
	).Scan(
		&organisation.Id,
		&organisation.CreatedAt,
		&organisation.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("create organisation: %w", err)
	}

	return nil
}

func (r *Repository) GetOrganisationByID(ctx context.Context, id uuid.UUID) (*Organisation, error) {
	if id == uuid.Nil {
		return nil, errors.New("get organisation: invalid id")
	}

	query := `SELECT id, 
		name,
		slug,
		created_at,
		updated_at
		FROM organisations
		WHERE id = $1;`

	organisation := &Organisation{}

	err := r.pool.QueryRow(
		ctx,
		query,
		id,
	).Scan(
		&organisation.Id,
		&organisation.Name,
		&organisation.Slug,
		&organisation.CreatedAt,
		&organisation.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrOrganisationNotFound
		}

		return nil, fmt.Errorf("get organisation: failed to scan organisation: %w", err)
	}

	return organisation, nil
}

func (r *Repository) GetOrganisationsByUserID(ctx context.Context, userId uuid.UUID) ([]Organisation, error) {
	if userId == uuid.Nil {
		return nil, errors.New("get organisation: invalid id")
	}

	orgs := make([]Organisation, 0)

	query := `SELECT o.id, 
		o.name,
		o.slug,
		o.created_at,
		o.updated_at
		FROM organisations o
		JOIN organisation_members om
			ON o.id = om.organisation_id
		WHERE om.user_id = $1;`

	rows, err := r.pool.Query(
		ctx,
		query,
		userId,
	)
	if err != nil {
		return nil, fmt.Errorf("get organisations: failed to query organisations: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		organisation := Organisation{}

		err := rows.Scan(
			&organisation.Id,
			&organisation.Name,
			&organisation.Slug,
			&organisation.CreatedAt,
			&organisation.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("get organisations: failed to scan organisations: %w", err)
		}

		orgs = append(orgs, organisation)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get organisations: failed to iterate rows: %w", err)
	}

	return orgs, nil
}

func (r *Repository) CreateOrganisationMember(ctx context.Context, member *OrganisationMember) error {
	if member == nil {
		return errors.New("create member: member cannot be nil")
	}

	if member.OrganisationId == uuid.Nil {
		return errors.New("create member: member's organisation id cannot be nil")
	}

	if member.OrganisationId == uuid.Nil {
		return errors.New("create member: member's organisation id cannot be nil")
	}

	if member.UserId == uuid.Nil {
		return errors.New("create member: member's user id cannot be nil")
	}

	switch member.Role {
	case "owner", "admin", "member":
		// Valid role
	default:
		return errors.New("create organisation member: invalid role")
	}

	query := `INSERT INTO organisation_members (
        organisation_id,
        user_id,
        role
    ) VALUES ($1, $2, $3)
    RETURNING id, joined_at;`

	err := r.pool.QueryRow(
		ctx,
		query,
		member.OrganisationId,
		member.UserId,
		member.Role,
	).Scan(
		&member.Id,
		&member.JoinedAt,
	)

	if err != nil {
		return fmt.Errorf("create organisation member: %w", err)
	}

	return nil
}
