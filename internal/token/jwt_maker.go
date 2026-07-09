package token

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JWTMaker struct {
	secretKey string
}

func NewJWTMaker(secretKey string) *JWTMaker {
	return &JWTMaker{secretKey: secretKey}
}

func (m *JWTMaker) CreateToken(id string, name string, email string, duration time.Duration) (string, *UserClaims, error) {
	claims, err := NewUserClaims(id, name, email, duration)
	if err != nil {
		return "", nil, fmt.Errorf("error creating claims: %w", err)
	}
	tkn := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	token, err := tkn.SignedString([]byte(m.secretKey))

	if err != nil {
		return "", nil, fmt.Errorf("error signing token: %w", err)
	}
	return token, claims, nil
}

func (m *JWTMaker) VerifyToken(token string) (*UserClaims, error) {
	tkn, err := jwt.ParseWithClaims(token, &UserClaims{}, func(t *jwt.Token) (interface{}, error) {
		_, ok := t.Method.(*jwt.SigningMethodHMAC)
		if !ok {
			return nil, fmt.Errorf("invalid signing method")
		}
		return []byte(m.secretKey), nil
	})
	if err != nil {
		return nil, fmt.Errorf("error verifying token: %w", err)
	}

	claims, ok := tkn.Claims.(*UserClaims)
	if !ok {
		return nil, fmt.Errorf("error verifying token: invalid claims")
	}
	return claims, nil
}
