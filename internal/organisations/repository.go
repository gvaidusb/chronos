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

	organisation.Name = strings.TrimSpace(organisation.Name)
	organisation.Slug = strings.TrimSpace(organisation.Slug)

	if organisation.Name == "" {
		return errors.New("create organisation: name cannot be empty")
	}

	if organisation.Slug == "" {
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

	if member.UserId == uuid.Nil {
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

func (r *Repository) CreateOrganisationWithOwner(ctx context.Context, organisation *Organisation, userId uuid.UUID) error {
	if organisation == nil {
		return errors.New("create organisation with owner: organisation cannot be nil")
	}

	if userId == uuid.Nil {
		return errors.New("create organisation with owner: invalid user id")
	}

	organisation.Name = strings.TrimSpace(organisation.Name)
	organisation.Slug = strings.TrimSpace(organisation.Slug)

	if organisation.Name == "" {
		return errors.New("create organisation with owner: name cannot be empty")
	}

	if organisation.Slug == "" {
		return errors.New("create organisation with owner: slug cannot be empty")
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	err = tx.QueryRow(
		ctx,
		`INSERT INTO organisations (name, slug)
		 VALUES ($1, $2)
		 RETURNING id, created_at, updated_at`,
		organisation.Name,
		organisation.Slug,
	).Scan(
		&organisation.Id,
		&organisation.CreatedAt,
		&organisation.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert organisation: %w", err)
	}

	_, err = tx.Exec(
		ctx,
		`INSERT INTO organisation_members (organisation_id, user_id, role)
		VALUES ($1, $2, $3)`,
		organisation.Id,
		userId,
		"owner",
	)
	if err != nil {
		return fmt.Errorf("insert organisation owner: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit organisation transaction: %w", err)
	}

	return nil
}

func (r *Repository) GetOrganisationMember(ctx context.Context, organisationId uuid.UUID, userId uuid.UUID) (*OrganisationMember, error) {
	if userId == uuid.Nil {
		return nil, errors.New("get organisation member: invalid user id")
	}

	if organisationId == uuid.Nil {
		return nil, errors.New("get organisation member: invalid organisation id")
	}

	query := `SELECT id, organisation_id, user_id, role, joined_at
		FROM organisation_members
		WHERE organisation_id = $1 AND user_id = $2`

	var member OrganisationMember

	err := r.pool.QueryRow(
		ctx,
		query,
		organisationId,
		userId,
	).Scan(
		&member.Id,
		&member.OrganisationId,
		&member.UserId,
		&member.Role,
		&member.JoinedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrOrganisationMemberNotFound
		}
		return nil, fmt.Errorf("get organisation member: %w", err)
	}

	return &member, nil
}

func (r *Repository) GetOrganisationMembers(ctx context.Context, organisationId uuid.UUID) ([]OrganisationMember, error) {
	if organisationId == uuid.Nil {
		return nil, errors.New("get organisation member: invalid organisation id")
	}

	query := `SELECT id, organisation_id, user_id, role, joined_at
		FROM organisation_members
		WHERE organisation_id = $1
		ORDER BY joined_at ASC;`

	members := make([]OrganisationMember, 0)

	rows, err := r.pool.Query(
		ctx,
		query,
		organisationId,
	)
	if err != nil {
		return nil, fmt.Errorf("get organisation members: failed to query members: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		member := OrganisationMember{}

		err := rows.Scan(
			&member.Id,
			&member.OrganisationId,
			&member.UserId,
			&member.Role,
			&member.JoinedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("get organisation member: %w", err)
		}

		members = append(members, member)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get organisation members: failed to iterate rows: %w", err)
	}

	return members, nil
}

func (r *Repository) UpdateOrganisationMemberRole(ctx context.Context, organisationId uuid.UUID, userId uuid.UUID, role string) error {
	if organisationId == uuid.Nil {
		return errors.New("update organisation member role: invalid organisation id")
	}

	if userId == uuid.Nil {
		return errors.New("update organisation member role: invalid user id")
	}

	if role != "owner" && role != "admin" && role != "member" {
		return errors.New("update organisation member role: invalid role")
	}

	query := `UPDATE organisation_members
		SET role = $1
		WHERE organisation_id = $2 AND user_id = $3`

	result, err := r.pool.Exec(
		ctx,
		query,
		role,
		organisationId,
		userId,
	)
	if err != nil {
		return fmt.Errorf("update organisation member role: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrOrganisationMemberNotFound
	}

	return nil
}

func (r *Repository) DeleteOrganisationMember(ctx context.Context, organisationId uuid.UUID, userId uuid.UUID) error {
	if organisationId == uuid.Nil {
		return errors.New("delete organisation member: invalid organisation id")
	}

	if userId == uuid.Nil {
		return errors.New("delete organisation member: invalid user id")
	}

	query := `DELETE FROM organisation_members
		WHERE organisation_id = $1 AND user_id = $2`

	result, err := r.pool.Exec(
		ctx,
		query,
		organisationId,
		userId,
	)
	if err != nil {
		return fmt.Errorf("delete organisation member: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrOrganisationMemberNotFound
	}

	return nil
}
