package organisations

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/vaidusdp/chronos/internal/auth"
)

func TestHandler_CreateOrganisation_Success(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	service, err := NewService(repo)
	if err != nil {
		t.Fatalf("failed to create service: %v", err)
	}

	handler, err := NewHandler(service)
	if err != nil {
		t.Fatalf("failed to create handler: %v", err)
	}

	userId := createTestUser(t, pool)

	secret := []byte("test-secret")

	token, err := auth.GenerateAccessToken(userId, secret, time.Hour)
	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}

	body := createOrganisationRequest{
		Name: "Test Organisation",
		Slug: "test-org-" + uuid.NewString(),
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("failed to marshal request: %v", err)
	}

	req := httptest.NewRequest(
		http.MethodPost,
		"/organisations",
		bytes.NewBuffer(jsonBody),
	)

	req.Header.Set("Authorization", "Bearer "+token)

	recorder := httptest.NewRecorder()

	auth.AuthMiddleware(secret)(
		http.HandlerFunc(handler.CreateOrganisation),
	).ServeHTTP(recorder, req)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d",
			http.StatusCreated,
			recorder.Code,
		)
	}
}

func TestHandler_CreateOrganisation_InvalidJSON(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	service, err := NewService(repo)
	if err != nil {
		t.Fatalf("failed to create service: %v", err)
	}

	handler, err := NewHandler(service)
	if err != nil {
		t.Fatalf("failed to create handler: %v", err)
	}

	req := httptest.NewRequest(
		http.MethodPost,
		"/organisations",
		bytes.NewBufferString("{invalid json"),
	)

	recorder := httptest.NewRecorder()

	handler.CreateOrganisation(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d",
			http.StatusBadRequest,
			recorder.Code,
		)
	}
}

func TestHandler_CreateOrganisation_EmptyName(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	service, err := NewService(repo)
	if err != nil {
		t.Fatalf("failed to create service: %v", err)
	}

	handler, err := NewHandler(service)
	if err != nil {
		t.Fatalf("failed to create handler: %v", err)
	}

	body := createOrganisationRequest{
		Name: "",
		Slug: "test-org",
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("failed to marshal request: %v", err)
	}

	req := httptest.NewRequest(
		http.MethodPost,
		"/organisations",
		bytes.NewBuffer(jsonBody),
	)

	recorder := httptest.NewRecorder()

	handler.CreateOrganisation(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d",
			http.StatusBadRequest,
			recorder.Code,
		)
	}
}

func TestHandler_CreateOrganisation_EmptySlug(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	service, err := NewService(repo)
	if err != nil {
		t.Fatalf("failed to create service: %v", err)
	}

	handler, err := NewHandler(service)
	if err != nil {
		t.Fatalf("failed to create handler: %v", err)
	}

	body := createOrganisationRequest{
		Name: "Test Organisation",
		Slug: "",
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("failed to marshal request: %v", err)
	}

	req := httptest.NewRequest(
		http.MethodPost,
		"/organisations",
		bytes.NewBuffer(jsonBody),
	)

	recorder := httptest.NewRecorder()

	handler.CreateOrganisation(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d",
			http.StatusBadRequest,
			recorder.Code,
		)
	}
}

func TestHandler_CreateOrganisation_Unauthorized(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	service, err := NewService(repo)
	if err != nil {
		t.Fatalf("failed to create service: %v", err)
	}

	handler, err := NewHandler(service)
	if err != nil {
		t.Fatalf("failed to create handler: %v", err)
	}

	body := createOrganisationRequest{
		Name: "Test Organisation",
		Slug: "test-org",
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("failed to marshal request: %v", err)
	}

	req := httptest.NewRequest(
		http.MethodPost,
		"/organisations",
		bytes.NewBuffer(jsonBody),
	)

	recorder := httptest.NewRecorder()

	handler.CreateOrganisation(recorder, req)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d",
			http.StatusUnauthorized,
			recorder.Code,
		)
	}
}

func TestHandler_AddMember_Success(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	service, err := NewService(repo)
	if err != nil {
		t.Fatalf("failed to create service: %v", err)
	}

	handler, err := NewHandler(service)
	if err != nil {
		t.Fatalf("failed to create handler: %v", err)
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

	secret := []byte("test-secret")

	token, err := auth.GenerateAccessToken(ownerId, secret, time.Hour)
	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}

	body := addMemberRequest{
		UserId: userId,
		Role:   "member",
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("failed to marshal request: %v", err)
	}

	req := httptest.NewRequest(
		http.MethodPost,
		"/organisations/"+organisation.Id.String()+"/members",
		bytes.NewBuffer(jsonBody),
	)

	req.SetPathValue("id", organisation.Id.String())
	req.Header.Set("Authorization", "Bearer "+token)

	recorder := httptest.NewRecorder()

	auth.AuthMiddleware(secret)(
		http.HandlerFunc(handler.AddMember),
	).ServeHTTP(recorder, req)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d",
			http.StatusCreated,
			recorder.Code,
		)
	}
}

