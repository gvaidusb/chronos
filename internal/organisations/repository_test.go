package organisations

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vaidusdp/chronos/internal/config"
	"github.com/vaidusdp/chronos/internal/users"
)

func TestCreateOrganisation_NilOrganisation(t *testing.T) {
	repo := &Repository{}

	err := repo.CreateOrganisation(context.Background(), nil)
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
}

func TestCreateOrganisation_Validation(t *testing.T) {
	tests := []struct {
		name string
		org  Organisation
		want string
	}{
		{
			name: "Empty name",
			org: Organisation{
				Name: "",
				Slug: "test-slug",
			},
			want: "create organisation: name cannot be empty",
		},
		{
			name: "Empty slug",
			org: Organisation{
				Name: "Test Org",
				Slug: "",
			},
			want: "create organisation: slug cannot be empty",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &Repository{}

			err := repo.CreateOrganisation(context.Background(), &tt.org)
			if err == nil {
				t.Fatalf("expected err %q, got nil", tt.want)
			}

			if err.Error() != tt.want {
				t.Fatalf("expected err: %q, got %q", tt.want, err.Error())
			}
		})
	}
}

func TestCreateOrganisation_Success(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	organisation := &Organisation{
		Name: "Test Organisation",
		Slug: uuid.NewString(),
	}

	err = repo.CreateOrganisation(context.Background(), organisation)
	if err != nil {
		t.Fatalf("failed to create organisation: %v", err)
	}

	t.Cleanup(func() {
		_, err := pool.Exec(
			context.Background(),
			"DELETE FROM organisations WHERE id = $1",
			organisation.Id,
		)
		if err != nil {
			t.Errorf("failed to clean up test organisation: %v", err)
		}
	})

	if organisation.Id == uuid.Nil {
		t.Fatal("expected generated organisation ID, got nil UUID")
	}

	if organisation.CreatedAt.IsZero() {
		t.Fatal("expected created_at to be populated")
	}

	if organisation.UpdatedAt.IsZero() {
		t.Fatal("expected updated_at to be populated")
	}

	var (
		name string
		slug string
	)

	query := `SELECT name, slug
			FROM organisations
			WHERE id = $1`

	err = pool.QueryRow(context.Background(), query, organisation.Id).Scan(&name, &slug)
	if err != nil {
		t.Fatalf("failed to scan organisation: %v", err)
	}

	if organisation.Name != name {
		t.Errorf("expected name %q, got %q", organisation.Name, name)
	}

	if organisation.Slug != slug {
		t.Errorf("expected slug %q, got %q", organisation.Slug, slug)
	}
}

func setupTestDB(t *testing.T) *pgxpool.Pool {
	t.Helper()

	config.LoadEnv()

	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Fatal("TEST_DATABASE_URL is not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatalf("failed to create database : %v", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		t.Fatalf("failed to connect to test database: %v", err)
	}

	t.Cleanup(func() {
		pool.Close()
	})

	return pool
}

func TestCreateOrganisation_DuplicateSlug(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	organisationSlug := uuid.NewString()

	firstOrganisation := &Organisation{
		Name: "Test Organisation 1",
		Slug: organisationSlug,
	}

	err = repo.CreateOrganisation(context.Background(), firstOrganisation)
	if err != nil {
		t.Fatalf("failed to create first organisation: %v", err)
	}

	t.Cleanup(func() {
		_, err := pool.Exec(
			context.Background(),
			"DELETE FROM organisations WHERE id = $1",
			firstOrganisation.Id,
		)
		if err != nil {
			t.Errorf("failed to clean up test organisation: %v", err)
		}
	})

	secondOrganisation := &Organisation{
		Name: "Test Organisation 2",
		Slug: organisationSlug,
	}

	err = repo.CreateOrganisation(context.Background(), secondOrganisation)
	if err == nil {
		t.Fatal("expected error for duplicate slug, got nil")
	}
}

func TestGetOrganisationByID_NotFound(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	id := uuid.New()

	organisation, err := repo.GetOrganisationByID(context.Background(), id)

	if organisation != nil {
		t.Fatalf("expected nil organisation, got %+v", organisation)
	}

	if !errors.Is(err, ErrOrganisationNotFound) {
		t.Fatalf("expected ErrOrganisationNotFound, got %v", err)
	}
}

