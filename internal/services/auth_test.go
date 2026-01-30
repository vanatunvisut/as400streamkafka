package services

import (
	"errors"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"

	"github.com/datasync/internal/testutil"
	"github.com/datasync/pkg/config"
)

// setupAuthService creates a test auth service with mocked dependencies.
func setupAuthService(t *testing.T) (*AuthService, *testutil.MockUserRepository) {
	logger := zerolog.New(nil).Level(zerolog.Disabled)
	mockUserRepo := new(testutil.MockUserRepository)

	cfg := &config.Config{
		Auth: config.AuthConfig{
			SecretKey:          "test-secret-key-for-jwt-signing-32chars-min",
			AccessTokenExpiry:  15 * time.Minute,
			RefreshTokenExpiry: 7 * 24 * time.Hour,
		},
	}

	service := &AuthService{
		config:   cfg,
		userRepo: mockUserRepo,
		logger:   logger,
	}

	return service, mockUserRepo
}

func TestAuthService_Login_Success(t *testing.T) {
	service, mockRepo := setupAuthService(t)

	// Create a test user with hashed password
	testUser := testutil.NewTestUser()
	testUser.Email = "user@example.com"
	testUser.IsActive = true

	// Setup mock expectations
	mockRepo.On("GetByEmail", "user@example.com").Return(testUser, nil)

	// Execute login
	accessToken, refreshToken, user, err := service.Login("user@example.com", "password123")

	// Assert results
	assert.NoError(t, err)
	assert.NotEmpty(t, accessToken)
	assert.NotEmpty(t, refreshToken)
	assert.NotNil(t, user)
	assert.Equal(t, testUser.ID, user.ID)
	assert.Equal(t, testUser.Email, user.Email)

	mockRepo.AssertExpectations(t)
}

func TestAuthService_Login_UserNotFound(t *testing.T) {
	service, mockRepo := setupAuthService(t)

	// Setup mock to return no user
	mockRepo.On("GetByEmail", "nonexistent@example.com").Return(nil, nil)

	// Execute login
	accessToken, refreshToken, user, err := service.Login("nonexistent@example.com", "password123")

	// Assert results
	assert.Error(t, err)
	assert.Equal(t, "invalid credentials", err.Error())
	assert.Empty(t, accessToken)
	assert.Empty(t, refreshToken)
	assert.Nil(t, user)

	mockRepo.AssertExpectations(t)
}

func TestAuthService_Login_DatabaseError(t *testing.T) {
	service, mockRepo := setupAuthService(t)

	// Setup mock to return database error
	mockRepo.On("GetByEmail", "user@example.com").Return(nil, errors.New("database connection failed"))

	// Execute login
	accessToken, refreshToken, user, err := service.Login("user@example.com", "password123")

	// Assert results
	assert.Error(t, err)
	assert.Equal(t, "invalid credentials", err.Error())
	assert.Empty(t, accessToken)
	assert.Empty(t, refreshToken)
	assert.Nil(t, user)

	mockRepo.AssertExpectations(t)
}

func TestAuthService_Login_InactiveUser(t *testing.T) {
	service, mockRepo := setupAuthService(t)

	// Create an inactive test user
	testUser := testutil.NewTestUser()
	testUser.Email = "inactive@example.com"
	testUser.IsActive = false

	mockRepo.On("GetByEmail", "inactive@example.com").Return(testUser, nil)

	// Execute login
	accessToken, refreshToken, user, err := service.Login("inactive@example.com", "password123")

	// Assert results
	assert.Error(t, err)
	assert.Equal(t, "user account is disabled", err.Error())
	assert.Empty(t, accessToken)
	assert.Empty(t, refreshToken)
	assert.Nil(t, user)

	mockRepo.AssertExpectations(t)
}

func TestAuthService_Login_InvalidPassword(t *testing.T) {
	service, mockRepo := setupAuthService(t)

	testUser := testutil.NewTestUser()
	testUser.Email = "user@example.com"

	mockRepo.On("GetByEmail", "user@example.com").Return(testUser, nil)

	// Execute login with wrong password
	accessToken, refreshToken, user, err := service.Login("user@example.com", "wrongpassword")

	// Assert results
	assert.Error(t, err)
	assert.Equal(t, "invalid credentials", err.Error())
	assert.Empty(t, accessToken)
	assert.Empty(t, refreshToken)
	assert.Nil(t, user)

	mockRepo.AssertExpectations(t)
}

func TestAuthService_ParseToken_ValidToken(t *testing.T) {
	service, _ := setupAuthService(t)

	// Create a test user
	testUser := testutil.NewTestUser()

	// Generate a token
	token, err := service.generateAccessToken(testUser)
	assert.NoError(t, err)
	assert.NotEmpty(t, token)

	// Parse the token
	claims, err := service.ParseToken(token)

	// Assert results
	assert.NoError(t, err)
	assert.NotNil(t, claims)
	assert.Equal(t, testUser.ID.String(), claims.UserID)
	assert.Equal(t, testUser.Email, claims.Email)
	assert.Equal(t, testUser.Role, claims.Role)
}

func TestAuthService_ParseToken_InvalidToken(t *testing.T) {
	service, _ := setupAuthService(t)

	// Try to parse an invalid token
	claims, err := service.ParseToken("invalid.token.string")

	// Assert results
	assert.Error(t, err)
	assert.Nil(t, claims)
}

