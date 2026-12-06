package users

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vaidusdp/chronos/internal/config"
)

func TestCreateUser_NilUser(t *testing.T) {
	repo := &Repository{}

	err := repo.CreateUser(context.Background(), nil)
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
}

func TestCreateUser_Validation(t *testing.T) {
	tests := []struct {
		name string
		user User
		want string
	}{
		{
			name: "empty first name",
			user: User{
				FirstName:    "",
				LastName:     "Doe",
				Email:        "jhondoe@gmail.com",
				PasswordHash: "$argon2id$test-hash-placeholder",
			},
			want: "create user: first name cannot be empty",
		},
		{
			name: "empty last name",
			user: User{
				FirstName:    "Jhon",
				LastName:     "",
				Email:        "jhondoe@gmail.com",
				PasswordHash: "$argon2id$test-hash-placeholder",
			},
			want: "create user: last name cannot be empty",
		},
		{
			name: "empty email",
			user: User{
				FirstName:    "Jhon",
				LastName:     "Doe",
				Email:        "",
				PasswordHash: "$argon2id$test-hash-placeholder",
			},
			want: "create user: email cannot be empty",
		},
		{
			name: "empty password",
			user: User{
				FirstName:    "Jhon",
				LastName:     "Doe",
				Email:        "jhondoe@gmail.com",
				PasswordHash: "",
			},
			want: "create user: encrypted password cannot be empty",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &Repository{}

			err := repo.CreateUser(context.Background(), &tt.user)
			if err == nil {
				t.Fatalf("expected err %q, got nil", tt.want)
			}

			if err.Error() != tt.want {
				t.Fatalf("expected err: %q, got %q", tt.want, err.Error())
			}
		})
	}
}