func TestGetOrganisationByID_Success(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	organisation := &Organisation{
		Name: "Test Organisation",
		Slug: uuid.NewString(),
	}

	err = repo.CreateOrganisation(context.Background(), organisation)
	if err != nil {
		t.Fatalf("failed to create test organisation: %v", err)
	}

	t.Cleanup(func() {
		_, err := pool.Exec(
			context.Background(),
			"DELETE FROM organisations WHERE id = $1",
			organisation.Id,
		)
		if err != nil {
			t.Errorf("failed to clean up test organisation: %v", err)
		}
	})

	retrievedOrganisation, err := repo.GetOrganisationByID(context.Background(), organisation.Id)
	if err != nil {
		t.Fatalf("failed to retrieve organisation: %v", err)
	}

	if retrievedOrganisation.Id != organisation.Id {
		t.Errorf("expected ID %q, got %q", organisation.Id, retrievedOrganisation.Id)
	}

	if retrievedOrganisation.Name != organisation.Name {
		t.Errorf("expected name %q, got %q", organisation.Name, retrievedOrganisation.Name)
	}

	if retrievedOrganisation.Slug != organisation.Slug {
		t.Errorf("expected slug %q, got %q", organisation.Slug, retrievedOrganisation.Slug)
	}

	if retrievedOrganisation.CreatedAt.IsZero() {
		t.Error("expected created_at to be populated")
	}

	if retrievedOrganisation.UpdatedAt.IsZero() {
		t.Error("expected updated_at to be populated")
	}
}

func TestGetOrganisationByUserID_Success(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	userId := createTestUser(t, pool)

	firstOrganisation := &Organisation{
		Name: "Organisation One",
		Slug: uuid.NewString(),
	}

	secondOrganisation := &Organisation{
		Name: "Organisation Two",
		Slug: uuid.NewString(),
	}

	err = repo.CreateOrganisation(context.Background(), firstOrganisation)
	if err != nil {
		t.Fatalf("failed to create first organisation: %v", err)
	}

	err = repo.CreateOrganisation(context.Background(), secondOrganisation)
	if err != nil {
		t.Fatalf("failed to create second organisation: %v", err)
	}

	t.Cleanup(func() {
		_, err := pool.Exec(
			context.Background(),
			"DELETE FROM organisations WHERE id = $1",
			firstOrganisation.Id,
		)
		if err != nil {
			t.Errorf("failed to clean up first organisation: %v", err)
		}

		_, err = pool.Exec(
			context.Background(),
			"DELETE FROM organisations WHERE id = $1",
			secondOrganisation.Id,
		)
		if err != nil {
			t.Errorf("failed to clean up second organisation: %v", err)
		}
	})

	firstMember := &OrganisationMember{
		OrganisationId: firstOrganisation.Id,
		UserId:         userId,
		Role:           "member",
	}

	err = repo.CreateOrganisationMember(context.Background(), firstMember)
	if err != nil {
		t.Fatalf("failed to create first organisation member: %v", err)
	}

	secondMember := &OrganisationMember{
		OrganisationId: secondOrganisation.Id,
		UserId:         userId,
		Role:           "member",
	}

	err = repo.CreateOrganisationMember(context.Background(), secondMember)
	if err != nil {
		t.Fatalf("failed to create second organisation member: %v", err)
	}

	organisations, err := repo.GetOrganisationsByUserID(context.Background(), userId)
	if err != nil {
		t.Fatalf("failed to fetch organisations: %v", err)
	}

	if len(organisations) != 2 {
		t.Fatalf("expected 2 organisations, got %d", len(organisations))
	}

	foundFirstOrganisation := false
	foundSecondOrganisation := false

	for _, organisation := range organisations {
		if organisation.Id == firstOrganisation.Id {
			foundFirstOrganisation = true
		}

		if organisation.Id == secondOrganisation.Id {
			foundSecondOrganisation = true
		}
	}

	if !foundFirstOrganisation {
		t.Errorf("first organisation %s was not found", firstOrganisation.Id)
	}

	if !foundSecondOrganisation {
		t.Errorf("second organisation %s was not found", secondOrganisation.Id)
	}

}