func TestAuthService_ParseToken_ExpiredToken(t *testing.T) {
	service, _ := setupAuthService(t)

	testUser := testutil.NewTestUser()

	// Generate an expired token manually
	expiresAt := time.Now().Add(-1 * time.Hour) // 1 hour in the past
	claims := &Claims{
		UserID: testUser.ID.String(),
		Email:  testUser.Email,
		Role:   testUser.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
			NotBefore: jwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(service.config.Auth.SecretKey))
	assert.NoError(t, err)

	// Try to parse the expired token
	parsedClaims, err := service.ParseToken(tokenString)

	// Assert results
	assert.Error(t, err)
	assert.Nil(t, parsedClaims)
}

func TestAuthService_RefreshToken_Success(t *testing.T) {
	service, mockRepo := setupAuthService(t)

	testUser := testutil.NewTestUser()

	// Generate a refresh token
	refreshToken, err := service.generateRefreshToken(testUser)
	assert.NoError(t, err)

	// Setup mock expectations
	mockRepo.On("GetByID", testUser.ID).Return(testUser, nil)

	// Execute refresh
	newAccessToken, err := service.RefreshToken(refreshToken)

	// Assert results
	assert.NoError(t, err)
	assert.NotEmpty(t, newAccessToken)

	// Verify the new access token is valid
	claims, err := service.ParseToken(newAccessToken)
	assert.NoError(t, err)
	assert.Equal(t, testUser.ID.String(), claims.UserID)

	mockRepo.AssertExpectations(t)
}

func TestAuthService_RefreshToken_InvalidToken(t *testing.T) {
	service, _ := setupAuthService(t)

	// Try to refresh with an invalid token
	newAccessToken, err := service.RefreshToken("invalid.token.string")

	// Assert results
	assert.Error(t, err)
	assert.Equal(t, "invalid refresh token", err.Error())
	assert.Empty(t, newAccessToken)
}

func TestAuthService_RefreshToken_UserNotFound(t *testing.T) {
	service, mockRepo := setupAuthService(t)

	testUser := testutil.NewTestUser()

	// Generate a refresh token
	refreshToken, err := service.generateRefreshToken(testUser)
	assert.NoError(t, err)

	// Setup mock to return no user
	mockRepo.On("GetByID", testUser.ID).Return(nil, nil)

	// Execute refresh
	newAccessToken, err := service.RefreshToken(refreshToken)

	// Assert results
	assert.Error(t, err)
	assert.Equal(t, "user not found", err.Error())
	assert.Empty(t, newAccessToken)

	mockRepo.AssertExpectations(t)
}

func TestAuthService_RefreshToken_InactiveUser(t *testing.T) {
	service, mockRepo := setupAuthService(t)

	testUser := testutil.NewTestUser()
	testUser.IsActive = false

	// Generate a refresh token
	refreshToken, err := service.generateRefreshToken(testUser)
	assert.NoError(t, err)

	// Setup mock to return inactive user
	mockRepo.On("GetByID", testUser.ID).Return(testUser, nil)

	// Execute refresh
	newAccessToken, err := service.RefreshToken(refreshToken)

	// Assert results
	assert.Error(t, err)
	assert.Equal(t, "user account is disabled", err.Error())
	assert.Empty(t, newAccessToken)

	mockRepo.AssertExpectations(t)
}

func TestAuthService_GetUserByID_Success(t *testing.T) {
	service, mockRepo := setupAuthService(t)

	testUser := testutil.NewTestUser()

	mockRepo.On("GetByID", testUser.ID).Return(testUser, nil)

	// Execute
	user, err := service.GetUserByID(testUser.ID)

	// Assert results
	assert.NoError(t, err)
	assert.NotNil(t, user)
	assert.Equal(t, testUser.ID, user.ID)
	assert.Equal(t, testUser.Email, user.Email)

	mockRepo.AssertExpectations(t)
}

func TestAuthService_GetUserByID_NotFound(t *testing.T) {
	service, mockRepo := setupAuthService(t)

	userID := uuid.New()

	mockRepo.On("GetByID", userID).Return(nil, nil)

	// Execute
	user, err := service.GetUserByID(userID)

	// Assert results
	assert.NoError(t, err)
	assert.Nil(t, user)

	mockRepo.AssertExpectations(t)
}

func TestAuthService_TokensContainCorrectClaims(t *testing.T) {
	service, _ := setupAuthService(t)

	testUser := testutil.NewTestUser()
	testUser.Role = "admin"

	// Generate tokens
	accessToken, err := service.generateAccessToken(testUser)
	assert.NoError(t, err)

	refreshToken, err := service.generateRefreshToken(testUser)
	assert.NoError(t, err)

	// Parse access token
	accessClaims, err := service.ParseToken(accessToken)
	assert.NoError(t, err)
	assert.Equal(t, testUser.ID.String(), accessClaims.UserID)
	assert.Equal(t, testUser.Email, accessClaims.Email)
	assert.Equal(t, "admin", accessClaims.Role)

	// Parse refresh token
	refreshClaims, err := service.ParseToken(refreshToken)
	assert.NoError(t, err)
	assert.Equal(t, testUser.ID.String(), refreshClaims.UserID)
	assert.Equal(t, testUser.Email, refreshClaims.Email)
	assert.Equal(t, "admin", refreshClaims.Role)

	// Verify expiry times are different
	assert.True(t, refreshClaims.ExpiresAt.After(accessClaims.ExpiresAt.Time))
}
