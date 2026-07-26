package service

import (
	"context"
	"fmt"
	"time"

	"auth-service/internal/model"
	"auth-service/internal/repository"
	"auth-service/internal/token"
	"auth-service/internal/config"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// AuthService handles authentication business logic.
type AuthService struct {
	userRepo         *repository.UserRepository
	refreshTokenRepo *repository.RefreshTokenRepository
	jwtProvider      *token.JWTProvider
	cfg              *config.Config
}

// NewAuthService creates a new auth service.
func NewAuthService(
	userRepo *repository.UserRepository,
	refreshTokenRepo *repository.RefreshTokenRepository,
	jwtProvider *token.JWTProvider,
	cfg *config.Config,
) *AuthService {
	return &AuthService{
		userRepo:         userRepo,
		refreshTokenRepo: refreshTokenRepo,
		jwtProvider:      jwtProvider,
		cfg:              cfg,
	}
}

// Register creates a new user account.
func (s *AuthService) Register(ctx context.Context, email, password, firstName, lastName string) (*model.User, error) {
	// Check if user already exists
	existingUser, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("failed to check existing user: %w", err)
	}
	if existingUser != nil {
		return nil, fmt.Errorf("user with email %s already exists", email)
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// Create user
	user := &model.User{
		ID:              uuid.New(),
		Email:           email,
		Password:        string(hashedPassword),
		FirstName:       firstName,
		LastName:        lastName,
		IsActive:        true,
		IsEmailVerified: false,
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return user, nil
}

// Login authenticates a user and returns tokens.
func (s *AuthService) Login(ctx context.Context, email, password string) (accessToken string, accessExp time.Time, refreshToken string, refreshExp time.Time, user *model.User, err error) {
	// Find user by email
	user, err = s.userRepo.FindByEmail(ctx, email)
	if err != nil {
		return "", time.Time{}, "", time.Time{}, nil, fmt.Errorf("failed to find user: %w", err)
	}
	if user == nil {
		return "", time.Time{}, "", time.Time{}, nil, fmt.Errorf("invalid email or password")
	}

	// Check if account is active
	if !user.IsActive {
		return "", time.Time{}, "", time.Time{}, nil, fmt.Errorf("account is deactivated")
	}

	// Check failed login attempts
	if user.FailedLoginCount >= 5 {
		if user.FailedLoginAt != nil && time.Since(*user.FailedLoginAt) < 30*time.Minute {
			return "", time.Time{}, "", time.Time{}, nil, fmt.Errorf("account temporarily locked due to too many failed attempts")
		}
		// Reset failed login attempts after 30 minutes
		_ = s.userRepo.IncrementFailedLogin(ctx, user.ID)
	}

	// Verify password
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		// Increment failed login attempts
		_ = s.userRepo.IncrementFailedLogin(ctx, user.ID)
		return "", time.Time{}, "", time.Time{}, nil, fmt.Errorf("invalid email or password")
	}

	// Reset failed login attempts on successful login
	_ = s.userRepo.UpdateLastLogin(ctx, user.ID)

	// Generate tokens
	accessToken, accessExp, err = s.jwtProvider.GenerateAccessToken(user.ID.String(), user.Email)
	if err != nil {
		return "", time.Time{}, "", time.Time{}, nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	refreshToken, refreshExp, err = s.jwtProvider.GenerateRefreshToken(user.ID.String())
	if err != nil {
		return "", time.Time{}, "", time.Time{}, nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	// Store refresh token in Redis
	if err := s.refreshTokenRepo.Save(refreshToken, user.ID.String(), refreshExp.Sub(time.Now())); err != nil {
		return "", time.Time{}, "", time.Time{}, nil, fmt.Errorf("failed to store refresh token: %w", err)
	}

	return accessToken, accessExp, refreshToken, refreshExp, user, nil
}

// Refresh issues a new access token using a valid refresh token.
func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (string, time.Time, string, time.Time, error) {
	// Validate refresh token
	claims, err := s.jwtProvider.ValidateRefreshToken(refreshToken)
	if err != nil {
		return "", time.Time{}, "", time.Time{}, fmt.Errorf("invalid refresh token: %w", err)
	}

	// Check if token exists in Redis
	exists, err := s.refreshTokenRepo.Exists(refreshToken)
	if err != nil {
		return "", time.Time{}, "", time.Time{}, fmt.Errorf("failed to check refresh token: %w", err)
	}
	if !exists {
		return "", time.Time{}, "", time.Time{}, fmt.Errorf("refresh token not found or revoked")
	}

	// Get user
	user, err := s.userRepo.FindByID(ctx, claims.UserID)
	if err != nil {
		return "", time.Time{}, "", time.Time{}, fmt.Errorf("failed to find user: %w", err)
	}
	if user == nil {
		return "", time.Time{}, "", time.Time{}, fmt.Errorf("user not found")
	}

	// Generate new access token
	newAccessToken, newAccessExp, err := s.jwtProvider.GenerateAccessToken(user.ID.String(), user.Email)
	if err != nil {
		return "", time.Time{}, "", time.Time{}, fmt.Errorf("failed to generate access token: %w", err)
	}

	// Generate new refresh token
	newRefreshToken, newRefreshExp, err := s.jwtProvider.GenerateRefreshToken(user.ID.String())
	if err != nil {
		return "", time.Time{}, "", time.Time{}, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	// Invalidate old refresh token
	_ = s.refreshTokenRepo.Invalidate(refreshToken)

	// Store new refresh token
	if err := s.refreshTokenRepo.Save(newRefreshToken, user.ID.String(), newRefreshExp.Sub(time.Now())); err != nil {
		return "", time.Time{}, "", time.Time{}, fmt.Errorf("failed to store new refresh token: %w", err)
	}

	return newAccessToken, newAccessExp, newRefreshToken, newRefreshExp, nil
}

// Logout invalidates the refresh token.
func (s *AuthService) Logout(ctx context.Context, refreshToken string) error {
	// Validate refresh token first
	claims, err := s.jwtProvider.ValidateRefreshToken(refreshToken)
	if err != nil {
		return fmt.Errorf("invalid refresh token: %w", err)
	}

	// Blacklist the token
	existingExpiration, err := s.refreshTokenRepo.Get(refreshToken)
	if err == nil && existingExpiration != "" {
		// Token exists, get its expiration and blacklist it
		_ = s.refreshTokenRepo.Blacklist(refreshToken, 7*24*time.Hour)
	}

	// Remove the refresh token
	if err := s.refreshTokenRepo.Invalidate(refreshToken); err != nil {
		return fmt.Errorf("failed to invalidate refresh token: %w", err)
	}

	return nil
}

// ForgotPassword sends a password reset link to the user's email.
func (s *AuthService) ForgotPassword(ctx context.Context, email string) error {
	// Find user by email
	user, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil {
		return fmt.Errorf("failed to find user: %w", err)
	}

	// Always return success to prevent email enumeration attacks
	if user == nil {
		return nil
	}

	// Generate password reset token
	resetToken, expiration, err := s.jwtProvider.GeneratePasswordResetToken(user.ID)
	if err != nil {
		return fmt.Errorf("failed to generate reset token: %w", err)
	}

	// Store reset token in Redis
	if err := s.refreshTokenRepo.SavePasswordResetToken(resetToken, email, expiration.Sub(time.Now())); err != nil {
		return fmt.Errorf("failed to store reset token: %w", err)
	}

	// Create password reset record in database
	passwordReset := &model.PasswordReset{
		UserID:  user.ID,
		Token:   resetToken,
		ExpiresAt: expiration,
	}
	_ = s.userRepo.CreatePasswordReset(ctx, passwordReset)

	// TODO: Send email with reset link
	// sendResetEmail(user.Email, resetToken)

	return nil
}

// ValidateToken validates an access token and returns the claims.
func (s *AuthService) ValidateToken(ctx context.Context, tokenString string) (*token.AccessClaims, error) {
	claims, err := s.jwtProvider.ValidateAccessToken(tokenString)
	if err != nil {
		return nil, fmt.Errorf("invalid access token: %w", err)
	}
	return claims, nil
}

// GetUserIDFromToken extracts the user ID from a valid access token.
func (s *AuthService) GetUserIDFromToken(ctx context.Context, tokenString string) (string, error) {
	claims, err := s.jwtProvider.ValidateAccessToken(tokenString)
	if err != nil {
		return "", fmt.Errorf("invalid access token: %w", err)
	}
	return claims.UserID, nil
}
