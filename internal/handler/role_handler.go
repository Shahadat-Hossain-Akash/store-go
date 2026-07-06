package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"store-go/internal/domain"
	"store-go/internal/service"

	"github.com/go-chi/chi/v5"
)

type RoleHandler struct {
	svc *service.RoleService
}

type roleRequest struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func NewRoleHandler(role *service.RoleService) *RoleHandler {
	return &RoleHandler{svc: role}
}

func (h *RoleHandler) ListRoles(w http.ResponseWriter, r *http.Request) {
	roles, err := h.svc.ListRoles(r.Context())
	if err != nil {
		ErrorResponse(w, http.StatusInternalServerError, "failed to list roles")
		return
	}

	WriteJSON(w, http.StatusOK, ToRoleResponses(roles))
}

func (h *RoleHandler) GetRoleByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	role, err := h.svc.GetRoleByID(r.Context(), id)

	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			ErrorResponse(w, http.StatusNotFound, "role not found")
			return
		}
		ErrorResponse(w, http.StatusInternalServerError, "failed to get role")
		return
	}

	WriteJSON(w, http.StatusOK, ToRoleResponse(*role))
}

func (h *RoleHandler) CreateRole(w http.ResponseWriter, r *http.Request) {
	var role domain.Role
	if err := json.NewDecoder(r.Body).Decode(&role); err != nil {
		ErrorResponse(w, http.StatusBadRequest, "invalid request body")
		return
	}

	role = domain.Role{
		ID:   role.ID,
		Name: role.Name,
	}

	if err := h.svc.CreateRole(r.Context(), &role); err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidInput):
			ErrorResponse(w, http.StatusBadRequest, "invalid role data")

		case errors.Is(err, domain.ErrAlreadyExists):
			ErrorResponse(w, http.StatusConflict, "role already exists")

		default:
			ErrorResponse(w, http.StatusInternalServerError, "failed to create role")

		}
		return
	}

	WriteJSON(w, http.StatusCreated, ToRoleResponse(role))
}

func (h *RoleHandler) UpdateRole(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req roleRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		ErrorResponse(w, http.StatusBadRequest, "invalid request body")
		return
	}

	role := domain.Role{
		ID:   id,
		Name: req.Name,
	}

	if err := h.svc.UpdateRole(r.Context(), &role); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			ErrorResponse(w, http.StatusNotFound, "role not found")
			return
		}
		ErrorResponse(w, http.StatusInternalServerError, "failed to update role")
		return
	}

	WriteJSON(w, http.StatusOK, ToRoleResponse(role))
}

func (h *RoleHandler) DeleteRole(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	if err := h.svc.DeleteRole(r.Context(), id); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			ErrorResponse(w, http.StatusNotFound, "role not found")
			return
		}
		ErrorResponse(w, http.StatusInternalServerError, "failed to delete role")
		return
	}

	WriteJSON(w, http.StatusNoContent, nil)
}
