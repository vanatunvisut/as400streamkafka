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

// InitialLoadHandler handles initial load job related requests.
type InitialLoadHandler struct {
	service *services.InitialLoadService
	config  *config.Config
}

// NewInitialLoadHandler creates a new initial load handler.
func NewInitialLoadHandler(cfg *config.Config, db *repository.DB) *InitialLoadHandler {
	return &InitialLoadHandler{
		service: services.NewInitialLoadService(cfg, db, db.Logger()),
		config:  cfg,
	}
}

// NewInitialLoadHandlerWithService creates a new initial load handler with a provided service.
func NewInitialLoadHandlerWithService(cfg *config.Config, db *repository.DB, service interface{}) *InitialLoadHandler {
	svc, ok := service.(*services.InitialLoadService)
	if !ok {
		// Fallback to creating a new service
		svc = services.NewInitialLoadService(cfg, db, db.Logger())
	}
	return &InitialLoadHandler{
		service: svc,
		config:  cfg,
	}
}

// CreateJobRequest represents the request to create an initial load job.
type CreateJobRequest struct {
	Name               string      `json:"name"`
	SourceConnectionID uuid.UUID   `json:"source_connection_id"`
	StreamIDs          []uuid.UUID `json:"stream_ids"`
	BatchSize          int         `json:"batch_size,omitempty"`
	ParallelTables     int         `json:"parallel_tables,omitempty"`
}

// Validate validates the CreateJobRequest
func (r *CreateJobRequest) Validate() error {
	v := validation.New()

	v.JobName("name", r.Name)

	if r.SourceConnectionID == uuid.Nil {
		v.AddError("source_connection_id", "is required")
	}
	if len(r.StreamIDs) == 0 {
		v.AddError("stream_ids", "at least one stream is required")
	}

	// Validate batch size if provided
	if r.BatchSize != 0 {
		v.IntRange("batch_size", r.BatchSize, 1, 100000)
	}

	// Validate parallel tables if provided
	if r.ParallelTables != 0 {
		v.IntRange("parallel_tables", r.ParallelTables, 1, 50)
	}

	if v.HasErrors() {
		return v.Errors()
	}
	return nil
}

// List returns all initial load jobs.
func (h *InitialLoadHandler) List(c *fiber.Ctx) error {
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

	jobs, total, err := h.service.List(limit, offset)
	if err != nil {
		return InternalError(c, err.Error())
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    jobs,
		"total":   total,
	})
}

// Create creates a new initial load job.
func (h *InitialLoadHandler) Create(c *fiber.Ctx) error {
	var req CreateJobRequest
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

	job, err := h.service.CreateJob(services.CreateJobRequest{
		Name:               req.Name,
		SourceConnectionID: req.SourceConnectionID,
		StreamIDs:          req.StreamIDs,
		BatchSize:          req.BatchSize,
		ParallelTables:     req.ParallelTables,
	}, userID)

	if err != nil {
		return InternalError(c, err.Error())
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    job,
	})
}

// Get returns a specific initial load job.
func (h *InitialLoadHandler) Get(c *fiber.Ctx) error {
	idStr := c.Params("id")
	if idStr == "" {
		return BadRequest(c, "Job ID is required")
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		return BadRequest(c, "Invalid job ID format")
	}

	job, err := h.service.Get(id)
	if err != nil {
		return InternalError(c, err.Error())
	}
	if job == nil {
		return NotFound(c, "Initial load job not found")
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    job,
	})
}

// Progress returns the progress of a specific job.
func (h *InitialLoadHandler) Progress(c *fiber.Ctx) error {
	idStr := c.Params("id")
	if idStr == "" {
		return BadRequest(c, "Job ID is required")
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		return BadRequest(c, "Invalid job ID format")
	}

	progress, err := h.service.GetJobProgress(id)
	if err != nil {
		if err.Error() == "job not found" {
			return NotFound(c, err.Error())
		}
		return InternalError(c, err.Error())
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"job_id":           progress.JobID.String(),
			"status":           progress.Status,
			"total_tables":     progress.TotalTables,
			"completed_tables": progress.CompletedTables,
			"total_rows":       progress.TotalRows,
			"processed_rows":   progress.ProcessedRows,
			"progress_percent": progress.ProgressPercentage,
			"eta":              progress.ETA,
			"started_at":       progress.StartedAt,
			"completed_at":     progress.CompletedAt,
			"error_message":    progress.ErrorMessage,
		},
	})
}

// Delete deletes an initial load job.
func (h *InitialLoadHandler) Delete(c *fiber.Ctx) error {
	idStr := c.Params("id")
	if idStr == "" {
		return BadRequest(c, "Job ID is required")
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		return BadRequest(c, "Invalid job ID format")
	}

	if err := h.service.DeleteJob(id); err != nil {
		if err.Error() == "initial load job not found" {
			return NotFound(c, err.Error())
		}
		return InternalError(c, err.Error())
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Job deleted",
	})
}

// Start starts an initial load job.
func (h *InitialLoadHandler) Start(c *fiber.Ctx) error {
	idStr := c.Params("id")
	if idStr == "" {
		return BadRequest(c, "Job ID is required")
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		return BadRequest(c, "Invalid job ID format")
	}

	if err := h.service.StartJob(id); err != nil {
		if err.Error() == "initial load job not found" {
			return NotFound(c, err.Error())
		}
		return InternalError(c, err.Error())
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Job started",
	})
}

// Pause pauses an initial load job.
func (h *InitialLoadHandler) Pause(c *fiber.Ctx) error {
	idStr := c.Params("id")
	if idStr == "" {
		return BadRequest(c, "Job ID is required")
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		return BadRequest(c, "Invalid job ID format")
	}

	if err := h.service.PauseJob(id); err != nil {
		if err.Error() == "initial load job not found" {
			return NotFound(c, err.Error())
		}
		return InternalError(c, err.Error())
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Job paused",
	})
}

// Resume resumes an initial load job.
func (h *InitialLoadHandler) Resume(c *fiber.Ctx) error {
	idStr := c.Params("id")
	if idStr == "" {
		return BadRequest(c, "Job ID is required")
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		return BadRequest(c, "Invalid job ID format")
	}

	if err := h.service.ResumeJob(id); err != nil {
		if err.Error() == "initial load job not found" {
			return NotFound(c, err.Error())
		}
		return InternalError(c, err.Error())
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Job resumed",
	})
}

// Cancel cancels an initial load job.
func (h *InitialLoadHandler) Cancel(c *fiber.Ctx) error {
	idStr := c.Params("id")
	if idStr == "" {
		return BadRequest(c, "Job ID is required")
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		return BadRequest(c, "Invalid job ID format")
	}

	if err := h.service.CancelJob(id); err != nil {
		if err.Error() == "initial load job not found" {
			return NotFound(c, err.Error())
		}
		return InternalError(c, err.Error())
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Job cancelled",
	})
}