func createTestUser(t *testing.T, pool *pgxpool.Pool) uuid.UUID {
	t.Helper()

	userRepo, err := users.NewRepository(pool)
	if err != nil {
		t.Fatalf("failed to create user repository: %v", err)
	}

	user := &users.User{
		FirstName:    "Test",
		LastName:     "User",
		Email:        uuid.NewString() + "@example.com",
		PasswordHash: "$argon2id$test-hash-placeholder",
	}

	err = userRepo.CreateUser(context.Background(), user)
	if err != nil {
		t.Fatalf("failed to create test user: %v", err)
	}

	t.Cleanup(func() {
		_, err := pool.Exec(
			context.Background(),
			"DELETE FROM users WHERE id = $1",
			user.ID,
		)
		if err != nil {
			t.Errorf("failed to clean up test user: %v", err)
		}
	})

	return user.ID
}

func TestGetOrganisationByUserID_Empty(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	userId := createTestUser(t, pool)

	organisations, err := repo.GetOrganisationsByUserID(context.Background(), userId)
	if err != nil {
		t.Fatalf("failed to fetch organisations: %v", err)
	}

	if organisations == nil {
		t.Fatal("expected empty slice, got nil")
	}

	if len(organisations) != 0 {
		t.Fatalf("expected 0 organisations, got %d", len(organisations))
	}
}

func TestCreateOrganisationMember_NilMember(t *testing.T) {
	repo := &Repository{}

	err := repo.CreateOrganisationMember(context.Background(), nil)
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
}

func TestCreateOrganisationMember_InvalidOrganisationID(t *testing.T) {
	repo := &Repository{}

	testMember := &OrganisationMember{
		OrganisationId: uuid.Nil,
		UserId:         uuid.New(),
		Role:           "member",
	}

	err := repo.CreateOrganisationMember(context.Background(), testMember)
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
}

func TestCreateOrganisationMember_InvalidUserID(t *testing.T) {
	repo := &Repository{}

	testMember := &OrganisationMember{
		OrganisationId: uuid.New(),
		UserId:         uuid.Nil,
		Role:           "member",
	}

	err := repo.CreateOrganisationMember(context.Background(), testMember)
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
}

func TestCreateOrganisationMember_InvalidRole(t *testing.T) {
	repo := &Repository{}

	testMember := &OrganisationMember{
		OrganisationId: uuid.New(),
		UserId:         uuid.New(),
		Role:           "invalid-role",
	}

	err := repo.CreateOrganisationMember(context.Background(), testMember)
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
}

func TestCreateOrganisationMember_Success(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	testUserId := createTestUser(t, pool)

	organisation := &Organisation{
		Name: "test-org",
		Slug: uuid.NewString(),
	}

	err = repo.CreateOrganisation(context.Background(), organisation)
	if err != nil {
		t.Fatalf("failed to create organisation: %v", err)
	}

	orgMember := &OrganisationMember{
		OrganisationId: organisation.Id,
		UserId:         testUserId,
		Role:           "member",
	}

	err = repo.CreateOrganisationMember(context.Background(), orgMember)
	if err != nil {
		t.Fatalf("failed to create organisation member: %v", err)
	}

	if orgMember.Id == uuid.Nil {
		t.Fatal("expected generated membership ID, got nil UUID")
	}

	if orgMember.JoinedAt.IsZero() {
		t.Fatal("expected joined_at to be populated")
	}

	var (
		organisationId uuid.UUID
		userId         uuid.UUID
		role           string
	)

	query := `SELECT organisation_id, user_id, role
			FROM organisation_members
			WHERE id = $1`

	err = pool.QueryRow(context.Background(), query, orgMember.Id).Scan(
		&organisationId,
		&userId,
		&role,
	)
	if err != nil {
		t.Fatalf("failed to retrieve organisation member: %v", err)
	}

	if organisationId != organisation.Id {
		t.Errorf("expected organisation ID %q, got %q", organisation.Id, organisationId)
	}

	if userId != testUserId {
		t.Errorf("expected user ID %q, got %q", testUserId, userId)
	}

	if role != "member" {
		t.Errorf("expected role %q, got %q", "member", role)
	}

	t.Cleanup(func() {
		_, err := pool.Exec(
			context.Background(),
			"DELETE FROM organisations WHERE id = $1",
			organisation.Id,
		)
		if err != nil {
			t.Errorf("failed to clean up test organisation: %v", err)
		}
	})
}

