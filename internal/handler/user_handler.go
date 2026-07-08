package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"store-go/internal/domain"
	"store-go/internal/service"
	"store-go/internal/token"
	"store-go/util"

	"github.com/go-chi/chi/v5"
)

type UserHandler struct {
	svc        *service.UserService
	tokenMaker *token.JWTMaker
}

func NewUserHandler(svc *service.UserService, secretKey string) *UserHandler {
	return &UserHandler{svc: svc, tokenMaker: token.NewJWTMaker(secretKey)}
}

func (h *UserHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.svc.ListUsers(r.Context())
	if err != nil {
		ErrorResponse(w, http.StatusInternalServerError, "failed to list users")
		return
	}
	WriteJSON(w, http.StatusOK, ToUserResponses(users))
}

func (h *UserHandler) GetUserByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	user, err := h.svc.GetUserByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			ErrorResponse(w, http.StatusNotFound, "user not found")
			return
		}
		ErrorResponse(w, http.StatusInternalServerError, "failed to get user")
		return
	}

	WriteJSON(w, http.StatusOK, ToUserResponse(*user))
}
func (h *UserHandler) GetUserByEmail(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	user, err := h.svc.GetUserByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			ErrorResponse(w, http.StatusNotFound, "user not found")
			return
		}
		ErrorResponse(w, http.StatusInternalServerError, "failed to get user")
		return
	}

	WriteJSON(w, http.StatusOK, ToUserResponse(*user))
}

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req createUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		ErrorResponse(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Email == "" || req.Name == "" {
		ErrorResponse(w, http.StatusBadRequest, "name and email is required")
		return
	}

	if req.Password == "" {
		ErrorResponse(w, http.StatusBadRequest, "password is required")
		return
	}

	user := domain.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
	}

	if err := h.svc.CreateUser(r.Context(), &user); err != nil {
		if errors.Is(err, domain.ErrAlreadyExists) {
			ErrorResponse(w, http.StatusConflict, "user email already exists")
			return
		}
		ErrorResponse(w, http.StatusInternalServerError, "failed to create user")
		return
	}

	WriteJSON(w, http.StatusCreated, ToUserResponse(user))
}

func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var req updateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		ErrorResponse(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Name == "" && req.Email == "" && req.Password == "" {
		WriteJSON(w, http.StatusOK, "")
		return
	}

	user := domain.User{
		ID:       id,
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
	}

	if err := h.svc.UpdateUser(r.Context(), &user); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			ErrorResponse(w, http.StatusNotFound, "user not found")
			return
		}
		if errors.Is(err, domain.ErrAlreadyExists) {
			ErrorResponse(w, http.StatusConflict, "email already in use")
			return
		}
		ErrorResponse(w, http.StatusInternalServerError, "failed to update user")
		return
	}

	WriteJSON(w, http.StatusOK, ToUserResponse(user))
}