func TestHandler_AddMember_InvalidOrganisationID(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	service, err := NewService(repo)
	if err != nil {
		t.Fatalf("failed to create service: %v", err)
	}

	handler, err := NewHandler(service)
	if err != nil {
		t.Fatalf("failed to create handler: %v", err)
	}

	req := httptest.NewRequest(
		http.MethodPost,
		"/organisations/invalid/members",
		nil,
	)

	req.SetPathValue("id", "invalid")

	recorder := httptest.NewRecorder()

	handler.AddMember(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d",
			http.StatusBadRequest,
			recorder.Code,
		)
	}
}

func TestHandler_AddMember_InvalidJSON(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	service, err := NewService(repo)
	if err != nil {
		t.Fatalf("failed to create service: %v", err)
	}

	handler, err := NewHandler(service)
	if err != nil {
		t.Fatalf("failed to create handler: %v", err)
	}

	req := httptest.NewRequest(
		http.MethodPost,
		"/organisations/"+uuid.NewString()+"/members",
		bytes.NewBufferString("{invalid json"),
	)

	req.SetPathValue("id", uuid.NewString())

	recorder := httptest.NewRecorder()

	handler.AddMember(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d",
			http.StatusBadRequest,
			recorder.Code,
		)
	}
}

func TestHandler_AddMember_Unauthorized(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	service, err := NewService(repo)
	if err != nil {
		t.Fatalf("failed to create service: %v", err)
	}

	handler, err := NewHandler(service)
	if err != nil {
		t.Fatalf("failed to create handler: %v", err)
	}

	body := addMemberRequest{
		UserId: uuid.New(),
		Role:   "member",
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("failed to marshal request: %v", err)
	}

	req := httptest.NewRequest(
		http.MethodPost,
		"/organisations/"+uuid.NewString()+"/members",
		bytes.NewBuffer(jsonBody),
	)

	req.SetPathValue("id", uuid.NewString())

	recorder := httptest.NewRecorder()

	handler.AddMember(recorder, req)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d",
			http.StatusUnauthorized,
			recorder.Code,
		)
	}
}

func TestRemoveMember_Success(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatal(err)
	}

	service, err := NewService(repo)
	if err != nil {
		t.Fatal(err)
	}

	handler, err := NewHandler(service)
	if err != nil {
		t.Fatal(err)
	}

	ownerId := createTestUser(t, pool)
	memberId := createTestUser(t, pool)

	organisation := &Organisation{
		Name: "Test Organisation",
		Slug: uuid.NewString(),
	}

	err = repo.CreateOrganisationWithOwner(context.Background(), organisation, ownerId)
	if err != nil {
		t.Fatal(err)
	}

	err = repo.CreateOrganisationMember(context.Background(), &OrganisationMember{
		OrganisationId: organisation.Id,
		UserId:         memberId,
		Role:           "member",
	})
	if err != nil {
		t.Fatal(err)
	}

	secret := []byte("test-secret")
	token, err := auth.GenerateAccessToken(ownerId, secret, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodDelete, "/organisations/"+organisation.Id.String()+"/members/"+memberId.String(), nil)
	req.SetPathValue("id", organisation.Id.String())
	req.SetPathValue("userId", memberId.String())
	req.Header.Set("Authorization", "Bearer "+token)

	recorder := httptest.NewRecorder()

	auth.AuthMiddleware(secret)(http.HandlerFunc(handler.RemoveMember)).ServeHTTP(recorder, req)

	if recorder.Code != http.StatusNoContent {
		t.Fatalf("expected status %d, got %d", http.StatusNoContent, recorder.Code)
	}
}

func TestRemoveMember_InvalidOrganisationID(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatal(err)
	}

	service, err := NewService(repo)
	if err != nil {
		t.Fatal(err)
	}

	handler, err := NewHandler(service)
	if err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodDelete, "/organisations/invalid/members/"+uuid.NewString(), nil)
	req.SetPathValue("id", "invalid")
	req.SetPathValue("userId", uuid.NewString())

	recorder := httptest.NewRecorder()

	handler.RemoveMember(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, recorder.Code)
	}
}

func TestRemoveMember_InvalidUserID(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatal(err)
	}

	service, err := NewService(repo)
	if err != nil {
		t.Fatal(err)
	}

	handler, err := NewHandler(service)
	if err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodDelete, "/organisations/"+uuid.NewString()+"/members/invalid", nil)
	req.SetPathValue("id", uuid.NewString())
	req.SetPathValue("userId", "invalid")

	recorder := httptest.NewRecorder()

	handler.RemoveMember(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, recorder.Code)
	}
}

