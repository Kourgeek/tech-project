package handler

import (
	"context"
	"fmt"
	"time"

	"auth-service/internal/model"
	"auth-service/internal/service"

	"google.golang.org/protobuf/types/known/timestamppb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// AuthServiceServer implements the auth.v1.AuthService gRPC service.
type AuthServiceServer struct {
	authService *service.AuthService
}

// NewAuthServiceServer creates a new gRPC auth service server.
func NewAuthServiceServer(authService *service.AuthService) *AuthServiceServer {
	return &AuthServiceServer{
		authService: authService,
	}
}

// Register handles user registration.
func (s *AuthServiceServer) Register(ctx context.Context, req *RegisterRequest) (*RegisterResponse, error) {
	// Validate input
	if req.GetEmail() == "" {
		return nil, status.Error(codes.InvalidArgument, "email is required")
	}
	if req.GetPassword() == "" {
		return nil, status.Error(codes.InvalidArgument, "password is required")
	}
	if len(req.GetPassword()) < 8 {
		return nil, status.Error(codes.InvalidArgument, "password must be at least 8 characters")
	}

	// Register user
	user, err := s.authService.Register(ctx, req.GetEmail(), req.GetPassword(), req.GetFirstName(), req.GetLastName())
	if err != nil {
		if err.Error() == fmt.Sprintf("user with email %s already exists", req.GetEmail()) {
			return nil, status.Error(codes.AlreadyExists, "user with this email already exists")
		}
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &RegisterResponse{
		Id:         user.ID.String(),
		Email:      user.Email,
		FirstName:  user.FirstName,
		LastName:   user.LastName,
		CreatedAt:  timestamppb.New(user.CreatedAt),
	}, nil
}

// Login handles user login.
func (s *AuthServiceServer) Login(ctx context.Context, req *LoginRequest) (*LoginResponse, error) {
	// Validate input
	if req.GetEmail() == "" {
		return nil, status.Error(codes.InvalidArgument, "email is required")
	}
	if req.GetPassword() == "" {
		return nil, status.Error(codes.InvalidArgument, "password is required")
	}

	// Authenticate user
	accessToken, accessExp, refreshToken, refreshExp, user, err := s.authService.Login(ctx, req.GetEmail(), req.GetPassword())
	if err != nil {
		if err.Error() == "invalid email or password" {
			return nil, status.Error(codes.Unauthenticated, "invalid email or password")
		}
		if err.Error() == "account is deactivated" {
			return nil, status.Error(codes.PermissionDenied, "account is deactivated")
		}
		if err.Error() == "account temporarily locked due to too many failed attempts" {
			return nil, status.Error(codes.ResourceExhausted, "account temporarily locked due to too many failed attempts")
		}
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &LoginResponse{
		AccessToken:     accessToken,
		RefreshToken:    refreshToken,
		AccessExpiresAt: timestamppb.New(accessExp),
		RefreshExpiresAt: timestamppb.New(refreshExp),
		UserId:          user.ID.String(),
		Email:           user.Email,
		FirstName:       user.FirstName,
		LastName:        user.LastName,
	}, nil
}

// Refresh handles token refresh.
func (s *AuthServiceServer) Refresh(ctx context.Context, req *RefreshRequest) (*RefreshResponse, error) {
	// Validate input
	if req.GetRefreshToken() == "" {
		return nil, status.Error(codes.InvalidArgument, "refresh token is required")
	}

	// Refresh tokens
	newAccessToken, newAccessExp, newRefreshToken, newRefreshExp, err := s.authService.Refresh(ctx, req.GetRefreshToken())
	if err != nil {
		if err.Error() == "invalid refresh token: invalid access token: token is expired" ||
			err.Error() == "invalid refresh token: invalid refresh token claims" {
			return nil, status.Error(codes.Unauthenticated, "refresh token is invalid or expired")
		}
		if err.Error() == "invalid refresh token: refresh token not found or revoked" {
			return nil, status.Error(codes.Unauthenticated, "refresh token not found or revoked")
		}
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &RefreshResponse{
		AccessToken:     newAccessToken,
		RefreshToken:    newRefreshToken,
		AccessExpiresAt: timestamppb.New(newAccessExp),
		RefreshExpiresAt: timestamppb.New(newRefreshExp),
	}, nil
}

// Logout handles user logout (token invalidation).
func (s *AuthServiceServer) Logout(ctx context.Context, req *LogoutRequest) (*LogoutResponse, error) {
	// Validate input
	if req.GetRefreshToken() == "" {
		return nil, status.Error(codes.InvalidArgument, "refresh token is required")
	}

	// Logout user
	if err := s.authService.Logout(ctx, req.GetRefreshToken()); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &LogoutResponse{
		Success: true,
		Message: "successfully logged out",
	}, nil
}

// ForgotPassword handles password reset requests.
func (s *AuthServiceServer) ForgotPassword(ctx context.Context, req *ForgotPasswordRequest) (*ForgotPasswordResponse, error) {
	// Validate input
	if req.GetEmail() == "" {
		return nil, status.Error(codes.InvalidArgument, "email is required")
	}

	// Send password reset email
	if err := s.authService.ForgotPassword(ctx, req.GetEmail()); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	// Always return success to prevent email enumeration
	return &ForgotPasswordResponse{
		Success: true,
		Message: "if the email exists, a reset link has been sent",
	}, nil
}

// AuthRequestValidator validates authentication requests.
type AuthRequestValidator struct{}

// NewAuthRequestValidator creates a new request validator.
func NewAuthRequestValidator() *AuthRequestValidator {
	return &AuthRequestValidator{}
}

// ValidateEmail validates an email address.
func (v *AuthRequestValidator) ValidateEmail(email string) bool {
	if len(email) < 3 || len(email) > 254 {
		return false
	}
	return true
}

// ValidatePassword validates password strength.
func (v *AuthRequestValidator) ValidatePassword(password string) error {
	if len(password) < 8 {
		return fmt.Errorf("password must be at least 8 characters")
	}
	return nil
}
