package jobs

import (
	"context"
	"encoding/json"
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
		return nil, errors.New("new jobs repository: database pool cannot be nil")
	}

	return &Repository{
		pool: pool,
	}, nil
}

func (r *Repository) CreateJob(ctx context.Context, job *Job) error {
	if job == nil {
		return errors.New("create job: job cannot be nil")
	}

	job.Name = strings.TrimSpace(job.Name)

	if job.OrganisationId == uuid.Nil {
		return errors.New("create job: organisation id be nil")
	}

	if job.CreatedBy != nil && *job.CreatedBy == uuid.Nil {
		return errors.New("create job: user id cannot be nil")
	}

	if job.Name == "" {
		return errors.New("create job: job name be empty")
	}

	if !json.Valid(job.Payload) {
		return errors.New("create job: job payload must contain valid JSON")
	}

	query := `INSERT INTO jobs (
		organisation_id,
		created_by,
		name,
		payload,
		priority,
		scheduled_at,
		max_attempts
	) VALUES ($1, $2, $3, $4, $5, $6, $7)
	RETURNING id, status, attempts, created_at, updated_at`

	err := r.pool.QueryRow(
		ctx,
		query,
		job.OrganisationId,
		job.CreatedBy,
		job.Name,
		job.Payload,
		job.Priority,
		job.ScheduledAt,
		job.MaxAttempts,
	).Scan(
		&job.ID,
		&job.Status,
		&job.Attempts,
		&job.CreatedAt,
		&job.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("create job: %w", err)
	}

	return nil
}

func (r *Repository) GetJobById(ctx context.Context, id uuid.UUID) (*Job, error) {
	if id == uuid.Nil {
		return nil, errors.New("get job: invalid id")
	}

	query := `SELECT id,
		organisation_id,
		created_by,
		name,
		payload,
		status,
		priority,
		scheduled_at,
		attempts,
		max_attempts,
		last_error,
		created_at,
		updated_at
		FROM jobs 
		WHERE id = $1`

	job := &Job{}

	err := r.pool.QueryRow(
		ctx,
		query,
		id,
	).Scan(
		&job.ID,
		&job.OrganisationId,
		&job.CreatedBy,
		&job.Name,
		&job.Payload,
		&job.Status,
		&job.Priority,
		&job.ScheduledAt,
		&job.Attempts,
		&job.MaxAttempts,
		&job.LastError,
		&job.CreatedAt,
		&job.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrJobNotFound
		}

		return nil, fmt.Errorf("get job: failed to scan job: %w", err)
	}

	return job, nil
}