func TestRemoveMember_Unauthorized(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatal(err)
	}

	service, err := NewService(repo)
	if err != nil {
		t.Fatal(err)
	}

	handler, err := NewHandler(service)
	if err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodDelete, "/organisations/"+uuid.NewString()+"/members/"+uuid.NewString(), nil)
	req.SetPathValue("id", uuid.NewString())
	req.SetPathValue("userId", uuid.NewString())

	recorder := httptest.NewRecorder()

	handler.RemoveMember(recorder, req)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, recorder.Code)
	}
}

func TestUpdateMemberRole_Success(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatal(err)
	}

	service, err := NewService(repo)
	if err != nil {
		t.Fatal(err)
	}

	handler, err := NewHandler(service)
	if err != nil {
		t.Fatal(err)
	}

	ownerId := createTestUser(t, pool)
	memberId := createTestUser(t, pool)

	organisation := &Organisation{
		Name: "Test Organisation",
		Slug: uuid.NewString(),
	}

	err = repo.CreateOrganisationWithOwner(context.Background(), organisation, ownerId)
	if err != nil {
		t.Fatal(err)
	}

	err = repo.CreateOrganisationMember(context.Background(), &OrganisationMember{
		OrganisationId: organisation.Id,
		UserId:         memberId,
		Role:           "member",
	})
	if err != nil {
		t.Fatal(err)
	}

	secret := []byte("test-secret")
	token, err := auth.GenerateAccessToken(ownerId, secret, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	body := `{"role":"admin"}`
	req := httptest.NewRequest(
		http.MethodPatch,
		"/organisations/"+organisation.Id.String()+"/members/"+memberId.String(),
		strings.NewReader(body),
	)

	req.SetPathValue("id", organisation.Id.String())
	req.SetPathValue("userId", memberId.String())
	req.Header.Set("Authorization", "Bearer "+token)

	recorder := httptest.NewRecorder()

	auth.AuthMiddleware(secret)(http.HandlerFunc(handler.UpdateMemberRole)).ServeHTTP(recorder, req)

	if recorder.Code != http.StatusNoContent {
		t.Fatalf("expected status %d, got %d", http.StatusNoContent, recorder.Code)
	}

	updatedMember, err := repo.GetOrganisationMember(context.Background(), organisation.Id, memberId)
	if err != nil {
		t.Fatal(err)
	}

	if updatedMember.Role != "admin" {
		t.Fatalf("expected role admin, got %s", updatedMember.Role)
	}
}

func TestUpdateMemberRole_InvalidOrganisationID(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatal(err)
	}

	service, err := NewService(repo)
	if err != nil {
		t.Fatal(err)
	}

	handler, err := NewHandler(service)
	if err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodPatch, "/organisations/invalid/members/"+uuid.NewString(), strings.NewReader(`{"role":"admin"}`))
	req.SetPathValue("id", "invalid")
	req.SetPathValue("userId", uuid.NewString())

	recorder := httptest.NewRecorder()

	handler.UpdateMemberRole(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, recorder.Code)
	}
}

func TestUpdateMemberRole_InvalidUserID(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatal(err)
	}

	service, err := NewService(repo)
	if err != nil {
		t.Fatal(err)
	}

	handler, err := NewHandler(service)
	if err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodPatch, "/organisations/"+uuid.NewString()+"/members/invalid", strings.NewReader(`{"role":"admin"}`))
	req.SetPathValue("id", uuid.NewString())
	req.SetPathValue("userId", "invalid")

	recorder := httptest.NewRecorder()

	handler.UpdateMemberRole(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, recorder.Code)
	}
}

func TestUpdateMemberRole_InvalidJSON(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatal(err)
	}

	service, err := NewService(repo)
	if err != nil {
		t.Fatal(err)
	}

	handler, err := NewHandler(service)
	if err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodPatch, "/organisations/"+uuid.NewString()+"/members/"+uuid.NewString(), strings.NewReader(`{"role":`))
	req.SetPathValue("id", uuid.NewString())
	req.SetPathValue("userId", uuid.NewString())

	recorder := httptest.NewRecorder()

	handler.UpdateMemberRole(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, recorder.Code)
	}
}

func TestUpdateMemberRole_Unauthorized(t *testing.T) {
	pool := setupTestDB(t)

	repo, err := NewRepository(pool)
	if err != nil {
		t.Fatal(err)
	}

	service, err := NewService(repo)
	if err != nil {
		t.Fatal(err)
	}

	handler, err := NewHandler(service)
	if err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodPatch, "/organisations/"+uuid.NewString()+"/members/"+uuid.NewString(), strings.NewReader(`{"role":"admin"}`))
	req.SetPathValue("id", uuid.NewString())
	req.SetPathValue("userId", uuid.NewString())

	recorder := httptest.NewRecorder()

	handler.UpdateMemberRole(recorder, req)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, recorder.Code)
	}
}