func TestCreateOrganisationMember_DuplicateMember(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	testUserId := createTestUser(t, pool)

	organisation := &Organisation{
		Name: "Test Organisation",
		Slug: uuid.NewString(),
	}

	err = repo.CreateOrganisation(context.Background(), organisation)
	if err != nil {
		t.Fatalf("failed to create organisation: %v", err)
	}

	t.Cleanup(func() {
		_, err := pool.Exec(
			context.Background(),
			"DELETE FROM organisations WHERE id = $1",
			organisation.Id,
		)
		if err != nil {
			t.Errorf("failed to clean up test organisation: %v", err)
		}
	})

	firstMember := &OrganisationMember{
		OrganisationId: organisation.Id,
		UserId:         testUserId,
		Role:           "member",
	}

	err = repo.CreateOrganisationMember(context.Background(), firstMember)
	if err != nil {
		t.Fatalf("failed to create first organisation member: %v", err)
	}

	secondMember := &OrganisationMember{
		OrganisationId: organisation.Id,
		UserId:         testUserId,
		Role:           "member",
	}

	err = repo.CreateOrganisationMember(context.Background(), secondMember)
	if err == nil {
		t.Fatal("expected error for duplicate organisation member, got nil")
	}
}

func TestCreateOrganisationMember_InvalidForeignKeys(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	testUserId := createTestUser(t, pool)

	organisation := &Organisation{
		Name: "Test Organisation",
		Slug: uuid.NewString(),
	}

	err = repo.CreateOrganisation(context.Background(), organisation)
	if err != nil {
		t.Fatalf("failed to create organisation: %v", err)
	}

	t.Cleanup(func() {
		_, err := pool.Exec(
			context.Background(),
			"DELETE FROM organisations WHERE id = $1",
			organisation.Id,
		)
		if err != nil {
			t.Errorf("failed to clean up test organisation: %v", err)
		}
	})

	tests := []struct {
		name           string
		organisationId uuid.UUID
		userId         uuid.UUID
	}{
		{
			name:           "invalid organisation ID",
			organisationId: uuid.New(),
			userId:         testUserId,
		},
		{
			name:           "invalid user ID",
			organisationId: organisation.Id,
			userId:         uuid.New(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			member := &OrganisationMember{
				OrganisationId: tt.organisationId,
				UserId:         tt.userId,
				Role:           "member",
			}

			err := repo.CreateOrganisationMember(context.Background(), member)
			if err == nil {
				t.Fatal("expected foreign key error, got nil")
			}
		})
	}
}

func TestCreateOrganisationWithOwner_Success(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	testUserId := createTestUser(t, pool)

	organisation := &Organisation{
		Name: "Test Organisation",
		Slug: uuid.NewString(),
	}

	err = repo.CreateOrganisationWithOwner(context.Background(), organisation, testUserId)
	if err != nil {
		t.Fatalf("failed to create organisation with owner: %v", err)
	}

	t.Cleanup(func() {
		_, err := pool.Exec(
			context.Background(),
			"DELETE FROM organisations WHERE id = $1",
			organisation.Id,
		)
		if err != nil {
			t.Errorf("failed to clean up test organisation: %v", err)
		}
	})

	if organisation.Id == uuid.Nil {
		t.Fatal("expected generated organisation ID, got nil UUID")
	}

	if organisation.CreatedAt.IsZero() {
		t.Fatal("expected created_at to be populated")
	}

	if organisation.UpdatedAt.IsZero() {
		t.Fatal("expected updated_at to be populated")
	}

	var (
		userId uuid.UUID
		role   string
	)

	query := `SELECT user_id, role
			FROM organisation_members
			WHERE organisation_id = $1`

	err = pool.QueryRow(context.Background(), query, organisation.Id).Scan(&userId, &role)
	if err != nil {
		t.Fatalf("failed to retrieve organisation owner: %v", err)
	}

	if userId != testUserId {
		t.Errorf("expected user ID %q, got %q", testUserId, userId)
	}

	if role != "owner" {
		t.Errorf("expected role %q, got %q", "owner", role)
	}
}

func TestCreateOrganisationWithOwner_InvalidUserID(t *testing.T) {
	repo := &Repository{}

	organisation := &Organisation{
		Name: "Test Organisation",
		Slug: uuid.NewString(),
	}

	err := repo.CreateOrganisationWithOwner(context.Background(), organisation, uuid.Nil)
	if err == nil {
		t.Fatal("expected an error for invalid user ID, got nil")
	}
}

