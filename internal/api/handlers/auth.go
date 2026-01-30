package handlers

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/datasync/internal/repository"
	"github.com/datasync/internal/services"
	"github.com/datasync/pkg/config"
)

// AuthHandler handles authentication related requests.
type AuthHandler struct {
	authService *services.AuthService
	auditHelper *AuditHelper
	config      *config.Config
}

// NewAuthHandler creates a new auth handler.
func NewAuthHandler(cfg *config.Config, db *repository.DB) *AuthHandler {
	auditService := services.NewAuditService(db, db.Logger())
	return &AuthHandler{
		authService: services.NewAuthService(cfg, db, db.Logger()),
		auditHelper: NewAuditHelper(auditService),
		config:      cfg,
	}
}

// LoginRequest represents the login request body.
type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
}

// LoginResponse represents the login response.
type LoginResponse struct {
	Success      bool   `json:"success"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
}

// Login handles user login.
// @Summary User login
// @Description Authenticate user and return JWT tokens
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body LoginRequest true "Login credentials"
// @Success 200 {object} LoginResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Router /api/v1/auth/login [post]
func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return BadRequest(c, "Invalid request body")
	}

	// Authenticate user
	accessToken, refreshToken, user, err := h.authService.Login(req.Email, req.Password)
	if err != nil {
		return Unauthorized(c, err.Error())
	}

	// Log successful login
	h.auditHelper.LogAction(c, services.ActionLogin, services.EntityUser, &user.ID, map[string]interface{}{
		"email": req.Email,
	})

	expiresIn := int64(h.config.Auth.AccessTokenExpiry.Seconds())

	return c.JSON(LoginResponse{
		Success:      true,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    expiresIn,
	})
}

// RefreshRequest represents the token refresh request.
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

// Refresh handles token refresh.
// @Summary Refresh access token
// @Description Get a new access token using refresh token
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body RefreshRequest true "Refresh token"
// @Success 200 {object} LoginResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Router /api/v1/auth/refresh [post]
func (h *AuthHandler) Refresh(c *fiber.Ctx) error {
	var req RefreshRequest
	if err := c.BodyParser(&req); err != nil {
		return BadRequest(c, "Invalid request body")
	}

	// Refresh token
	accessToken, err := h.authService.RefreshToken(req.RefreshToken)
	if err != nil {
		return Unauthorized(c, err.Error())
	}

	expiresIn := int64(h.config.Auth.AccessTokenExpiry.Seconds())

	return c.JSON(LoginResponse{
		Success:      true,
		AccessToken:  accessToken,
		RefreshToken: req.RefreshToken,
		ExpiresIn:    expiresIn,
	})
}

// LogoutRequest represents the logout request body.
type LogoutRequest struct {
	RefreshToken string `json:"refresh_token"` // Optional: invalidate refresh token too
}

// Logout handles user logout.
// @Summary User logout
// @Description Invalidate the current session and optionally the refresh token
// @Tags Auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body LogoutRequest false "Optional refresh token to invalidate"
// @Success 200 {object} map[string]interface{}
// @Router /api/v1/auth/logout [post]
func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	// Get access token from Authorization header
	authHeader := c.Get("Authorization")
	var accessToken string
	if authHeader != "" {
		// Extract Bearer token
		parts := strings.Split(authHeader, " ")
		if len(parts) == 2 && parts[0] == "Bearer" {
			accessToken = parts[1]
		}
	}

	// Invalidate access token
	if accessToken != "" {
		if err := h.authService.InvalidateToken(accessToken); err != nil {
			logger := h.authService.Logger()
			logger.Warn().Err(err).Msg("Failed to invalidate access token on logout")
			// Continue anyway - don't fail logout if blacklist is unavailable
		}
	}

	// Check if refresh token was provided and invalidate it too
	var req LogoutRequest
	if err := c.BodyParser(&req); err == nil && req.RefreshToken != "" {
		if err := h.authService.InvalidateToken(req.RefreshToken); err != nil {
			logger := h.authService.Logger()
			logger.Warn().Err(err).Msg("Failed to invalidate refresh token on logout")
			// Continue anyway
		}
	}

	// Log logout action
	userID := GetUserID(c)
	if userID != nil {
		h.auditHelper.LogAction(c, services.ActionLogout, services.EntityUser, userID, nil)
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Logged out successfully",
	})
}

// Me returns the current user information.
// @Summary Get current user
// @Description Get the currently authenticated user's information
// @Tags Auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} ErrorResponse
// @Router /api/v1/auth/me [get]
func (h *AuthHandler) Me(c *fiber.Ctx) error {
	// Get user ID from context (set by auth middleware)
	userIDStr := c.Locals("user_id")
	if userIDStr == nil {
		return Unauthorized(c, "User not found in context")
	}

	userID, err := uuid.Parse(userIDStr.(string))
	if err != nil {
		return InternalError(c, "Invalid user ID")
	}

	// Get user from database
	user, err := h.authService.GetUserByID(userID)
	if err != nil || user == nil {
		return NotFound(c, "User not found")
	}

	return c.JSON(fiber.Map{
		"success": true,
		"user": fiber.Map{
			"id":    user.ID.String(),
			"email": user.Email,
			"name":  user.Name,
			"role":  user.Role,
		},
	})
}
