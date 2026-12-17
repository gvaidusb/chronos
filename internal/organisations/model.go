package organisations

import (
	"time"

	"github.com/google/uuid"
)

type Organisation struct {
	Id        uuid.UUID `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	Slug      string    `json:"slug" db:"slug"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

type OrganisationMember struct {
	Id             uuid.UUID `json:"id" db:"id"`
	OrganisationId uuid.UUID `json:"organisation_id" db:"organisation_id"`
	UserId         uuid.UUID `json:"user_id" db:"user_id"`
	Role           string    `json:"role" db:"role"`
	JoinedAt       time.Time `json:"joined_at" db:"joined_at"`
}
