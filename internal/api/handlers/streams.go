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

// StreamHandler handles stream related requests.
type StreamHandler struct {
	streamService *services.StreamService
	auditHelper   *AuditHelper
	config        *config.Config
}

// NewStreamHandler creates a new stream handler.
func NewStreamHandler(cfg *config.Config, db *repository.DB) *StreamHandler {
	auditService := services.NewAuditService(db, db.Logger())
	return &StreamHandler{
		streamService: services.NewStreamService(cfg, db, db.Logger()),
		auditHelper:   NewAuditHelper(auditService),
		config:        cfg,
	}
}

// CreateStreamRequest represents the request to create a stream.
type CreateStreamRequest struct {
	Name               string `json:"name"`
	SourceConnectionID string `json:"source_connection_id"`
	SourceTable        string `json:"source_table"`
	KafkaTopic         string `json:"kafka_topic,omitempty"`
}

// Validate validates the CreateStreamRequest
func (r *CreateStreamRequest) Validate() error {
	v := validation.New()

	v.JobName("name", r.Name)
	v.Required("source_connection_id", r.SourceConnectionID, "Source connection ID")
	v.TableName("source_table", r.SourceTable)

	if r.KafkaTopic != "" {
		v.KafkaTopic("kafka_topic", r.KafkaTopic)
	}

	if v.HasErrors() {
		return v.Errors()
	}
	return nil
}

// UpdateStreamRequest represents the request to update a stream.
type UpdateStreamRequest struct {
	Name        string `json:"name"`
	SourceTable string `json:"source_table"`
	KafkaTopic  string `json:"kafka_topic"`
	IsActive    bool   `json:"is_active"`
}

// Validate validates the UpdateStreamRequest
func (r *UpdateStreamRequest) Validate() error {
	v := validation.New()

	v.JobName("name", r.Name)
	v.TableName("source_table", r.SourceTable)
	v.KafkaTopic("kafka_topic", r.KafkaTopic)

	if v.HasErrors() {
		return v.Errors()
	}
	return nil
}

// StreamResponse represents a stream response.
type StreamResponse struct {
	ID                 string `json:"id"`
	Name               string `json:"name"`
	SourceConnectionID string `json:"source_connection_id"`
	SourceTable        string `json:"source_table"`
	KafkaTopic         string `json:"kafka_topic"`
	IsActive           bool   `json:"is_active"`
	CreatedBy          string `json:"created_by,omitempty"`
	CreatedAt          string `json:"created_at"`
	UpdatedAt          string `json:"updated_at"`
}

// List returns all streams.
// @Summary List streams
// @Description Get all streams with optional filtering
// @Tags Streams
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param name query string false "Filter by name"
// @Param source_id query string false "Filter by source connection ID"
// @Param active query bool false "Filter by active status"
// @Param limit query int false "Limit results"
// @Param offset query int false "Offset results"
// @Success 200 {object} map[string]interface{}
// @Router /api/v1/streams [get]
func (h *StreamHandler) List(c *fiber.Ctx) error {
	filter := services.StreamFilter{
		Limit:  100,
		Offset: 0,
	}

	if nameStr := c.Query("name"); nameStr != "" {
		filter.Name = &nameStr
	}

	if sourceIDStr := c.Query("source_id"); sourceIDStr != "" {
		if sourceID, err := uuid.Parse(sourceIDStr); err == nil {
			filter.SourceConnectionID = &sourceID
		}
	}

	if activeStr := c.Query("active"); activeStr != "" {
		if active, err := strconv.ParseBool(activeStr); err == nil {
			filter.IsActive = &active
		}
	}

	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil {
			filter.Limit = l
		}
	}
	if offsetStr := c.Query("offset"); offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil {
			filter.Offset = o
		}
	}

	streams, total, err := h.streamService.List(filter)
	if err != nil {
		return InternalError(c, err.Error())
	}

	responses := make([]StreamResponse, len(streams))
	for i, stream := range streams {
		responses[i] = StreamResponse{
			ID:                 stream.ID.String(),
			Name:               stream.Name,
			SourceConnectionID: stream.SourceConnectionID.String(),
			SourceTable:        stream.SourceTable,
			KafkaTopic:         stream.KafkaTopic,
			IsActive:           stream.IsActive,
			CreatedBy:          stream.CreatedBy.String(),
			CreatedAt:          stream.CreatedAt.Format("2006-01-02T15:04:05Z"),
			UpdatedAt:          stream.UpdatedAt.Format("2006-01-02T15:04:05Z"),
		}
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    responses,
		"total":   total,
	})
}

