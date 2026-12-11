package users

import (
	"context"
	"testing"

	"github.com/google/uuid"
)

type mockUserRepository struct {
	users map[string]*User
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
		LastName: "Paul",
		Email: uuid.NewString() + "@example.com",
		Password: "StrongPassword123!",
	}

	user, err := service.CreateUser(context.Background(), params)
	if err != nil {
		t.Fatalf("failed to create user: %v", err)
	}

	if user == nil {
		t.Fatal("expected user, got nil")
	}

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

	savedUser, err := service.repo.GetUserByEmail(context.Background(), user.Email)
	if err != nil {
		t.Fatalf("failed to retrieve user from database: %v", err)
	}

	if savedUser.ID != user.ID {
		t.Errorf("expected saved user ID %v, got %v", user.ID, savedUser.ID)
	}
}

// func TestService_CreateUser_Validation(t *testing.T) {
// 	pool := setupTestDB(t)

// 	repo, err := NewRepository(pool)
// 	if err != nil {
// 		t.Fatalf("failed to create repository: %v", err)
// 	}


// }