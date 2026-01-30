package handlers

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/datasync/internal/repository"
	"github.com/datasync/internal/services"
	"github.com/datasync/pkg/config"
	"github.com/datasync/pkg/validation"
)

// SourceHandler handles source connection related requests.
type SourceHandler struct {
	sourceService *services.SourceService
	auditHelper   *AuditHelper
	config        *config.Config
}

// NewSourceHandler creates a new source handler.
func NewSourceHandler(cfg *config.Config, db *repository.DB) *SourceHandler {
	auditService := services.NewAuditService(db, db.Logger())
	return &SourceHandler{
		sourceService: services.NewSourceService(cfg, db, db.Logger()),
		auditHelper:   NewAuditHelper(auditService),
		config:        cfg,
	}
}

// CreateSourceRequest represents the request to create a source connection.
type CreateSourceRequest struct {
	Name     string `json:"name"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Library  string `json:"library"`
	Username string `json:"username"`
	Password string `json:"password"`
}

// Validate validates the CreateSourceRequest
func (r *CreateSourceRequest) Validate() error {
	v := validation.New()

	v.ConnectionName("name", r.Name)
	v.Host("host", r.Host)
	v.Port("port", r.Port)
	v.LibraryName("library", r.Library)
	v.Username("username", r.Username)
	v.Password("password", r.Password)

	if v.HasErrors() {
		return v.Errors()
	}
	return nil
}

// SourceResponse represents a source connection response.
type SourceResponse struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Host      string `json:"host"`
	Port      int    `json:"port"`
	Library   string `json:"library"`
	Username  string `json:"username"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// List returns all source connections.
// @Summary List source connections
// @Description Get all AS/400 source connections
// @Tags Sources
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Router /api/v1/sources [get]
func (h *SourceHandler) List(c *fiber.Ctx) error {
	limit := 100
	offset := 0

	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil {
			limit = l
		}
	}
	if offsetStr := c.Query("offset"); offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil {
			offset = o
		}
	}

	connections, total, err := h.sourceService.List(limit, offset)
	if err != nil {
		return InternalError(c, err.Error())
	}

	responses := make([]SourceResponse, len(connections))
	for i, conn := range connections {
		responses[i] = SourceResponse{
			ID:        conn.ID.String(),
			Name:      conn.Name,
			Host:      conn.Host,
			Port:      conn.Port,
			Library:   conn.Library,
			Username:  conn.Username,
			Status:    conn.Status,
			CreatedAt: conn.CreatedAt.Format("2006-01-02T15:04:05Z"),
			UpdatedAt: conn.UpdatedAt.Format("2006-01-02T15:04:05Z"),
		}
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    responses,
		"total":   total,
	})
}

// Create creates a new source connection.
// @Summary Create source connection
// @Description Create a new AS/400 source connection
// @Tags Sources
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateSourceRequest true "Source connection details"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} ErrorResponse
// @Router /api/v1/sources [post]
func (h *SourceHandler) Create(c *fiber.Ctx) error {
	var req CreateSourceRequest
	if err := c.BodyParser(&req); err != nil {
		return BadRequest(c, "Invalid request body")
	}

	// Validate request
	if err := req.Validate(); err != nil {
		return ValidationError(c, err.Error())
	}

	// Get user ID from context
	userIDStr := c.Locals("user_id")
	if userIDStr == nil {
		return Unauthorized(c, "User not found in context")
	}

	userID, err := uuid.Parse(userIDStr.(string))
	if err != nil {
		return InternalError(c, "Invalid user ID")
	}

	// Create connection
	conn, err := h.sourceService.Create(req.Name, req.Host, req.Port, req.Library, req.Username, req.Password, userID)
	if err != nil {
		return InternalError(c, err.Error())
	}

	// Log audit action
	h.auditHelper.LogAction(c, services.ActionCreate, services.EntitySourceConnection, &conn.ID, map[string]interface{}{
		"name":    conn.Name,
		"host":    conn.Host,
		"port":    conn.Port,
		"library": conn.Library,
	})

	response := SourceResponse{
		ID:        conn.ID.String(),
		Name:      conn.Name,
		Host:      conn.Host,
		Port:      conn.Port,
		Library:   conn.Library,
		Username:  conn.Username,
		Status:    conn.Status,
		CreatedAt: conn.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt: conn.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    response,
	})
}