// Create creates a new stream.
// @Summary Create stream
// @Description Create a new stream mapping a source table to a Kafka topic
// @Tags Streams
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateStreamRequest true "Stream details"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} ErrorResponse
// @Router /api/v1/streams [post]
func (h *StreamHandler) Create(c *fiber.Ctx) error {
	var req CreateStreamRequest
	if err := c.BodyParser(&req); err != nil {
		return BadRequest(c, "Invalid request body")
	}

	// Validate request
	if err := req.Validate(); err != nil {
		return ValidationError(c, err.Error())
	}

	// Parse source connection ID
	sourceConnID, err := uuid.Parse(req.SourceConnectionID)
	if err != nil {
		return BadRequest(c, "Invalid source connection ID format")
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

	// Create stream
	stream, err := h.streamService.Create(req.Name, req.SourceTable, req.KafkaTopic, sourceConnID, userID)
	if err != nil {
		return InternalError(c, err.Error())
	}

	// Log audit action
	h.auditHelper.LogAction(c, services.ActionCreate, services.EntityStream, &stream.ID, map[string]interface{}{
		"name":         stream.Name,
		"source_table": stream.SourceTable,
		"kafka_topic":  stream.KafkaTopic,
	})

	response := StreamResponse{
		ID:                 stream.ID.String(),
		Name:               stream.Name,
		SourceConnectionID: stream.SourceConnectionID.String(),
		SourceTable:        stream.SourceTable,
		KafkaTopic:         stream.KafkaTopic,
		IsActive:           stream.IsActive,
		CreatedBy:          stream.CreatedBy.String(),
		CreatedAt:          stream.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt:          stream.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    response,
	})
}

// Get returns a specific stream.
// @Summary Get stream
// @Description Get a specific stream by ID
// @Tags Streams
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Stream ID"
// @Success 200 {object} map[string]interface{}
// @Failure 404 {object} ErrorResponse
// @Router /api/v1/streams/{id} [get]
func (h *StreamHandler) Get(c *fiber.Ctx) error {
	idStr := c.Params("id")
	if idStr == "" {
		return BadRequest(c, "Stream ID is required")
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		return BadRequest(c, "Invalid stream ID format")
	}

	stream, err := h.streamService.Get(id)
	if err != nil {
		return InternalError(c, err.Error())
	}
	if stream == nil {
		return NotFound(c, "Stream not found")
	}

	response := StreamResponse{
		ID:                 stream.ID.String(),
		Name:               stream.Name,
		SourceConnectionID: stream.SourceConnectionID.String(),
		SourceTable:        stream.SourceTable,
		KafkaTopic:         stream.KafkaTopic,
		IsActive:           stream.IsActive,
		CreatedBy:          stream.CreatedBy.String(),
		CreatedAt:          stream.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt:          stream.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    response,
	})
}

// Update updates a stream.
// @Summary Update stream
// @Description Update an existing stream
// @Tags Streams
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Stream ID"
// @Param request body UpdateStreamRequest true "Stream details"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /api/v1/streams/{id} [put]
func (h *StreamHandler) Update(c *fiber.Ctx) error {
	idStr := c.Params("id")
	if idStr == "" {
		return BadRequest(c, "Stream ID is required")
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		return BadRequest(c, "Invalid stream ID format")
	}

	var req UpdateStreamRequest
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

	// Get original stream for audit log
	oldStream, _ := h.streamService.Get(id)

	stream, err := h.streamService.Update(id, req.Name, req.SourceTable, req.KafkaTopic, req.IsActive, userID)
	if err != nil {
		if err.Error() == "stream not found" {
			return NotFound(c, err.Error())
		}
		return InternalError(c, err.Error())
	}

	// Log audit action with before/after
	before := map[string]interface{}{}
	after := map[string]interface{}{
		"name":         stream.Name,
		"source_table": stream.SourceTable,
		"kafka_topic":  stream.KafkaTopic,
		"is_active":    stream.IsActive,
	}
	if oldStream != nil {
		before = map[string]interface{}{
			"name":         oldStream.Name,
			"source_table": oldStream.SourceTable,
			"kafka_topic":  oldStream.KafkaTopic,
			"is_active":    oldStream.IsActive,
		}
	}
	h.auditHelper.LogAction(c, services.ActionUpdate, services.EntityStream, &stream.ID, map[string]interface{}{
		"before": before,
		"after":  after,
	})

	response := StreamResponse{
		ID:                 stream.ID.String(),
		Name:               stream.Name,
		SourceConnectionID: stream.SourceConnectionID.String(),
		SourceTable:        stream.SourceTable,
		KafkaTopic:         stream.KafkaTopic,
		IsActive:           stream.IsActive,
		CreatedBy:          stream.CreatedBy.String(),
		CreatedAt:          stream.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt:          stream.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    response,
	})
}

