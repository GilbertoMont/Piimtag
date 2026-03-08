package services

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type TokenService struct {
	AccessSecret  string
	RefreshSecret string
	AccessTTL     time.Duration
	RefreshTTL    time.Duration
}

type AccessClaims struct {
	Email string `json:"email"`
	Role  string `json:"role,omitempty"`
	Type  string `json:"type"`
	jwt.RegisteredClaims
}

func NewTokenService(accessSecret, refreshSecret string) *TokenService {
	return &TokenService{
		AccessSecret:  accessSecret,
		RefreshSecret: refreshSecret,
		AccessTTL:     2 * time.Hour,
		RefreshTTL:    30 * 24 * time.Hour,
	}
}

func (s *TokenService) GenerateAccessToken(email, role string) (string, int64, error) {
	expiresAt := time.Now().Add(s.AccessTTL)

	claims := AccessClaims{
		Email: email,
		Role:  role,
		Type:  "access",
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   email,
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(s.AccessSecret))
	if err != nil {
		return "", 0, err
	}

	return signed, int64(s.AccessTTL.Seconds()), nil
}

func (s *TokenService) GenerateRefreshToken(email, role string) (string, error) {
	expiresAt := time.Now().Add(s.RefreshTTL)

	claims := AccessClaims{
		Email: email,
		Role:  role,
		Type:  "refresh",
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   email,
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.RefreshSecret))
}

func (s *TokenService) ValidateAccessToken(tokenString string) (*AccessClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &AccessClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.AccessSecret), nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*AccessClaims)
	if !ok || !token.Valid {
		return nil, errors.New("token inválido")
	}

	if claims.Type != "access" {
		return nil, errors.New("tipo de token inválido")
	}

	return claims, nil
}

func (s *TokenService) ValidateRefreshToken(tokenString string) (*AccessClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &AccessClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.RefreshSecret), nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*AccessClaims)
	if !ok || !token.Valid {
		return nil, errors.New("refresh token inválido")
	}

	if claims.Type != "refresh" {
		return nil, errors.New("tipo de token inválido")
	}

	return claims, nil
}

func (s *TokenService) RefreshExpiration() time.Duration {
	return s.RefreshTTL
}
