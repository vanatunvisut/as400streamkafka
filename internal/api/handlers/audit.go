package handlers

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/datasync/internal/repository"
	"github.com/datasync/internal/services"
	"github.com/datasync/pkg/config"
)

// AuditLogHandler handles audit log related requests.
type AuditLogHandler struct {
	auditService *services.AuditService
	config       *config.Config
}

// NewAuditLogHandler creates a new audit log handler.
func NewAuditLogHandler(cfg *config.Config, db *repository.DB) *AuditLogHandler {
	return &AuditLogHandler{
		auditService: services.NewAuditService(db, db.Logger()),
		config:       cfg,
	}
}

// AuditLogResponse represents an audit log entry in API responses.
type AuditLogResponse struct {
	ID         int64                  `json:"id"`
	UserID     *string                `json:"user_id,omitempty"`
	Action     string                 `json:"action"`
	EntityType string                 `json:"entity_type"`
	EntityID   *string                `json:"entity_id,omitempty"`
	Details    map[string]interface{} `json:"details"`
	IPAddress  string                 `json:"ip_address"`
	CreatedAt  string                 `json:"created_at"`
}

// List returns all audit logs with pagination and filters.
// @Summary List audit logs
// @Description Get all audit logs with optional filtering
// @Tags Audit
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param limit query int false "Limit"
// @Param offset query int false "Offset"
// @Param user_id query string false "Filter by user ID"
// @Param action query string false "Filter by action"
// @Param entity_type query string false "Filter by entity type"
// @Param entity_id query string false "Filter by entity ID"
// @Success 200 {object} map[string]interface{}
// @Router /api/v1/audit-logs [get]
func (h *AuditLogHandler) List(c *fiber.Ctx) error {
	limit := 100
	offset := 0

	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}
	if offsetStr := c.Query("offset"); offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			offset = o
		}
	}

	// Build filters
	filters := make(map[string]interface{})

	if userIDStr := c.Query("user_id"); userIDStr != "" {
		if userID, err := uuid.Parse(userIDStr); err == nil {
			filters["user_id"] = userID
		}
	}

	if action := c.Query("action"); action != "" {
		filters["action"] = action
	}

	if entityType := c.Query("entity_type"); entityType != "" {
		filters["entity_type"] = entityType
	}

	if entityIDStr := c.Query("entity_id"); entityIDStr != "" {
		if entityID, err := uuid.Parse(entityIDStr); err == nil {
			filters["entity_id"] = entityID
		}
	}

	logs, total, err := h.auditService.List(limit, offset, filters)
	if err != nil {
		return InternalError(c, err.Error())
	}

	responses := make([]AuditLogResponse, len(logs))
	for i, log := range logs {
		details, _ := h.auditService.ParseDetails(log.Details)

		response := AuditLogResponse{
			ID:         log.ID,
			Action:     log.Action,
			EntityType: log.EntityType,
			Details:    details,
			IPAddress:  log.IPAddress,
			CreatedAt:  log.CreatedAt.Format("2006-01-02T15:04:05Z"),
		}

		if log.UserID != nil {
			userIDStr := log.UserID.String()
			response.UserID = &userIDStr
		}

		if log.EntityID != nil {
			entityIDStr := log.EntityID.String()
			response.EntityID = &entityIDStr
		}

		responses[i] = response
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    responses,
		"total":   total,
	})
}

// Get returns a specific audit log by ID.
// @Summary Get audit log
// @Description Get a specific audit log by ID
// @Tags Audit
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Audit log ID"
// @Success 200 {object} map[string]interface{}
// @Failure 404 {object} ErrorResponse
// @Router /api/v1/audit-logs/{id} [get]
func (h *AuditLogHandler) Get(c *fiber.Ctx) error {
	idStr := c.Params("id")
	if idStr == "" {
		return BadRequest(c, "Audit log ID is required")
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return BadRequest(c, "Invalid audit log ID format")
	}

	log, err := h.auditService.GetByID(id)
	if err != nil {
		return InternalError(c, err.Error())
	}
	if log == nil {
		return NotFound(c, "Audit log not found")
	}

	details, _ := h.auditService.ParseDetails(log.Details)

	response := AuditLogResponse{
		ID:         log.ID,
		Action:     log.Action,
		EntityType: log.EntityType,
		Details:    details,
		IPAddress:  log.IPAddress,
		CreatedAt:  log.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}

	if log.UserID != nil {
		userIDStr := log.UserID.String()
		response.UserID = &userIDStr
	}

	if log.EntityID != nil {
		entityIDStr := log.EntityID.String()
		response.EntityID = &entityIDStr
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    response,
	})
}

