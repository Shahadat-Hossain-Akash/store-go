package handler

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"store-go/internal/domain"
	"store-go/internal/service"
	"store-go/internal/token"
	"store-go/util"
	"strings"
)

type contextKey string

const authKey contextKey = "authClaims"

func GetAuthMiddleware(TokenMaker *token.JWTMaker) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, err := VerifyClaimsFromAuthHeader(r, TokenMaker)
			if err != nil {
				ErrorResponse(w, http.StatusUnauthorized, "unauthorized")
				return
			}

			ctx := context.WithValue(r.Context(), authKey, claims)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func RequireRole(role string, userSvc *service.UserService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := r.Context().Value(authKey).(*token.UserClaims)
			if !ok || claims == nil {
				ErrorResponse(w, http.StatusUnauthorized, "unauthorized")
				return
			}

			roles, err := userSvc.GetUserRole(r.Context(), claims.UserID)
			if err != nil {
				if errors.Is(err, domain.ErrNotFound) {
					ErrorResponse(w, http.StatusForbidden, "forbidden")
					return
				}
				ErrorResponse(w, http.StatusInternalServerError, "failed to check permissions")
				return
			}

			for _, ro := range roles {
				if ro.ID == role {
					next.ServeHTTP(w, r)
					return
				}
			}
			ErrorResponse(w, http.StatusForbidden, "forbidden")
		})
	}
}

func VerifyClaimsFromAuthHeader(r *http.Request, tokenMaker *token.JWTMaker) (*token.UserClaims, error) {
	authHeader := r.Header.Get("Authorization")
	if util.IsEmptyString(authHeader) {
		return nil, fmt.Errorf("authorization header is missing")
	}

	fields := strings.Fields(authHeader)
	if len(fields) != 2 || fields[0] != "Bearer" {
		return nil, fmt.Errorf("invalid authorization header")
	}

	userClaims, err := tokenMaker.VerifyToken(fields[1])
	if err != nil {
		return nil, fmt.Errorf("error verify token from header: %w", err)
	}

	return userClaims, nil
}

func ClaimsFromContext(ctx context.Context) (*token.UserClaims, bool) {
	claims, ok := ctx.Value(authKey).(*token.UserClaims)
	return claims, ok
}
