// Package services provides business logic services.
package services

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/datasync/internal/models"
	"github.com/datasync/internal/repository"
	"github.com/datasync/pkg/config"
	"github.com/datasync/pkg/utils"
)

// AuthService handles authentication logic.
type AuthService struct {
	config     *config.Config
	userRepo   UserRepository
	blacklist  *TokenBlacklist
	logger     zerolog.Logger
}

// NewAuthService creates a new auth service.
func NewAuthService(cfg *config.Config, db *repository.DB, logger zerolog.Logger) *AuthService {
	// Initialize token blacklist
	blacklist, err := NewTokenBlacklist(cfg, logger)
	if err != nil {
		logger.Warn().Err(err).Msg("Failed to initialize token blacklist, tokens won't be invalidated on logout")
		blacklist = nil
	}

	return &AuthService{
		config:    cfg,
		userRepo:  repository.NewUserRepository(db, logger),
		blacklist: blacklist,
		logger:    logger.With().Str("component", "auth_service").Logger(),
	}
}

// Claims represents JWT claims.
type Claims struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

// Login authenticates a user and returns JWT tokens.
func (s *AuthService) Login(email, password string) (accessToken, refreshToken string, user *models.User, err error) {
	// Get user by email
	user, err = s.userRepo.GetByEmail(email)
	if err != nil {
		s.logger.Warn().Str("email", email).Err(err).Msg("Login failed: user not found")
		return "", "", nil, errors.New("invalid credentials")
	}
	if user == nil {
		return "", "", nil, errors.New("invalid credentials")
	}

	// Check if user is active
	if !user.IsActive {
		return "", "", nil, errors.New("user account is disabled")
	}

	// Verify password
	if !utils.CheckPasswordHash(password, user.PasswordHash) {
		s.logger.Warn().Str("email", email).Msg("Login failed: invalid password")
		return "", "", nil, errors.New("invalid credentials")
	}

	// Generate access token
	accessToken, err = s.generateAccessToken(user)
	if err != nil {
		return "", "", nil, err
	}

	// Generate refresh token
	refreshToken, err = s.generateRefreshToken(user)
	if err != nil {
		return "", "", nil, err
	}

	s.logger.Info().Str("email", email).Str("user_id", user.ID.String()).Msg("User logged in successfully")

	return accessToken, refreshToken, user, nil
}

// RefreshToken generates a new access token from a refresh token.
func (s *AuthService) RefreshToken(refreshTokenString string) (accessToken string, err error) {
	// Parse and validate refresh token
	token, err := jwt.ParseWithClaims(refreshTokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("invalid token signing method")
		}
		return []byte(s.config.Auth.SecretKey), nil
	})

	if err != nil {
		return "", errors.New("invalid refresh token")
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return "", errors.New("invalid refresh token")
	}

	// Check if refresh token is blacklisted
	if isBlacklisted, err := s.IsTokenBlacklisted(claims); err == nil && isBlacklisted {
		s.logger.Warn().Str("user_id", claims.UserID).Msg("Attempted to use blacklisted refresh token")
		return "", errors.New("refresh token has been invalidated")
	}

	// Get user
	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		return "", errors.New("invalid user ID in token")
	}

	user, err := s.userRepo.GetByID(userID)
	if err != nil || user == nil {
		return "", errors.New("user not found")
	}

	if !user.IsActive {
		return "", errors.New("user account is disabled")
	}

	// Generate new access token
	accessToken, err = s.generateAccessToken(user)
	if err != nil {
		return "", err
	}

	return accessToken, nil
}

// ParseToken parses and validates a JWT token.
func (s *AuthService) ParseToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("invalid token signing method")
		}
		return []byte(s.config.Auth.SecretKey), nil
	})

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}

	return claims, nil
}

// InvalidateToken invalidates a token by adding it to the blacklist.
// This is called during logout or when a refresh token is used.
func (s *AuthService) InvalidateToken(tokenString string) error {
	if s.blacklist == nil {
		s.logger.Warn().Msg("Token blacklist not available, token invalidation skipped")
		return nil
	}

	// Parse token to get claims
	claims, err := s.ParseToken(tokenString)
	if err != nil {
		// If token is already invalid/expired, no need to blacklist
		s.logger.Debug().Err(err).Msg("Token already invalid, skipping blacklist")
		return nil
	}

	// Get expiration time
	expiresAt := claims.ExpiresAt.Time

	// Use JTI if available (more efficient), otherwise hash the token
	if claims.ID != "" {
		return s.blacklist.BlacklistTokenByJTI(nil, claims.ID, expiresAt)
	}

	return s.blacklist.BlacklistToken(nil, tokenString, expiresAt)
}

// IsTokenBlacklisted checks if a token is in the blacklist.
func (s *AuthService) IsTokenBlacklisted(claims *Claims) (bool, error) {
	if s.blacklist == nil {
		// If blacklist is not available, assume token is not blacklisted
		return false, nil
	}

	// Check by JTI if available
	if claims.ID != "" {
		return s.blacklist.IsBlacklistedByJTI(nil, claims.ID)
	}

	// If no JTI, we can't check blacklist status
	// This shouldn't happen with new tokens, but handle gracefully
	s.logger.Warn().Msg("Token has no JTI, cannot check blacklist status")
	return false, nil
}

// GetUserByID retrieves a user by ID.
func (s *AuthService) GetUserByID(userID uuid.UUID) (*models.User, error) {
	return s.userRepo.GetByID(userID)
}

// Logger returns the service logger.
func (s *AuthService) Logger() zerolog.Logger {
	return s.logger
}

// generateAccessToken generates an access token for a user.
func (s *AuthService) generateAccessToken(user *models.User) (string, error) {
	expiresAt := time.Now().Add(s.config.Auth.AccessTokenExpiry)
	jti := uuid.New().String() // Generate unique token ID

	claims := &Claims{
		UserID: user.ID.String(),
		Email:  user.Email,
		Role:   user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        jti, // Set JWT ID for blacklist tracking
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.config.Auth.SecretKey))
}

// generateRefreshToken generates a refresh token for a user.
func (s *AuthService) generateRefreshToken(user *models.User) (string, error) {
	expiresAt := time.Now().Add(s.config.Auth.RefreshTokenExpiry)
	jti := uuid.New().String() // Generate unique token ID

	claims := &Claims{
		UserID: user.ID.String(),
		Email:  user.Email,
		Role:   user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        jti, // Set JWT ID for blacklist tracking
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.config.Auth.SecretKey))
}
