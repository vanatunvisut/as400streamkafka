package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/datasync/internal/services"
)

// AuditHelper provides helper methods for audit logging in handlers.
type AuditHelper struct {
	auditService *services.AuditService
}

// NewAuditHelper creates a new audit helper.
func NewAuditHelper(auditService *services.AuditService) *AuditHelper {
	return &AuditHelper{
		auditService: auditService,
	}
}

// GetUserID extracts the user ID from the Fiber context.
func GetUserID(c *fiber.Ctx) *uuid.UUID {
	userIDStr := c.Locals("user_id")
	if userIDStr == nil {
		return nil
	}

	userID, err := uuid.Parse(userIDStr.(string))
	if err != nil {
		return nil
	}

	return &userID
}

// GetIPAddress extracts the client IP address from the request.
func GetIPAddress(c *fiber.Ctx) string {
	// Try X-Forwarded-For first (for proxied requests)
	ip := c.Get("X-Forwarded-For")
	if ip != "" {
		return ip
	}

	// Try X-Real-IP
	ip = c.Get("X-Real-IP")
	if ip != "" {
		return ip
	}

	// Fall back to RemoteIP
	return c.IP()
}

// LogAction is a convenience method to log an audit action.
func (h *AuditHelper) LogAction(
	c *fiber.Ctx,
	action services.AuditAction,
	entityType services.AuditEntityType,
	entityID *uuid.UUID,
	details map[string]interface{},
) {
	userID := GetUserID(c)
	ipAddress := GetIPAddress(c)

	// Log audit action (errors are logged internally, no need to return)
	_ = h.auditService.Log(services.LogInput{
		UserID:     userID,
		Action:     action,
		EntityType: entityType,
		EntityID:   entityID,
		Details:    details,
		IPAddress:  ipAddress,
	})
}