func TestCreateOrganisationWithOwner_InvalidUserForeignKey(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	organisation := &Organisation{
		Name: "Test Organisation",
		Slug: uuid.NewString(),
	}

	invalidUserId := uuid.New()

	err = repo.CreateOrganisationWithOwner(context.Background(), organisation, invalidUserId)
	if err == nil {
		t.Fatal("expected foreign key error, got nil")
	}

	var count int

	query := `SELECT COUNT(*)
			FROM organisations
			WHERE slug = $1`

	err = pool.QueryRow(context.Background(), query, organisation.Slug).Scan(&count)
	if err != nil {
		t.Fatalf("failed to check organisation: %v", err)
	}

	if count != 0 {
		t.Fatalf("expected organisation creation to rollback, found %d organisations", count)
	}
}

func TestCreateOrganisationWithOwner_DuplicateSlug(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	testUserId := createTestUser(t, pool)

	organisationSlug := uuid.NewString()

	firstOrganisation := &Organisation{
		Name: "First Organisation",
		Slug: organisationSlug,
	}

	err = repo.CreateOrganisationWithOwner(context.Background(), firstOrganisation, testUserId)
	if err != nil {
		t.Fatalf("failed to create first organisation: %v", err)
	}

	t.Cleanup(func() {
		_, err := pool.Exec(
			context.Background(),
			"DELETE FROM organisations WHERE id = $1",
			firstOrganisation.Id,
		)
		if err != nil {
			t.Errorf("failed to clean up first organisation: %v", err)
		}
	})

	secondOrganisation := &Organisation{
		Name: "Second Organisation",
		Slug: organisationSlug,
	}

	err = repo.CreateOrganisationWithOwner(context.Background(), secondOrganisation, testUserId)
	if err == nil {
		t.Fatal("expected duplicate slug error, got nil")
	}

	var count int

	query := `SELECT COUNT(*)
			FROM organisations
			WHERE slug = $1`

	err = pool.QueryRow(context.Background(), query, organisationSlug).Scan(&count)
	if err != nil {
		t.Fatalf("failed to check organisations: %v", err)
	}

	if count != 1 {
		t.Fatalf("expected 1 organisation, got %d", count)
	}
}

func TestGetOrganisationMember_Success(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	testUserId := createTestUser(t, pool)

	organisation := &Organisation{
		Name: "Test Org",
		Slug: "test-slug" + uuid.NewString(),
	}

	err = repo.CreateOrganisation(context.Background(), organisation)
	if err != nil {
		t.Fatalf("failed to create organisation: %v", err)
	}

	member := &OrganisationMember{
		OrganisationId: organisation.Id,
		UserId:         testUserId,
		Role:           "member",
	}

	repo.CreateOrganisationMember(context.Background(), member)

	savedMember, err := repo.GetOrganisationMember(context.Background(), organisation.Id, testUserId)
	if err != nil {
		t.Fatalf("failed to get organisation member: %v", err)
	}

	if savedMember == nil {
		t.Fatal("expected member, got nil")
	}

	if savedMember.OrganisationId != organisation.Id {
		t.Errorf("expected organisation ID %v, got %v", organisation.Id, savedMember.OrganisationId)
	}

	if savedMember.UserId != testUserId {
		t.Errorf("expected user ID %v, got %v", testUserId, savedMember.UserId)
	}

	if savedMember.Role != "member" {
		t.Errorf("expected role %q, got %q", "member", savedMember.Role)
	}
}

func TestGetOrganisationMember_NotFound(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	organisationId := uuid.New()
	userId := uuid.New()

	member, err := repo.GetOrganisationMember(context.Background(), organisationId, userId)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if member != nil {
		t.Fatalf("expected nil member, got %+v", member)
	}

	if !errors.Is(err, ErrOrganisationMemberNotFound) {
		t.Fatalf("expected ErrOrganisationMemberNotFound, got %v", err)
	}
}

func TestGetOrganisationMember_InvalidOrganisationID(t *testing.T) {
	repo := &Repository{}

	member, err := repo.GetOrganisationMember(context.Background(), uuid.Nil, uuid.New())

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if member != nil {
		t.Fatalf("expected nil member, got %+v", member)
	}

	if err.Error() != "get organisation member: invalid organisation id" {
		t.Fatalf("expected invalid organisation id error, got %v", err)
	}
}

