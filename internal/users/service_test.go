package users

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
)

type errorUserRepository struct {
	err error
}

func (m *errorUserRepository) GetUserByEmail(
	ctx context.Context,
	email string,
) (*User, error) {
	return nil, m.err
}

func (m *errorUserRepository) CreateUser(
	ctx context.Context,
	user *User,
) error {
	return errors.New("unexpected CreateUser call")
}

func TestService_CreateUser_Success(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	service, err := NewService(repo)
	if err != nil {
		t.Fatalf("failed to create service: %v", err)
	}

	params := CreateUserParams{
		FirstName: "Jake",
		LastName:  "Paul",
		Email:     uuid.NewString() + "@example.com",
		Password:  "StrongPassword123!",
	}

	user, err := service.CreateUser(context.Background(), params)
	if err != nil {
		t.Fatalf("failed to create user: %v", err)
	}

	if user == nil {
		t.Fatal("expected user, got nil")
	}

	t.Cleanup(func() {
		_, err := pool.Exec(
			context.Background(),
			`DELETE FROM users WHERE id = $1`,
			user.ID,
		)
		if err != nil {
			t.Errorf("failed to clean up test user: %v", err)
		}
	})

	if user.FirstName != params.FirstName {
		t.Errorf("expected first name %q, got %q", params.FirstName, user.FirstName)
	}

	if user.LastName != params.LastName {
		t.Errorf("expected last name %q, got %q", params.LastName, user.LastName)
	}

	if user.Email != params.Email {
		t.Errorf("expected email %q, got %q", params.Email, user.Email)
	}

	if user.Status != "active" {
		t.Errorf("expected status %q, got %q", "active", user.Status)
	}

	if user.PasswordHash == params.Password {
		t.Error("password should be hashed, not stored as plaintext")
	}

	valid, err := VerifyPassword(params.Password, user.PasswordHash)
	if err != nil {
		t.Fatalf("failed to verify password: %v", err)
	}

	if !valid {
		t.Error("password hash does not match original password")
	}

	savedUser, err := repo.GetUserByEmail(context.Background(), user.Email)
	if err != nil {
		t.Fatalf("failed to retrieve user from database: %v", err)
	}

	if savedUser.ID != user.ID {
		t.Errorf("expected saved user ID %v, got %v", user.ID, savedUser.ID)
	}
}

func TestService_CreateUser_Validation(t *testing.T) {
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
		params CreateUserParams
		want   string
	}{
		{
			name: "empty first name",
			params: CreateUserParams{
				FirstName: "",
				LastName:  "Doe",
				Email:     "johndoe@example.com",
				Password:  "StrongPassword123!",
			},
			want: "create user: first name cannot be empty",
		},
		{
			name: "whitespace first name",
			params: CreateUserParams{
				FirstName: "   ",
				LastName:  "Doe",
				Email:     "johndoe@example.com",
				Password:  "StrongPassword123!",
			},
			want: "create user: first name cannot be empty",
		},
		{
			name: "empty last name",
			params: CreateUserParams{
				FirstName: "John",
				LastName:  "",
				Email:     "johndoe@example.com",
				Password:  "StrongPassword123!",
			},
			want: "create user: last name cannot be empty",
		},
		{
			name: "whitespace last name",
			params: CreateUserParams{
				FirstName: "John",
				LastName:  "   ",
				Email:     "johndoe@example.com",
				Password:  "StrongPassword123!",
			},
			want: "create user: last name cannot be empty",
		},
		{
			name: "empty email",
			params: CreateUserParams{
				FirstName: "John",
				LastName:  "Doe",
				Email:     "",
				Password:  "StrongPassword123!",
			},
			want: "create user: email cannot be empty",
		},
		{
			name: "whitespace email",
			params: CreateUserParams{
				FirstName: "John",
				LastName:  "Doe",
				Email:     "   ",
				Password:  "StrongPassword123!",
			},
			want: "create user: email cannot be empty",
		},
		{
			name: "empty password",
			params: CreateUserParams{
				FirstName: "John",
				LastName:  "Doe",
				Email:     "johndoe@example.com",
				Password:  "",
			},
			want: "create user: password cannot be empty",
		},
		{
			name: "whitespace password",
			params: CreateUserParams{
				FirstName: "John",
				LastName:  "Doe",
				Email:     "johndoe@example.com",
				Password:  "   ",
			},
			want: "create user: password cannot be empty",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user, err := service.CreateUser(context.Background(), tt.params)

			if err == nil {
				t.Fatal("expected error, got nil")
			}

			if user != nil {
				t.Fatalf("expected nil user, got %+v", user)
			}

			if err.Error() != tt.want {
				t.Fatalf("expected error %q, got %q", tt.want, err.Error())
			}
		})
	}
}

func TestService_CreateUser_DuplicateEmail(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	service, err := NewService(repo)
	if err != nil {
		t.Fatalf("failed to create service: %v", err)
	}

	firstUserParams := &CreateUserParams{
		FirstName: "Jake",
		LastName:  "Paul",
		Email:     uuid.NewString() + "@example.com",
		Password:  "UniquePass",
	}

	firstUser, err := service.CreateUser(context.Background(), *firstUserParams)
	if err != nil {
		t.Fatalf("failed to create user: %v", err)
	}

	t.Cleanup(func() {
		_, err := pool.Exec(
			context.Background(),
			`DELETE FROM users WHERE id = $1`,
			firstUser.ID,
		)
		if err != nil {
			t.Errorf("failed to clean up test user: %v", err)
		}
	})

	secondUserParams := &CreateUserParams{
		FirstName: "Jhake",
		LastName:  "Pole",
		Email:     firstUser.Email,
		Password:  "UniquePass1234",
	}

	secondUser, err := service.CreateUser(context.Background(), *secondUserParams)

	if err == nil {
		t.Fatal("expected duplicate email error, got nil")
	}

	if secondUser != nil {
		t.Fatalf("expected nil, got %+v", secondUser)
	}

	if err.Error() != "create user: email already exists" {
		t.Fatalf("expected error %q, got %q",
			"create user: email already exists", err.Error())
	}

	user, err := repo.GetUserByEmail(context.Background(), firstUserParams.Email)
	if err != nil {
		t.Fatalf("failed to retrieve original user: %v", err)
	}

	if user.ID != firstUser.ID {
		t.Fatalf("expected user ID %v, got %v", firstUser.ID, user.ID)
	}
}

func TestService_CreateUser_RepositoryError(t *testing.T) {
	expectedErr := errors.New("database connection failed")

	repo := &errorUserRepository{
		err: expectedErr,
	}

	service, err := NewService(repo)
	if err != nil {
		t.Fatalf("failed to create service: %v", err)
	}

	params := CreateUserParams{
		FirstName: "Jake",
		LastName:  "Paul",
		Email:     uuid.NewString() + "@example.com",
		Password:  "StrongPassword123!",
	}

	user, err := service.CreateUser(context.Background(), params)

	if err == nil {
		t.Fatal("expected repository error, got nil")
	}

	if user != nil {
		t.Fatalf("expected nil user, got %+v", user)
	}

	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected wrapped error %v, got %v", expectedErr, err)
	}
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
