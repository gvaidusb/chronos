package organisations

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vaidusdp/chronos/internal/config"
)

func TestNewRepository_NilPool(t *testing.T) {
	repo, err := NewRepository(nil)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if repo != nil {
		t.Fatal("expected nil, got repo")
	}
}

func TestCreateOrganisation_NilOrganisation(t *testing.T) {
	repo := newTestRepository(t)

	err := repo.CreateOrganisation(context.Background(), nil)

	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestCreateOrganisation_EmptyName(t *testing.T) {
	repo := newTestRepository(t)

	organisation := &Organisation{
		Name: "",
		Slug: "test-" + uuid.NewString(),
	}

	err := repo.CreateOrganisation(context.Background(), organisation)

	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestCreateOrganisation_EmptySlug(t *testing.T) {
	repo := newTestRepository(t)

	organisation := &Organisation{
		Name: "Test Organisation",
		Slug: "",
	}

	err := repo.CreateOrganisation(context.Background(), organisation)

	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestCreateOrganisation_Success(t *testing.T) {
	repo := newTestRepository(t)

	organisation := &Organisation{
		Name: "Test Organisation",
		Slug: "test-" + uuid.NewString(),
	}

	err := repo.CreateOrganisation(context.Background(), organisation)
	if err != nil {
		t.Fatalf("failed to create organisation: %v", err)
	}

	if organisation.Id == uuid.Nil {
		t.Fatal("expected generated organisation ID, got nil")
	}

	if organisation.CreatedAt.IsZero() {
		t.Fatal("expected created_at to be set")
	}

	if organisation.UpdatedAt.IsZero() {
		t.Fatal("expected updated_at to be set")
	}
}

func TestGetOrganisationByID_InvalidID(t *testing.T) {
	repo := newTestRepository(t)

	organisation, err := repo.GetOrganisationByID(
		context.Background(),
		uuid.Nil,
	)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if organisation != nil {
		t.Fatal("expected nil organisation")
	}
}

func TestGetOrganisationByID_NotFound(t *testing.T) {
	repo := newTestRepository(t)

	organisation, err := repo.GetOrganisationByID(
		context.Background(),
		uuid.New(),
	)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if organisation != nil {
		t.Fatal("expected nil organisation")
	}

	if err != ErrOrganisationNotFound {
		t.Fatalf("expected ErrOrganisationNotFound, got %v", err)
	}
}

func TestGetOrganisationByID_Success(t *testing.T) {
	repo := newTestRepository(t)

	expectedOrganisation := createTestOrganisation(t, repo)

	organisation, err := repo.GetOrganisationByID(
		context.Background(),
		expectedOrganisation.Id,
	)

	if err != nil {
		t.Fatalf("failed to get organisation: %v", err)
	}

	if organisation.Id != expectedOrganisation.Id {
		t.Errorf("expected ID %v, got %v", expectedOrganisation.Id, organisation.Id)
	}

	if organisation.Name != expectedOrganisation.Name {
		t.Errorf("expected name %s, got %s", expectedOrganisation.Name, organisation.Name)
	}

	if organisation.Slug != expectedOrganisation.Slug {
		t.Errorf("expected slug %s, got %s", expectedOrganisation.Slug, organisation.Slug)
	}
}

func TestGetOrganisationByUserID_InvalidID(t *testing.T) {
	repo := newTestRepository(t)

	organisations, err := repo.GetOrganisationsByUserID(
		context.Background(),
		uuid.Nil,
	)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if organisations != nil {
		t.Fatal("expected nil organisations")
	}
}

func TestGetOrganisationByUserID_EmptyResult(t *testing.T) {
	repo := newTestRepository(t)

	userId := createTestUser(t, repo)

	organisations, err := repo.GetOrganisationsByUserID(
		context.Background(),
		userId,
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if organisations == nil {
		t.Fatal("expected empty slice, got nil")
	}

	if len(organisations) != 0 {
		t.Fatalf("expected 0 organisations, got %d", len(organisations))
	}
}

func TestGetOrganisationByUserID_Success(t *testing.T) {
	repo := newTestRepository(t)

	userId := createTestUser(t, repo)

	firstOrganisation := createTestOrganisation(t, repo)
	secondOrganisation := createTestOrganisation(t, repo)

	firstMember := &OrganisationMember{
		OrganisationId: firstOrganisation.Id,
		UserId:         userId,
		Role:           "owner",
	}

	secondMember := &OrganisationMember{
		OrganisationId: secondOrganisation.Id,
		UserId:         userId,
		Role:           "member",
	}

	if err := repo.CreateOrganisationMember(context.Background(), firstMember); err != nil {
		t.Fatalf("failed to create first membership: %v", err)
	}

	if err := repo.CreateOrganisationMember(context.Background(), secondMember); err != nil {
		t.Fatalf("failed to create second membership: %v", err)
	}

	organisations, err := repo.GetOrganisationsByUserID(
		context.Background(),
		userId,
	)

	if err != nil {
		t.Fatalf("failed to get organisations: %v", err)
	}

	if len(organisations) != 2 {
		t.Fatalf("expected 2 organisations, got %d", len(organisations))
	}
}

func TestCreateOrganisationMember_NilMember(t *testing.T) {
	repo := newTestRepository(t)

	err := repo.CreateOrganisationMember(context.Background(), nil)

	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestCreateOrganisationMember_InvalidOrganisationID(t *testing.T) {
	repo := newTestRepository(t)

	member := &OrganisationMember{
		OrganisationId: uuid.Nil,
		UserId:         uuid.New(),
		Role:           "member",
	}

	err := repo.CreateOrganisationMember(context.Background(), member)

	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestCreateOrganisationMember_InvalidUserID(t *testing.T) {
	repo := newTestRepository(t)

	member := &OrganisationMember{
		OrganisationId: uuid.New(),
		UserId:         uuid.Nil,
		Role:           "member",
	}

	err := repo.CreateOrganisationMember(context.Background(), member)

	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestCreateOrganisationMember_InvalidRole(t *testing.T) {
	repo := newTestRepository(t)

	member := &OrganisationMember{
		OrganisationId: uuid.New(),
		UserId:         uuid.New(),
		Role:           "superadmin",
	}

	err := repo.CreateOrganisationMember(context.Background(), member)

	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestCreateOrganisationMember_Success(t *testing.T) {
	repo := newTestRepository(t)

	organisation := createTestOrganisation(t, repo)
	userId := createTestUser(t, repo)

	member := &OrganisationMember{
		OrganisationId: organisation.Id,
		UserId:         userId,
		Role:           "owner",
	}

	err := repo.CreateOrganisationMember(context.Background(), member)
	if err != nil {
		t.Fatalf("failed to create organisation member: %v", err)
	}

	if member.Id == uuid.Nil {
		t.Fatal("expected generated membership ID, got nil")
	}

	if member.JoinedAt.IsZero() {
		t.Fatal("expected joined_at to be set")
	}
}

func TestCreateOrganisationMember_Duplicate(t *testing.T) {
	repo := newTestRepository(t)

	organisation := createTestOrganisation(t, repo)
	userId := createTestUser(t, repo)

	member := &OrganisationMember{
		OrganisationId: organisation.Id,
		UserId:         userId,
		Role:           "owner",
	}

	err := repo.CreateOrganisationMember(context.Background(), member)
	if err != nil {
		t.Fatalf("failed to create first membership: %v", err)
	}

	duplicateMember := &OrganisationMember{
		OrganisationId: organisation.Id,
		UserId:         userId,
		Role:           "member",
	}

	err = repo.CreateOrganisationMember(context.Background(), duplicateMember)

	if err == nil {
		t.Fatal("expected duplicate membership error, got nil")
	}
}

// Test helpers

func newTestRepository(t *testing.T) *Repository {
	t.Helper()

	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	return repo
}

func createTestOrganisation(t *testing.T, repo *Repository) *Organisation {
	t.Helper()

	organisation := &Organisation{
		Name: "Test Organisation",
		Slug: "test-" + uuid.NewString(),
	}

	err := repo.CreateOrganisation(context.Background(), organisation)
	if err != nil {
		t.Fatalf("failed to create test organisation: %v", err)
	}

	return organisation
}

func createTestUser(t *testing.T, repo *Repository) uuid.UUID {
	t.Helper()

	var userId uuid.UUID

	query := `INSERT INTO users (
		first_name,
		last_name,
		email,
		password_hash
	) VALUES ($1, $2, $3, $4)
	RETURNING id;`

	err := repo.pool.QueryRow(
		context.Background(),
		query,
		"Test",
		"User",
		"test-"+uuid.NewString()+"@example.com",
		"test-password-hash",
	).Scan(&userId)

	if err != nil {
		t.Fatalf("failed to create test user: %v", err)
	}

	return userId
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
		t.Fatalf("failed to create database: %v", err)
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

func TestCreateOrganisationWithOwner_Success(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	userId := createTestUser(t, repo)

	organisation := &Organisation{
		Name: "Test Organisation",
		Slug: "test-org-" + uuid.NewString(),
	}

	err = repo.CreateOrganisationWithOwner(context.Background(), organisation, userId)
	if err != nil {
		t.Fatalf("failed to create organisation with owner: %v", err)
	}

	if organisation.Id == uuid.Nil {
		t.Fatal("expected organisation ID, got nil")
	}

	var organisationName string

	err = pool.QueryRow(
		context.Background(),
		`SELECT name FROM organisations WHERE id = $1`,
		organisation.Id,
	).Scan(&organisationName)

	if err != nil {
		t.Fatalf("failed to fetch organisation: %v", err)
	}

	if organisationName != organisation.Name {
		t.Errorf("expected organisation name %q, got %q", organisation.Name, organisationName)
	}

	var role string

	err = pool.QueryRow(
		context.Background(),
		`SELECT role
		 FROM organisation_members
		 WHERE organisation_id = $1 AND user_id = $2`,
		organisation.Id,
		userId,
	).Scan(&role)

	if err != nil {
		t.Fatalf("failed to fetch organisation membership: %v", err)
	}

	if role != "owner" {
		t.Errorf("expected role owner, got %q", role)
	}
}

func TestCreateOrganisationWithOwner_InvalidUserID(t *testing.T) {
	repo := newTestRepository(t)

	organisation := &Organisation{
		Name: "Test Organisation",
		Slug: "test-" + uuid.NewString(),
	}

	err := repo.CreateOrganisationWithOwner(
		context.Background(),
		organisation,
		uuid.Nil,
	)

	if err == nil {
		t.Fatal("expected error for invalid user ID, got nil")
	}

	if organisation.Id != uuid.Nil {
		t.Fatal("expected organisation ID to remain nil")
	}
}

func TestCreateOrganisationWithOwner_InvalidUserForeignKey(t *testing.T) {
	repo := newTestRepository(t)

	organisation := &Organisation{
		Name: "Rollback Organisation",
		Slug: "rollback-" + uuid.NewString(),
	}

	invalidUserId := uuid.New()

	err := repo.CreateOrganisationWithOwner(
		context.Background(),
		organisation,
		invalidUserId,
	)

	if err == nil {
		t.Fatal("expected foreign key error, got nil")
	}

	var count int

	err = repo.pool.QueryRow(
		context.Background(),
		`SELECT COUNT(*) FROM organisations WHERE slug = $1`,
		organisation.Slug,
	).Scan(&count)

	if err != nil {
		t.Fatalf("failed to check organisation: %v", err)
	}

	if count != 0 {
		t.Fatalf("expected organisation to be rolled back, found %d", count)
	}
}

func TestCreateOrganisationWithOwner_DuplicateSlug(t *testing.T) {
	repo := newTestRepository(t)

	userId := createTestUser(t, repo)

	// Create the first organisation.
	existingOrganisation := createTestOrganisation(t, repo)

	// Attempt to create another organisation with the same slug.
	duplicateOrganisation := &Organisation{
		Name: "Another Organisation",
		Slug: existingOrganisation.Slug,
	}

	err := repo.CreateOrganisationWithOwner(
		context.Background(),
		duplicateOrganisation,
		userId,
	)

	if err == nil {
		t.Fatal("expected duplicate slug error, got nil")
	}

	var count int

	err = repo.pool.QueryRow(
		context.Background(),
		`SELECT COUNT(*) FROM organisations WHERE slug = $1`,
		existingOrganisation.Slug,
	).Scan(&count)

	if err != nil {
		t.Fatalf("failed to count organisations: %v", err)
	}

	if count != 1 {
		t.Fatalf("expected 1 organisation, got %d", count)
	}
}
