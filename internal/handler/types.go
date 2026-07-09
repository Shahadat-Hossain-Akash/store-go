package handler

import (
	"time"
)

type createUserRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type updateUserRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type userRoleReq struct {
	UserID string `json:"user_id"`
}

type userRoleRes struct {
	ID    string         `json:"id"`
	Name  string         `json:"name"`
	Email string         `json:"email"`
	Roles []RoleResponse `json:"roles"`
}

type userRes struct {
	Email string `json:"email"`
	Name  string `json:"name"`
}

type loginUserReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginUserRes struct {
	SessionID             string    `json:"id"`
	AccessToken           string    `json:"access_token"`
	RefreshToken          string    `json:"refresh_token"`
	AccessTokenExpiresAt  time.Time `json:"access_token_expires_at"`
	RefreshTokenExpiresAt time.Time `json:"refresh_token_expires_at"`
	User                  userRes   `json:"user"`
}

type SessionID struct {
	SessionID string `json:"session_id"`
}

type renewTokenReq struct {
	RefreshToken string `json:"refresh_token"`
}

type refreshToken struct {
	RefreshToken string `json:"refresh_token"`
}

type renewTokenRes struct {
	SessionID    string    `json:"session_id"`
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresAt    time.Time `json:"expires_at"`
}
