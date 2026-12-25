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
	RETURNING id, status, attempts, created_at, updated_at;`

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
		WHERE id = $1;`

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

func (r *Repository) ListJobs(ctx context.Context, organisationId uuid.UUID, limit, offset int) ([]Job, error) {
	if organisationId == uuid.Nil {
		return nil, errors.New("get jobs: organisation id cannot be nil")
	}

	if limit <= 0 {
		return nil, errors.New("get jobs: limit must be greater than zero")
	}

	if limit > 100 {
		return nil, errors.New("get jobs: limit cannot exceed 100")
	}

	if offset < 0 {
		return nil, errors.New("get jobs: offset cannot be negative")
	}

	jobs := make([]Job, 0)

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
		WHERE organisation_id = $1
		ORDER BY created_at DESC, id DESC
		LIMIT $2 OFFSET $3;`

	rows, err := r.pool.Query(
		ctx,
		query,
		organisationId,
		limit,
		offset,
	)
	if err != nil {
		return nil, fmt.Errorf("get jobs: failed to query jobs: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		job := Job{}

		err := rows.Scan(&job.ID,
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
			&job.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("get jobs: failed to scan jobs: %w", err)
		}

		jobs = append(jobs, job)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get jobs: failed to iterate rows: %w", err)
	}

	return jobs, nil
}

func (r *Repository) UpdateJobStatus(ctx context.Context, organisationID uuid.UUID, jobID uuid.UUID, status string) error {
	if organisationID == uuid.Nil {
		return errors.New("update job status: organisation id cannot be nil")
	}

	if jobID == uuid.Nil {
		return errors.New("update job status: job id cannot be nil")
	}

	if status == "" {
		return errors.New("update job status: status cannot be empty")
	}

	query := `
		UPDATE jobs
		SET status = $1,
			updated_at = NOW()
		WHERE id = $2
		  AND organisation_id = $3
	`

	result, err := r.pool.Exec(
		ctx,
		query,
		status,
		jobID,
		organisationID,
	)
	if err != nil {
		return fmt.Errorf("update job status: failed to update job: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrJobNotFound
	}

	return nil
}

func (r *Repository) CancelJob(ctx context.Context, organisationID uuid.UUID, jobID uuid.UUID) error {
	if organisationID == uuid.Nil {
		return errors.New("cancel job: organisation id cannot be nil")
	}

	if jobID == uuid.Nil {
		return errors.New("cancel job: job id cannot be nil")
	}

	query := `
		UPDATE jobs
		SET status = 'cancelled',
			updated_at = NOW()
		WHERE id = $1
		  AND organisation_id = $2
		  AND status = 'pending'
	`

	result, err := r.pool.Exec(
		ctx,
		query,
		jobID,
		organisationID,
	)
	if err != nil {
		return fmt.Errorf("cancel job: failed to cancel job: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrJobNotFound
	}

	return nil
}