// ListByEntity returns audit logs for a specific entity.
// @Summary List audit logs by entity
// @Description Get audit logs for a specific entity
// @Tags Audit
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param entity_type query string true "Entity type"
// @Param entity_id query string true "Entity ID"
// @Param limit query int false "Limit"
// @Param offset query int false "Offset"
// @Success 200 {object} map[string]interface{}
// @Router /api/v1/audit-logs/entity [get]
func (h *AuditLogHandler) ListByEntity(c *fiber.Ctx) error {
	entityType := c.Query("entity_type")
	entityIDStr := c.Query("entity_id")

	if entityType == "" || entityIDStr == "" {
		return BadRequest(c, "Entity type and entity ID are required")
	}

	entityID, err := uuid.Parse(entityIDStr)
	if err != nil {
		return BadRequest(c, "Invalid entity ID format")
	}

	limit := 100
	offset := 0

	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}
	if offsetStr := c.Query("offset"); offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			offset = o
		}
	}

	logs, err := h.auditService.ListByEntity(entityType, entityID, limit, offset)
	if err != nil {
		return InternalError(c, err.Error())
	}

	responses := make([]AuditLogResponse, len(logs))
	for i, log := range logs {
		details, _ := h.auditService.ParseDetails(log.Details)

		response := AuditLogResponse{
			ID:         log.ID,
			Action:     log.Action,
			EntityType: log.EntityType,
			Details:    details,
			IPAddress:  log.IPAddress,
			CreatedAt:  log.CreatedAt.Format("2006-01-02T15:04:05Z"),
		}

		if log.UserID != nil {
			userIDStr := log.UserID.String()
			response.UserID = &userIDStr
		}

		if log.EntityID != nil {
			entityIDStr := log.EntityID.String()
			response.EntityID = &entityIDStr
		}

		responses[i] = response
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    responses,
		"total":   len(responses),
	})
}

// ListByUser returns audit logs for a specific user.
// @Summary List audit logs by user
// @Description Get audit logs for a specific user
// @Tags Audit
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param user_id query string true "User ID"
// @Param limit query int false "Limit"
// @Param offset query int false "Offset"
// @Success 200 {object} map[string]interface{}
// @Router /api/v1/audit-logs/user [get]
func (h *AuditLogHandler) ListByUser(c *fiber.Ctx) error {
	userIDStr := c.Query("user_id")

	if userIDStr == "" {
		return BadRequest(c, "User ID is required")
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return BadRequest(c, "Invalid user ID format")
	}

	limit := 100
	offset := 0

	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}
	if offsetStr := c.Query("offset"); offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			offset = o
		}
	}

	logs, err := h.auditService.ListByUser(userID, limit, offset)
	if err != nil {
		return InternalError(c, err.Error())
	}

	responses := make([]AuditLogResponse, len(logs))
	for i, log := range logs {
		details, _ := h.auditService.ParseDetails(log.Details)

		response := AuditLogResponse{
			ID:         log.ID,
			Action:     log.Action,
			EntityType: log.EntityType,
			Details:    details,
			IPAddress:  log.IPAddress,
			CreatedAt:  log.CreatedAt.Format("2006-01-02T15:04:05Z"),
		}

		if log.UserID != nil {
			userIDStr := log.UserID.String()
			response.UserID = &userIDStr
		}

		if log.EntityID != nil {
			entityIDStr := log.EntityID.String()
			response.EntityID = &entityIDStr
		}

		responses[i] = response
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    responses,
		"total":   len(responses),
	})
}
