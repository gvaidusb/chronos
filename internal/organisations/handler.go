package organisations

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/vaidusdp/chronos/internal/auth"
)

type Handler struct {
	s *Service
}

type createOrganisationRequest struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type addMemberRequest struct {
	UserId uuid.UUID `json:"userId"`
	Role   string    `json:"role"`
}

type updateMemberRoleRequest struct {
	Role string `json:"role"`
}

func NewHandler(s *Service) (*Handler, error) {
	if s == nil {
		return nil, errors.New("new organisation handler: service cannot be nil")
	}

	return &Handler{
		s: s,
	}, nil
}

func (h *Handler) CreateOrganisation(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)

	var req createOrganisationRequest

	err := decoder.Decode(&req)
	if err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(req.Name) == "" {
		http.Error(w, "invalid organisation name", http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(req.Slug) == "" {
		http.Error(w, "invalid organisation slug", http.StatusBadRequest)
		return
	}

	userId, ok := auth.UserIdFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized access", http.StatusUnauthorized)
		return
	}

	params := CreateOrganisationParams{
		Name: req.Name,
		Slug: req.Slug,
	}

	organisation, err := h.s.CreateOrganisation(r.Context(), userId, params)
	if err != nil {
		http.Error(w, "failed to create organisation", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	err = json.NewEncoder(w).Encode(organisation)
	if err != nil {
		return
	}
}

func (h *Handler) AddMember(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")

	orgId, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "Invalid UUID", http.StatusBadRequest)
		return
	}

	decoder := json.NewDecoder(r.Body)

	var req addMemberRequest

	err = decoder.Decode(&req)
	if err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	actorId, ok := auth.UserIdFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized access", http.StatusUnauthorized)
		return
	}

	err = h.s.AddMember(r.Context(), orgId, actorId, req.UserId, req.Role)
	if err != nil {
		if errors.Is(err, ErrOrganisationMemberNotFound) {
			http.Error(w, "unauthorized access", http.StatusForbidden)
			return
		}
		http.Error(w, "failed to add member", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	err = json.NewEncoder(w).Encode(req)
	if err != nil {
		return
	}
}

func (h *Handler) RemoveMember(w http.ResponseWriter, r *http.Request) {
	orgIdStr := r.PathValue("id")
	userIdStr := r.PathValue("userId")

	orgId, err := uuid.Parse(orgIdStr)
	if err != nil {
		http.Error(w, "Invalid organisation UUID", http.StatusBadRequest)
		return
	}

	userId, err := uuid.Parse(userIdStr)
	if err != nil {
		http.Error(w, "Invalid user UUID", http.StatusBadRequest)
		return
	}

	actorId, ok := auth.UserIdFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized access", http.StatusUnauthorized)
		return
	}

	err = h.s.RemoveMember(r.Context(), orgId, actorId, userId)
	if err != nil {
		if errors.Is(err, ErrOrganisationMemberNotFound) {
			http.Error(w, "organisation member not found", http.StatusNotFound)
			return
		}
		http.Error(w, "failed to remove member", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) UpdateMemberRole(w http.ResponseWriter, r *http.Request) {
	orgIdStr := r.PathValue("id")
	userIdStr := r.PathValue("userId")

	orgId, err := uuid.Parse(orgIdStr)
	if err != nil {
		http.Error(w, "Invalid organisation UUID", http.StatusBadRequest)
		return
	}

	userId, err := uuid.Parse(userIdStr)
	if err != nil {
		http.Error(w, "Invalid user UUID", http.StatusBadRequest)
		return
	}

	decoder := json.NewDecoder(r.Body)

	var req updateMemberRoleRequest

	err = decoder.Decode(&req)
	if err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	actorId, ok := auth.UserIdFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized access", http.StatusUnauthorized)
		return
	}

	err = h.s.UpdateMemberRole(r.Context(), orgId, actorId, userId, req.Role)
	if err != nil {
		if errors.Is(err, ErrOrganisationMemberNotFound) {
			http.Error(w, "organisation member not found", http.StatusNotFound)
			return
		}
		http.Error(w, "failed to update member role", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
