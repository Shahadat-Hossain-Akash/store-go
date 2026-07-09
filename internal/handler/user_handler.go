package handler

import (
	"encoding/json"
	"errors"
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
	roleSvc    *service.RoleService
	TokenMaker *token.JWTMaker
}

func NewUserHandler(svc *service.UserService, roleService *service.RoleService, secretKey string) *UserHandler {
	return &UserHandler{svc: svc, roleSvc: roleService, TokenMaker: token.NewJWTMaker(secretKey)}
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
	claims, ok := ClaimsFromContext(r.Context())
	if !ok {
		ErrorResponse(w, http.StatusUnauthorized, "unauthorized user email")
		return
	}

	user, err := h.svc.GetUserByEmail(r.Context(), claims.Email)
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

	if util.IsEmptyString(req.Email) || util.IsEmptyString(req.Name) {
		ErrorResponse(w, http.StatusBadRequest, "name and email is required")
		return
	}

	if util.IsEmptyString(req.Password) {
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

	if util.IsEmptyString(id) {
		ErrorResponse(w, http.StatusBadRequest, "id is required")
		return
	}

	var req updateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		ErrorResponse(w, http.StatusBadRequest, "invalid request body")
		return
	}

	isPayloadEmpty := util.IsEmptyString(req.Email) && util.IsEmptyString(req.Name) && util.IsEmptyString(req.Password)

	if isPayloadEmpty {
		ErrorResponse(w, http.StatusBadRequest, "at least one field must be provided")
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

	if util.IsEmptyString(id) {
		ErrorResponse(w, http.StatusBadRequest, "id is required")
		return
	}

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

func (h *UserHandler) GetUserRoles(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "id")

	if util.IsEmptyString(userID) {
		ErrorResponse(w, http.StatusBadRequest, "user_id is required")
		return
	}

	user, err := h.svc.GetUserByID(r.Context(), userID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			ErrorResponse(w, http.StatusNotFound, "user not found")
			return
		}
		ErrorResponse(w, http.StatusInternalServerError, "failed to get user")
		return
	}

	roles, err := h.svc.GetUserRole(r.Context(), userID)
	if err != nil {
		ErrorResponse(w, http.StatusInternalServerError, "failed to get user roles")
		return
	}

	WriteJSON(w, http.StatusOK, userRoleRes{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
		Roles: ToRoleResponses(roles),
	})
}

func (h *UserHandler) AssignUserRole(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "id")
	roleID := chi.URLParam(r, "roleID")

	if util.IsEmptyString(userID) {
		ErrorResponse(w, http.StatusBadRequest, "user_id is required")
		return
	}
	if util.IsEmptyString(roleID) {
		ErrorResponse(w, http.StatusBadRequest, "role_id is required")
		return
	}

	user, err := h.svc.GetUserByID(r.Context(), userID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			ErrorResponse(w, http.StatusNotFound, "user not found")
			return
		}
		ErrorResponse(w, http.StatusInternalServerError, "failed to get user")
		return
	}

	if _, err := h.roleSvc.GetRoleByID(r.Context(), roleID); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			ErrorResponse(w, http.StatusNotFound, "role not found")
			return
		}
		ErrorResponse(w, http.StatusInternalServerError, "failed to check role")
		return
	}

	if err := h.svc.AssignUserRole(r.Context(), userID, roleID); err != nil {
		if errors.Is(err, domain.ErrAlreadyExists) {
			ErrorResponse(w, http.StatusConflict, "user with this role already exists")
			return
		}
		ErrorResponse(w, http.StatusInternalServerError, "failed to assign role")
		return
	}

	roles, err := h.svc.GetUserRole(r.Context(), userID)
	if err != nil {
		ErrorResponse(w, http.StatusInternalServerError, "failed to get updated roles")
		return
	}

	WriteJSON(w, http.StatusCreated, userRoleRes{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
		Roles: ToRoleResponses(roles),
	})
}