func TestCreateUser_Success(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	user := &User{
		FirstName:    "John",
		LastName:     "Doe",
		Email:        uuid.NewString() + "@example.com",
		PasswordHash: "$argon2id$test-hash-placeholder",
	}

	err = repo.CreateUser(context.Background(), user)
	if err != nil {
		t.Fatalf("failed to create user: %v", err)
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

	if user.ID == uuid.Nil {
		t.Fatal("expected generated user ID, got nil UUID")
	}

	if user.CreatedAt.IsZero() {
		t.Fatal("expected created_at to be populated")
	}

	if user.UpdatedAt.IsZero() {
		t.Fatal("expected updated_at to be populated")
	}

	var (
		firstName string
		lastName  string
		email     string
	)

	query := `SELECT first_name, last_name, email
			FROM users
			WHERE id = $1`

	err = pool.QueryRow(context.Background(), query, user.ID).Scan(&firstName, &lastName, &email)
	if err != nil {
		t.Fatalf("failed to scan user: %v", err)
	}

	if firstName != user.FirstName {
		t.Fatalf("expected first name %q, got %q", user.FirstName, firstName)
	}

	if lastName != user.LastName {
		t.Fatalf("expected last name %q, got %q", user.LastName, lastName)
	}

	if email != user.Email {
		t.Fatalf("expected email %q, got %q", user.Email, email)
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

func TestGetUserByID_NotFound(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	id := uuid.New()

	user, err := repo.GetUserByID(context.Background(), id)

	if user != nil {
		t.Fatalf("expected nil user, got %+v", user)
	}

	if !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("expected ErrUserNotFound, got %v", err)
	}
}

func TestGetUserByID_Success(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	user := &User{
		FirstName:    "Jane",
		LastName:     "Doe",
		Email:        uuid.NewString() + "@example.com",
		PasswordHash: "$argon2id$test-hash-placeholder",
	}

	err = repo.CreateUser(context.Background(), user)
	if err != nil {
		t.Fatalf("failed to create test user: %v", err)
	}

	t.Cleanup(func() {
		_, cleanupErr := pool.Exec(context.Background(),
			"DELETE FROM users WHERE id = $1",
			user.ID)

		if cleanupErr != nil {
			t.Errorf("failed to clean up test user: %v", cleanupErr)
		}
	})

	retrievedUser, err := repo.GetUserByID(context.Background(), user.ID)
	if err != nil {
		t.Fatalf("failed to retrieve user: %v", err)
	}

	if retrievedUser.ID != user.ID {
		t.Errorf("expected ID %q, got %q", user.ID, retrievedUser.ID)
	}

	if retrievedUser.FirstName != user.FirstName {
		t.Errorf("expected FirstName %q, got %q", user.FirstName, retrievedUser.FirstName)
	}

	if retrievedUser.LastName != user.LastName {
		t.Errorf("expected LastName %q, got %q", user.LastName, retrievedUser.LastName)
	}

	if retrievedUser.Email != user.Email {
		t.Errorf("expected Email %q, got %q", user.Email, retrievedUser.Email)
	}

	if retrievedUser.Status != "active" {
		t.Errorf("expected status %q, got %q", "active", retrievedUser.Status)
	}

	if retrievedUser.PasswordHash != user.PasswordHash {
		t.Error("expected password hash does not match")
	}

	if retrievedUser.CreatedAt.IsZero() {
		t.Error("expected CreatedAt to be populated")
	}

	if retrievedUser.UpdatedAt.IsZero() {
		t.Error("expected UpdatedAt to be populated")
	}

	if retrievedUser.EmailVerifiedAt != nil {
		t.Error("expected EmailVerifiedAt to be nil")
	}

	if retrievedUser.LastLoginAt != nil {
		t.Error("expected LastLoginAt to be nil")
	}
}

func TestGetUserByEmail_NotFound(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	user, err := repo.GetUserByEmail(context.Background(), uuid.NewString()+"@example.com")

	if user != nil {
		t.Fatalf("expected nil user, got %+v", user)
	}

	if !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("expected ErrUserNotFound, got %v", err)
	}
}

func TestGetUserByEmail_Success(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatalf("failed to create new repository: %v", err)
	}

	user := &User{
		FirstName:    "Jynxi",
		LastName:     "Doe",
		Email:        uuid.NewString() + "@example.com",
		PasswordHash: "$argon2id$test-hash-placeholder",
	}

	err = repo.CreateUser(context.Background(), user)
	if err != nil {
		t.Fatalf("failed to create test user: %v", err)
	}

	t.Cleanup(func() {
		_, cleanupErr := pool.Exec(context.Background(),
			"DELETE FROM users WHERE email = $1",
			user.Email)

		if cleanupErr != nil {
			t.Errorf("failed to clean up test user: %v", cleanupErr)
		}
	})

	retrievedUser, err := repo.GetUserByEmail(context.Background(), user.Email)
	if err != nil {
		t.Fatalf("failed to retrieve user: %v", err)
	}

	if retrievedUser.ID != user.ID {
		t.Errorf("expected ID %q, got %q", user.ID, retrievedUser.ID)
	}

	if retrievedUser.FirstName != user.FirstName {
		t.Errorf("expected FirstName %q, got %q", user.FirstName, retrievedUser.FirstName)
	}

	if retrievedUser.LastName != user.LastName {
		t.Errorf("expected LastName %q, got %q", user.LastName, retrievedUser.LastName)
	}

	if retrievedUser.Email != user.Email {
		t.Errorf("expected Email %q, got %q", user.Email, retrievedUser.Email)
	}

	if retrievedUser.Status != "active" {
		t.Errorf("expected status %q, got %q", "active", retrievedUser.Status)
	}

	if retrievedUser.PasswordHash != user.PasswordHash {
		t.Error("expected password hash does not match")
	}

	if retrievedUser.CreatedAt.IsZero() {
		t.Error("expected CreatedAt to be populated")
	}

	if retrievedUser.UpdatedAt.IsZero() {
		t.Error("expected UpdatedAt to be populated")
	}

	if retrievedUser.EmailVerifiedAt != nil {
		t.Error("expected EmailVerifiedAt to be nil")
	}

	if retrievedUser.LastLoginAt != nil {
		t.Error("expected LastLoginAt to be nil")
	}
}