// Get returns a specific source connection.
// @Summary Get source connection
// @Description Get a specific AS/400 source connection by ID
// @Tags Sources
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Source connection ID"
// @Success 200 {object} map[string]interface{}
// @Failure 404 {object} ErrorResponse
// @Router /api/v1/sources/{id} [get]
func (h *SourceHandler) Get(c *fiber.Ctx) error {
	idStr := c.Params("id")
	if idStr == "" {
		return BadRequest(c, "Source ID is required")
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		return BadRequest(c, "Invalid source ID format")
	}

	conn, err := h.sourceService.Get(id)
	if err != nil {
		return InternalError(c, err.Error())
	}
	if conn == nil {
		return NotFound(c, "Source connection not found")
	}

	response := SourceResponse{
		ID:        conn.ID.String(),
		Name:      conn.Name,
		Host:      conn.Host,
		Port:      conn.Port,
		Library:   conn.Library,
		Username:  conn.Username,
		Status:    conn.Status,
		CreatedAt: conn.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt: conn.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    response,
	})
}

// Update updates a source connection.
// @Summary Update source connection
// @Description Update an existing AS/400 source connection
// @Tags Sources
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Source connection ID"
// @Param request body CreateSourceRequest true "Source connection details"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /api/v1/sources/{id} [put]
func (h *SourceHandler) Update(c *fiber.Ctx) error {
	idStr := c.Params("id")
	if idStr == "" {
		return BadRequest(c, "Source ID is required")
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		return BadRequest(c, "Invalid source ID format")
	}

	var req CreateSourceRequest
	if err := c.BodyParser(&req); err != nil {
		return BadRequest(c, "Invalid request body")
	}

	// Validate request
	if err := req.Validate(); err != nil {
		return ValidationError(c, err.Error())
	}

	// Get user ID from context
	var userID *uuid.UUID
	if userIDStr := c.Locals("user_id"); userIDStr != nil {
		if uid, err := uuid.Parse(userIDStr.(string)); err == nil {
			userID = &uid
		}
	}

	// Get original connection for audit log
	oldConn, _ := h.sourceService.Get(id)

	conn, err := h.sourceService.Update(id, req.Name, req.Host, req.Port, req.Library, req.Username, req.Password, userID)
	if err != nil {
		if err.Error() == "source connection not found" {
			return NotFound(c, err.Error())
		}
		return InternalError(c, err.Error())
	}

	// Log audit action with before/after
	before := map[string]interface{}{}
	after := map[string]interface{}{
		"name":    conn.Name,
		"host":    conn.Host,
		"port":    conn.Port,
		"library": conn.Library,
	}
	if oldConn != nil {
		before = map[string]interface{}{
			"name":    oldConn.Name,
			"host":    oldConn.Host,
			"port":    oldConn.Port,
			"library": oldConn.Library,
		}
	}
	h.auditHelper.LogAction(c, services.ActionUpdate, services.EntitySourceConnection, &conn.ID, map[string]interface{}{
		"before": before,
		"after":  after,
	})

	response := SourceResponse{
		ID:        conn.ID.String(),
		Name:      conn.Name,
		Host:      conn.Host,
		Port:      conn.Port,
		Library:   conn.Library,
		Username:  conn.Username,
		Status:    conn.Status,
		CreatedAt: conn.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt: conn.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    response,
	})
}