func TestGetOrganisationMember_InvalidUserID(t *testing.T) {
	repo := &Repository{}

	member, err := repo.GetOrganisationMember(context.Background(), uuid.New(), uuid.Nil)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if member != nil {
		t.Fatalf("expected nil member, got %+v", member)
	}

	if err.Error() != "get organisation member: invalid user id" {
		t.Fatalf("expected invalid user id error, got %v", err)
	}
}

func TestGetOrganisationMembers_Success(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	firstUserId := createTestUser(t, pool)
	secondUserId := createTestUser(t, pool)

	organisation := &Organisation{
		Name: "Test Org",
		Slug: "test-slug-" + uuid.NewString(),
	}

	err = repo.CreateOrganisation(context.Background(), organisation)
	if err != nil {
		t.Fatalf("failed to create organisation: %v", err)
	}

	firstMember := &OrganisationMember{
		OrganisationId: organisation.Id,
		UserId:         firstUserId,
		Role:           "member",
	}

	err = repo.CreateOrganisationMember(context.Background(), firstMember)
	if err != nil {
		t.Fatalf("failed to create first organisation member: %v", err)
	}

	secondMember := &OrganisationMember{
		OrganisationId: organisation.Id,
		UserId:         secondUserId,
		Role:           "admin",
	}

	err = repo.CreateOrganisationMember(context.Background(), secondMember)
	if err != nil {
		t.Fatalf("failed to create second organisation member: %v", err)
	}

	members, err := repo.GetOrganisationMembers(context.Background(), organisation.Id)
	if err != nil {
		t.Fatalf("failed to get organisation members: %v", err)
	}

	if len(members) != 2 {
		t.Fatalf("expected 2 members, got %d", len(members))
	}

	if members[0].OrganisationId != organisation.Id {
		t.Errorf("expected organisation ID %v, got %v", organisation.Id, members[0].OrganisationId)
	}

	if members[1].OrganisationId != organisation.Id {
		t.Errorf("expected organisation ID %v, got %v", organisation.Id, members[1].OrganisationId)
	}

	foundFirstUser := false
	foundSecondUser := false

	for _, member := range members {
		if member.UserId == firstUserId && member.Role == "member" {
			foundFirstUser = true
		}

		if member.UserId == secondUserId && member.Role == "admin" {
			foundSecondUser = true
		}
	}

	if !foundFirstUser {
		t.Error("expected first user with member role")
	}

	if !foundSecondUser {
		t.Error("expected second user with admin role")
	}
}

func TestGetOrganisationMembers_Empty(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	organisation := &Organisation{
		Name: "Test Org",
		Slug: "test-slug-" + uuid.NewString(),
	}

	err = repo.CreateOrganisation(context.Background(), organisation)
	if err != nil {
		t.Fatalf("failed to create organisation: %v", err)
	}

	members, err := repo.GetOrganisationMembers(context.Background(), organisation.Id)
	if err != nil {
		t.Fatalf("failed to get organisation members: %v", err)
	}

	if members == nil {
		t.Fatal("expected empty slice, got nil")
	}

	if len(members) != 0 {
		t.Fatalf("expected 0 members, got %d", len(members))
	}
}

func TestGetOrganisationMembers_InvalidOrganisationID(t *testing.T) {
	repo := &Repository{}

	members, err := repo.GetOrganisationMembers(context.Background(), uuid.Nil)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if members != nil {
		t.Fatalf("expected nil members, got %+v", members)
	}

	if err.Error() != "get organisation member: invalid organisation id" {
		t.Fatalf("expected invalid organisation id error, got %v", err)
	}
}

func TestUpdateOrganisationMemberRole_Success(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	testUserId := createTestUser(t, pool)

	organisation := &Organisation{
		Name: "Test Org",
		Slug: "test-slug-" + uuid.NewString(),
	}

	err = repo.CreateOrganisation(context.Background(), organisation)
	if err != nil {
		t.Fatalf("failed to create organisation: %v", err)
	}

	member := &OrganisationMember{
		OrganisationId: organisation.Id,
		UserId:         testUserId,
		Role:           "member",
	}

	err = repo.CreateOrganisationMember(context.Background(), member)
	if err != nil {
		t.Fatalf("failed to create organisation member: %v", err)
	}

	err = repo.UpdateOrganisationMemberRole(
		context.Background(),
		organisation.Id,
		testUserId,
		"admin",
	)
	if err != nil {
		t.Fatalf("failed to update organisation member role: %v", err)
	}

	savedMember, err := repo.GetOrganisationMember(context.Background(), organisation.Id, testUserId)
	if err != nil {
		t.Fatalf("failed to get organisation member: %v", err)
	}

	if savedMember.Role != "admin" {
		t.Errorf("expected role %q, got %q", "admin", savedMember.Role)
	}
}