// UpdateActive updates the active status of a stream.
// @Summary Update stream active status
// @Description Update the active status of a stream
// @Tags Streams
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Stream ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /api/v1/streams/{id}/active [patch]
func (h *StreamHandler) UpdateActive(c *fiber.Ctx) error {
	idStr := c.Params("id")
	if idStr == "" {
		return BadRequest(c, "Stream ID is required")
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		return BadRequest(c, "Invalid stream ID format")
	}

	var req struct {
		IsActive bool `json:"is_active"`
	}
	if err := c.BodyParser(&req); err != nil {
		return BadRequest(c, "Invalid request body")
	}

	// Get user ID from context
	var userID *uuid.UUID
	if userIDStr := c.Locals("user_id"); userIDStr != nil {
		if uid, err := uuid.Parse(userIDStr.(string)); err == nil {
			userID = &uid
		}
	}

	if err := h.streamService.UpdateActive(id, req.IsActive, userID); err != nil {
		if err.Error() == "stream not found" {
			return NotFound(c, err.Error())
		}
		return InternalError(c, err.Error())
	}

	// Log audit action
	h.auditHelper.LogAction(c, services.ActionUpdate, services.EntityStream, &id, map[string]interface{}{
		"is_active": req.IsActive,
	})

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Stream active status updated",
	})
}

// Delete deletes a stream.
// @Summary Delete stream
// @Description Delete a stream
// @Tags Streams
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Stream ID"
// @Success 200 {object} map[string]interface{}
// @Failure 404 {object} ErrorResponse
// @Router /api/v1/streams/{id} [delete]
func (h *StreamHandler) Delete(c *fiber.Ctx) error {
	idStr := c.Params("id")
	if idStr == "" {
		return BadRequest(c, "Stream ID is required")
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		return BadRequest(c, "Invalid stream ID format")
	}

	// Get user ID from context
	var userID *uuid.UUID
	if userIDStr := c.Locals("user_id"); userIDStr != nil {
		if uid, err := uuid.Parse(userIDStr.(string)); err == nil {
			userID = &uid
		}
	}

	// Get stream for audit log before deletion
	stream, _ := h.streamService.Get(id)

	if err := h.streamService.Delete(id, userID); err != nil {
		if err.Error() == "stream not found" {
			return NotFound(c, err.Error())
		}
		return InternalError(c, err.Error())
	}

	// Log audit action
	details := map[string]interface{}{}
	if stream != nil {
		details = map[string]interface{}{
			"name":         stream.Name,
			"source_table": stream.SourceTable,
			"kafka_topic":  stream.KafkaTopic,
		}
	}
	h.auditHelper.LogAction(c, services.ActionDelete, services.EntityStream, &id, details)

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Stream deleted",
	})
}

// ListBySource returns all streams for a source connection.
// @Summary List streams by source
// @Description Get all streams for a specific source connection
// @Tags Streams
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param source_id path string true "Source connection ID"
// @Success 200 {object} map[string]interface{}
// @Router /api/v1/sources/{source_id}/streams [get]
func (h *StreamHandler) ListBySource(c *fiber.Ctx) error {
	sourceIDStr := c.Params("source_id")
	if sourceIDStr == "" {
		return BadRequest(c, "Source connection ID is required")
	}

	sourceID, err := uuid.Parse(sourceIDStr)
	if err != nil {
		return BadRequest(c, "Invalid source connection ID format")
	}

	streams, err := h.streamService.ListBySourceConnection(sourceID)
	if err != nil {
		return InternalError(c, err.Error())
	}

	responses := make([]StreamResponse, len(streams))
	for i, stream := range streams {
		responses[i] = StreamResponse{
			ID:                 stream.ID.String(),
			Name:               stream.Name,
			SourceConnectionID: stream.SourceConnectionID.String(),
			SourceTable:        stream.SourceTable,
			KafkaTopic:         stream.KafkaTopic,
			IsActive:           stream.IsActive,
			CreatedBy:          stream.CreatedBy.String(),
			CreatedAt:          stream.CreatedAt.Format("2006-01-02T15:04:05Z"),
			UpdatedAt:          stream.UpdatedAt.Format("2006-01-02T15:04:05Z"),
		}
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    responses,
	})
}