// Delete deletes a source connection.
// @Summary Delete source connection
// @Description Delete an AS/400 source connection
// @Tags Sources
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Source connection ID"
// @Success 200 {object} map[string]interface{}
// @Failure 404 {object} ErrorResponse
// @Router /api/v1/sources/{id} [delete]
func (h *SourceHandler) Delete(c *fiber.Ctx) error {
	idStr := c.Params("id")
	if idStr == "" {
		return BadRequest(c, "Source ID is required")
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		return BadRequest(c, "Invalid source ID format")
	}

	// Get user ID from context
	var userID *uuid.UUID
	if userIDStr := c.Locals("user_id"); userIDStr != nil {
		if uid, err := uuid.Parse(userIDStr.(string)); err == nil {
			userID = &uid
		}
	}

	// Get connection for audit log before deletion
	conn, _ := h.sourceService.Get(id)

	if err := h.sourceService.Delete(id, userID); err != nil {
		if err.Error() == "source connection not found" {
			return NotFound(c, err.Error())
		}
		return InternalError(c, err.Error())
	}

	// Log audit action
	details := map[string]interface{}{}
	if conn != nil {
		details = map[string]interface{}{
			"name":    conn.Name,
			"host":    conn.Host,
			"library": conn.Library,
		}
	}
	h.auditHelper.LogAction(c, services.ActionDelete, services.EntitySourceConnection, &id, details)

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Source connection deleted",
	})
}

// Test tests a source connection.
// @Summary Test source connection
// @Description Test connectivity to an AS/400 source
// @Tags Sources
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Source connection ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /api/v1/sources/{id}/test [post]
func (h *SourceHandler) Test(c *fiber.Ctx) error {
	idStr := c.Params("id")
	if idStr == "" {
		return BadRequest(c, "Source ID is required")
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		return BadRequest(c, "Invalid source ID format")
	}

	if err := h.sourceService.TestConnection(id); err != nil {
		if err.Error() == "source connection not found" {
			return NotFound(c, err.Error())
		}
		return InternalError(c, err.Error())
	}

	// Log test action
	h.auditHelper.LogAction(c, services.ActionTest, services.EntitySourceConnection, &id, map[string]interface{}{
		"result": "success",
	})

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Connection test successful",
	})
}

// ListTables returns tables from a source connection.
// @Summary List tables
// @Description Get all tables from an AS/400 source connection
// @Tags Sources
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Source connection ID"
// @Success 200 {object} map[string]interface{}
// @Failure 404 {object} ErrorResponse
// @Router /api/v1/sources/{id}/tables [get]
func (h *SourceHandler) ListTables(c *fiber.Ctx) error {
	idStr := c.Params("id")
	if idStr == "" {
		return BadRequest(c, "Source ID is required")
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		return BadRequest(c, "Invalid source ID format")
	}

	tables, err := h.sourceService.ListTables(id)
	if err != nil {
		if err.Error() == "source connection not found" {
			return NotFound(c, err.Error())
		}
		return InternalError(c, err.Error())
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    tables,
	})
}

// GetTableColumns returns columns for a specific table.
// @Summary Get table columns
// @Description Get columns for a specific table from an AS/400 source
// @Tags Sources
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Source connection ID"
// @Param table path string true "Table name"
// @Success 200 {object} map[string]interface{}
// @Failure 404 {object} ErrorResponse
// @Router /api/v1/sources/{id}/tables/{table}/columns [get]
func (h *SourceHandler) GetTableColumns(c *fiber.Ctx) error {
	idStr := c.Params("id")
	table := c.Params("table")
	if idStr == "" || table == "" {
		return BadRequest(c, "Source ID and table name are required")
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		return BadRequest(c, "Invalid source ID format")
	}

	// Validate table name to prevent SQL injection
	v := validation.New()
	v.TableName("table", table)
	if v.HasErrors() {
		return ValidationError(c, v.Errors().Error())
	}

	columns, err := h.sourceService.GetTableColumns(id, table)
	if err != nil {
		if err.Error() == "source connection not found" {
			return NotFound(c, err.Error())
		}
		return InternalError(c, err.Error())
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    columns,
	})
}
