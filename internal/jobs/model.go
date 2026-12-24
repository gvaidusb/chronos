package jobs

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type Job struct {
	ID             uuid.UUID       `json:"id" db:"id"`
	OrganisationId uuid.UUID       `json:"organisation_id" db:"organisation_id"`
	CreatedBy      *uuid.UUID      `json:"created_by" db:"created_by"`
	Name           string          `json:"name" db:"name"`
	Payload        json.RawMessage `json:"payload" db:"payload"`
	Status         string          `json:"status" db:"status"`
	Priority       int16           `json:"priority" db:"priority"`
	ScheduledAt    time.Time       `json:"scheduled_at" db:"scheduled_at"`
	Attempts       int             `json:"attempts" db:"attempts"`
	MaxAttempts    int             `json:"max_attempts" db:"max_attempts"`
	LastError      *string         `json:"last_error" db:"last_error"`
	CreatedAt      time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at" db:"updated_at"`
}
