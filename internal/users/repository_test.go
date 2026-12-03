package users

import (
	"context"
	"testing"
)

func TestCreateUser_NilUser(t *testing.T) {
	repo := &Repository{}

	err := repo.CreateUser(context.Background(), nil)
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
}
