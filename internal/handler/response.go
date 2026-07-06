package handler

import (
	"encoding/json"
	"net/http"
	"store-go/internal/domain"
	"time"
)

func WriteJSON(w http.ResponseWriter, statusCode int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if data != nil {
		json.NewEncoder(w).Encode(data)
	}
}

type errorResponse struct {
	Error string `json:"error"`
}

func ErrorResponse(w http.ResponseWriter, statusCode int, message string) {
	WriteJSON(w, statusCode, errorResponse{Error: message})
}

type UserResponse struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
type RoleResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func ToRoleResponse(role domain.Role) RoleResponse {
	return RoleResponse{
		ID:   role.ID,
		Name: role.Name,
	}
}

func ToRoleResponses(roles []domain.Role) []RoleResponse {
	resp := make([]RoleResponse, 0)
	for _, r := range roles {
		resp = append(resp, ToRoleResponse(r))
	}
	return resp
}

func ToUserResponse(u domain.User) UserResponse {
	return UserResponse{
		ID:        u.ID,
		Name:      u.Name,
		Email:     u.Email,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
}

func ToUserResponses(users []domain.User) []UserResponse {
	resp := make([]UserResponse, 0, len(users))
	for _, u := range users {
		resp = append(resp, ToUserResponse(u))
	}
	return resp
}
