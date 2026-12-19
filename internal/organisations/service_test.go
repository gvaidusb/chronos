package organisations

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
)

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
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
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

	member, err := repo.GetOrganisationMember(
		context.Background(),
		organisation.Id,
		userId,
	)

	if err != nil {
		t.Fatalf("failed to fetch membership: %v", err)
	}

	if member.Role != "owner" {
		t.Errorf("expected owner role, got %q", member.Role)
	}
}

func TestService_CreateOrganisation_Validation(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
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

func TestService_AddMember_Success(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	service, err := NewService(repo)
	if err != nil {
		t.Fatalf("failed to create service: %v", err)
	}

	ownerId := createTestUser(t, pool)
	userId := createTestUser(t, pool)

	organisation, err := service.CreateOrganisation(
		context.Background(),
		ownerId,
		CreateOrganisationParams{
			Name: "Test Organisation",
			Slug: "test-org-" + uuid.NewString(),
		},
	)
	if err != nil {
		t.Fatalf("failed to create organisation: %v", err)
	}

	err = service.AddMember(
		context.Background(),
		organisation.Id,
		ownerId,
		userId,
		"member",
	)

	if err != nil {
		t.Fatalf("failed to add member: %v", err)
	}

	member, err := repo.GetOrganisationMember(
		context.Background(),
		organisation.Id,
		userId,
	)

	if err != nil {
		t.Fatalf("failed to fetch member: %v", err)
	}

	if member.Role != "member" {
		t.Errorf("expected member role, got %q", member.Role)
	}
}

func TestService_AddMember_Duplicate(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	service, err := NewService(repo)
	if err != nil {
		t.Fatalf("failed to create service: %v", err)
	}

	ownerId := createTestUser(t, pool)
	userId := createTestUser(t, pool)

	organisation, err := service.CreateOrganisation(
		context.Background(),
		ownerId,
		CreateOrganisationParams{
			Name: "Test Organisation",
			Slug: "test-org-" + uuid.NewString(),
		},
	)
	if err != nil {
		t.Fatalf("failed to create organisation: %v", err)
	}

	err = service.AddMember(
		context.Background(),
		organisation.Id,
		ownerId,
		userId,
		"member",
	)
	if err != nil {
		t.Fatalf("failed to add member: %v", err)
	}

	err = service.AddMember(
		context.Background(),
		organisation.Id,
		ownerId,
		userId,
		"member",
	)

	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestService_AddMember_Unauthorized(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	service, err := NewService(repo)
	if err != nil {
		t.Fatalf("failed to create service: %v", err)
	}

	ownerId := createTestUser(t, pool)
	actorId := createTestUser(t, pool)
	userId := createTestUser(t, pool)

	organisation, err := service.CreateOrganisation(
		context.Background(),
		ownerId,
		CreateOrganisationParams{
			Name: "Test Organisation",
			Slug: "test-org-" + uuid.NewString(),
		},
	)
	if err != nil {
		t.Fatalf("failed to create organisation: %v", err)
	}

	err = service.AddMember(
		context.Background(),
		organisation.Id,
		actorId,
		userId,
		"member",
	)

	if err == nil {
		t.Fatal("expected unauthorized error, got nil")
	}
}

func TestService_AddMember_InvalidRole(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	service, err := NewService(repo)
	if err != nil {
		t.Fatalf("failed to create service: %v", err)
	}

	err = service.AddMember(
		context.Background(),
		uuid.New(),
		uuid.New(),
		uuid.New(),
		"invalid",
	)

	if err == nil {
		t.Fatal("expected invalid role error, got nil")
	}

	if err.Error() != "add member: invalid role" {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestService_RemoveMember_Success(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	service, err := NewService(repo)
	if err != nil {
		t.Fatalf("failed to create service: %v", err)
	}

	ownerId := createTestUser(t, pool)
	userId := createTestUser(t, pool)

	organisation, err := service.CreateOrganisation(
		context.Background(),
		ownerId,
		CreateOrganisationParams{
			Name: "Test Organisation",
			Slug: "test-org-" + uuid.NewString(),
		},
	)
	if err != nil {
		t.Fatalf("failed to create organisation: %v", err)
	}

	err = service.AddMember(
		context.Background(),
		organisation.Id,
		ownerId,
		userId,
		"member",
	)
	if err != nil {
		t.Fatalf("failed to add member: %v", err)
	}

	err = service.RemoveMember(
		context.Background(),
		organisation.Id,
		ownerId,
		userId,
	)

	if err != nil {
		t.Fatalf("failed to remove member: %v", err)
	}

	_, err = repo.GetOrganisationMember(
		context.Background(),
		organisation.Id,
		userId,
	)

	if !errors.Is(err, ErrOrganisationMemberNotFound) {
		t.Fatalf("expected ErrOrganisationMemberNotFound, got %v", err)
	}
}

func TestService_RemoveMember_OwnerProtection(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	service, err := NewService(repo)
	if err != nil {
		t.Fatalf("failed to create service: %v", err)
	}

	ownerId := createTestUser(t, pool)

	organisation, err := service.CreateOrganisation(
		context.Background(),
		ownerId,
		CreateOrganisationParams{
			Name: "Test Organisation",
			Slug: "test-org-" + uuid.NewString(),
		},
	)
	if err != nil {
		t.Fatalf("failed to create organisation: %v", err)
	}

	err = service.RemoveMember(
		context.Background(),
		organisation.Id,
		ownerId,
		ownerId,
	)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	member, err := repo.GetOrganisationMember(
		context.Background(),
		organisation.Id,
		ownerId,
	)
	if err != nil {
		t.Fatalf("failed to fetch owner membership: %v", err)
	}

	if member.Role != "owner" {
		t.Errorf("expected owner role, got %q", member.Role)
	}
}

func TestService_UpdateMemberRole_Success(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	service, err := NewService(repo)
	if err != nil {
		t.Fatalf("failed to create service: %v", err)
	}

	ownerId := createTestUser(t, pool)
	userId := createTestUser(t, pool)

	organisation, err := service.CreateOrganisation(
		context.Background(),
		ownerId,
		CreateOrganisationParams{
			Name: "Test Organisation",
			Slug: "test-org-" + uuid.NewString(),
		},
	)
	if err != nil {
		t.Fatalf("failed to create organisation: %v", err)
	}

	err = service.AddMember(
		context.Background(),
		organisation.Id,
		ownerId,
		userId,
		"member",
	)
	if err != nil {
		t.Fatalf("failed to add member: %v", err)
	}

	err = service.UpdateMemberRole(
		context.Background(),
		organisation.Id,
		ownerId,
		userId,
		"admin",
	)

	if err != nil {
		t.Fatalf("failed to update member role: %v", err)
	}

	member, err := repo.GetOrganisationMember(
		context.Background(),
		organisation.Id,
		userId,
	)
	if err != nil {
		t.Fatalf("failed to fetch member: %v", err)
	}

	if member.Role != "admin" {
		t.Errorf("expected admin role, got %q", member.Role)
	}
}

func TestService_UpdateMemberRole_OwnerProtection(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	service, err := NewService(repo)
	if err != nil {
		t.Fatalf("failed to create service: %v", err)
	}

	ownerId := createTestUser(t, pool)

	organisation, err := service.CreateOrganisation(
		context.Background(),
		ownerId,
		CreateOrganisationParams{
			Name: "Test Organisation",
			Slug: "test-org-" + uuid.NewString(),
		},
	)
	if err != nil {
		t.Fatalf("failed to create organisation: %v", err)
	}

	err = service.UpdateMemberRole(
		context.Background(),
		organisation.Id,
		ownerId,
		ownerId,
		"member",
	)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	member, err := repo.GetOrganisationMember(
		context.Background(),
		organisation.Id,
		ownerId,
	)
	if err != nil {
		t.Fatalf("failed to fetch owner membership: %v", err)
	}

	if member.Role != "owner" {
		t.Errorf("expected owner role, got %q", member.Role)
	}
}

func TestService_UpdateMemberRole_InvalidRole(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	service, err := NewService(repo)
	if err != nil {
		t.Fatalf("failed to create service: %v", err)
	}

	err = service.UpdateMemberRole(
		context.Background(),
		uuid.New(),
		uuid.New(),
		uuid.New(),
		"invalid",
	)

	if err == nil {
		t.Fatal("expected invalid role error, got nil")
	}

	if err.Error() != "update member role: invalid role" {
		t.Fatalf("unexpected error: %v", err)
	}
}
