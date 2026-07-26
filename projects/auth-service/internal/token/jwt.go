package token

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// JWTProvider handles JWT token generation and validation.
type JWTProvider struct {
	accessSecret     []byte
	refreshSecret    []byte
	accessExpiration time.Duration
	refreshExpiration time.Duration
}

// NewJWTProvider creates a new JWT provider.
func NewJWTProvider(accessSecret, refreshSecret string, accessExp, refreshExp time.Duration) *JWTProvider {
	return &JWTProvider{
		accessSecret:     []byte(accessSecret),
		refreshSecret:    []byte(refreshSecret),
		accessExpiration: accessExp,
		refreshExpiration: refreshExp,
	}
}

// AccessClaims represents the claims for an access token.
type AccessClaims struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	Type   string `json:"type"`
	jwt.RegisteredClaims
}

// RefreshClaims represents the claims for a refresh token.
type RefreshClaims struct {
	UserID string `json:"user_id"`
	Type   string `json:"type"`
	jwt.RegisteredClaims
}

// GenerateAccessToken generates a new access token for the given user.
func (p *JWTProvider) GenerateAccessToken(userID, email string) (string, time.Time, error) {
	accessExp := time.Now().Add(p.accessExpiration)

	claims := &AccessClaims{
		UserID: userID,
		Email:  email,
		Type:   "access",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(accessExp),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "auth-service",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(p.accessSecret)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("failed to generate access token: %w", err)
	}

	return tokenString, accessExp, nil
}

// GenerateRefreshToken generates a new refresh token for the given user.
func (p *JWTProvider) GenerateRefreshToken(userID string) (string, time.Time, error) {
	refreshExp := time.Now().Add(p.refreshExpiration)

	claims := &RefreshClaims{
		UserID: userID,
		Type:   "refresh",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(refreshExp),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "auth-service",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(p.refreshSecret)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	return tokenString, refreshExp, nil
}

// ValidateAccessToken validates an access token and returns the claims.
func (p *JWTProvider) ValidateAccessToken(tokenString string) (*AccessClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &AccessClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return p.accessSecret, nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to parse access token: %w", err)
	}

	claims, ok := token.Claims.(*AccessClaims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid access token claims")
	}

	if claims.Type != "access" {
		return nil, fmt.Errorf("invalid token type: expected 'access', got '%s'", claims.Type)
	}

	return claims, nil
}

// ValidateRefreshToken validates a refresh token and returns the claims.
func (p *JWTProvider) ValidateRefreshToken(tokenString string) (*RefreshClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &RefreshClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return p.refreshSecret, nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to parse refresh token: %w", err)
	}

	claims, ok := token.Claims.(*RefreshClaims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid refresh token claims")
	}

	if claims.Type != "refresh" {
		return nil, fmt.Errorf("invalid token type: expected 'refresh', got '%s'", claims.Type)
	}

	return claims, nil
}

// GeneratePasswordResetToken generates a password reset token.
func (p *JWTProvider) GeneratePasswordResetToken(userID uuid.UUID) (string, time.Time, error) {
	expiration := time.Now().Add(24 * time.Hour)

	claims := &jwt.RegisteredClaims{
		Subject:   userID.String(),
		ExpiresAt: jwt.NewNumericDate(expiration),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		Issuer:    "auth-service",
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(p.accessSecret)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("failed to generate password reset token: %w", err)
	}

	return tokenString, expiration, nil
}
