package organisations

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
)

type errorOrganisationRepository struct {
	err error
}

func (m *errorOrganisationRepository) CreateOrganisationWithOwner(
	ctx context.Context,
	organisation *Organisation,
	userId uuid.UUID,
) error {
	return m.err
}

func TestNewService_NilRepository(t *testing.T) {
	service, err := NewService(nil)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if service != nil {
		t.Fatalf("expected nil service, got %+v", service)
	}
}

func TestNewService_Success(t *testing.T) {
	repo := &errorOrganisationRepository{
		err: errors.New("unused repository error"),
	}

	service, err := NewService(repo)

	if err != nil {
		t.Fatalf("failed to create service: %v", err)
	}

	if service == nil {
		t.Fatal("expected service, got nil")
	}
}

func TestService_CreateOrganisation_Success(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	service, err := NewService(repo)
	if err != nil {
		t.Fatalf("failed to create service: %v", err)
	}

	userId := createTestUser(t, pool)

	params := CreateOrganisationParams{
		Name: "Test Organisation",
		Slug: "test-org-" + uuid.NewString(),
	}

	organisation, err := service.CreateOrganisation(
		context.Background(),
		userId,
		params,
	)

	if err != nil {
		t.Fatalf("failed to create organisation: %v", err)
	}

	if organisation == nil {
		t.Fatal("expected organisation, got nil")
	}

	if organisation.Id == uuid.Nil {
		t.Fatal("expected organisation ID, got nil")
	}

	if organisation.Name != params.Name {
		t.Errorf("expected name %q, got %q", params.Name, organisation.Name)
	}

	if organisation.Slug != params.Slug {
		t.Errorf("expected slug %q, got %q", params.Slug, organisation.Slug)
	}

	var role string

	err = pool.QueryRow(
		context.Background(),
		`SELECT role FROM organisation_members
		 WHERE organisation_id = $1 AND user_id = $2`,
		organisation.Id,
		userId,
	).Scan(&role)

	if err != nil {
		t.Fatalf("failed to fetch membership: %v", err)
	}

	if role != "owner" {
		t.Errorf("expected owner role, got %q", role)
	}
}

func TestService_CreateOrganisation_Validation(t *testing.T) {
	repo := &errorOrganisationRepository{
		err: errors.New("repository should not be called"),
	}

	service, err := NewService(repo)
	if err != nil {
		t.Fatalf("failed to create service: %v", err)
	}

	tests := []struct {
		name   string
		userId uuid.UUID
		params CreateOrganisationParams
		want   string
	}{
		{
			name:   "invalid user ID",
			userId: uuid.Nil,
			params: CreateOrganisationParams{
				Name: "Test Organisation",
				Slug: "test-org",
			},
			want: "create organisation: invalid user id",
		},
		{
			name:   "empty name",
			userId: uuid.New(),
			params: CreateOrganisationParams{
				Name: "",
				Slug: "test-org",
			},
			want: "create organisation: name cannot be empty",
		},
		{
			name:   "whitespace name",
			userId: uuid.New(),
			params: CreateOrganisationParams{
				Name: "   ",
				Slug: "test-org",
			},
			want: "create organisation: name cannot be empty",
		},
		{
			name:   "empty slug",
			userId: uuid.New(),
			params: CreateOrganisationParams{
				Name: "Test Organisation",
				Slug: "",
			},
			want: "create organisation: slug cannot be empty",
		},
		{
			name:   "whitespace slug",
			userId: uuid.New(),
			params: CreateOrganisationParams{
				Name: "Test Organisation",
				Slug: "   ",
			},
			want: "create organisation: slug cannot be empty",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			organisation, err := service.CreateOrganisation(
				context.Background(),
				tt.userId,
				tt.params,
			)

			if err == nil {
				t.Fatal("expected error, got nil")
			}

			if organisation != nil {
				t.Fatalf("expected nil organisation, got %+v", organisation)
			}

			if err.Error() != tt.want {
				t.Fatalf("expected error %q, got %q", tt.want, err.Error())
			}
		})
	}
}

func TestService_CreateOrganisation_RepositoryError(t *testing.T) {
	expectedErr := errors.New("database connection failed")

	repo := &errorOrganisationRepository{
		err: expectedErr,
	}

	service, err := NewService(repo)
	if err != nil {
		t.Fatalf("failed to create service: %v", err)
	}

	organisation, err := service.CreateOrganisation(
		context.Background(),
		uuid.New(),
		CreateOrganisationParams{
			Name: "Test Organisation",
			Slug: "test-org",
		},
	)

	if err == nil {
		t.Fatal("expected repository error, got nil")
	}

	if organisation != nil {
		t.Fatalf("expected nil organisation, got %+v", organisation)
	}

	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected wrapped error %v, got %v", expectedErr, err)
	}
}