func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	if err := h.svc.DeleteUser(r.Context(), id); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			ErrorResponse(w, http.StatusNotFound, "user not found")
			return
		}
		ErrorResponse(w, http.StatusInternalServerError, "failed to delete user")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *UserHandler) LoginUser(w http.ResponseWriter, r *http.Request) {
	var req loginUserReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		ErrorResponse(w, http.StatusBadRequest, "invalid request body")
		return
	}

	user, err := h.svc.GetUserByEmail(r.Context(), req.Email)

	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			ErrorResponse(w, http.StatusNotFound, "user not found")
			return
		}
		ErrorResponse(w, http.StatusInternalServerError, "failed to get user")
		return
	}

	if !util.CheckPasswordHash(req.Password, user.Password) {
		ErrorResponse(w, http.StatusUnauthorized, "invalid email or password")
		return
	}

	accessToken, accessClaims, err := h.tokenMaker.CreateToken(user.ID, user.Email, 24*time.Hour)

	if err != nil {
		ErrorResponse(w, http.StatusInternalServerError, "failed to create token")
		return
	}

	refreshToken, refreshClaims, err := h.tokenMaker.CreateToken(user.ID, user.Email, 30*24*time.Hour)

	if err != nil {
		ErrorResponse(w, http.StatusInternalServerError, "failed to create refresh token")
		return
	}

	// fmt.Printf("%+v \n %+v ----------", accessClaims, refreshClaims)

	session, err := h.svc.CreateSession(r.Context(), &domain.Session{
		ID:           refreshClaims.RegisteredClaims.ID,
		Email:        user.Email,
		IsRevoked:    false,
		ExpiresAt:    refreshClaims.ExpiresAt.Time,
		RefreshToken: refreshToken,
	})

	if err != nil {
		ErrorResponse(w, http.StatusInternalServerError, "failed to create session")
		return
	}

	res := loginUserRes{
		SessionID:    session.ID,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User: userRes{
			Name:  user.Name,
			Email: user.Email,
		},
		AccessTokenExpiresAt:  accessClaims.ExpiresAt.Time,
		RefreshTokenExpiresAt: refreshClaims.ExpiresAt.Time,
	}

	WriteJSON(w, http.StatusOK, res)
}

func (h *UserHandler) LogoutUser(w http.ResponseWriter, r *http.Request) {
	var req SessionID
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		ErrorResponse(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.SessionID == "" {
		ErrorResponse(w, http.StatusBadRequest, "session_id is required")
		return
	}

	if err := h.svc.RevokeSession(r.Context(), req.SessionID); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			ErrorResponse(w, http.StatusNotFound, "session not found")
			return
		}
		ErrorResponse(w, http.StatusInternalServerError, "failed to log out")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *UserHandler) RenewSession(w http.ResponseWriter, r *http.Request) {
	var req renewTokenReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		ErrorResponse(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.RefreshToken == "" {
		ErrorResponse(w, http.StatusBadRequest, "refresh token is missing")
		return
	}

	claims, err := h.tokenMaker.VerifyToken(req.RefreshToken)
	if err != nil {
		ErrorResponse(w, http.StatusUnauthorized, "invalid or expired refresh token")
		return
	}

	session, err := h.svc.GetSession(r.Context(), claims.RegisteredClaims.ID)

	if err != nil {
		ErrorResponse(w, http.StatusUnauthorized, fmt.Sprintf("invalid session err : %v", err))
		return
	}

	if session.IsRevoked {
		ErrorResponse(w, http.StatusUnauthorized, "session has been revoked")
		return
	}
	if time.Now().After(session.ExpiresAt) {
		ErrorResponse(w, http.StatusUnauthorized, "session has expired")
		return
	}
	if claims.Email != session.Email {
		ErrorResponse(w, http.StatusUnauthorized, "invalid credentials")
		return
	}

	accessToken, accessClaims, err := h.tokenMaker.CreateToken(claims.UserID, claims.Email, 24*time.Hour)
	if err != nil {
		ErrorResponse(w, http.StatusInternalServerError, fmt.Sprintf("error renewing access token: %v", err))
		return
	}

	res := renewTokenRes{
		SessionID:    session.ID,
		AccessToken:  accessToken,
		RefreshToken: session.RefreshToken,
		ExpiresAt:    accessClaims.RegisteredClaims.ExpiresAt.Time,
	}
	WriteJSON(w, http.StatusOK, res)
}

func (h *UserHandler) RevokeSession(w http.ResponseWriter, r *http.Request) {
	var req SessionID
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		ErrorResponse(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.SessionID == "" {
		ErrorResponse(w, http.StatusBadRequest, "session_id is required")
		return
	}

	if err := h.svc.RevokeSession(r.Context(), req.SessionID); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			ErrorResponse(w, http.StatusNotFound, "session not found")
			return
		}
		ErrorResponse(w, http.StatusInternalServerError, "failed to log out")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