func TestUpdateOrganisationMemberRole_InvalidOrganisationID(t *testing.T) {
	repo := &Repository{}

	err := repo.UpdateOrganisationMemberRole(
		context.Background(),
		uuid.Nil,
		uuid.New(),
		"admin",
	)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if err.Error() != "update organisation member role: invalid organisation id" {
		t.Fatalf("expected invalid organisation id error, got %v", err)
	}
}

func TestUpdateOrganisationMemberRole_InvalidUserID(t *testing.T) {
	repo := &Repository{}

	err := repo.UpdateOrganisationMemberRole(
		context.Background(),
		uuid.New(),
		uuid.Nil,
		"admin",
	)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if err.Error() != "update organisation member role: invalid user id" {
		t.Fatalf("expected invalid user id error, got %v", err)
	}
}

func TestUpdateOrganisationMemberRole_InvalidRole(t *testing.T) {
	repo := &Repository{}

	err := repo.UpdateOrganisationMemberRole(
		context.Background(),
		uuid.New(),
		uuid.New(),
		"invalid",
	)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if err.Error() != "update organisation member role: invalid role" {
		t.Fatalf("expected invalid role error, got %v", err)
	}
}

func TestUpdateOrganisationMemberRole_NotFound(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	err = repo.UpdateOrganisationMemberRole(
		context.Background(),
		uuid.New(),
		uuid.New(),
		"admin",
	)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if !errors.Is(err, ErrOrganisationMemberNotFound) {
		t.Fatalf("expected ErrOrganisationMemberNotFound, got %v", err)
	}
}

func TestDeleteOrganisationMember_Success(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	testUserId := createTestUser(t, pool)

	organisation := &Organisation{
		Name: "Test Org",
		Slug: "test-slug-" + uuid.NewString(),
	}

	err = repo.CreateOrganisation(context.Background(), organisation)
	if err != nil {
		t.Fatalf("failed to create organisation: %v", err)
	}

	member := &OrganisationMember{
		OrganisationId: organisation.Id,
		UserId:         testUserId,
		Role:           "member",
	}

	err = repo.CreateOrganisationMember(context.Background(), member)
	if err != nil {
		t.Fatalf("failed to create organisation member: %v", err)
	}

	err = repo.DeleteOrganisationMember(
		context.Background(),
		organisation.Id,
		testUserId,
	)
	if err != nil {
		t.Fatalf("failed to delete organisation member: %v", err)
	}

	savedMember, err := repo.GetOrganisationMember(
		context.Background(),
		organisation.Id,
		testUserId,
	)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if savedMember != nil {
		t.Fatalf("expected nil member, got %+v", savedMember)
	}

	if !errors.Is(err, ErrOrganisationMemberNotFound) {
		t.Fatalf("expected ErrOrganisationMemberNotFound, got %v", err)
	}
}

func TestDeleteOrganisationMember_InvalidOrganisationID(t *testing.T) {
	repo := &Repository{}

	err := repo.DeleteOrganisationMember(
		context.Background(),
		uuid.Nil,
		uuid.New(),
	)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if err.Error() != "delete organisation member: invalid organisation id" {
		t.Fatalf("expected invalid organisation id error, got %v", err)
	}
}

func TestDeleteOrganisationMember_InvalidUserID(t *testing.T) {
	repo := &Repository{}

	err := repo.DeleteOrganisationMember(
		context.Background(),
		uuid.New(),
		uuid.Nil,
	)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if err.Error() != "delete organisation member: invalid user id" {
		t.Fatalf("expected invalid user id error, got %v", err)
	}
}

func TestDeleteOrganisationMember_NotFound(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	err = repo.DeleteOrganisationMember(
		context.Background(),
		uuid.New(),
		uuid.New(),
	)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if !errors.Is(err, ErrOrganisationMemberNotFound) {
		t.Fatalf("expected ErrOrganisationMemberNotFound, got %v", err)
	}
}