func (h *UserHandler) RemoveUserRole(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "id")
	roleID := chi.URLParam(r, "roleID")

	if util.IsEmptyString(userID) {
		ErrorResponse(w, http.StatusBadRequest, "user_id is required")
		return
	}
	if util.IsEmptyString(roleID) {
		ErrorResponse(w, http.StatusBadRequest, "role_id is required")
		return
	}

	if _, err := h.roleSvc.GetRoleByID(r.Context(), roleID); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			ErrorResponse(w, http.StatusNotFound, "role not found")
			return
		}
		ErrorResponse(w, http.StatusInternalServerError, "failed to check role")
		return
	}

	if err := h.svc.RemoveUserRole(r.Context(), userID, roleID); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			ErrorResponse(w, http.StatusNotFound, "user does not have this role assigned")
			return
		}
		ErrorResponse(w, http.StatusInternalServerError, "failed to remove role")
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

	accessToken, accessClaims, err := h.TokenMaker.CreateToken(user.ID, user.Name, user.Email, 24*time.Hour)

	if err != nil {
		ErrorResponse(w, http.StatusInternalServerError, "failed to create token")
		return
	}

	refreshToken, refreshClaims, err := h.TokenMaker.CreateToken(user.ID, user.Name, user.Email, 30*24*time.Hour)

	if err != nil {
		ErrorResponse(w, http.StatusInternalServerError, "failed to create refresh token")
		return
	}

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
		User: userRes{
			Name:  user.Name,
			Email: user.Email,
		},
		SessionID:             session.ID,
		AccessToken:           accessToken,
		RefreshToken:          refreshToken,
		AccessTokenExpiresAt:  accessClaims.ExpiresAt.Time,
		RefreshTokenExpiresAt: refreshClaims.ExpiresAt.Time,
	}

	WriteJSON(w, http.StatusOK, res)
}

func (h *UserHandler) LogoutUser(w http.ResponseWriter, r *http.Request) {
	claims, ok := ClaimsFromContext(r.Context())
	if !ok {
		ErrorResponse(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req refreshToken
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		ErrorResponse(w, http.StatusBadRequest, "invalid request body")
		return
	}

	refreshClaims, err := h.TokenMaker.VerifyToken(req.RefreshToken)
	if err != nil {
		ErrorResponse(w, http.StatusBadRequest, "invalid refresh token")
		return
	}

	if refreshClaims.UserID != claims.UserID {
		ErrorResponse(w, http.StatusForbidden, "forbidden")
		return
	}

	if err := h.svc.RevokeSession(r.Context(), refreshClaims.RegisteredClaims.ID); err != nil {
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
	if util.IsEmptyString(req.RefreshToken) {
		ErrorResponse(w, http.StatusBadRequest, "refresh token is missing")
		return
	}

	claims, err := h.TokenMaker.VerifyToken(req.RefreshToken)
	if err != nil {
		ErrorResponse(w, http.StatusUnauthorized, "invalid or expired refresh token")
		return
	}

	session, err := h.svc.GetSession(r.Context(), claims.RegisteredClaims.ID)

	if err != nil {
		ErrorResponse(w, http.StatusUnauthorized, "invalid session")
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

	accessToken, accessClaims, err := h.TokenMaker.CreateToken(claims.UserID, claims.Name, claims.Email, 24*time.Hour)

	if err != nil {
		ErrorResponse(w, http.StatusInternalServerError, "error renewing access token")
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
	claims, ok := ClaimsFromContext(r.Context())
	if !ok {
		ErrorResponse(w, http.StatusUnauthorized, "unauthorized user revoke")
		return
	}

	if err := h.svc.RevokeSession(r.Context(), claims.RegisteredClaims.ID); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			ErrorResponse(w, http.StatusNotFound, "session not found")
			return
		}
		ErrorResponse(w, http.StatusInternalServerError, "failed to log out")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
